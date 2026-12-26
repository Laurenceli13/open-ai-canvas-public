package app

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"yingce/backend/internal/audiovoices"
	"yingce/backend/internal/model"
)

type OfficialAudioVoiceCatalog struct {
	Provider string              `json:"provider"`
	Version  int                 `json:"version"`
	Source   string              `json:"sourceVersion"`
	SyncedAt time.Time           `json:"syncedAt"`
	Checksum string              `json:"checksum"`
	Data     []audiovoices.Voice `json:"data"`
}

type AudioVoiceCatalogSummary struct {
	Provider      string                `json:"provider"`
	Version       int                   `json:"version"`
	Source        string                `json:"sourceVersion"`
	SyncedAt      time.Time             `json:"syncedAt"`
	Checksum      string                `json:"checksum"`
	VoiceCount    int                   `json:"voiceCount"`
	HasUpdate     bool                  `json:"hasUpdate"`
	PendingChange audiovoices.ChangeSet `json:"pendingChanges"`
}

func normalizeAudioVoiceProvider(provider string) (string, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	switch provider {
	case "doubao", "aliyun", "tencent":
		return provider, nil
	default:
		return "", BadAuthRequest("不支持的音频音色供应商")
	}
}

func audioVoiceCatalogSnapshot(provider string) ([]audiovoices.Voice, string, error) {
	provider, err := normalizeAudioVoiceProvider(provider)
	if err != nil {
		return nil, "", err
	}
	voices, err := audiovoices.Voices(provider, "")
	if err != nil {
		return nil, "", err
	}
	checksum, err := audiovoices.Checksum(provider)
	if err != nil {
		return nil, "", err
	}
	return voices, checksum, nil
}

func decodeAudioVoiceCatalogItems(raw string) ([]audiovoices.Voice, error) {
	var voices []audiovoices.Voice
	if strings.TrimSpace(raw) == "" {
		return voices, nil
	}
	err := json.Unmarshal([]byte(raw), &voices)
	return voices, err
}

func filterAudioVoiceCatalog(voices []audiovoices.Voice, modelKey string) []audiovoices.Voice {
	modelKey = strings.ToLower(strings.TrimSpace(modelKey))
	switch modelKey {
	case "tencent_tts":
		modelKey = "tencent-tts"
	case "aliyun_cosyvoice":
		modelKey = "aliyun-cosyvoice"
	}
	result := make([]audiovoices.Voice, 0, len(voices))
	for _, voice := range voices {
		if modelKey == "" || voice.Model == "" || strings.EqualFold(voice.Model, modelKey) {
			result = append(result, voice)
		}
	}
	return result
}

func (s *Service) activeAudioVoiceCatalog(provider string) (*model.AudioVoiceCatalogVersion, error) {
	provider, err := normalizeAudioVoiceProvider(provider)
	if err != nil {
		return nil, err
	}
	version, err := s.repo.ActiveAudioVoiceCatalog(provider)
	if err == nil {
		return version, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// First use seeds the active version from the catalog embedded in this build.
	// Later builds never replace it until an administrator explicitly syncs.
	voices, checksum, err := audioVoiceCatalogSnapshot(provider)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(voices)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	seeded := &model.AudioVoiceCatalogVersion{
		ID: newID(), Provider: provider, Version: 1, Checksum: checksum, SourceVersion: audiovoices.Version,
		ItemsJSON: string(encoded), DiffJSON: `{"added":[],"removed":[],"renamed":[]}`, Active: true,
		SyncedAt: now, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.SaveAudioVoiceCatalogVersion(seeded); err != nil {
		// Another request may have seeded it concurrently.
		if current, loadErr := s.repo.ActiveAudioVoiceCatalog(provider); loadErr == nil {
			return current, nil
		}
		return nil, err
	}
	return seeded, nil
}

func (s *Service) OfficialAudioVoiceCatalog(provider, modelKey string) (*OfficialAudioVoiceCatalog, error) {
	version, err := s.activeAudioVoiceCatalog(provider)
	if err != nil {
		return nil, err
	}
	voices, err := decodeAudioVoiceCatalogItems(version.ItemsJSON)
	if err != nil {
		return nil, err
	}
	return &OfficialAudioVoiceCatalog{
		Provider: version.Provider, Version: version.Version, Source: version.SourceVersion,
		SyncedAt: version.SyncedAt, Checksum: version.Checksum, Data: filterAudioVoiceCatalog(voices, modelKey),
	}, nil
}

func (s *Service) AdminAudioVoiceCatalogs(actor *model.User) ([]AudioVoiceCatalogSummary, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	providers, err := audiovoices.Providers()
	if err != nil {
		return nil, err
	}
	result := make([]AudioVoiceCatalogSummary, 0, len(providers))
	for _, provider := range providers {
		current, err := s.activeAudioVoiceCatalog(provider)
		if err != nil {
			return nil, err
		}
		oldVoices, err := decodeAudioVoiceCatalogItems(current.ItemsJSON)
		if err != nil {
			return nil, err
		}
		nextVoices, nextChecksum, err := audioVoiceCatalogSnapshot(provider)
		if err != nil {
			return nil, err
		}
		pending := audiovoices.Compare(oldVoices, nextVoices)
		result = append(result, AudioVoiceCatalogSummary{
			Provider: provider, Version: current.Version, Source: current.SourceVersion,
			SyncedAt: current.SyncedAt, Checksum: current.Checksum, VoiceCount: len(oldVoices),
			HasUpdate: current.Checksum != nextChecksum, PendingChange: pending,
		})
	}
	return result, nil
}

func (s *Service) SyncAudioVoiceCatalog(actor *model.User, provider string) (*AudioVoiceCatalogSummary, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	provider, err := normalizeAudioVoiceProvider(provider)
	if err != nil {
		return nil, err
	}
	current, err := s.activeAudioVoiceCatalog(provider)
	if err != nil {
		return nil, err
	}
	oldVoices, err := decodeAudioVoiceCatalogItems(current.ItemsJSON)
	if err != nil {
		return nil, err
	}
	nextVoices, checksum, err := audioVoiceCatalogSnapshot(provider)
	if err != nil {
		return nil, err
	}
	changes := audiovoices.Compare(oldVoices, nextVoices)
	summary := &AudioVoiceCatalogSummary{
		Provider: provider, Version: current.Version, Source: current.SourceVersion,
		SyncedAt: current.SyncedAt, Checksum: current.Checksum, VoiceCount: len(oldVoices),
		HasUpdate: current.Checksum != checksum, PendingChange: changes,
	}
	if current.Checksum == checksum {
		summary.PendingChange = audiovoices.ChangeSet{Added: []audiovoices.VoiceChange{}, Removed: []audiovoices.VoiceChange{}, Renamed: []audiovoices.VoiceChange{}, Updated: []audiovoices.VoiceChange{}}
		return summary, nil
	}
	itemsJSON, err := json.Marshal(nextVoices)
	if err != nil {
		return nil, err
	}
	diffJSON, err := json.Marshal(changes)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	next := &model.AudioVoiceCatalogVersion{
		ID: newID(), Provider: provider, Version: current.Version + 1, Checksum: checksum,
		SourceVersion: audiovoices.Version, ItemsJSON: string(itemsJSON), DiffJSON: string(diffJSON),
		Active: true, SyncedAt: now, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.SaveAudioVoiceCatalogVersion(next); err != nil {
		return nil, err
	}
	if err := s.appendAdminAudit(actor, "audio_voice_catalog.sync", "audio_voice_catalog", provider,
		"同步官方音频音色目录", map[string]any{"version": next.Version, "added": len(changes.Added), "removed": len(changes.Removed), "renamed": len(changes.Renamed), "updated": len(changes.Updated)}); err != nil {
		return nil, err
	}
	return &AudioVoiceCatalogSummary{
		Provider: provider, Version: next.Version, Source: next.SourceVersion, SyncedAt: next.SyncedAt,
		Checksum: next.Checksum, VoiceCount: len(nextVoices), HasUpdate: false, PendingChange: changes,
	}, nil
}
