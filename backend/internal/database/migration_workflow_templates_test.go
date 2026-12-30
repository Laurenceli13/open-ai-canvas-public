package database

import (
	"path/filepath"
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
	if sample.CoverPath != "/discover/workflows/accessible-video.webp" || sample.NodeCount < 15 || sample.SnapshotPayloadJSON == "" {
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
