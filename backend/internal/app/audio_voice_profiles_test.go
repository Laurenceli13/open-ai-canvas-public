package app

import (
	"testing"
	"time"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

func TestAudioVoiceProfileRenameFavoriteAndRecent(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.AutoMigrate(&model.VoiceProfile{}, &model.CharacterVoiceBinding{}, &model.Project{}, &model.DramaCast{}); err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	profile := model.VoiceProfile{ID: "voice-1", UserID: "user-1", Provider: "aliyun", VoiceKey: "aliyun:clone-1", Source: "voice_clone", Name: "旧名字", Status: "active"}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	name := "新名字"
	favorite := true
	updated, err := svc.UpdateAudioVoiceProfile("user-1", profile.ID, UpdateAudioVoiceProfileRequest{Name: &name, Favorite: &favorite, MarkUsed: true})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != name || !updated.Favorite || updated.LastUsedAt == nil {
		t.Fatalf("updated profile = %#v", updated)
	}
	if _, err := svc.UpdateAudioVoiceProfile("other-user", profile.ID, UpdateAudioVoiceProfileRequest{Favorite: &favorite}); err == nil {
		t.Fatal("cross-user update accepted")
	}
}

func TestDeleteAudioVoiceProfileBlocksReferencedClone(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.AutoMigrate(&model.VoiceProfile{}, &model.CharacterVoiceBinding{}, &model.Project{}, &model.DramaCast{}); err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	profile := model.VoiceProfile{ID: "voice-ref", UserID: "user-1", Provider: "aliyun", VoiceKey: "aliyun:clone-ref", Source: "voice_clone", Name: "引用音色", Status: "active"}
	project := model.Project{ID: "project-1", UserID: "user-1", Name: "测试项目", Status: model.ProjectStatusActive}
	cast := model.DramaCast{ID: "cast-1", ProjectID: project.ID, Kind: "character", Name: "角色", VoiceProfileID: profile.ID}
	for _, value := range []any{&profile, &project, &cast} {
		if err := db.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.DeleteAudioVoiceProfile("user-1", profile.ID); err == nil {
		t.Fatal("referenced clone voice was deleted")
	}
	cast.VoiceProfileID = ""
	if err := db.Save(&cast).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteAudioVoiceProfile("user-1", profile.ID); err != nil {
		t.Fatal(err)
	}
	var deleted model.VoiceProfile
	if err := db.First(&deleted, "id = ?", profile.ID).Error; err != nil {
		t.Fatal(err)
	}
	if deleted.Status != "deleted" {
		t.Fatalf("status = %q", deleted.Status)
	}
	if deleted.UpdatedAt.Before(time.Now().Add(-time.Minute)) {
		t.Fatalf("updatedAt = %v", deleted.UpdatedAt)
	}
}

func TestSaveClonedAudioVoiceProfileReactivatesDeletedKey(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.AutoMigrate(&model.VoiceProfile{}); err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	deleted := model.VoiceProfile{
		ID: "voice-old", UserID: "user-1", Provider: "aliyun", VoiceKey: "aliyun:same-key",
		Source: "voice_clone", Name: "旧音色", Status: "deleted",
	}
	if err := db.Create(&deleted).Error; err != nil {
		t.Fatal(err)
	}
	task := &model.AudioVoiceCloneTask{
		Provider: "aliyun", Name: "新音色", ChannelID: "channel-1", ChannelModelID: "model-1", ModelKey: "cosyvoice-v3-flash",
	}
	profile, err := svc.saveClonedAudioVoiceProfile("user-1", task, &AudioVoiceCloneResult{
		VoiceValue: "aliyun:same-key", VoiceID: "same-key", DemoAudioURL: "https://example.com/new.mp3",
	}, []string{"cosyvoice-v3-flash"})
	if err != nil {
		t.Fatal(err)
	}
	if profile.ID != deleted.ID || profile.Status != "active" || profile.Name != "新音色" || profile.DemoAudioURL != "https://example.com/new.mp3" {
		t.Fatalf("reactivated profile = %#v", profile)
	}
}
