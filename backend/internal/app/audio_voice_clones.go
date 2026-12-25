package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"yingce/backend/internal/model"
	"yingce/backend/internal/protocol"
)

const (
	audioVoiceCloneMaxBytes        = 10 << 20
	audioVoiceCloneTencentMaxBytes = 2 << 20
	audioVoiceCloneTimeout         = 2 * time.Minute
	audioVoiceCloneProviderDoubao  = "doubao"
	audioVoiceCloneProviderAliyun  = "aliyun"
	audioVoiceCloneProviderTencent = "tencent"
)

var tencentVoiceCloneBaseURL = "https://vrs.tencentcloudapi.com"

type AudioVoiceCloneInput struct {
	Provider       string
	ChannelID      string
	ModelKey       string
	LogicalModelID string
	Name           string
	Language       string
	Gender         string
	Engine         string
	SampleRate     string
	DemoText       string
	PromptText     string
	Consent        bool
	FileName       string
	MIMEType       string
	Data           []byte
}

type AudioVoiceCloneStatusInput struct {
	Provider        string
	ChannelID       string
	ModelKey        string
	LogicalModelID  string
	TaskID          string
	VoiceID         string
	SpeakerID       string
	CustomSpeakerID string
}

type AudioVoiceCloneResult struct {
	Provider        string `json:"provider"`
	Status          string `json:"status"`
	TaskID          string `json:"taskId,omitempty"`
	VoiceID         string `json:"voiceId,omitempty"`
	VoiceValue      string `json:"voiceValue,omitempty"`
	CustomSpeakerID string `json:"customSpeakerId,omitempty"`
	VoiceType       int64  `json:"voiceType,omitempty"`
	FastVoiceType   string `json:"fastVoiceType,omitempty"`
	DemoAudioURL    string `json:"demoAudioUrl,omitempty"`
	Message         string `json:"message,omitempty"`
}

type audioVoiceCloneRoute struct {
	channel  *model.ModelChannel
	protocol model.ChannelInterfaceType
	modelKey string
}

func audioVoiceCloneProtocol(provider string) (model.ChannelInterfaceType, error) {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case audioVoiceCloneProviderDoubao:
		return model.ChannelInterfaceDoubaoStreamingTTS, nil
	case audioVoiceCloneProviderAliyun:
		return model.ChannelInterfaceAliyunCosyVoice, nil
	case audioVoiceCloneProviderTencent:
		return model.ChannelInterfaceTencentTTS, nil
	default:
		return "", BadAuthRequest("不支持的声音克隆供应商")
	}
}

func (s *Service) audioVoiceCloneRoute(access *userGroupAccess, provider, channelID, modelKey, logicalModelID string) (*audioVoiceCloneRoute, error) {
	protocolID, err := audioVoiceCloneProtocol(provider)
	if err != nil {
		return nil, err
	}
	if logicalModelID = strings.TrimSpace(logicalModelID); logicalModelID != "" {
		snapshot, snapshotErr := s.routeCatalogSnapshot()
		if snapshotErr != nil {
			return nil, snapshotErr
		}
		cached, ok := snapshot.Models[logicalModelID]
		if !ok {
			return nil, BadAuthRequest("所选模型不可用")
		}
		intent := resolveModelRequestIntent(cached.ProductSpec, ModelRequestIntent{Capability: "audio"}, cached.Defaults)
		for _, route := range s.eligibleLogicalRoutes(access, cached.Routes, intent, nil, cached.Model.PricePolicy == "channel") {
			if route.ChannelModel.Protocol != protocolID {
				continue
			}
			channel, channelErr := s.SystemChannel(route.ChannelModel.ChannelID)
			if channelErr != nil || !channel.Enabled || !access.allowsChannel(channel.ID) {
				continue
			}
			return &audioVoiceCloneRoute{channel: channel, protocol: protocolID, modelKey: firstNonEmpty(strings.TrimSpace(route.ChannelModel.ProviderModelKey), strings.TrimSpace(route.ChannelModel.ModelKey))}, nil
		}
		return nil, BadAuthRequest("当前模型未配置可用的声音克隆线路")
	}
	channelID = strings.TrimSpace(channelID)
	if channelID == "" || strings.EqualFold(channelID, "managed") {
		return nil, BadAuthRequest("缺少声音克隆渠道 ID")
	}
	channel, err := s.SystemChannel(channelID)
	if err != nil {
		return nil, err
	}
	if !channel.Enabled || !access.allowsChannel(channel.ID) {
		return nil, Forbidden("当前模型渠道不可用")
	}
	models, err := s.repo.ChannelModels(channel.ID, false)
	if err != nil {
		return nil, err
	}
	modelKey = strings.TrimPrefix(strings.TrimSpace(modelKey), "models/")
	for _, item := range models {
		if !item.Enabled || item.Protocol != protocolID {
			continue
		}
		if modelKey != "" && item.ModelKey != modelKey && item.ProviderModelKey != modelKey {
			continue
		}
		return &audioVoiceCloneRoute{channel: channel, protocol: protocolID, modelKey: firstNonEmpty(strings.TrimSpace(item.ProviderModelKey), strings.TrimSpace(item.ModelKey))}, nil
	}
	return nil, BadAuthRequest("当前渠道未配置可用的声音克隆模型")
}

func (s *Service) CreateAudioVoiceClone(ctx context.Context, user *model.User, input AudioVoiceCloneInput) (*AudioVoiceCloneResult, error) {
	if user == nil || strings.TrimSpace(user.ID) == "" {
		return nil, Unauthorized("请先登录")
	}
	if user.Role != model.UserRoleAdmin {
		return nil, Forbidden("声音复刻当前仅管理员可用")
	}
	if !input.Consent {
		return nil, BadAuthRequest("请先确认已获得声音授权")
	}
	if len(input.Data) == 0 || len(input.Data) > audioVoiceCloneMaxBytes {
		return nil, BadAuthRequest("参考音频不能为空且不能超过 10 MB")
	}
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	input.Provider = provider
	input.Name = strings.TrimSpace(input.Name)
	switch provider {
	case audioVoiceCloneProviderDoubao:
		if err := validateDoubaoCustomSpeakerID(input.Name); err != nil {
			return nil, err
		}
	case audioVoiceCloneProviderAliyun:
		if !isAliyunVoicePrefix(input.Name) {
			return nil, BadAuthRequest("阿里音色前缀仅支持 1-10 位数字或英文字母")
		}
	case audioVoiceCloneProviderTencent:
		if input.Name == "" {
			return nil, BadAuthRequest("请填写音色名称")
		}
		if len(input.Data) > audioVoiceCloneTencentMaxBytes {
			return nil, BadAuthRequest("腾讯云一句话声音复刻的参考音频不能超过 2 MB")
		}
	default:
		return nil, BadAuthRequest("不支持的声音克隆供应商")
	}
	access, err := s.userGroupAccess(user.ID)
	if err != nil {
		return nil, err
	}
	route, err := s.audioVoiceCloneRoute(access, input.Provider, input.ChannelID, input.ModelKey, input.LogicalModelID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, audioVoiceCloneTimeout)
	defer cancel()
	ctx = context.WithValue(ctx, providerProxyURLKey{}, route.channel.ProxyURL)
	headers, err := ParseOutboundHeadersJSON(route.channel.HeadersJSON)
	if err != nil {
		return nil, err
	}
	config := providerConfig{BaseURL: route.channel.BaseURL, APIKey: route.channel.APIKey, SecretKey: route.channel.SecretKey, Headers: headers}
	switch provider {
	case audioVoiceCloneProviderDoubao:
		return createDoubaoAudioVoiceClone(ctx, config, input)
	case audioVoiceCloneProviderAliyun:
		return createAliyunAudioVoiceClone(ctx, config, route.modelKey, input)
	case audioVoiceCloneProviderTencent:
		return createTencentAudioVoiceClone(ctx, config, input)
	default:
		return nil, BadAuthRequest("不支持的声音克隆供应商")
	}
}

func (s *Service) AudioVoiceCloneStatus(ctx context.Context, user *model.User, input AudioVoiceCloneStatusInput) (*AudioVoiceCloneResult, error) {
	if user == nil || strings.TrimSpace(user.ID) == "" {
		return nil, Unauthorized("请先登录")
	}
	if user.Role != model.UserRoleAdmin {
		return nil, Forbidden("声音复刻当前仅管理员可用")
	}
	access, err := s.userGroupAccess(user.ID)
	if err != nil {
		return nil, err
	}
	route, err := s.audioVoiceCloneRoute(access, input.Provider, input.ChannelID, input.ModelKey, input.LogicalModelID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, audioVoiceCloneTimeout)
	defer cancel()
	ctx = context.WithValue(ctx, providerProxyURLKey{}, route.channel.ProxyURL)
	headers, err := ParseOutboundHeadersJSON(route.channel.HeadersJSON)
	if err != nil {
		return nil, err
	}
	config := providerConfig{BaseURL: route.channel.BaseURL, APIKey: route.channel.APIKey, SecretKey: route.channel.SecretKey, Headers: headers}
	input.Provider = strings.ToLower(strings.TrimSpace(input.Provider))
	switch input.Provider {
	case audioVoiceCloneProviderDoubao:
		return queryDoubaoAudioVoiceClone(ctx, config, input)
	case audioVoiceCloneProviderAliyun:
		return queryAliyunAudioVoiceClone(ctx, config, input)
	case audioVoiceCloneProviderTencent:
		return queryTencentAudioVoiceClone(ctx, config, input)
	default:
		return nil, BadAuthRequest("不支持的声音克隆供应商")
	}
}

func audioVoiceCloneFormat(fileName, mimeType string) (string, error) {
	format := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(path.Ext(fileName), ".")))
	if format == "" {
		format = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(mimeType), "audio/")))
	}
	switch format {
	case "mpeg", "mp3":
		return "mp3", nil
	case "x-wav", "wave", "vnd.wave":
		return "wav", nil
	case "mp4", "x-m4a":
		return "m4a", nil
	case "wav", "aac", "m4a", "ogg", "pcm":
		return format, nil
	default:
		return "", BadAuthRequest("参考音频仅支持 WAV、MP3、AAC、M4A、OGG 或 PCM")
	}
}

func audioVoiceCloneJSONRequest(ctx context.Context, target string, headers map[string]string, outboundHeaders []OutboundHeader, body any) ([]byte, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	ApplyOutboundHeaders(request, outboundHeaders)
	response, _, err := doBinary(request)
	return response, err
}

func createDoubaoAudioVoiceClone(ctx context.Context, config providerConfig, input AudioVoiceCloneInput) (*AudioVoiceCloneResult, error) {
	if strings.TrimSpace(config.APIKey) == "" {
		return nil, BadAuthRequest("豆包声音复刻缺少 API Key")
	}
	format, err := audioVoiceCloneFormat(input.FileName, input.MIMEType)
	if err != nil {
		return nil, err
	}
	language, _ := strconv.Atoi(strings.TrimSpace(input.Language))
	body := map[string]any{
		"speaker_id":        "custom_speaker_id",
		"custom_speaker_id": strings.TrimSpace(input.Name),
		"audio":             map[string]any{"data": base64.StdEncoding.EncodeToString(input.Data), "format": format},
		"language":          language,
	}
	extra := map[string]any{}
	if prompt := strings.TrimSpace(input.PromptText); prompt != "" {
		if doubaoVoiceCloneUsesPromptTextExtra(config.BaseURL) {
			extra["prompt_text"] = prompt
		} else {
			body["text"] = prompt
		}
	}
	if demo := strings.TrimSpace(input.DemoText); demo != "" {
		extra["demo_text"] = demo
	}
	if len(extra) > 0 {
		body["extra_params"] = extra
	}
	target := ChannelAPIURLForProtocol(config.BaseURL, "/api/v3/tts/voice_clone", model.ChannelInterfaceDoubaoStreamingTTS)
	data, err := audioVoiceCloneJSONRequest(ctx, target, map[string]string{"X-Api-Key": config.APIKey, "X-Api-Request-Id": newID()}, config.Headers, body)
	if err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "豆包声音复刻请求失败", err)
	}
	var payload struct {
		Code          int    `json:"code"`
		Message       string `json:"message"`
		SpeakerID     string `json:"speaker_id"`
		Status        int    `json:"status"`
		SpeakerStatus []struct {
			DemoAudio string `json:"demo_audio"`
		} `json:"speaker_status"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "豆包声音复刻返回格式无效", err)
	}
	if payload.Code != 0 && payload.Code != 200 {
		return nil, BadAuthRequest(firstNonEmpty(strings.TrimSpace(payload.Message), "豆包声音复刻失败"))
	}
	voiceID := firstNonEmpty(strings.TrimSpace(payload.SpeakerID), strings.TrimSpace(input.Name))
	result := &AudioVoiceCloneResult{
		Provider: audioVoiceCloneProviderDoubao, VoiceID: voiceID, VoiceValue: voiceID,
		CustomSpeakerID: strings.TrimSpace(input.Name), Message: strings.TrimSpace(payload.Message),
	}
	if len(payload.SpeakerStatus) > 0 {
		result.DemoAudioURL = strings.TrimSpace(payload.SpeakerStatus[0].DemoAudio)
	}
	switch payload.Status {
	case 2, 4:
		result.Status = "ready"
	case 1:
		result.Status = "processing"
	default:
		result.Status = "failed"
		if result.Message == "" {
			result.Message = "豆包声音复刻未成功"
		}
	}
	return result, nil
}

func doubaoVoiceCloneUsesPromptTextExtra(baseURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	return err == nil && strings.EqualFold(parsed.Hostname(), "voice.cn-beijing.volces.com")
}

func validateDoubaoCustomSpeakerID(value string) error {
	if value == "" {
		return BadAuthRequest("请填写豆包自定义音色 ID")
	}
	if len(value) < 8 || len(value) > 256 || !isASCIILetter(value[0]) || !isASCIILetterOrDigit(value[len(value)-1]) {
		return BadAuthRequest("豆包自定义音色 ID 需为 8-256 位，以英文字母开头并以英文字母或数字结尾")
	}
	for index := 1; index < len(value)-1; index++ {
		if !isASCIILetterOrDigit(value[index]) && value[index] != '-' && value[index] != '_' {
			return BadAuthRequest("豆包自定义音色 ID 仅支持英文字母、数字、下划线和连字符")
		}
	}
	lower := strings.ToLower(value)
	for _, prefix := range []string{"s_", "icl_", "mix_", "dit_", "bv", "wvae_", "moon_", "mercury_", "venus_", "earth_", "mars_", "jupiter_", "saturn_", "uranus_", "neptune_", "pluto_", "umm_"} {
		if strings.HasPrefix(lower, prefix) {
			return BadAuthRequest("豆包自定义音色 ID 不能使用官方音色保留前缀")
		}
	}
	if len(lower) > 3 && lower[2] == '_' && isASCIILetter(lower[0]) && isASCIILetter(lower[1]) {
		return BadAuthRequest("豆包自定义音色 ID 不能使用两位语言代码前缀")
	}
	for _, suffix := range []string{"_bigtts", "_bigtts_cc", "_tob", "_cs_tob", "_streaming"} {
		if strings.HasSuffix(lower, suffix) {
			return BadAuthRequest("豆包自定义音色 ID 不能使用官方音色保留后缀")
		}
	}
	return nil
}

func isASCIILetter(value byte) bool {
	return value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
}

func isASCIILetterOrDigit(value byte) bool {
	return isASCIILetter(value) || value >= '0' && value <= '9'
}

func queryDoubaoAudioVoiceClone(ctx context.Context, config providerConfig, input AudioVoiceCloneStatusInput) (*AudioVoiceCloneResult, error) {
	speakerID := firstNonEmpty(strings.TrimSpace(input.SpeakerID), strings.TrimSpace(input.VoiceID))
	customSpeakerID := strings.TrimSpace(input.CustomSpeakerID)
	if speakerID == "" && customSpeakerID == "" {
		return nil, BadAuthRequest("缺少豆包音色 ID")
	}
	body := map[string]any{"speaker_id": speakerID}
	if customSpeakerID != "" && (speakerID == "" || speakerID == customSpeakerID) {
		body["speaker_id"] = "custom_speaker_id"
		body["custom_speaker_id"] = customSpeakerID
	}
	target := ChannelAPIURLForProtocol(config.BaseURL, "/api/v3/tts/get_voice", model.ChannelInterfaceDoubaoStreamingTTS)
	data, err := audioVoiceCloneJSONRequest(ctx, target, map[string]string{"X-Api-Key": config.APIKey, "X-Api-Request-Id": newID()}, config.Headers, body)
	if err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "豆包音色状态查询失败", err)
	}
	var payload struct {
		Code          int    `json:"code"`
		Message       string `json:"message"`
		SpeakerID     string `json:"speaker_id"`
		Status        int    `json:"status"`
		SpeakerStatus []struct {
			DemoAudio string `json:"demo_audio"`
		} `json:"speaker_status"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "豆包音色状态返回格式无效", err)
	}
	if payload.Code != 0 && payload.Code != 200 {
		return nil, BadAuthRequest(firstNonEmpty(strings.TrimSpace(payload.Message), "豆包音色状态查询失败"))
	}
	voiceID := firstNonEmpty(strings.TrimSpace(payload.SpeakerID), speakerID, customSpeakerID)
	result := &AudioVoiceCloneResult{
		Provider: audioVoiceCloneProviderDoubao, VoiceID: voiceID, VoiceValue: voiceID,
		CustomSpeakerID: customSpeakerID, Message: strings.TrimSpace(payload.Message),
	}
	if len(payload.SpeakerStatus) > 0 {
		result.DemoAudioURL = strings.TrimSpace(payload.SpeakerStatus[0].DemoAudio)
	}
	switch payload.Status {
	case 2, 4:
		result.Status = "ready"
	case 1:
		result.Status = "processing"
	default:
		result.Status = "failed"
		if result.Message == "" {
			result.Message = "豆包声音复刻未成功"
		}
	}
	return result, nil
}

func aliyunAudioVoiceCloneURL(config providerConfig) (string, error) {
	wsURL, err := aliyunCosyVoiceURL(config)
	if err != nil {
		return "", err
	}
	parsed, err := url.Parse(wsURL)
	if err != nil {
		return "", err
	}
	if parsed.Scheme == "wss" {
		parsed.Scheme = "https"
	} else {
		parsed.Scheme = "http"
	}
	parsed.Path = "/api/v1/services/audio/tts/customization"
	parsed.RawQuery = ""
	return parsed.String(), nil
}

func aliyunAudioVoiceCloneRequest(ctx context.Context, config providerConfig, body any) ([]byte, error) {
	target, err := aliyunAudioVoiceCloneURL(config)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{"Authorization": "Bearer " + strings.TrimSpace(config.APIKey)}
	return audioVoiceCloneJSONRequest(ctx, target, headers, config.Headers, body)
}

func aliyunVoiceCloneSupportsLanguageHints(modelKey string) bool {
	normalized := strings.ToLower(strings.TrimSpace(modelKey))
	return strings.HasPrefix(normalized, "cosyvoice-v3") || strings.HasPrefix(normalized, "cosyvoice-v3.5")
}

func createAliyunAudioVoiceClone(ctx context.Context, config providerConfig, modelKey string, input AudioVoiceCloneInput) (*AudioVoiceCloneResult, error) {
	if strings.TrimSpace(config.APIKey) == "" {
		return nil, BadAuthRequest("阿里 CosyVoice 声音复刻缺少 API Key")
	}
	format, err := audioVoiceCloneFormat(input.FileName, input.MIMEType)
	if err != nil {
		return nil, err
	}
	prefix := strings.TrimSpace(input.Name)
	if !isAliyunVoicePrefix(prefix) {
		return nil, BadAuthRequest("阿里音色前缀仅支持 1-10 位数字或英文字母")
	}
	language := strings.TrimSpace(input.Language)
	if language == "" {
		language = "zh"
	}
	voiceInput := map[string]any{
		"action":       "create_voice",
		"target_model": modelKey,
		"prefix":       prefix,
		"audio":        "data:audio/" + format + ";base64," + base64.StdEncoding.EncodeToString(input.Data),
	}
	if aliyunVoiceCloneSupportsLanguageHints(modelKey) {
		voiceInput["language_hints"] = []string{language}
	}
	body := map[string]any{
		"model": "voice-enrollment",
		"input": voiceInput,
	}
	data, err := aliyunAudioVoiceCloneRequest(ctx, config, body)
	if err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "阿里声音复刻请求失败", err)
	}
	var payload struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Output  struct {
			VoiceID string `json:"voice_id"`
			Status  string `json:"status"`
		} `json:"output"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "阿里声音复刻返回格式无效", err)
	}
	if payload.Code != 0 && payload.Code != 200 {
		return nil, BadAuthRequest(firstNonEmpty(strings.TrimSpace(payload.Message), "阿里声音复刻失败"))
	}
	voiceID := strings.TrimSpace(payload.Output.VoiceID)
	if voiceID == "" {
		return nil, BadAuthRequest("阿里声音复刻没有返回音色 ID")
	}
	result := &AudioVoiceCloneResult{Provider: audioVoiceCloneProviderAliyun, VoiceID: voiceID, VoiceValue: "aliyun:" + voiceID, Message: strings.TrimSpace(payload.Message)}
	switch strings.ToUpper(strings.TrimSpace(payload.Output.Status)) {
	case "OK", "READY", "SUCCESS":
		result.Status = "ready"
	case "DEPLOYING", "PROCESSING", "PENDING":
		result.Status = "processing"
	default:
		result.Status = "failed"
		if result.Message == "" {
			result.Message = "阿里声音复刻未成功"
		}
	}
	return result, nil
}

func queryAliyunAudioVoiceClone(ctx context.Context, config providerConfig, input AudioVoiceCloneStatusInput) (*AudioVoiceCloneResult, error) {
	voiceID := firstNonEmpty(strings.TrimSpace(input.VoiceID), strings.TrimSpace(input.SpeakerID))
	if voiceID == "" {
		return nil, BadAuthRequest("缺少阿里音色 ID")
	}
	data, err := aliyunAudioVoiceCloneRequest(ctx, config, map[string]any{"model": "voice-enrollment", "input": map[string]any{"action": "query_voice", "voice_id": voiceID}})
	if err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "阿里音色状态查询失败", err)
	}
	var payload struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Output  struct {
			VoiceID      string `json:"voice_id"`
			Status       string `json:"status"`
			ResourceLink string `json:"resource_link"`
		} `json:"output"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "阿里音色状态返回格式无效", err)
	}
	if payload.Code != 0 && payload.Code != 200 {
		return nil, BadAuthRequest(firstNonEmpty(strings.TrimSpace(payload.Message), "阿里音色状态查询失败"))
	}
	result := &AudioVoiceCloneResult{Provider: audioVoiceCloneProviderAliyun, VoiceID: firstNonEmpty(strings.TrimSpace(payload.Output.VoiceID), voiceID), VoiceValue: "aliyun:" + firstNonEmpty(strings.TrimSpace(payload.Output.VoiceID), voiceID), DemoAudioURL: strings.TrimSpace(payload.Output.ResourceLink), Message: strings.TrimSpace(payload.Message)}
	switch strings.ToUpper(strings.TrimSpace(payload.Output.Status)) {
	case "OK", "READY", "SUCCESS":
		result.Status = "ready"
	case "DEPLOYING", "PROCESSING", "PENDING":
		result.Status = "processing"
	default:
		result.Status = "failed"
		if result.Message == "" {
			result.Message = "阿里声音复刻未成功"
		}
	}
	return result, nil
}

func isAliyunVoicePrefix(value string) bool {
	if value == "" || len(value) > 10 {
		return false
	}
	for _, item := range value {
		if (item < '0' || item > '9') && (item < 'A' || item > 'Z') && (item < 'a' || item > 'z') {
			return false
		}
	}
	return true
}

func tencentVoiceCloneConfig(config providerConfig) providerConfig {
	config.BaseURL = tencentVoiceCloneBaseURL
	return config
}

func tencentVoiceCloneRequest(ctx context.Context, config providerConfig, action string, body any) ([]byte, error) {
	region := platformHeaderValue(config.Headers, "X-TC-Region")
	if region == "" {
		region = "ap-guangzhou"
	}
	spec := protocol.RequestSpec{
		Method:      http.MethodPost,
		Path:        "/",
		OriginPath:  true,
		ContentType: "application/json",
		Headers:     map[string]string{"X-TC-Action": action, "X-TC-Version": "2020-08-24"},
		Body:        body,
		Auth:        protocol.ManifestAuth{Type: "tc3", Field: "apiKey", SecretField: "secretKey", Service: "vrs", Region: region},
	}
	data, _, err := executeProtocolBinaryRequest(ctx, tencentVoiceCloneConfig(config), spec)
	return data, err
}

func createTencentAudioVoiceClone(ctx context.Context, config providerConfig, input AudioVoiceCloneInput) (*AudioVoiceCloneResult, error) {
	if strings.TrimSpace(config.APIKey) == "" || strings.TrimSpace(config.SecretKey) == "" {
		return nil, BadAuthRequest("腾讯云声音复刻缺少 SecretId 或 SecretKey")
	}
	if len(input.Data) > audioVoiceCloneTencentMaxBytes {
		return nil, BadAuthRequest("腾讯云一句话声音复刻的参考音频不能超过 2 MB")
	}
	format, err := audioVoiceCloneFormat(input.FileName, input.MIMEType)
	if err != nil {
		return nil, err
	}
	switch format {
	case "wav", "mp3", "aac", "m4a":
	default:
		return nil, BadAuthRequest("腾讯云一句话声音复刻仅支持 WAV、MP3、AAC 或 M4A")
	}
	sampleRate, _ := strconv.ParseInt(strings.TrimSpace(input.SampleRate), 10, 64)
	if sampleRate == 0 {
		sampleRate = 16000
	}
	if sampleRate != 16000 && sampleRate != 24000 && sampleRate != 48000 {
		return nil, BadAuthRequest("腾讯云一句话声音复刻采样率仅支持 16 kHz、24 kHz 或 48 kHz")
	}
	detectData, err := tencentVoiceCloneRequest(ctx, config, "DetectEnvAndSoundQuality", map[string]any{
		"AudioData":  base64.StdEncoding.EncodeToString(input.Data),
		"TypeId":     2,
		"Codec":      format,
		"SampleRate": sampleRate,
		"TaskType":   5,
	})
	if err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "腾讯云音质检测失败", err)
	}
	var detect struct {
		Response struct {
			Data struct {
				AudioID       string `json:"AudioId"`
				DetectionCode int64  `json:"DetectionCode"`
				DetectionMsg  string `json:"DetectionMsg"`
			} `json:"Data"`
			Error *struct {
				Code    string `json:"Code"`
				Message string `json:"Message"`
			} `json:"Error"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(detectData, &detect); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "腾讯云音质检测返回格式无效", err)
	}
	if detect.Response.Error != nil {
		return nil, BadAuthRequest(firstNonEmpty(detect.Response.Error.Message, "腾讯云音质检测失败"))
	}
	if detect.Response.Data.DetectionCode != 0 || strings.TrimSpace(detect.Response.Data.AudioID) == "" {
		return nil, BadAuthRequest(firstNonEmpty(strings.TrimSpace(detect.Response.Data.DetectionMsg), "参考音频未通过音质检测"))
	}
	gender, _ := strconv.ParseInt(strings.TrimSpace(input.Gender), 10, 64)
	if gender == 0 {
		gender = 2
	}
	if gender != 1 && gender != 2 {
		return nil, BadAuthRequest("腾讯云音色性别仅支持男声或女声")
	}
	language, _ := strconv.ParseInt(strings.TrimSpace(input.Language), 10, 64)
	if language == 0 {
		language = 1
	}
	if language < 1 || language > 3 {
		return nil, BadAuthRequest("腾讯云复刻语言仅支持中文、英文或粤语")
	}
	engine := strings.TrimSpace(input.Engine)
	if engine == "" {
		engine = "YTLX_V2"
	}
	if engine != "WXZL" && engine != "YTLX_V2" {
		return nil, BadAuthRequest("腾讯云复刻引擎仅支持 WXZL 或 YTLX_V2")
	}
	if language == 3 && engine != "YTLX_V2" {
		return nil, BadAuthRequest("腾讯云粤语复刻仅支持 YTLX_V2 引擎")
	}
	createData, err := tencentVoiceCloneRequest(ctx, config, "CreateVRSTask", map[string]any{
		"SessionId":     newID(),
		"VoiceName":     strings.TrimSpace(input.Name),
		"VoiceGender":   gender,
		"VoiceLanguage": language,
		"AudioIdList":   []string{detect.Response.Data.AudioID},
		"SampleRate":    16000,
		"Codec":         format,
		"ModelType":     1,
		"TaskType":      5,
		"EngineType":    engine,
	})
	if err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "腾讯云声音复刻任务创建失败", err)
	}
	var created struct {
		Response struct {
			Data struct {
				TaskID string `json:"TaskId"`
			} `json:"Data"`
			Error *struct {
				Code    string `json:"Code"`
				Message string `json:"Message"`
			} `json:"Error"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(createData, &created); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "腾讯云声音复刻任务返回格式无效", err)
	}
	if created.Response.Error != nil {
		return nil, BadAuthRequest(firstNonEmpty(created.Response.Error.Message, "腾讯云声音复刻任务创建失败"))
	}
	if strings.TrimSpace(created.Response.Data.TaskID) == "" {
		return nil, BadAuthRequest("腾讯云声音复刻没有返回任务 ID")
	}
	return &AudioVoiceCloneResult{Provider: audioVoiceCloneProviderTencent, Status: "processing", TaskID: strings.TrimSpace(created.Response.Data.TaskID)}, nil
}

func queryTencentAudioVoiceClone(ctx context.Context, config providerConfig, input AudioVoiceCloneStatusInput) (*AudioVoiceCloneResult, error) {
	taskID := strings.TrimSpace(input.TaskID)
	if taskID == "" {
		return nil, BadAuthRequest("缺少腾讯云声音复刻任务 ID")
	}
	data, err := tencentVoiceCloneRequest(ctx, config, "DescribeVRSTaskStatus", map[string]any{"TaskId": taskID})
	if err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "腾讯云声音复刻状态查询失败", err)
	}
	var payload struct {
		Response struct {
			Data struct {
				TaskID        string `json:"TaskId"`
				Status        int64  `json:"Status"`
				StatusStr     string `json:"StatusStr"`
				VoiceType     int64  `json:"VoiceType"`
				FastVoiceType string `json:"FastVoiceType"`
				ErrorMsg      string `json:"ErrorMsg"`
			} `json:"Data"`
			Error *struct {
				Code    string `json:"Code"`
				Message string `json:"Message"`
			} `json:"Error"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, WrapAppError(http.StatusBadGateway, "腾讯云声音复刻状态返回格式无效", err)
	}
	if payload.Response.Error != nil {
		return nil, BadAuthRequest(firstNonEmpty(payload.Response.Error.Message, "腾讯云声音复刻状态查询失败"))
	}
	result := &AudioVoiceCloneResult{
		Provider: audioVoiceCloneProviderTencent, TaskID: firstNonEmpty(strings.TrimSpace(payload.Response.Data.TaskID), taskID),
		VoiceType: payload.Response.Data.VoiceType, FastVoiceType: strings.TrimSpace(payload.Response.Data.FastVoiceType),
		Message: firstNonEmpty(strings.TrimSpace(payload.Response.Data.ErrorMsg), strings.TrimSpace(payload.Response.Data.StatusStr)),
	}
	if result.VoiceType > 0 {
		result.VoiceID = strconv.FormatInt(result.VoiceType, 10)
		result.VoiceValue = "tencent:" + result.VoiceID
		if result.FastVoiceType != "" {
			result.VoiceValue += ":" + result.FastVoiceType
		}
	}
	switch payload.Response.Data.Status {
	case 2:
		if result.VoiceType > 0 && result.FastVoiceType != "" {
			result.Status = "ready"
		} else {
			result.Status = "failed"
			result.Message = "腾讯云声音复刻成功但没有返回可用音色 ID"
		}
	case 0, 1:
		result.Status = "processing"
	default:
		result.Status = "failed"
		if result.Message == "" {
			result.Message = "腾讯云声音复刻未成功"
		}
	}
	return result, nil
}
