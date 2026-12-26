package app

import (
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

func TestOfficialAudioVoiceCatalogSeedsAndFiltersByModel(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.AutoMigrate(&model.AudioVoiceCatalogVersion{}); err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	catalog, err := svc.OfficialAudioVoiceCatalog("aliyun", "cosyvoice-v3-plus")
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Version != 1 || len(catalog.Data) == 0 {
		t.Fatalf("catalog = %#v", catalog)
	}
	for _, voice := range catalog.Data {
		if voice.Model != "cosyvoice-v3-plus" {
			t.Fatalf("filtered catalog contains %#v", voice)
		}
	}
}

func TestAdminAudioVoiceCatalogSyncIsVersionedAndReportsNoChange(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.AutoMigrate(&model.User{}, &model.AdminAuditEvent{}, &model.AudioVoiceCatalogVersion{}); err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin, Username: "admin", Status: model.UserStatusActive}
	if err := db.Create(admin).Error; err != nil {
		t.Fatal(err)
	}
	before, err := svc.AdminAudioVoiceCatalogs(admin)
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 3 {
		t.Fatalf("provider summaries = %d", len(before))
	}
	result, err := svc.SyncAudioVoiceCatalog(admin, "tencent")
	if err != nil {
		t.Fatal(err)
	}
	if result.HasUpdate || result.Version != 1 {
		t.Fatalf("sync result = %#v", result)
	}
}
