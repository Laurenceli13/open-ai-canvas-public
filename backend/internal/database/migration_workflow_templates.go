package database

import (
	"encoding/json"
	"fmt"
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
	Tags                []string `json:"tags"`
	CoverPath           string   `json:"coverPath"`
	NodeCount           int      `json:"nodeCount"`
	SnapshotPayloadJSON string   `json:"snapshotPayloadJson"`
	SourceCanvasID      string   `json:"sourceCanvasId"`
	SortOrder           int      `json:"sortOrder"`
}

func migrateWorkflowTemplateCatalog(tx *gorm.DB) error {
	if !tx.Migrator().HasColumn(&model.DiscoverCanvas{}, "CoverPath") {
		if err := tx.Migrator().AddColumn(&model.DiscoverCanvas{}, "CoverPath"); err != nil {
			return fmt.Errorf("添加发现画布静态封面字段失败: %w", err)
		}
	}
	data, err := builtin.FS.ReadFile("omniboard/discover_catalog.json")
	if err != nil {
		return fmt.Errorf("读取行业工作流画布目录失败: %w", err)
	}
	var catalog struct {
		Items []workflowTemplateSeedItem `json:"items"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		return fmt.Errorf("解析行业工作流画布目录失败: %w", err)
	}
	if len(catalog.Items) == 0 {
		return fmt.Errorf("行业工作流画布目录为空")
	}
	stamp := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	rows := make([]model.DiscoverCanvas, 0, len(catalog.Items))
	for _, item := range catalog.Items {
		if item.ID == "" || item.Title == "" || item.Category == "" || item.SnapshotPayloadJSON == "" {
			return fmt.Errorf("行业工作流画布 %q 元数据不完整", item.ID)
		}
		publishedAt := stamp
		rows = append(rows, model.DiscoverCanvas{
			ID:                      item.ID,
			SourceCanvasID:          item.SourceCanvasID,
			SourceUserID:            "aimerfeng",
			Title:                   item.Title,
			Description:             item.Description,
			CoverPath:               item.CoverPath,
			Category:                item.Category,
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
