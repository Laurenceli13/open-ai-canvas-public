package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"yingce/backend/internal/model"
)

func (r *Repository) AudioVoiceProfiles(userID string) ([]model.VoiceProfile, error) {
	var profiles []model.VoiceProfile
	err := r.db.Where("user_id = ? AND status = ?", userID, "active").
		Order("favorite desc, last_used_at desc, created_at asc").
		Find(&profiles).Error
	return profiles, err
}

func (r *Repository) CountAudioVoiceProfiles(userID, provider, source string) (int64, error) {
	var count int64
	query := r.db.Model(&model.VoiceProfile{}).Where("user_id = ? AND status = ?", userID, "active")
	if provider != "" {
		query = query.Where("provider = ?", provider)
	}
	if source != "" {
		query = query.Where("source = ?", source)
	}
	err := query.Count(&count).Error
	return count, err
}

func (r *Repository) UpdateAudioVoiceProfile(userID, id string, updates map[string]any) error {
	updates["updated_at"] = time.Now()
	result := r.db.Model(&model.VoiceProfile{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userID, "active").
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) DeleteAudioVoiceProfile(userID, id string) error {
	result := r.db.Model(&model.VoiceProfile{}).
		Where("id = ? AND user_id = ? AND source = ? AND status = ?", id, userID, "voice_clone", "active").
		Updates(map[string]any{"status": "deleted", "updated_at": time.Now()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) UpsertAudioVoiceProfile(profile *model.VoiceProfile) error {
	if profile == nil {
		return gorm.ErrInvalidData
	}
	updates := map[string]any{
		"name":                   profile.Name,
		"source":                 profile.Source,
		"channel_id":             profile.ChannelID,
		"channel_model_id":       profile.ChannelModelID,
		"target_model":           profile.TargetModel,
		"language":               profile.Language,
		"timbre":                 profile.Timbre,
		"gender":                 profile.Gender,
		"scene":                  profile.Scene,
		"age":                    profile.Age,
		"tier":                   profile.Tier,
		"demo_audio_url":         profile.DemoAudioURL,
		"demo_expires_at":        profile.DemoExpiresAt,
		"compatible_models_json": profile.CompatibleModelsJSON,
		"provider_data_json":     profile.ProviderDataJSON,
		"favorite":               false,
		"last_used_at":           nil,
		"expires_at":             profile.ExpiresAt,
		"status":                 "active",
		"updated_at":             time.Now(),
	}
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "provider"}, {Name: "voice_key"}},
		DoUpdates: clause.Assignments(updates),
	}).Create(profile).Error
}

func (r *Repository) VoiceProfileReferenced(userID, id string) (bool, error) {
	var count int64
	err := r.db.Table("character_voice_bindings AS bindings").
		Joins("JOIN voice_profiles ON voice_profiles.id = bindings.voice_profile_id").
		Where("voice_profiles.user_id = ? AND bindings.voice_profile_id = ?", userID, id).
		Count(&count).Error
	if err != nil || count > 0 {
		return count > 0, err
	}
	err = r.db.Table("drama_casts AS casts").
		Joins("JOIN projects ON projects.id = casts.project_id").
		Where("projects.user_id = ? AND casts.voice_profile_id = ?", userID, id).
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) AudioVoiceCloneTaskForUser(userID, id string) (*model.AudioVoiceCloneTask, error) {
	var task model.AudioVoiceCloneTask
	if err := r.db.First(&task, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *Repository) AudioVoiceCloneTaskByIdempotency(userID, key string) (*model.AudioVoiceCloneTask, error) {
	var task model.AudioVoiceCloneTask
	if err := r.db.First(&task, "user_id = ? AND idempotency_key = ?", userID, key).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *Repository) AudioVoiceCloneTasks(userID string, limit int) ([]model.AudioVoiceCloneTask, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	var tasks []model.AudioVoiceCloneTask
	err := r.db.Where("user_id = ?", userID).Order("created_at desc").Limit(limit).Find(&tasks).Error
	return tasks, err
}

func (r *Repository) CreateAudioVoiceCloneTask(task *model.AudioVoiceCloneTask) error {
	return r.db.Create(task).Error
}

func (r *Repository) UpdateAudioVoiceCloneTask(id string, updates map[string]any) error {
	updates["updated_at"] = time.Now()
	return r.db.Model(&model.AudioVoiceCloneTask{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) ProcessingAudioVoiceCloneTasks(limit int) ([]model.AudioVoiceCloneTask, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	var tasks []model.AudioVoiceCloneTask
	err := r.db.Where("(status = ? OR (status = ? AND upstream_task_id <> '')) AND (last_checked_at IS NULL OR last_checked_at < ?)",
		model.AudioVoiceCloneStatusProcessing, model.AudioVoiceCloneStatusUncertain, time.Now().Add(-10*time.Second)).
		Order("last_checked_at asc NULLS FIRST, created_at asc").
		Limit(limit).Find(&tasks).Error
	return tasks, err
}

func (r *Repository) SaveAudioVoiceCatalogVersion(version *model.AudioVoiceCatalogVersion) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AudioVoiceCatalogVersion{}).
			Where("provider = ? AND active = ?", version.Provider, true).
			Update("active", false).Error; err != nil {
			return err
		}
		return tx.Create(version).Error
	})
}

func (r *Repository) ActiveAudioVoiceCatalog(provider string) (*model.AudioVoiceCatalogVersion, error) {
	var version model.AudioVoiceCatalogVersion
	err := r.db.Where("provider = ? AND active = ?", provider, true).
		Order("version desc").First(&version).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &version, err
}

func (r *Repository) AudioVoiceCatalogVersions() ([]model.AudioVoiceCatalogVersion, error) {
	var versions []model.AudioVoiceCatalogVersion
	err := r.db.Order("provider asc, version desc").Limit(100).Find(&versions).Error
	return versions, err
}

func (r *Repository) EnsureAudioVoiceCatalogVersion(version *model.AudioVoiceCatalogVersion) error {
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(version).Error
}
