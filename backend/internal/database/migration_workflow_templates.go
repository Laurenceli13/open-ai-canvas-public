package database

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"yingce/backend/builtin"
	"yingce/backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type workflowTemplateSeedItem struct {
	ID                  string   `json:"id"`
	Title               string   `json:"title"`
	Description         string   `json:"description"`
	Category            string   `json:"category"`
	TemplateKind        string   `json:"templateKind"`
	Tags                []string `json:"tags"`
	CoverPath           string   `json:"coverPath"`
	NodeCount           int      `json:"nodeCount"`
	SnapshotPayloadJSON string   `json:"snapshotPayloadJson"`
	SourceCanvasID      string   `json:"sourceCanvasId"`
	SourceUserID        string   `json:"sourceUserId"`
	SortOrder           int      `json:"sortOrder"`
	ExecutablePilot     bool     `json:"executablePilot"`
	ExecutableTemplate  bool     `json:"executableTemplate"`
}

func loadWorkflowTemplates() ([]workflowTemplateSeedItem, error) {
	data, err := builtin.FS.ReadFile("omniboard/discover_catalog.json")
	if err != nil {
		return nil, fmt.Errorf("读取行业工作流画布目录失败: %w", err)
	}
	var catalog struct {
		Items []workflowTemplateSeedItem `json:"items"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("解析行业工作流画布目录失败: %w", err)
	}
	if len(catalog.Items) == 0 {
		return nil, fmt.Errorf("行业工作流画布目录为空")
	}
	return catalog.Items, nil
}

func loadAgentBlueprintTemplates() ([]workflowTemplateSeedItem, error) {
	data, err := builtin.FS.ReadFile("mineagent/blueprint_catalog.json")
	if err != nil {
		return nil, fmt.Errorf("读取 Agent 编排历史蓝图目录失败: %w", err)
	}
	var catalog struct {
		Items []workflowTemplateSeedItem `json:"items"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("解析 Agent 编排历史蓝图目录失败: %w", err)
	}
	if len(catalog.Items) == 0 {
		return nil, fmt.Errorf("Agent 编排历史蓝图目录为空")
	}
	return catalog.Items, nil
}

func loadMineAgentExecutableTemplates() ([]workflowTemplateSeedItem, error) {
	data, err := builtin.FS.ReadFile("mineagent/discover_catalog.json")
	if err != nil {
		return nil, fmt.Errorf("读取 MineAgent 可执行媒体模板目录失败: %w", err)
	}
	var catalog struct {
		Items []workflowTemplateSeedItem `json:"items"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("解析 MineAgent 可执行媒体模板目录失败: %w", err)
	}
	if len(catalog.Items) == 0 {
		return nil, fmt.Errorf("MineAgent 可执行媒体模板目录为空")
	}
	return catalog.Items, nil
}

func migrateWorkflowTemplateCatalog(tx *gorm.DB) error {
	if err := tx.AutoMigrate(&model.DiscoverCanvas{}); err != nil {
		return fmt.Errorf("迁移发现画布表失败: %w", err)
	}
	items, err := loadWorkflowTemplates()
	if err != nil {
		return err
	}
	stamp := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	rows := make([]model.DiscoverCanvas, 0, len(items))
	for _, item := range items {
		if item.ID == "" || item.Title == "" || item.Category == "" || item.SnapshotPayloadJSON == "" {
			return fmt.Errorf("行业工作流画布 %q 元数据不完整", item.ID)
		}
		templateKind := strings.TrimSpace(item.TemplateKind)
		if templateKind == "" {
			templateKind = "executable"
		}
		sourceUserID := strings.TrimSpace(item.SourceUserID)
		if sourceUserID == "" {
			sourceUserID = "aimerfeng"
		}
		publishedAt := stamp
		rows = append(rows, model.DiscoverCanvas{
			ID:                      item.ID,
			SourceCanvasID:          item.SourceCanvasID,
			SourceUserID:            sourceUserID,
			Title:                   item.Title,
			Description:             item.Description,
			CoverPath:               item.CoverPath,
			Category:                item.Category,
			TemplateKind:            templateKind,
			TagsJSON:                model.EncodeDiscoverStringSlice(item.Tags),
			SnapshotPayloadJSON:     item.SnapshotPayloadJSON,
			SnapshotResourceIDsJSON: "[]",
			NodeCount:               item.NodeCount,
			Status:                  model.DiscoverCanvasStatusPublished,
			SortOrder:               item.SortOrder,
			CreatedBy:               "yingce-system",
			PublishedAt:             &publishedAt,
			CreatedAt:               stamp,
			UpdatedAt:               stamp,
		})
	}
	for start := 0; start < len(rows); start += 25 {
		end := start + 25
		if end > len(rows) {
			end = len(rows)
		}
		batch := rows[start:end]
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
			return fmt.Errorf("写入行业工作流画布失败: %w", err)
		}
	}
	return nil
}

// Only snapshots shipped in v138 are eligible. Admin-edited display fields
// are compared independently so a custom title does not block the upgrade.
type workflowPilotBaseline struct {
	hash, title, description string
	sortOrder                int
}

func migrateExecutableWorkflowPilots(tx *gorm.DB) error {
	baselines := map[string]workflowPilotBaseline{
		"wfd-c100541cfbe00002": {"7b60ba41ae236607047a8e7e92ab0412584ab92b72acadf853c8ff108dd7bb5a", "AI 角色设计工作流", "面向插画师、编剧、游戏团队、漫剧团队、创作者的AI 角色设计工作流，包含身份与目标、关系与冲突、外观锚点、动作与语气、连续性检查五个阶段。", 25},
		"wfd-ebcafc48cac58e9f": {"d3069444131ff3331f6ead2a6460574431a574134588879f3ca3220dc9265095", "短视频脚本与分镜", "面向短视频编导、MCN、品牌账号、直播团队的短视频脚本与分镜，包含开场钩子、信息节奏、镜头变化、行动号召、评论与迭代五个阶段。", 26},
		"wfd-f245f96385e2ad80": {"8ea59ad054028a35d66cd05a9073ab7718b6f2906540e0b0217384462323c7a1", "旁白脚本创作画布", "面向旁白作者、配音导演、教育内容、视频编导的旁白脚本创作画布，包含观众与目的、画面证据、旁白新增信息、节奏与语气、录音复盘五个阶段。", 13},
	}
	items, err := loadWorkflowTemplates()
	if err != nil {
		return err
	}
	for _, item := range items {
		old, ok := baselines[item.ID]
		if !ok || !item.ExecutablePilot {
			continue
		}
		if err := upgradeWorkflowPilot(tx, item, old); err != nil {
			return fmt.Errorf("更新可执行工作流 %s 失败: %w", item.ID, err)
		}
	}
	return nil
}

func migrateExecutableWorkflowCatalog(tx *gorm.DB) error {
	items, err := loadWorkflowTemplates()
	if err != nil {
		return err
	}
	wanted := make(map[string]struct{}, len(items))
	for _, item := range items {
		if !item.ExecutableTemplate {
			return fmt.Errorf("行业工作流画布 %s 缺少可执行标记", item.ID)
		}
		wanted[item.ID] = struct{}{}
		var row model.DiscoverCanvas
		result := tx.Unscoped().Where("id = ? AND created_by = ? AND source_user_id = ?", item.ID, "yingce-system", "aimerfeng").Limit(1).Find(&row)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			continue
		}
		if row.DeletedAt != nil {
			if err := deleteWorkflowTemplateArtifacts(tx, []string{row.ID}); err != nil {
				return err
			}
			if err := tx.Unscoped().Delete(&row).Error; err != nil {
				return err
			}
			continue
		}
		updates := map[string]any{
			"snapshot_payload_json": item.SnapshotPayloadJSON,
			"node_count":            item.NodeCount,
		}
		oldTitle := strings.TrimSuffix(item.Title, " · 可直接生成")
		if row.Title == oldTitle {
			updates["title"] = item.Title
		}
		if strings.HasPrefix(row.Description, "面向") && strings.Contains(row.Description, "，包含") && strings.HasSuffix(row.Description, "五个阶段。") {
			updates["description"] = item.Description
		}
		if row.TagsJSON == model.EncodeDiscoverStringSlice([]string{item.Category, oldTitle, "行业工作流"}) {
			updates["tags_json"] = model.EncodeDiscoverStringSlice(item.Tags)
		}
		if err := tx.Model(&model.DiscoverCanvas{}).Where("id = ? AND snapshot_payload_json = ?", row.ID, row.SnapshotPayloadJSON).Updates(updates).Error; err != nil {
			return err
		}
	}

	var rows []model.DiscoverCanvas
	if err := tx.Unscoped().Where("created_by = ? AND source_user_id = ?", "yingce-system", "aimerfeng").Find(&rows).Error; err != nil {
		return err
	}
	staleIDs := make([]string, 0)
	for _, row := range rows {
		if _, ok := wanted[row.ID]; !ok {
			staleIDs = append(staleIDs, row.ID)
		}
	}
	if len(staleIDs) > 0 {
		if err := deleteWorkflowTemplateArtifacts(tx, staleIDs); err != nil {
			return err
		}
		if err := tx.Unscoped().Where("id IN ?", staleIDs).Delete(&model.DiscoverCanvas{}).Error; err != nil {
			return err
		}
	}
	return migrateWorkflowTemplateCatalog(tx)
}

func migrateAgentBlueprintCatalog(tx *gorm.DB) error {
	if err := tx.AutoMigrate(&model.DiscoverCanvas{}); err != nil {
		return fmt.Errorf("迁移发现画布表失败: %w", err)
	}
	if err := tx.Model(&model.DiscoverCanvas{}).
		Where("created_by = ? AND source_user_id = ? AND (template_kind = ? OR template_kind IS NULL)", "yingce-system", "aimerfeng", "").
		Update("template_kind", "executable").Error; err != nil {
		return fmt.Errorf("回填媒体模板类型失败: %w", err)
	}

	items, err := loadAgentBlueprintTemplates()
	if err != nil {
		return err
	}
	stamp := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	wanted := make(map[string]struct{}, len(items))
	pending := make([]model.DiscoverCanvas, 0, len(items))
	for _, item := range items {
		if item.ID == "" || item.Title == "" || item.Category == "" || item.SnapshotPayloadJSON == "" || item.CoverPath == "" {
			return fmt.Errorf("MineAgent 编排蓝图 %q 元数据不完整", item.ID)
		}
		if item.TemplateKind != "agent-blueprint" {
			return fmt.Errorf("MineAgent 编排蓝图 %s 类型无效: %q", item.ID, item.TemplateKind)
		}
		if item.ExecutableTemplate {
			return fmt.Errorf("MineAgent 编排蓝图 %s 不能标记为可执行模板", item.ID)
		}
		sourceUserID := strings.TrimSpace(item.SourceUserID)
		if sourceUserID == "" {
			sourceUserID = "YT-Proteus-bot"
		}
		wanted[item.ID] = struct{}{}

		var row model.DiscoverCanvas
		result := tx.Unscoped().
			Where("id = ? AND created_by = ? AND source_user_id = ?", item.ID, "yingce-system", sourceUserID).
			Limit(1).
			Find(&row)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected > 0 && row.DeletedAt == nil {
			updates := map[string]any{
				"source_canvas_id":      item.SourceCanvasID,
				"snapshot_payload_json": item.SnapshotPayloadJSON,
				"node_count":            item.NodeCount,
				"template_kind":         item.TemplateKind,
			}
			if err := tx.Model(&model.DiscoverCanvas{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
				return fmt.Errorf("更新 MineAgent 编排蓝图 %s 失败: %w", item.ID, err)
			}
			continue
		}
		if result.RowsAffected > 0 {
			if err := deleteWorkflowTemplateArtifacts(tx, []string{row.ID}); err != nil {
				return err
			}
			if err := tx.Unscoped().Delete(&row).Error; err != nil {
				return err
			}
		}
		publishedAt := stamp
		pending = append(pending, model.DiscoverCanvas{
			ID:                      item.ID,
			SourceCanvasID:          item.SourceCanvasID,
			SourceUserID:            sourceUserID,
			Title:                   item.Title,
			Description:             item.Description,
			CoverPath:               item.CoverPath,
			Category:                item.Category,
			TemplateKind:            item.TemplateKind,
			TagsJSON:                model.EncodeDiscoverStringSlice(item.Tags),
			SnapshotPayloadJSON:     item.SnapshotPayloadJSON,
			SnapshotResourceIDsJSON: "[]",
			NodeCount:               item.NodeCount,
			Status:                  model.DiscoverCanvasStatusPublished,
			SortOrder:               item.SortOrder,
			CreatedBy:               "yingce-system",
			PublishedAt:             &publishedAt,
			CreatedAt:               stamp,
			UpdatedAt:               stamp,
		})
	}
	for start := 0; start < len(pending); start += 25 {
		end := min(start+25, len(pending))
		batch := pending[start:end]
		if err := tx.Create(&batch).Error; err != nil {
			return fmt.Errorf("写入 MineAgent 编排蓝图失败: %w", err)
		}
	}

	var rows []model.DiscoverCanvas
	if err := tx.Unscoped().
		Where("created_by = ? AND source_user_id = ?", "yingce-system", "YT-Proteus-bot").
		Find(&rows).Error; err != nil {
		return err
	}
	staleIDs := make([]string, 0)
	for _, row := range rows {
		if _, ok := wanted[row.ID]; !ok {
			staleIDs = append(staleIDs, row.ID)
		}
	}
	if len(staleIDs) > 0 {
		if err := deleteWorkflowTemplateArtifacts(tx, staleIDs); err != nil {
			return err
		}
		if err := tx.Unscoped().Where("id IN ?", staleIDs).Delete(&model.DiscoverCanvas{}).Error; err != nil {
			return err
		}
	}
	return nil
}

func migrateExecutableMineAgentCatalog(tx *gorm.DB) error {
	if err := tx.AutoMigrate(&model.DiscoverCanvas{}); err != nil {
		return fmt.Errorf("迁移发现画布表失败: %w", err)
	}
	items, err := loadMineAgentExecutableTemplates()
	if err != nil {
		return err
	}
	stamp := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	wanted := make(map[string]struct{}, len(items))
	pending := make([]model.DiscoverCanvas, 0, len(items))
	for _, item := range items {
		if item.ID == "" || item.Title == "" || item.Category == "" || item.SnapshotPayloadJSON == "" || item.CoverPath == "" {
			return fmt.Errorf("MineAgent 可执行媒体模板 %q 元数据不完整", item.ID)
		}
		if item.TemplateKind != "executable" || !item.ExecutableTemplate {
			return fmt.Errorf("MineAgent 媒体模板 %s 缺少可执行标记", item.ID)
		}
		sourceUserID := strings.TrimSpace(item.SourceUserID)
		if sourceUserID == "" {
			sourceUserID = "YT-Proteus-bot"
		}
		wanted[item.ID] = struct{}{}

		var row model.DiscoverCanvas
		result := tx.Unscoped().
			Where("id = ? AND created_by = ? AND source_user_id = ?", item.ID, "yingce-system", sourceUserID).
			Limit(1).
			Find(&row)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected > 0 && row.DeletedAt == nil {
			updates := map[string]any{
				"source_canvas_id":      item.SourceCanvasID,
				"snapshot_payload_json": item.SnapshotPayloadJSON,
				"node_count":            item.NodeCount,
				"template_kind":         item.TemplateKind,
			}
			baseTitle := strings.TrimSuffix(item.Title, " · 可直接生成")
			if row.Title == baseTitle+" · 编排蓝图" || row.Title == baseTitle {
				updates["title"] = item.Title
			}
			if row.Description == "" || strings.HasPrefix(row.Description, "基于 YT-Proteus-bot/MineAgent-Templates 的公开结构整理") {
				updates["description"] = item.Description
			}
			oldBlueprintTags := false
			for _, tag := range model.DecodeDiscoverStringSlice(row.TagsJSON) {
				if tag == "编排蓝图" {
					oldBlueprintTags = true
					break
				}
			}
			if oldBlueprintTags || strings.TrimSpace(row.TagsJSON) == "" || row.TagsJSON == "[]" {
				updates["tags_json"] = model.EncodeDiscoverStringSlice(item.Tags)
			}
			if strings.TrimSpace(row.CoverPath) == "" {
				updates["cover_path"] = item.CoverPath
			}
			if strings.TrimSpace(row.Category) == "" {
				updates["category"] = item.Category
			}
			if err := tx.Model(&model.DiscoverCanvas{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
				return fmt.Errorf("更新 MineAgent 可执行媒体模板 %s 失败: %w", item.ID, err)
			}
			continue
		}
		if result.RowsAffected > 0 {
			if err := deleteWorkflowTemplateArtifacts(tx, []string{row.ID}); err != nil {
				return err
			}
			if err := tx.Unscoped().Delete(&row).Error; err != nil {
				return err
			}
		}
		publishedAt := stamp
		pending = append(pending, model.DiscoverCanvas{
			ID:                      item.ID,
			SourceCanvasID:          item.SourceCanvasID,
			SourceUserID:            sourceUserID,
			Title:                   item.Title,
			Description:             item.Description,
			CoverPath:               item.CoverPath,
			Category:                item.Category,
			TemplateKind:            item.TemplateKind,
			TagsJSON:                model.EncodeDiscoverStringSlice(item.Tags),
			SnapshotPayloadJSON:     item.SnapshotPayloadJSON,
			SnapshotResourceIDsJSON: "[]",
			NodeCount:               item.NodeCount,
			Status:                  model.DiscoverCanvasStatusPublished,
			SortOrder:               item.SortOrder,
			CreatedBy:               "yingce-system",
			PublishedAt:             &publishedAt,
			CreatedAt:               stamp,
			UpdatedAt:               stamp,
		})
	}
	for start := 0; start < len(pending); start += 25 {
		end := min(start+25, len(pending))
		batch := pending[start:end]
		if err := tx.Create(&batch).Error; err != nil {
			return fmt.Errorf("写入 MineAgent 可执行媒体模板失败: %w", err)
		}
	}

	var rows []model.DiscoverCanvas
	if err := tx.Unscoped().
		Where("created_by = ? AND source_user_id = ?", "yingce-system", "YT-Proteus-bot").
		Find(&rows).Error; err != nil {
		return err
	}
	staleIDs := make([]string, 0)
	for _, row := range rows {
		if _, ok := wanted[row.ID]; !ok {
			staleIDs = append(staleIDs, row.ID)
		}
	}
	if len(staleIDs) > 0 {
		if err := deleteWorkflowTemplateArtifacts(tx, staleIDs); err != nil {
			return err
		}
		if err := tx.Unscoped().Where("id IN ?", staleIDs).Delete(&model.DiscoverCanvas{}).Error; err != nil {
			return err
		}
	}
	return nil
}

func deleteWorkflowTemplateArtifacts(tx *gorm.DB, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Where("discover_id IN ?", ids).Delete(&model.DiscoverCanvasLike{}).Error; err != nil {
		return err
	}
	return tx.Where("discover_id IN ?", ids).Delete(&model.DiscoverCanvasClone{}).Error
}

func upgradeWorkflowPilot(tx *gorm.DB, item workflowTemplateSeedItem, old workflowPilotBaseline) error {
	var row model.DiscoverCanvas
	result := tx.Where("id = ? AND source_canvas_id = ? AND source_user_id = ? AND created_by = ? AND deleted_at IS NULL", item.ID, item.SourceCanvasID, "aimerfeng", "yingce-system").Limit(1).Find(&row)
	if result.Error != nil || result.RowsAffected == 0 {
		return result.Error
	}
	if fmt.Sprintf("%x", sha256.Sum256([]byte(row.SnapshotPayloadJSON))) != old.hash {
		return nil
	}
	updates := map[string]any{"snapshot_payload_json": item.SnapshotPayloadJSON, "node_count": item.NodeCount}
	if row.Title == old.title {
		updates["title"] = item.Title
	}
	if row.Description == old.description {
		updates["description"] = item.Description
	}
	if row.TagsJSON == model.EncodeDiscoverStringSlice([]string{item.Category, old.title, "行业工作流"}) {
		updates["tags_json"] = model.EncodeDiscoverStringSlice(item.Tags)
	}
	if row.SortOrder == old.sortOrder {
		updates["sort_order"] = item.SortOrder
	}
	return tx.Model(&row).Where("deleted_at IS NULL AND snapshot_payload_json = ?", row.SnapshotPayloadJSON).Updates(updates).Error
}
