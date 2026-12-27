package repository

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"yingce/backend/internal/model"
)

var (
	ErrCreationConversationActiveTasks      = errors.New("创作对话仍有关联任务在执行")
	ErrCreationConversationUnsettledBilling = errors.New("创作对话仍有关联订单未结算")
)

func (r *Repository) ReadCreationConversationSnapshot(fn func(*Repository) error) error {
	options := &sql.TxOptions{ReadOnly: true}
	if r.Dialect() == "postgres" {
		options.Isolation = sql.LevelRepeatableRead
	}
	return r.db.Transaction(func(tx *gorm.DB) error { return fn(New(tx)) }, options)
}

func (r *Repository) CreationConversation(userID, id string) (*model.CreationConversation, error) {
	var row model.CreationConversation
	err := r.db.First(&row, "user_id = ? AND id = ?", userID, id).Error
	return &row, err
}

func (r *Repository) CreationConversationPage(userID, after string) ([]model.CreationConversation, error) {
	rows := []model.CreationConversation{}
	err := r.db.Where("user_id = ? AND id > ?", userID, after).Order("id").Limit(100).Find(&rows).Error
	return rows, err
}

func (r *Repository) CreationConversationMessages(userID, id string) ([]model.CreationConversationMessage, error) {
	rows := []model.CreationConversationMessage{}
	err := r.db.Where("user_id = ? AND conversation_id = ?", userID, id).Order("sequence, id").Find(&rows).Error
	return rows, err
}

type creationTaskMetadata struct {
	Metadata struct {
		Source         string `json:"source"`
		ConversationID string `json:"conversationId"`
	} `json:"metadata"`
}

func creationTaskContext(raw string) creationTaskMetadata {
	var value creationTaskMetadata
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &value)
	}
	return value
}

// DeleteCreationConversationTasks removes tasks owned by one conversation and
// their task-scoped artifacts. It runs inside the conversation mutation
// transaction; billing, request audit, resources and canvases remain intact.
func (r *Repository) DeleteCreationConversationTasks(userID, conversationID string) error {
	messageRows := []model.CreationConversationMessage{}
	if err := r.db.Select("payload_json").
		Where("user_id = ? AND conversation_id = ? AND deleted = ?", userID, conversationID, false).
		Find(&messageRows).Error; err != nil {
		return err
	}
	messageTaskIDs := make([]string, 0)
	seenMessageTaskIDs := make(map[string]struct{})
	for _, row := range messageRows {
		var payload struct {
			TaskIDs []string `json:"taskIds"`
		}
		if json.Unmarshal([]byte(row.PayloadJSON), &payload) != nil {
			continue
		}
		for _, taskID := range payload.TaskIDs {
			if taskID == "" {
				continue
			}
			if _, exists := seenMessageTaskIDs[taskID]; exists {
				continue
			}
			seenMessageTaskIDs[taskID] = struct{}{}
			messageTaskIDs = append(messageTaskIDs, taskID)
		}
	}

	metadataQuery := r.db.Where("user_id = ? AND input_json <> ''", userID)
	if r.Dialect() == "postgres" {
		metadataQuery = metadataQuery.Where(
			"input_json::jsonb -> 'metadata' ->> 'source' = ? AND input_json::jsonb -> 'metadata' ->> 'conversationId' = ?",
			"create-page", conversationID,
		)
	} else {
		metadataQuery = metadataQuery.Where(
			"json_valid(input_json) AND json_extract(input_json, '$.metadata.source') = ? AND json_extract(input_json, '$.metadata.conversationId') = ?",
			"create-page", conversationID,
		)
	}
	if r.Dialect() == "postgres" {
		metadataQuery = metadataQuery.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	matched := []model.Task{}
	if err := metadataQuery.Find(&matched).Error; err != nil {
		return err
	}
	taskIDs := make([]string, 0, len(matched)+len(messageTaskIDs))
	seenTaskIDs := make(map[string]struct{}, len(matched)+len(messageTaskIDs))
	for _, task := range matched {
		if _, exists := seenTaskIDs[task.ID]; exists {
			continue
		}
		seenTaskIDs[task.ID] = struct{}{}
		taskIDs = append(taskIDs, task.ID)
	}
	if len(messageTaskIDs) > 0 {
		candidateQuery := r.db.Where("user_id = ? AND id IN ?", userID, messageTaskIDs)
		if r.Dialect() == "postgres" {
			candidateQuery = candidateQuery.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		candidates := []model.Task{}
		if err := candidateQuery.Find(&candidates).Error; err != nil {
			return err
		}
		for _, task := range candidates {
			context := creationTaskContext(task.InputJSON)
			if context.Metadata.ConversationID != "" && context.Metadata.ConversationID != conversationID {
				continue
			}
			if context.Metadata.Source != "" && context.Metadata.Source != "create-page" {
				continue
			}
			if _, exists := seenTaskIDs[task.ID]; exists {
				continue
			}
			seenTaskIDs[task.ID] = struct{}{}
			taskIDs = append(taskIDs, task.ID)
		}
	}
	if len(taskIDs) == 0 {
		return nil
	}

	tasks := []model.Task{}
	taskQuery := r.db.Where("user_id = ? AND id IN ?", userID, taskIDs)
	if r.Dialect() == "postgres" {
		taskQuery = taskQuery.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := taskQuery.Find(&tasks).Error; err != nil {
		return err
	}
	orderIDs := make([]string, 0, len(tasks))
	for _, task := range tasks {
		switch task.Status {
		case model.TaskStatusSucceeded, model.TaskStatusFailed, model.TaskStatusCancelled:
		default:
			return ErrCreationConversationActiveTasks
		}
		if task.BillingOrderID != "" {
			orderIDs = append(orderIDs, task.BillingOrderID)
		}
	}
	var unsettled int64
	billingQuery := r.db.Model(&model.BillingOrder{})
	if len(orderIDs) > 0 {
		billingQuery = billingQuery.Where("(task_id IN ? OR id IN ?) AND status NOT IN ?", taskIDs, orderIDs, []model.BillingStatus{model.BillingStatusSettled, model.BillingStatusRefunded})
	} else {
		billingQuery = billingQuery.Where("task_id IN ? AND status NOT IN ?", taskIDs, []model.BillingStatus{model.BillingStatusSettled, model.BillingStatusRefunded})
	}
	if err := billingQuery.Count(&unsettled).Error; err != nil {
		return err
	}
	if unsettled > 0 {
		return ErrCreationConversationUnsettledBilling
	}
	if err := r.db.Where("task_id IN ?", taskIDs).Delete(&model.TaskResourceReference{}).Error; err != nil {
		return err
	}
	if err := r.db.Where("task_id IN ?", taskIDs).Delete(&model.Result{}).Error; err != nil {
		return err
	}
	if err := r.db.Where("task_id IN ?", taskIDs).Delete(&model.TaskLog{}).Error; err != nil {
		return err
	}
	if err := r.db.Where("task_id IN ?", taskIDs).Delete(&model.TaskTextDelta{}).Error; err != nil {
		return err
	}
	return r.db.Where("user_id = ? AND id IN ?", userID, taskIDs).Delete(&model.Task{}).Error
}

func (r *Repository) MutateCreationConversation(userID, id string, fn func(*model.CreationConversation, *Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		row := model.CreationConversation{UserID: userID, ID: id}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
			return err
		}
		// Acquire the same row write lock on SQLite and PostgreSQL before reading revisions.
		if err := tx.Model(&row).Where("user_id = ? AND id = ?", userID, id).UpdateColumn("revision", gorm.Expr("revision")).Error; err != nil {
			return err
		}
		scoped := New(tx)
		current, err := scoped.CreationConversation(userID, id)
		if err != nil {
			return err
		}
		if err := fn(current, scoped); err != nil {
			return err
		}
		return tx.Save(current).Error
	})
}

type CreationConversationMessageStats struct {
	Count        int64
	PayloadBytes int64
	MaxSequence  int64
}

// CreationConversationMessageStats 只读取消息规模，避免同步对话时把整段 payload 载入内存。
func (r *Repository) CreationConversationMessageStats(userID, id string) (CreationConversationMessageStats, error) {
	lengthExpr := "OCTET_LENGTH(payload_json)"
	if r.Dialect() == "sqlite" {
		lengthExpr = "LENGTH(CAST(payload_json AS BLOB))"
	}
	var stats CreationConversationMessageStats
	err := r.db.Model(&model.CreationConversationMessage{}).
		Select("COUNT(*) AS count, COALESCE(SUM("+lengthExpr+"), 0) AS payload_bytes, COALESCE(MAX(sequence), 0) AS max_sequence").
		Where("user_id = ? AND conversation_id = ?", userID, id).
		Scan(&stats).Error
	if err != nil {
		return stats, fmt.Errorf("读取创作对话消息统计失败：%w", err)
	}
	return stats, nil
}

func (r *Repository) CreationConversationMessagesByIDs(userID, id string, messageIDs []string) ([]model.CreationConversationMessage, error) {
	rows := []model.CreationConversationMessage{}
	if len(messageIDs) == 0 {
		return rows, nil
	}
	err := r.db.Where("user_id = ? AND conversation_id = ? AND id IN ?", userID, id, messageIDs).Order("sequence, id").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("读取创作对话消息失败：%w", err)
	}
	return rows, nil
}

func (r *Repository) SaveCreationConversationMessage(row *model.CreationConversationMessage, resources []string) error {
	if err := r.db.Save(row).Error; err != nil {
		return err
	}
	if err := r.db.Where("user_id = ? AND conversation_id = ? AND message_id = ?", row.UserID, row.ConversationID, row.ID).Delete(&model.CreationConversationResource{}).Error; err != nil {
		return err
	}
	for _, id := range resources {
		link := model.CreationConversationResource{UserID: row.UserID, ConversationID: row.ConversationID, MessageID: row.ID, ResourceID: id}
		if err := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&link).Error; err != nil {
			return err
		}
	}
	return nil
}

// Serialize media attachment with the resource cleanup transaction.
func (r *Repository) CreationHistoryResources(userID string, ids []string) ([]model.Resource, error) {
	rows := []model.Resource{}
	if len(ids) == 0 {
		return rows, nil
	}
	query := r.db.Where("user_id = ? AND id IN ?", userID, ids).Order("id")
	if r.Dialect() == "postgres" {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := query.Find(&rows).Error
	return rows, err
}

func (r *Repository) ClearCreationConversationMessages(userID, id string) error {
	if err := r.db.Where("user_id = ? AND conversation_id = ?", userID, id).Delete(&model.CreationConversationResource{}).Error; err != nil {
		return err
	}
	return r.db.Where("user_id = ? AND conversation_id = ?", userID, id).Delete(&model.CreationConversationMessage{}).Error
}
