package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"yingce/backend/internal/model"
)

const audioVoiceClonePolicySettingKey = "audio_voice_clone_policy"

type AudioVoiceCloneProviderPolicy struct {
	Enabled          bool `json:"enabled"`
	MaxVoicesPerUser int  `json:"maxVoicesPerUser"`
}

type AudioVoiceClonePolicy struct {
	Providers map[string]AudioVoiceCloneProviderPolicy `json:"providers"`
	UpdatedAt *time.Time                               `json:"updatedAt,omitempty"`
}

type AudioVoiceCloneProviderConfig struct {
	Provider          string `json:"provider"`
	Enabled           bool   `json:"enabled"`
	AdminOnly         bool   `json:"adminOnly"`
	MaxVoicesPerUser  int    `json:"maxVoicesPerUser"`
	UsedVoices        int64  `json:"usedVoices"`
	RemainingVoices   int64  `json:"remainingVoices"`
	Remaining         int64  `json:"remaining"`
	EstimatedCredits  int64  `json:"estimatedCredits"`
	PriceMicrocredits int64  `json:"priceMicrocredits"`
	AvailableCredits  int64  `json:"availableCredits"`
	RequiresPayment   bool   `json:"requiresPayment"`
}

type AudioVoiceCloneConfig struct {
	AudioVoiceCloneProviderConfig
	Providers map[string]AudioVoiceCloneProviderConfig `json:"providers,omitempty"`
	IsAdmin   bool                                     `json:"isAdmin"`
}

func defaultAudioVoiceClonePolicy() AudioVoiceClonePolicy {
	return AudioVoiceClonePolicy{Providers: map[string]AudioVoiceCloneProviderPolicy{
		"aliyun":  {Enabled: true, MaxVoicesPerUser: 10},
		"tencent": {Enabled: false, MaxVoicesPerUser: 5},
		"doubao":  {Enabled: false, MaxVoicesPerUser: 1},
	}}
}

func normalizeAudioVoiceClonePolicy(input AudioVoiceClonePolicy) (AudioVoiceClonePolicy, error) {
	defaults := defaultAudioVoiceClonePolicy()
	result := AudioVoiceClonePolicy{Providers: map[string]AudioVoiceCloneProviderPolicy{}}
	for _, provider := range []string{"aliyun", "tencent", "doubao"} {
		item, ok := input.Providers[provider]
		if !ok {
			item = defaults.Providers[provider]
		}
		if item.MaxVoicesPerUser < 0 || item.MaxVoicesPerUser > 1000 {
			return AudioVoiceClonePolicy{}, BadAuthRequest("每个用户可保存的音色数量必须在 0 到 1000 之间")
		}
		result.Providers[provider] = item
	}
	return result, nil
}

func (s *Service) audioVoiceClonePolicy(ctx context.Context) (AudioVoiceClonePolicy, error) {
	setting, err := s.repo.WithContext(ctx).SystemSettingOptional(audioVoiceClonePolicySettingKey)
	if errors.Is(err, gorm.ErrRecordNotFound) || setting == nil {
		return defaultAudioVoiceClonePolicy(), nil
	}
	if err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	var value AudioVoiceClonePolicy
	if err := json.Unmarshal([]byte(setting.ValueJSON), &value); err != nil {
		return AudioVoiceClonePolicy{}, errors.New("声音复刻策略配置格式无效")
	}
	normalized, err := normalizeAudioVoiceClonePolicy(value)
	if err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	updatedAt := setting.UpdatedAt
	normalized.UpdatedAt = &updatedAt
	return normalized, nil
}

func (s *Service) AdminAudioVoiceClonePolicy(actor *model.User) (AudioVoiceClonePolicy, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	return s.audioVoiceClonePolicy(context.Background())
}

func (s *Service) UpdateAudioVoiceClonePolicy(actor *model.User, input AudioVoiceClonePolicy) (AudioVoiceClonePolicy, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	normalized, err := normalizeAudioVoiceClonePolicy(input)
	if err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	setting := &model.SystemSetting{Key: audioVoiceClonePolicySettingKey, ValueJSON: string(encoded), UpdatedBy: actor.ID}
	if current, currentErr := s.repo.SystemSettingOptional(audioVoiceClonePolicySettingKey); currentErr == nil && current != nil {
		setting.CreatedAt = current.CreatedAt
	}
	if err := s.repo.SaveSystemSetting(setting); err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	if err := s.appendAdminAudit(actor, "audio_voice_clone_policy.update", "system_setting", audioVoiceClonePolicySettingKey,
		"更新声音复刻开放策略", normalized.Providers); err != nil {
		return AudioVoiceClonePolicy{}, err
	}
	return s.audioVoiceClonePolicy(context.Background())
}

func (s *Service) AudioVoiceCloneConfig(user *model.User, provider, channelID, modelKey, logicalModelID string) (*AudioVoiceCloneConfig, error) {
	if user == nil || strings.TrimSpace(user.ID) == "" {
		return nil, Unauthorized("请先登录")
	}
	policy, err := s.audioVoiceClonePolicy(context.Background())
	if err != nil {
		return nil, err
	}
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider == "" {
		result := &AudioVoiceCloneConfig{Providers: map[string]AudioVoiceCloneProviderConfig{}, IsAdmin: user.Role == model.UserRoleAdmin}
		for _, name := range []string{"aliyun", "tencent", "doubao"} {
			item, configErr := s.audioVoiceCloneProviderConfig(user, name, "", "", "", policy)
			if configErr != nil {
				return nil, configErr
			}
			result.Providers[name] = item
		}
		return result, nil
	}
	provider, err = normalizeAudioVoiceProvider(provider)
	if err != nil {
		return nil, err
	}
	item, err := s.audioVoiceCloneProviderConfig(user, provider, channelID, modelKey, logicalModelID, policy)
	if err != nil {
		return nil, err
	}
	return &AudioVoiceCloneConfig{
		AudioVoiceCloneProviderConfig: item,
		Providers:                     map[string]AudioVoiceCloneProviderConfig{provider: item},
		IsAdmin:                       user.Role == model.UserRoleAdmin,
	}, nil
}

func (s *Service) audioVoiceCloneProviderConfig(user *model.User, provider, channelID, modelKey, logicalModelID string, policy AudioVoiceClonePolicy) (AudioVoiceCloneProviderConfig, error) {
	providerPolicy := policy.Providers[provider]
	isAdmin := user.Role == model.UserRoleAdmin
	used, err := s.repo.CountAudioVoiceProfiles(user.ID, provider, "voice_clone")
	if err != nil {
		return AudioVoiceCloneProviderConfig{}, err
	}
	remaining := int64(max(0, providerPolicy.MaxVoicesPerUser-int(used)))
	if isAdmin && !providerPolicy.Enabled {
		remaining = 0
	}
	result := AudioVoiceCloneProviderConfig{
		Provider: provider, Enabled: isAdmin || providerPolicy.Enabled, AdminOnly: !providerPolicy.Enabled,
		MaxVoicesPerUser: providerPolicy.MaxVoicesPerUser, UsedVoices: used, RemainingVoices: remaining, Remaining: remaining,
	}
	if strings.TrimSpace(channelID) != "" || strings.TrimSpace(modelKey) != "" || strings.TrimSpace(logicalModelID) != "" {
		access, accessErr := s.userGroupAccess(user.ID)
		if accessErr == nil {
			if route, routeErr := s.audioVoiceCloneRoute(access, provider, channelID, modelKey, logicalModelID); routeErr == nil && route.channelModel != nil {
				if order, orderErr := s.audioVoiceCloneBillingOrder(user.ID, "quote-"+newID(), "quote-"+newID(), route); orderErr == nil && order != nil {
					result.EstimatedCredits = order.AmountMicrocredits
					result.PriceMicrocredits = order.AmountMicrocredits
					result.RequiresPayment = order.AmountMicrocredits > 0
				}
			}
		}
	} else if access, accessErr := s.userGroupAccess(user.ID); accessErr == nil {
		if route, routeErr := s.defaultAudioVoiceCloneRoute(access, provider); routeErr == nil && route.channelModel != nil {
			if order, orderErr := s.audioVoiceCloneBillingOrder(user.ID, "quote-"+newID(), "quote-"+newID(), route); orderErr == nil && order != nil {
				result.EstimatedCredits = order.AmountMicrocredits
				result.PriceMicrocredits = order.AmountMicrocredits
				result.RequiresPayment = order.AmountMicrocredits > 0
			}
		}
	}
	if account, accountErr := s.repo.CreditAccount(user.ID); accountErr == nil {
		result.AvailableCredits = account.AvailableMicrocredits
	}
	return result, nil
}
