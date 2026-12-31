package database

import (
	"path/filepath"
	"strings"
	"testing"

	"yingce/backend/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestWorkflowTemplateCatalogMigrationSeedsPublishedTemplates(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "workflow.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.DiscoverCanvas{}); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkflowTemplateCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkflowTemplateCatalog(db); err != nil {
		t.Fatalf("idempotent migration: %v", err)
	}
	var count int64
	if err := db.Model(&model.DiscoverCanvas{}).Where("status = ?", model.DiscoverCanvasStatusPublished).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 100 {
		t.Fatalf("published workflow templates = %d, want 100", count)
	}
	var sample model.DiscoverCanvas
	if err := db.First(&sample, "id = ?", "wfd-c4bf12b2842bbabc").Error; err != nil {
		t.Fatal(err)
	}
	if sample.CoverPath != "/discover/workflows/accessible-video.webp" || sample.NodeCount != 6 || sample.SnapshotPayloadJSON == "" {
		t.Fatalf("unexpected seeded template: %+v", sample)
	}
	if sample.SourceCanvasID == "" || sample.CreatedBy != "yingce-system" {
		t.Fatalf("seeded provenance missing: %+v", sample)
	}
	var first model.DiscoverCanvas
	if err := db.Where("status = ?", model.DiscoverCanvasStatusPublished).Order("sort_order DESC, id ASC").First(&first).Error; err != nil {
		t.Fatal(err)
	}
	if first.SortOrder != 33 {
		t.Fatalf("featured workflow sort order = %d, want 33", first.SortOrder)
	}
}

func TestExecutableWorkflowPilotMigrationUpdatesUnmodifiedRows(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "workflow-pilot.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.DiscoverCanvas{}); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkflowTemplateCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateExecutableWorkflowPilots(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateExecutableWorkflowPilots(db); err != nil {
		t.Fatalf("pilot migration is not idempotent: %v", err)
	}
	var pilot model.DiscoverCanvas
	if err := db.First(&pilot, "id = ?", "wfd-c100541cfbe00002").Error; err != nil {
		t.Fatal(err)
	}
	if pilot.NodeCount != 4 || pilot.SortOrder != 33 || pilot.Title != "AI 角色设计工作流 · 可直接生成" {
		t.Fatalf("unexpected executable pilot: %+v", pilot)
	}
}

func TestExecutableWorkflowCatalogMigrationReplacesOldRowsAndPreservesCustomDisplay(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "workflow-catalog.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.DiscoverCanvas{}, &model.DiscoverCanvasLike{}, &model.DiscoverCanvasClone{}); err != nil {
		t.Fatal(err)
	}
	oldRows := []model.DiscoverCanvas{
		{
			ID:                  "wfd-c4bf12b2842bbabc",
			SourceCanvasID:      "OmniBoard:omniboard-accessible-video",
			SourceUserID:        "aimerfeng",
			Title:               "无障碍视频内容画布",
			Description:         "面向内容团队、公共机构、教育机构、产品与品牌团队的无障碍视频内容画布，包含受众与障碍、脚本信息、视觉替代、字幕与音频描述、发布验收五个阶段。",
			CoverPath:           "/discover/workflows/accessible-video.webp",
			Category:            "教育与知识传播",
			TagsJSON:            `["教育与知识传播","无障碍视频内容画布","行业工作流"]`,
			SnapshotPayloadJSON: `{"nodes":[{"id":"old"}],"connections":[]}`,
			NodeCount:           29,
			Status:              model.DiscoverCanvasStatusPublished,
			SortOrder:           -1,
			CreatedBy:           "yingce-system",
		},
		{
			ID:                  "wfd-9c4492afb2828fd3",
			SourceCanvasID:      "OmniBoard:omniboard-ai-storyboard-canvas",
			SourceUserID:        "aimerfeng",
			Title:               "管理员自定义分镜模板",
			Description:         "管理员保留的说明",
			CoverPath:           "/custom/storyboard.webp",
			Category:            "影视、动画与故事创作",
			TagsJSON:            `["自定义"]`,
			SnapshotPayloadJSON: `{"nodes":[{"id":"old"}],"connections":[]}`,
			NodeCount:           29,
			Status:              model.DiscoverCanvasStatusPublished,
			SortOrder:           88,
			CreatedBy:           "yingce-system",
		},
		{
			ID:             "wfd-stale-old",
			SourceCanvasID: "OmniBoard:old-template",
			SourceUserID:   "aimerfeng",
			Title:          "旧模板",
			CreatedBy:      "yingce-system",
			Status:         model.DiscoverCanvasStatusPublished,
		},
	}
	if err := db.Create(&oldRows).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.DiscoverCanvasLike{ID: "like-stale", DiscoverID: "wfd-stale-old", UserID: "u1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.DiscoverCanvasClone{ID: "clone-stale", DiscoverID: "wfd-stale-old", UserID: "u1", Status: model.DiscoverCloneStatusSucceeded}).Error; err != nil {
		t.Fatal(err)
	}

	if err := migrateExecutableWorkflowCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateExecutableWorkflowCatalog(db); err != nil {
		t.Fatalf("executable catalog migration is not idempotent: %v", err)
	}

	var updated model.DiscoverCanvas
	if err := db.First(&updated, "id = ?", "wfd-c4bf12b2842bbabc").Error; err != nil {
		t.Fatal(err)
	}
	if updated.NodeCount != 6 || updated.Title != "无障碍视频内容画布 · 可直接生成" || updated.Description == oldRows[0].Description {
		t.Fatalf("old built-in template was not upgraded: %+v", updated)
	}
	if updated.TagsJSON != `["教育与知识传播","无障碍视频内容画布","可直接生成"]` {
		t.Fatalf("old built-in tags were not upgraded: %s", updated.TagsJSON)
	}

	var custom model.DiscoverCanvas
	if err := db.First(&custom, "id = ?", "wfd-9c4492afb2828fd3").Error; err != nil {
		t.Fatal(err)
	}
	if custom.Title != "管理员自定义分镜模板" || custom.Description != "管理员保留的说明" || custom.CoverPath != "/custom/storyboard.webp" || custom.TagsJSON != `["自定义"]` || custom.NodeCount != 6 {
		t.Fatalf("admin display fields were not preserved: %+v", custom)
	}
	if err := db.First(&model.DiscoverCanvas{}, "id = ?", "wfd-stale-old").Error; err == nil {
		t.Fatal("stale built-in template was not deleted")
	}
	var staleLike, staleClone int64
	if err := db.Model(&model.DiscoverCanvasLike{}).Where("discover_id = ?", "wfd-stale-old").Count(&staleLike).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.DiscoverCanvasClone{}).Where("discover_id = ?", "wfd-stale-old").Count(&staleClone).Error; err != nil {
		t.Fatal(err)
	}
	if staleLike != 0 || staleClone != 0 {
		t.Fatalf("stale template artifacts remain: likes=%d clones=%d", staleLike, staleClone)
	}
	var published int64
	if err := db.Model(&model.DiscoverCanvas{}).Where("status = ?", model.DiscoverCanvasStatusPublished).Count(&published).Error; err != nil {
		t.Fatal(err)
	}
	if published != 100 {
		t.Fatalf("published templates = %d, want 100", published)
	}
}

func TestAgentBlueprintCatalogMigrationSeedsPreservesAndCleansUp(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "agent-blueprints.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.DiscoverCanvas{}, &model.DiscoverCanvasLike{}, &model.DiscoverCanvasClone{}); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkflowTemplateCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateAgentBlueprintCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateAgentBlueprintCatalog(db); err != nil {
		t.Fatalf("Agent blueprint migration is not idempotent: %v", err)
	}

	items, err := loadAgentBlueprintTemplates()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 35 {
		t.Fatalf("Agent blueprint seed items = %d, want 35", len(items))
	}
	var blueprintCount, published int64
	if err := db.Model(&model.DiscoverCanvas{}).Where("template_kind = ?", "agent-blueprint").Count(&blueprintCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.DiscoverCanvas{}).Where("status = ?", model.DiscoverCanvasStatusPublished).Count(&published).Error; err != nil {
		t.Fatal(err)
	}
	if blueprintCount != 35 || published != 135 {
		t.Fatalf("blueprints=%d published=%d, want 35/135", blueprintCount, published)
	}

	sampleSeed := items[0]
	var sample model.DiscoverCanvas
	if err := db.First(&sample, "id = ?", sampleSeed.ID).Error; err != nil {
		t.Fatal(err)
	}
	if sample.TemplateKind != "agent-blueprint" || sample.SourceUserID != "YT-Proteus-bot" || sample.NodeCount != sampleSeed.NodeCount || sample.CreatedBy != "yingce-system" {
		t.Fatalf("unexpected seeded blueprint: %+v", sample)
	}

	custom := map[string]any{
		"title":       "管理员自定义编排蓝图",
		"description": "管理员保留的说明",
		"cover_path":  "/custom/blueprint.webp",
		"category":    "自定义编排",
		"tags_json":   `["自定义"]`,
		"sort_order":  88,
	}
	if err := db.Model(&model.DiscoverCanvas{}).Where("id = ?", sample.ID).Updates(custom).Error; err != nil {
		t.Fatal(err)
	}
	stale := model.DiscoverCanvas{
		ID:             "wfd-ma-stale",
		SourceCanvasID: "MineAgent:stale",
		SourceUserID:   "YT-Proteus-bot",
		Title:          "旧编排蓝图",
		CreatedBy:      "yingce-system",
		TemplateKind:   "agent-blueprint",
		Status:         model.DiscoverCanvasStatusPublished,
	}
	if err := db.Create(&stale).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.DiscoverCanvasLike{ID: "like-agent-stale", DiscoverID: stale.ID, UserID: "u1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.DiscoverCanvasClone{ID: "clone-agent-stale", DiscoverID: stale.ID, UserID: "u1", Status: model.DiscoverCloneStatusSucceeded}).Error; err != nil {
		t.Fatal(err)
	}

	if err := migrateAgentBlueprintCatalog(db); err != nil {
		t.Fatal(err)
	}
	var preserved model.DiscoverCanvas
	if err := db.First(&preserved, "id = ?", sample.ID).Error; err != nil {
		t.Fatal(err)
	}
	if preserved.Title != "管理员自定义编排蓝图" || preserved.Description != "管理员保留的说明" || preserved.CoverPath != "/custom/blueprint.webp" || preserved.Category != "自定义编排" || preserved.TagsJSON != `["自定义"]` || preserved.SortOrder != 88 {
		t.Fatalf("admin display fields were not preserved: %+v", preserved)
	}
	if preserved.TemplateKind != "agent-blueprint" || preserved.NodeCount != sampleSeed.NodeCount {
		t.Fatalf("managed blueprint fields were not refreshed: %+v", preserved)
	}
	if err := db.First(&model.DiscoverCanvas{}, "id = ?", stale.ID).Error; err == nil {
		t.Fatal("stale Agent blueprint was not deleted")
	}
	var staleLike, staleClone int64
	if err := db.Model(&model.DiscoverCanvasLike{}).Where("discover_id = ?", stale.ID).Count(&staleLike).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.DiscoverCanvasClone{}).Where("discover_id = ?", stale.ID).Count(&staleClone).Error; err != nil {
		t.Fatal(err)
	}
	if staleLike != 0 || staleClone != 0 {
		t.Fatalf("stale Agent blueprint artifacts remain: likes=%d clones=%d", staleLike, staleClone)
	}
	var media model.DiscoverCanvas
	if err := db.First(&media, "id = ?", "wfd-c4bf12b2842bbabc").Error; err != nil {
		t.Fatal(err)
	}
	if media.TemplateKind != "executable" || media.NodeCount != 6 {
		t.Fatalf("media template changed unexpectedly: %+v", media)
	}
}

func TestExecutableMineAgentCatalogMigrationReplacesBlueprints(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "executable-mineagent.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.DiscoverCanvas{}, &model.DiscoverCanvasLike{}, &model.DiscoverCanvasClone{}); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkflowTemplateCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateAgentBlueprintCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateExecutableMineAgentCatalog(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateExecutableMineAgentCatalog(db); err != nil {
		t.Fatalf("executable MineAgent migration is not idempotent: %v", err)
	}

	items, err := loadMineAgentExecutableTemplates()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 35 {
		t.Fatalf("executable MineAgent seed items = %d, want 35", len(items))
	}
	var executableCount, blueprintCount, published int64
	if err := db.Model(&model.DiscoverCanvas{}).Where("template_kind = ?", "executable").Count(&executableCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.DiscoverCanvas{}).Where("template_kind = ?", "agent-blueprint").Count(&blueprintCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.DiscoverCanvas{}).Where("status = ?", model.DiscoverCanvasStatusPublished).Count(&published).Error; err != nil {
		t.Fatal(err)
	}
	if executableCount != 135 || blueprintCount != 0 || published != 135 {
		t.Fatalf("executable=%d blueprints=%d published=%d, want 135/0/135", executableCount, blueprintCount, published)
	}

	sampleSeed := items[0]
	var sample model.DiscoverCanvas
	if err := db.First(&sample, "id = ?", sampleSeed.ID).Error; err != nil {
		t.Fatal(err)
	}
	if sample.Title != sampleSeed.Title || sample.Description != sampleSeed.Description || sample.TemplateKind != "executable" || sample.NodeCount != sampleSeed.NodeCount || sample.SourceUserID != "YT-Proteus-bot" {
		t.Fatalf("unexpected executable MineAgent row: %+v", sample)
	}
	if !strings.Contains(sample.SnapshotPayloadJSON, `"executableTemplate":true`) || strings.Contains(sample.SnapshotPayloadJSON, "blueprintReference") {
		t.Fatalf("snapshot was not replaced with an executable media workflow: %s", sample.SnapshotPayloadJSON)
	}

	customSeed := items[1]
	custom := map[string]any{
		"title":       "管理员自定义媒体模板",
		"description": "管理员保留的说明",
		"cover_path":  "/custom/mineagent.webp",
		"category":    "自定义分类",
		"tags_json":   `["自定义"]`,
		"sort_order":  88,
	}
	if err := db.Model(&model.DiscoverCanvas{}).Where("id = ?", customSeed.ID).Updates(custom).Error; err != nil {
		t.Fatal(err)
	}
	stale := model.DiscoverCanvas{
		ID:             "wfd-ma-executable-stale",
		SourceCanvasID: "MineAgent:stale-executable",
		SourceUserID:   "YT-Proteus-bot",
		Title:          "旧媒体模板",
		CreatedBy:      "yingce-system",
		TemplateKind:   "executable",
		Status:         model.DiscoverCanvasStatusPublished,
	}
	if err := db.Create(&stale).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.DiscoverCanvasLike{ID: "like-mineagent-stale", DiscoverID: stale.ID, UserID: "u1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.DiscoverCanvasClone{ID: "clone-mineagent-stale", DiscoverID: stale.ID, UserID: "u1", Status: model.DiscoverCloneStatusSucceeded}).Error; err != nil {
		t.Fatal(err)
	}

	if err := migrateExecutableMineAgentCatalog(db); err != nil {
		t.Fatal(err)
	}
	var preserved model.DiscoverCanvas
	if err := db.First(&preserved, "id = ?", customSeed.ID).Error; err != nil {
		t.Fatal(err)
	}
	if preserved.Title != "管理员自定义媒体模板" || preserved.Description != "管理员保留的说明" || preserved.CoverPath != "/custom/mineagent.webp" || preserved.Category != "自定义分类" || preserved.TagsJSON != `["自定义"]` || preserved.SortOrder != 88 {
		t.Fatalf("admin display fields were not preserved: %+v", preserved)
	}
	if preserved.TemplateKind != "executable" || preserved.NodeCount != customSeed.NodeCount {
		t.Fatalf("managed executable fields were not refreshed: %+v", preserved)
	}
	if err := db.First(&model.DiscoverCanvas{}, "id = ?", stale.ID).Error; err == nil {
		t.Fatal("stale executable MineAgent template was not deleted")
	}
	var staleLike, staleClone int64
	if err := db.Model(&model.DiscoverCanvasLike{}).Where("discover_id = ?", stale.ID).Count(&staleLike).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.DiscoverCanvasClone{}).Where("discover_id = ?", stale.ID).Count(&staleClone).Error; err != nil {
		t.Fatal(err)
	}
	if staleLike != 0 || staleClone != 0 {
		t.Fatalf("stale executable MineAgent artifacts remain: likes=%d clones=%d", staleLike, staleClone)
	}
	var media model.DiscoverCanvas
	if err := db.First(&media, "id = ?", "wfd-c4bf12b2842bbabc").Error; err != nil {
		t.Fatal(err)
	}
	if media.TemplateKind != "executable" || media.NodeCount != 6 {
		t.Fatalf("OmniBoard media template changed unexpectedly: %+v", media)
	}
}
