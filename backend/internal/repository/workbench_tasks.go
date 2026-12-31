package repository

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"yingce/backend/internal/model"
)

var (
	ErrWorkbenchTaskNotFound          = errors.New("workbench task not found")
	ErrWorkbenchTasksActive           = errors.New("workbench tasks are still active")
	ErrWorkbenchTasksUnsettledBilling = errors.New("workbench tasks have unsettled billing")
)

// DeleteWorkbenchTasks removes completed workbench history rows and their
// task-scoped artifacts. Generated resources, assets, billing and request
// audit rows are intentionally left for the service layer to handle by mode.
func (r *Repository) DeleteWorkbenchTasks(userID, kind string, ids []string) ([]model.Task, error) {
	var deleted []model.Task
	err := r.db.Transaction(func(tx *gorm.DB) error {
		query := tx.Where("user_id = ? AND workbench_kind = ? AND id IN ?", userID, kind, ids).Order("id")
		if r.Dialect() == "postgres" {
			query = query.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		tasks := []model.Task{}
		if err := query.Find(&tasks).Error; err != nil {
			return err
		}
		if len(tasks) != len(ids) {
			return ErrWorkbenchTaskNotFound
		}

		orderIDs := make([]string, 0, len(tasks))
		for _, task := range tasks {
			if !task.Status.IsTerminal() {
				return ErrWorkbenchTasksActive
			}
			if task.BillingOrderID != "" {
				orderIDs = append(orderIDs, task.BillingOrderID)
			}
		}

		billingQuery := tx.Model(&model.BillingOrder{}).Where("user_id = ?", userID)
		if len(orderIDs) > 0 {
			billingQuery = billingQuery.Where("(task_id IN ? OR id IN ?) AND status NOT IN ?", ids, orderIDs, []model.BillingStatus{model.BillingStatusSettled, model.BillingStatusRefunded})
		} else {
			billingQuery = billingQuery.Where("task_id IN ? AND status NOT IN ?", ids, []model.BillingStatus{model.BillingStatusSettled, model.BillingStatusRefunded})
		}
		var unsettled int64
		if err := billingQuery.Count(&unsettled).Error; err != nil {
			return err
		}
		if unsettled > 0 {
			return ErrWorkbenchTasksUnsettledBilling
		}

		if err := tx.Where("task_id IN ?", ids).Delete(&model.TaskResourceReference{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND task_id IN ?", userID, ids).Delete(&model.Result{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND task_id IN ?", userID, ids).Delete(&model.TaskLog{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND task_id IN ?", userID, ids).Delete(&model.TaskTextDelta{}).Error; err != nil {
			return err
		}
		result := tx.Where("user_id = ? AND workbench_kind = ? AND id IN ?", userID, kind, ids).Delete(&model.Task{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != int64(len(ids)) {
			return ErrWorkbenchTaskNotFound
		}
		deleted = tasks
		return nil
	})
	return deleted, err
}
