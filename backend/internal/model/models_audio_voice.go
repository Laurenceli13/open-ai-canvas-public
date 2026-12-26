package model

import "time"

const (
	AudioVoiceCloneStatusProcessing = "processing"
	AudioVoiceCloneStatusReady      = "ready"
	AudioVoiceCloneStatusFailed     = "failed"
	AudioVoiceCloneStatusUncertain  = "uncertain"
)

// AudioVoiceCloneTask stores the provider task and billing identity so a
// clone can be resumed after a browser refresh and reconciled by the worker.
type AudioVoiceCloneTask struct {
	ID              string     `json:"id" gorm:"primaryKey;size:36"`
	UserID          string     `json:"userId" gorm:"size:36;index;uniqueIndex:idx_audio_voice_clone_user_idempotency,priority:1"`
	IdempotencyKey  string     `json:"-" gorm:"size:160;uniqueIndex:idx_audio_voice_clone_user_idempotency,priority:2"`
	Provider        string     `json:"provider" gorm:"size:24;index"`
	ChannelID       string     `json:"channelId" gorm:"size:36;index"`
	ChannelModelID  string     `json:"channelModelId" gorm:"size:36;index"`
	ModelKey        string     `json:"modelKey" gorm:"size:120"`
	LogicalModelID  string     `json:"logicalModelId,omitempty" gorm:"size:36"`
	Name            string     `json:"name" gorm:"size:160"`
	Status          string     `json:"status" gorm:"size:24;index"`
	UpstreamTaskID  string     `json:"upstreamTaskId,omitempty" gorm:"size:160;index"`
	VoiceID         string     `json:"voiceId,omitempty" gorm:"size:200"`
	VoiceValue      string     `json:"voiceValue,omitempty" gorm:"size:240"`
	CustomSpeakerID string     `json:"customSpeakerId,omitempty" gorm:"size:160"`
	VoiceType       int64      `json:"voiceType,omitempty"`
	FastVoiceType   string     `json:"fastVoiceType,omitempty" gorm:"size:256"`
	DemoAudioURL    string     `json:"demoAudioUrl,omitempty" gorm:"type:text"`
	Error           string     `json:"error,omitempty" gorm:"size:1000"`
	BillingOrderID  string     `json:"billingOrderId,omitempty" gorm:"size:36;index"`
	VoiceProfileID  string     `json:"voiceProfileId,omitempty" gorm:"size:36;index"`
	LastCheckedAt   *time.Time `json:"lastCheckedAt,omitempty"`
	CompletedAt     *time.Time `json:"completedAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt" gorm:"index"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

// AudioVoiceCatalogVersion is the versioned, admin-synchronized official voice
// catalog. ItemsJSON stores the full provider snapshot used by API responses.
type AudioVoiceCatalogVersion struct {
	ID            string    `json:"id" gorm:"primaryKey;size:36"`
	Provider      string    `json:"provider" gorm:"size:24;index;uniqueIndex:idx_audio_voice_catalog_provider_version,priority:1"`
	Version       int       `json:"version" gorm:"uniqueIndex:idx_audio_voice_catalog_provider_version,priority:2"`
	Checksum      string    `json:"checksum" gorm:"size:64"`
	SourceVersion string    `json:"sourceVersion" gorm:"size:64"`
	ItemsJSON     string    `json:"-" gorm:"type:text"`
	DiffJSON      string    `json:"diffJson,omitempty" gorm:"type:text"`
	Active        bool      `json:"active" gorm:"index"`
	SyncedAt      time.Time `json:"syncedAt"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}
