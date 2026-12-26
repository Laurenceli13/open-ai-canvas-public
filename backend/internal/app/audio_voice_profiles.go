package app

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"yingce/backend/internal/model"
)

type AudioVoiceProfileFilter struct {
	Source      string
	Provider    string
	TargetModel string
	Favorite    bool
	Query       string
}

type UpdateAudioVoiceProfileRequest struct {
	Name     *string `json:"name"`
	Favorite *bool   `json:"favorite"`
	Used     bool    `json:"used"`
	MarkUsed bool    `json:"markUsed"`
}

func (s *Service) AudioVoiceProfiles(userID string, filter AudioVoiceProfileFilter) ([]VoiceProfileSummary, error) {
	all, err := s.ListVoiceProfiles(userID)
	if err != nil {
		return nil, err
	}
	source := strings.ToLower(strings.TrimSpace(filter.Source))
	provider := strings.ToLower(strings.TrimSpace(filter.Provider))
	targetModel := strings.ToLower(strings.TrimSpace(filter.TargetModel))
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	result := make([]VoiceProfileSummary, 0, len(all))
	for _, item := range all {
		if source != "" && item.Source != source {
			continue
		}
		if provider != "" && item.Provider != provider {
			continue
		}
		if targetModel != "" && item.TargetModel != "" && !strings.EqualFold(item.TargetModel, targetModel) {
			continue
		}
		if filter.Favorite && !item.Favorite {
			continue
		}
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{item.Name, item.VoiceKey, item.Provider, item.Language, item.Timbre, item.Scene, item.Tier}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		result = append(result, item)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Favorite != result[j].Favorite {
			return result[i].Favorite
		}
		if result[i].LastUsedAt != nil && result[j].LastUsedAt != nil {
			return result[i].LastUsedAt.After(*result[j].LastUsedAt)
		}
		if result[i].LastUsedAt != nil {
			return true
		}
		return false
	})
	return result, nil
}

func (s *Service) UpdateAudioVoiceProfile(userID, id string, request UpdateAudioVoiceProfileRequest) (*VoiceProfileSummary, error) {
	profile, err := s.repo.VoiceProfileForUser(userID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	updates := map[string]any{}
	if request.Name != nil {
		name := strings.TrimSpace(*request.Name)
		if name == "" || utf8.RuneCountInString(name) > 80 {
			return nil, BadAuthRequest("音色名称需为 1 到 80 个字符")
		}
		if profile.Source == "builtin" || profile.Provider == "openai_compatible" {
			return nil, BadAuthRequest("内置音色不能重命名")
		}
		updates["name"] = name
	}
	if request.Favorite != nil {
		updates["favorite"] = *request.Favorite
	}
	if request.Used || request.MarkUsed {
		updates["last_used_at"] = time.Now()
	}
	if len(updates) == 0 {
		return nil, BadAuthRequest("没有可更新的音色字段")
	}
	if err := s.repo.UpdateAudioVoiceProfile(userID, profile.ID, updates); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, BadAuthRequest("音色不存在或已删除")
		}
		return nil, err
	}
	profile, err = s.repo.VoiceProfileForUser(userID, profile.ID)
	if err != nil {
		return nil, err
	}
	summary := voiceProfileSummary(*profile)
	return &summary, nil
}

func (s *Service) DeleteAudioVoiceProfile(userID, id string) error {
	profile, err := s.repo.VoiceProfileForUser(userID, strings.TrimSpace(id))
	if err != nil {
		return err
	}
	if profile.Source != "voice_clone" {
		return BadAuthRequest("只能删除自己复刻的音色")
	}
	referenced, err := s.repo.VoiceProfileReferenced(userID, profile.ID)
	if err != nil {
		return err
	}
	if referenced {
		return BadAuthRequest("该音色已被角色卡使用，请先解除角色绑定后再删除")
	}
	if err := s.repo.DeleteAudioVoiceProfile(userID, profile.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return BadAuthRequest("音色不存在或已删除")
		}
		return err
	}
	return nil
}

func (s *Service) saveClonedAudioVoiceProfile(userID string, task *model.AudioVoiceCloneTask, result *AudioVoiceCloneResult, compatibleModels []string) (*model.VoiceProfile, error) {
	if task == nil || result == nil || result.VoiceValue == "" {
		return nil, BadAuthRequest("复刻音色结果无效")
	}
	now := time.Now()
	compatibleJSON, _ := json.Marshal(compatibleModels)
	profile := &model.VoiceProfile{
		ID: newID(), UserID: userID, Name: task.Name, Provider: task.Provider,
		VoiceKey: result.VoiceValue, Source: "voice_clone", ChannelID: task.ChannelID,
		ChannelModelID: task.ChannelModelID, TargetModel: task.ModelKey, Language: "按复刻样本",
		Timbre: "用户复刻音色", DemoAudioURL: result.DemoAudioURL, CompatibleModelsJSON: string(compatibleJSON),
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	providerData := map[string]any{
		"provider": task.Provider, "targetModel": task.ModelKey,
		"voiceId": result.VoiceID, "customSpeakerId": result.CustomSpeakerID,
		"voiceType": result.VoiceType, "fastVoiceType": result.FastVoiceType,
	}
	if encoded, err := json.Marshal(providerData); err == nil {
		profile.ProviderDataJSON = string(encoded)
	}
	if task.Provider == "tencent" {
		profile.Tier = "clone_2"
	} else if task.Provider == "aliyun" {
		profile.Tier = task.ModelKey
	} else if task.Provider == "doubao" {
		profile.Tier = "tts_2"
	}
	if err := s.repo.UpsertAudioVoiceProfile(profile); err != nil {
		return nil, err
	}
	existing, err := s.repo.VoiceProfileByKey(userID, task.Provider, result.VoiceValue)
	if err != nil {
		return nil, err
	}
	if task.Provider == "doubao" && result.DemoAudioURL != "" {
		_ = s.repo.UpdateAudioVoiceProfile(userID, existing.ID, map[string]any{"demo_audio_url": result.DemoAudioURL})
		existing.DemoAudioURL = result.DemoAudioURL
	}
	return existing, nil
}
