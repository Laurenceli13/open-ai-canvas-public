package app

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"yingce/backend/internal/model"
)

const (
	museAudioVoiceCacheTTL     = 10 * time.Minute
	museAudioVoiceRetryDelay   = 30 * time.Second
	museAudioVoiceFetchTimeout = 20 * time.Second
	museAudioVoiceMaxEntries   = 500
	museAudioVoiceCacheMaxSize = 64
)

type MuseAudioVoiceCatalog struct {
	Object                   string                   `json:"object"`
	Count                    int                      `json:"count"`
	OfficialCatalogSize      int                      `json:"officialCatalogSize"`
	OfficialCatalogCheckedAt string                   `json:"officialCatalogCheckedAt"`
	Categories               []MuseAudioVoiceCategory `json:"categories"`
	Languages                []MuseAudioVoiceLanguage `json:"languages"`
	Data                     []MuseAudioVoice         `json:"data"`
}

type MuseAudioVoiceCategory struct {
	ID     string `json:"id"`
	NameZH string `json:"nameZh"`
}

type MuseAudioVoiceLanguage struct {
	Code         string `json:"code"`
	NameZH       string `json:"nameZh"`
	OfficialName string `json:"officialName"`
}

type MuseAudioVoice struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	NameZH           string   `json:"nameZh"`
	OfficialName     string   `json:"officialName"`
	OfficialVoiceID  string   `json:"officialVoiceId"`
	Language         string   `json:"language"`
	LanguageZH       string   `json:"languageZh"`
	OfficialLanguage string   `json:"officialLanguage"`
	Tone             string   `json:"tone"`
	ToneZH           string   `json:"toneZh"`
	Categories       []string `json:"categories"`
	CategoryLabelsZH []string `json:"categoryLabelsZh"`
	ScenarioZH       string   `json:"scenarioZh"`
}

type museAudioVoiceCacheEntry struct {
	catalog   *MuseAudioVoiceCatalog
	expiresAt time.Time
	retryAt   time.Time
	err       error
}

type rawMuseAudioVoiceCatalog struct {
	Object                   string                      `json:"object"`
	Count                    int                         `json:"count"`
	OfficialCatalogSize      int                         `json:"official_catalog_size"`
	OfficialCatalogCheckedAt string                      `json:"official_catalog_checked_at"`
	Categories               []rawMuseAudioVoiceCategory `json:"categories"`
	Languages                []rawMuseAudioVoiceLanguage `json:"languages"`
	Data                     []rawMuseAudioVoice         `json:"data"`
}

type rawMuseAudioVoiceCategory struct {
	ID     string `json:"id"`
	NameZH string `json:"name_zh"`
}

type rawMuseAudioVoiceLanguage struct {
	Code         string `json:"code"`
	NameZH       string `json:"name_zh"`
	OfficialName string `json:"official_name"`
}

type rawMuseAudioVoice struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	NameZH           string   `json:"name_zh"`
	OfficialName     string   `json:"official_name"`
	OfficialVoiceID  string   `json:"official_voice_id"`
	Language         string   `json:"language"`
	LanguageZH       string   `json:"language_zh"`
	OfficialLanguage string   `json:"official_language"`
	Tone             string   `json:"tone"`
	ToneZH           string   `json:"tone_zh"`
	Categories       []string `json:"categories"`
	CategoryLabelsZH []string `json:"category_labels_zh"`
	ScenarioZH       string   `json:"scenario_zh"`
}

func (s *Service) MuseAudioVoiceCatalog(ctx context.Context, user *model.User, channelID, modelKey, logicalModelID string) (*MuseAudioVoiceCatalog, error) {
	if user == nil || strings.TrimSpace(user.ID) == "" {
		return nil, Unauthorized("请先登录")
	}
	access, err := s.userGroupAccess(user.ID)
	if err != nil {
		return nil, err
	}
	channel, protocol, err := s.museAudioVoiceChannel(access, channelID, modelKey, logicalModelID)
	if err != nil {
		return nil, err
	}
	return s.cachedMuseAudioVoiceCatalog(ctx, channel, protocol)
}

func isMuseAudioVoiceProtocol(protocol model.ChannelInterfaceType) bool {
	return protocol == model.ChannelInterfaceMuse2APIAudio || protocol == model.ChannelInterfaceMuse2APIAudioSpeech
}

// museAudioVoiceChannel resolves both direct system-channel selections and
// user-visible logical audio models to the concrete channel that owns the
// voice catalog. Logical routes are resolved with the same group/capability/
// health checks used by audio generation.
func (s *Service) museAudioVoiceChannel(access *userGroupAccess, channelID, modelKey, logicalModelID string) (*model.ModelChannel, model.ChannelInterfaceType, error) {
	if logicalModelID = strings.TrimSpace(logicalModelID); logicalModelID != "" {
		return s.logicalMuseAudioVoiceChannel(access, logicalModelID)
	}
	channelID = strings.TrimSpace(channelID)
	if channelID == "" || strings.EqualFold(channelID, "managed") {
		return nil, "", BadAuthRequest("缺少 MUSE2API 渠道 ID")
	}
	channel, err := s.SystemChannel(channelID)
	if err != nil {
		return nil, "", err
	}
	if !channel.Enabled || !access.allowsChannel(channel.ID) {
		return nil, "", Forbidden("当前模型渠道不可用")
	}
	models, err := s.repo.ChannelModels(channel.ID, false)
	if err != nil {
		return nil, "", err
	}
	modelKey = strings.TrimPrefix(strings.TrimSpace(modelKey), "models/")
	if modelKey != "" {
		for _, item := range models {
			if !item.Enabled || (item.ModelKey != modelKey && item.ProviderModelKey != modelKey) {
				continue
			}
			if isMuseAudioVoiceProtocol(item.Protocol) {
				return channel, item.Protocol, nil
			}
			return nil, "", BadAuthRequest("当前模型不是 MUSE2API 音频协议")
		}
	}
	for _, item := range models {
		if item.Enabled && isMuseAudioVoiceProtocol(item.Protocol) {
			return channel, item.Protocol, nil
		}
	}
	return nil, "", BadAuthRequest("当前渠道未配置 MUSE2API 音频协议")
}

func (s *Service) logicalMuseAudioVoiceChannel(access *userGroupAccess, logicalModelID string) (*model.ModelChannel, model.ChannelInterfaceType, error) {
	snapshot, err := s.routeCatalogSnapshot()
	if err != nil {
		return nil, "", err
	}
	cached, ok := snapshot.Models[strings.TrimSpace(logicalModelID)]
	if !ok {
		return nil, "", BadAuthRequest("所选模型不可用")
	}
	intent := resolveModelRequestIntent(cached.ProductSpec, ModelRequestIntent{Capability: "audio"}, cached.Defaults)
	routes := s.eligibleLogicalRoutes(access, cached.Routes, intent, nil, cached.Model.PricePolicy == "channel")
	for _, route := range routes {
		if !isMuseAudioVoiceProtocol(route.ChannelModel.Protocol) {
			continue
		}
		channel, channelErr := s.SystemChannel(route.ChannelModel.ChannelID)
		if channelErr != nil || !channel.Enabled || !access.allowsChannel(channel.ID) {
			continue
		}
		return channel, route.ChannelModel.Protocol, nil
	}
	return nil, "", BadAuthRequest("当前模型未配置可用的 MUSE2API 音频线路")
}

func (s *Service) cachedMuseAudioVoiceCatalog(ctx context.Context, channel *model.ModelChannel, protocol model.ChannelInterfaceType) (*MuseAudioVoiceCatalog, error) {
	if channel == nil {
		return nil, BadAuthRequest("MUSE2API 渠道不存在")
	}
	key := strings.Join([]string{channel.ID, strings.TrimRight(strings.TrimSpace(channel.BaseURL), "/"), string(protocol)}, "\x00")
	now := time.Now()

	s.museAudioVoiceMu.Lock()
	if s.museAudioVoiceCache == nil {
		s.museAudioVoiceCache = make(map[string]museAudioVoiceCacheEntry)
	}
	if entry, ok := s.museAudioVoiceCache[key]; ok {
		if entry.catalog != nil && now.Before(entry.expiresAt) {
			s.museAudioVoiceMu.Unlock()
			return entry.catalog, nil
		}
		if now.Before(entry.retryAt) {
			s.museAudioVoiceMu.Unlock()
			if entry.catalog != nil {
				return entry.catalog, nil
			}
			if entry.err != nil {
				return nil, entry.err
			}
		}
	}
	s.museAudioVoiceMu.Unlock()

	fetchCtx, cancel := context.WithTimeout(ctx, museAudioVoiceFetchTimeout)
	defer cancel()
	catalog, err := s.fetchMuseAudioVoiceCatalog(fetchCtx, channel, protocol)
	now = time.Now()

	s.museAudioVoiceMu.Lock()
	defer s.museAudioVoiceMu.Unlock()
	if err != nil {
		wrapped := WrapAppError(http.StatusBadGateway, "MUSE2API 音色目录读取失败", err)
		previous := s.museAudioVoiceCache[key]
		if previous.catalog != nil {
			previous.retryAt = now.Add(museAudioVoiceRetryDelay)
			previous.err = wrapped
			s.museAudioVoiceCache[key] = previous
			return previous.catalog, nil
		}
		s.museAudioVoiceCache[key] = museAudioVoiceCacheEntry{retryAt: now.Add(museAudioVoiceRetryDelay), err: wrapped}
		return nil, wrapped
	}
	if len(s.museAudioVoiceCache) >= museAudioVoiceCacheMaxSize {
		s.museAudioVoiceCache = make(map[string]museAudioVoiceCacheEntry)
	}
	s.museAudioVoiceCache[key] = museAudioVoiceCacheEntry{
		catalog:   catalog,
		expiresAt: now.Add(museAudioVoiceCacheTTL),
	}
	return catalog, nil
}

func (s *Service) fetchMuseAudioVoiceCatalog(ctx context.Context, channel *model.ModelChannel, protocol model.ChannelInterfaceType) (*MuseAudioVoiceCatalog, error) {
	if channel == nil {
		return nil, BadAuthRequest("MUSE2API 渠道不存在")
	}
	if strings.TrimSpace(channel.BaseURL) == "" || strings.TrimSpace(channel.APIKey) == "" {
		return nil, BadAuthRequest("请先在渠道中配置 Base URL 和 API Key")
	}
	target := ChannelAPIURLForProtocol(channel.BaseURL, "/audio/voices", protocol)
	if _, err := ValidateOutboundURLWithProxy(target, channel.ProxyURL); err != nil {
		return nil, err
	}
	headers, err := ParseOutboundHeadersJSON(channel.HeadersJSON)
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, providerProxyURLKey{}, channel.ProxyURL)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, BadAuthRequest("MUSE2API 音色目录地址无效")
	}
	request.Header.Set("Accept", "application/json")
	applySystemProxyBuiltinAuth(request, channel.APIKey, protocol)
	ApplyOutboundHeaders(request, headers)
	data, _, err := doBinary(request)
	if err != nil {
		return nil, err
	}
	var payload rawMuseAudioVoiceCatalog
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "MUSE2API 音色目录返回了无效 JSON", err)
	}
	catalog := normalizeMuseAudioVoiceCatalog(payload)
	if len(catalog.Data) == 0 {
		return nil, BadAuthRequest("MUSE2API 未返回可用音色")
	}
	return catalog, nil
}

func normalizeMuseAudioVoiceCatalog(payload rawMuseAudioVoiceCatalog) *MuseAudioVoiceCatalog {
	catalog := &MuseAudioVoiceCatalog{
		Object:                   "audio.voice.list",
		OfficialCatalogSize:      payload.OfficialCatalogSize,
		OfficialCatalogCheckedAt: cleanMuseVoiceText(payload.OfficialCatalogCheckedAt, 40),
		Categories:               make([]MuseAudioVoiceCategory, 0, len(payload.Categories)),
		Languages:                make([]MuseAudioVoiceLanguage, 0, len(payload.Languages)),
		Data:                     make([]MuseAudioVoice, 0, len(payload.Data)),
	}
	for _, item := range payload.Categories {
		if id := cleanMuseVoiceText(item.ID, 80); id != "" {
			catalog.Categories = append(catalog.Categories, MuseAudioVoiceCategory{ID: id, NameZH: cleanMuseVoiceText(item.NameZH, 80)})
		}
	}
	for _, item := range payload.Languages {
		if code := cleanMuseVoiceText(item.Code, 40); code != "" {
			catalog.Languages = append(catalog.Languages, MuseAudioVoiceLanguage{
				Code: code, NameZH: cleanMuseVoiceText(item.NameZH, 80), OfficialName: cleanMuseVoiceText(item.OfficialName, 120),
			})
		}
	}
	seen := make(map[string]bool, len(payload.Data))
	for _, item := range payload.Data {
		id := cleanMuseVoiceText(item.ID, 80)
		if id == "" || seen[id] || len(catalog.Data) >= museAudioVoiceMaxEntries {
			continue
		}
		seen[id] = true
		name := firstNonEmpty(cleanMuseVoiceText(item.NameZH, 120), cleanMuseVoiceText(item.Name, 120), cleanMuseVoiceText(item.OfficialName, 120), id)
		catalog.Data = append(catalog.Data, MuseAudioVoice{
			ID: id, Name: name, NameZH: cleanMuseVoiceText(item.NameZH, 120), OfficialName: cleanMuseVoiceText(item.OfficialName, 120),
			OfficialVoiceID: cleanMuseVoiceText(item.OfficialVoiceID, 160), Language: cleanMuseVoiceText(item.Language, 40),
			LanguageZH: cleanMuseVoiceText(item.LanguageZH, 80), OfficialLanguage: cleanMuseVoiceText(item.OfficialLanguage, 120),
			Tone: cleanMuseVoiceText(item.Tone, 80), ToneZH: cleanMuseVoiceText(item.ToneZH, 80),
			Categories: cleanMuseVoiceList(item.Categories, 12, 80), CategoryLabelsZH: cleanMuseVoiceList(item.CategoryLabelsZH, 12, 80),
			ScenarioZH: cleanMuseVoiceText(item.ScenarioZH, 240),
		})
	}
	catalog.Count = len(catalog.Data)
	return catalog
}

func cleanMuseVoiceText(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 || len([]rune(value)) <= limit {
		return value
	}
	return string([]rune(value)[:limit])
}

func cleanMuseVoiceList(values []string, maxItems int, limit int) []string {
	result := make([]string, 0, min(len(values), maxItems))
	for _, value := range values {
		value = cleanMuseVoiceText(value, limit)
		if value != "" && len(result) < maxItems {
			result = append(result, value)
		}
	}
	return result
}
