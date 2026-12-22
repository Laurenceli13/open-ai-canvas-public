package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"yingce/backend/internal/model"
)

type ChannelModelsRequest struct {
	ProxyURL  string           `json:"-"`
	BaseURL   string           `json:"baseUrl"`
	APIKey    string           `json:"apiKey"`
	APIFormat string           `json:"apiFormat"`
	Headers   []OutboundHeader `json:"headers"`
}

type channelModelsPayload struct {
	Complete      *bool              `json:"complete"`
	HasMoreCamel  bool               `json:"hasMore"`
	NextPage      json.RawMessage    `json:"next_page"`
	NextCursor    string             `json:"next_cursor"`
	Pagination    json.RawMessage    `json:"pagination"`
	HasMore       bool               `json:"has_more"`
	NextPageToken string             `json:"nextPageToken"`
	Next          string             `json:"next"`
	Total         *int               `json:"total"`
	Data          []channelModelItem `json:"data"`
	Models        []channelModelItem `json:"models"`
	Error         *providerError     `json:"error"`
	Code          *int               `json:"code"`
	Msg           string             `json:"msg"`
}

type channelModelItem struct {
	ID                     string                        `json:"id"`
	Name                   string                        `json:"name"`
	DisplayName            string                        `json:"display_name"`
	ModelType              string                        `json:"model_type"`
	SupportedEndpointTypes []string                      `json:"supported_endpoint_types"`
	DefaultParameters      channelModelCatalogParameters `json:"default_parameters"`
	Options                channelModelCatalogOptions    `json:"options"`
	SupportsImages         *bool                         `json:"supports_images"`
	MinImages              *int                          `json:"min_images"`
	MaxImages              *int                          `json:"max_images"`
}

type channelModelCatalogParameters struct {
	AspectRatio     string `json:"aspect_ratio"`
	DurationSeconds string `json:"duration_seconds"`
	Resolution      string `json:"resolution"`
}

type channelModelCatalogOptions struct {
	AspectRatio     []ChannelModelCatalogOption `json:"aspect_ratio"`
	DurationSeconds []ChannelModelCatalogOption `json:"duration_seconds"`
	Resolution      []ChannelModelCatalogOption `json:"resolution"`
}

func (s *Service) FetchChannelModels(ctx context.Context, actor *model.User, input ChannelModelsRequest) ([]string, error) {
	items, err := s.FetchChannelModelCatalog(ctx, actor, input)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(items))
	models := make([]string, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.ID)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		models = append(models, name)
	}
	sort.Strings(models)
	return models, nil
}

// ChannelModelCatalogItem 是前端自定义渠道拉取模型目录后的最小合同；
// 协议、能力和可选参数均来自上游公开元数据，不展开供应商内部兼容模型。
type ChannelModelCatalogItem struct {
	ID                     string                               `json:"id"`
	DisplayName            string                               `json:"displayName,omitempty"`
	ModelType              string                               `json:"modelType,omitempty"`
	SupportedEndpointTypes []string                             `json:"supportedEndpointTypes,omitempty"`
	DefaultParameters      ChannelModelCatalogDefaultParameters `json:"defaultParameters,omitempty"`
	Options                ChannelModelCatalogOptions           `json:"options,omitempty"`
	SupportsImages         *bool                                `json:"supportsImages,omitempty"`
	MinImages              *int                                 `json:"minImages,omitempty"`
	MaxImages              *int                                 `json:"maxImages,omitempty"`
}

type ChannelModelCatalogDefaultParameters struct {
	AspectRatio     string `json:"aspectRatio,omitempty"`
	DurationSeconds string `json:"durationSeconds,omitempty"`
	Resolution      string `json:"resolution,omitempty"`
}

type ChannelModelCatalogOptions struct {
	AspectRatio     []ChannelModelCatalogOption `json:"aspectRatio,omitempty"`
	DurationSeconds []ChannelModelCatalogOption `json:"durationSeconds,omitempty"`
	Resolution      []ChannelModelCatalogOption `json:"resolution,omitempty"`
}

type ChannelModelCatalogOption struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

func (s *Service) FetchChannelModelCatalog(ctx context.Context, actor *model.User, input ChannelModelsRequest) ([]ChannelModelCatalogItem, error) {
	if actor == nil || strings.TrimSpace(actor.ID) == "" {
		return nil, Unauthorized("请先登录")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(input.BaseURL), "/")
	apiKey := strings.TrimSpace(input.APIKey)
	if baseURL == "" {
		return nil, BadAuthRequest("请填写 Base URL")
	}
	if apiKey == "" {
		return nil, BadAuthRequest("请填写 API Key")
	}
	headers, err := NormalizeOutboundHeaders(input.Headers)
	if err != nil {
		return nil, err
	}
	if static, ok := staticMetasoChannelModelCatalog(baseURL, input.APIFormat); ok {
		return static, nil
	}
	apiFormat, catalogFormat, supported := normalizeChannelCatalogFormat(input.APIFormat)
	if !supported {
		return nil, BadAuthRequest("模型目录格式不支持，请选择 OpenAI 兼容或 Gemini")
	}

	target := apiURL(baseURL, "/models")
	if catalogFormat == "gemini" {
		if !strings.HasSuffix(strings.ToLower(baseURL), "/v1beta") {
			baseURL += "/v1beta"
		}
		target = baseURL + "/models"
	}
	if _, err := ValidateOutboundURLWithProxy(target, input.ProxyURL); err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, providerProxyURLKey{}, input.ProxyURL)
	var payload channelModelsPayload
	allItems := []channelModelItem{}
	pageURL := target
	seenPages := map[string]bool{}
	for page := 0; ; page++ {
		if page >= 20 || seenPages[pageURL] {
			return nil, NewAppError(http.StatusBadGateway, "模型目录分页未完整结束，本次未更新读取结果")
		}
		seenPages[pageURL] = true
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
		if err != nil {
			return nil, BadAuthRequest("模型服务地址无效")
		}
		if catalogFormat == "gemini" {
			request.Header.Set("x-goog-api-key", apiKey)
		} else {
			request.Header.Set("Authorization", "Bearer "+apiKey)
		}
		ApplyOutboundHeaders(request, headers)

		// 只代理固定的模型目录 GET；用户密钥仅用于本次请求，不写入数据库或日志。
		data, _, err := doBinary(request)
		if err != nil {
			return nil, channelModelsUpstreamError(err)
		}
		payload = channelModelsPayload{}
		if err := json.Unmarshal(data, &payload); err != nil {
			return nil, WrapAppError(http.StatusBadGateway, "模型服务返回的不是有效 JSON", err)
		}
		if payload.Error != nil && strings.TrimSpace(payload.Error.Message) != "" {
			return nil, NewAppError(http.StatusBadGateway, "模型服务返回失败，请检查渠道配置")
		}
		if payload.Code != nil && *payload.Code != 0 {
			return nil, NewAppError(http.StatusBadGateway, "模型服务返回失败，请检查渠道配置")
		}
		if (payload.Complete != nil && !*payload.Complete) || payload.HasMoreCamel || payload.NextCursor != "" || (len(payload.NextPage) > 0 && string(payload.NextPage) != "null") || (len(payload.Pagination) > 0 && string(payload.Pagination) != "null") {
			return nil, NewAppError(http.StatusBadGateway, "模型目录未声明完整结束或使用不支持的分页格式，本次未更新读取结果")
		}
		pageItems := payload.Data
		if catalogFormat == "gemini" {
			pageItems = payload.Models
		}
		if pageItems == nil {
			return nil, NewAppError(http.StatusBadGateway, "模型服务未返回完整目录数组，本次未更新读取结果")
		}
		for _, item := range pageItems {
			if strings.TrimSpace(firstNonEmpty(item.ID, item.Name)) == "" {
				return nil, NewAppError(http.StatusBadGateway, "模型目录存在缺少标识的条目，本次未更新读取结果")
			}
		}
		allItems = append(allItems, pageItems...)
		if len(allItems) > 5000 {
			return nil, NewAppError(http.StatusBadGateway, "模型目录超过 5000 条，本次未更新读取结果")
		}
		if payload.NextPageToken == "" && !payload.HasMore && payload.Next == "" {
			if payload.Total != nil && *payload.Total > len(allItems) {
				return nil, NewAppError(http.StatusBadGateway, "模型目录条数不完整，本次未更新读取结果")
			}
			break
		}
		next, _ := url.Parse(target)
		query := next.Query()
		if catalogFormat == "gemini" && payload.NextPageToken != "" {
			query.Set("pageToken", payload.NextPageToken)
		} else if catalogFormat == "openai" && payload.HasMore && len(pageItems) > 0 {
			query.Set("after", firstNonEmpty(pageItems[len(pageItems)-1].ID, pageItems[len(pageItems)-1].Name))
		} else {
			return nil, NewAppError(http.StatusBadGateway, "模型目录使用不支持的分页格式，本次未更新读取结果")
		}
		next.RawQuery = query.Encode()
		pageURL = next.String()
	}

	items := allItems
	seen := make(map[string]bool, len(items))
	catalog := make([]ChannelModelCatalogItem, 0, len(items))
	for _, item := range items {
		name := strings.TrimPrefix(strings.TrimSpace(firstNonEmpty(item.ID, item.Name)), "models/")
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		catalog = append(catalog, ChannelModelCatalogItem{
			ID:                     name,
			DisplayName:            strings.TrimSpace(item.DisplayName),
			ModelType:              normalizeCatalogModelType(item.ModelType),
			SupportedEndpointTypes: normalizeCatalogEndpointTypes(item.SupportedEndpointTypes),
			DefaultParameters: ChannelModelCatalogDefaultParameters{
				AspectRatio:     strings.TrimSpace(item.DefaultParameters.AspectRatio),
				DurationSeconds: strings.TrimSpace(item.DefaultParameters.DurationSeconds),
				Resolution:      strings.TrimSpace(item.DefaultParameters.Resolution),
			},
			Options: ChannelModelCatalogOptions{
				AspectRatio:     normalizeCatalogOptions(item.Options.AspectRatio),
				DurationSeconds: normalizeCatalogOptions(item.Options.DurationSeconds),
				Resolution:      normalizeCatalogOptions(item.Options.Resolution),
			},
			SupportsImages: item.SupportsImages,
			MinImages:      item.MinImages,
			MaxImages:      item.MaxImages,
		})
	}
	sort.Slice(catalog, func(left int, right int) bool {
		return catalog[left].ID < catalog[right].ID
	})
	if s.isPluginEnabled() {
		catalog = extendChannelModelCatalog(baseURL, apiFormat, headers, catalog)
	}
	return catalog, nil
}

// METASO 的 MiniMax H3 网关不提供 OpenAI /models 目录，只提供视频生成接口。
// 目录拉取使用官方插件已知的模型，避免后台把正常渠道误报为接口故障。
func staticMetasoChannelModelCatalog(baseURL, apiFormat string) ([]ChannelModelCatalogItem, bool) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || parsed.Scheme != "https" {
		return nil, false
	}
	host := strings.ToLower(parsed.Hostname())
	format := strings.ToLower(strings.TrimSpace(apiFormat))
	if host != "metaso.cn" && !strings.HasSuffix(host, ".metaso.cn") {
		return nil, false
	}
	if format != "minimax" && format != "metaso" && format != "metaso-h3" {
		return nil, false
	}
	ratios := []ChannelModelCatalogOption{
		{Value: "21:9"}, {Value: "16:9"}, {Value: "4:3"}, {Value: "1:1"}, {Value: "3:4"}, {Value: "9:16"},
	}
	return []ChannelModelCatalogItem{
		{
			ID:                     "MiniMax-H3",
			DisplayName:            "METASO MiniMax H3",
			ModelType:              "video",
			SupportedEndpointTypes: []string{"video"},
			DefaultParameters: ChannelModelCatalogDefaultParameters{
				AspectRatio: "16:9", DurationSeconds: "5", Resolution: "768P",
			},
			Options: ChannelModelCatalogOptions{
				AspectRatio: ratios,
				DurationSeconds: []ChannelModelCatalogOption{
					{Value: "4"}, {Value: "5"}, {Value: "10"}, {Value: "15"}, {Value: "30"},
				},
				Resolution: []ChannelModelCatalogOption{{Value: "768P"}, {Value: "2K"}},
			},
			SupportsImages: boolPointer(true),
			MinImages:      intPointer(0),
			MaxImages:      intPointer(9),
		},
		{
			ID:                     "MiniMax-H3-Max",
			DisplayName:            "METASO MiniMax H3 Max",
			ModelType:              "video",
			SupportedEndpointTypes: []string{"video"},
			DefaultParameters: ChannelModelCatalogDefaultParameters{
				AspectRatio: "16:9", DurationSeconds: "5", Resolution: "480P",
			},
			Options: ChannelModelCatalogOptions{
				AspectRatio: ratios,
				DurationSeconds: []ChannelModelCatalogOption{
					{Value: "5"}, {Value: "10"}, {Value: "15"},
				},
				Resolution: []ChannelModelCatalogOption{{Value: "480P"}, {Value: "768P"}},
			},
			SupportsImages: boolPointer(true),
			MinImages:      intPointer(0),
			MaxImages:      intPointer(9),
		},
	}, true
}

func boolPointer(value bool) *bool { return &value }

func intPointer(value int) *int { return &value }

// normalizeChannelCatalogFormat separates the saved provider format from the
// wire format used only to read /models. Generation keeps using apiFormat.
func normalizeChannelCatalogFormat(value string) (format string, wire string, supported bool) {
	format = strings.ToLower(strings.TrimSpace(value))
	if format == "" {
		format = "openai"
	}
	switch format {
	case "openai", "apimart", "agnes", "muse2api", "grok2api", "minimax":
		return format, "openai", true
	case "gemini":
		return format, "gemini", true
	default:
		return format, "", false
	}
}

func normalizeCatalogModelType(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "text", "image", "video", "audio":
		return normalized
	default:
		return ""
	}
}

func normalizeCatalogOptions(options []ChannelModelCatalogOption) []ChannelModelCatalogOption {
	seen := make(map[string]bool, len(options))
	normalized := make([]ChannelModelCatalogOption, 0, len(options))
	for _, option := range options {
		value := strings.TrimSpace(option.Value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		normalized = append(normalized, ChannelModelCatalogOption{Value: value, Label: strings.TrimSpace(option.Label)})
	}
	return normalized
}

func normalizeCatalogEndpointTypes(values []string) []string {
	seen := make(map[string]bool, len(values))
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		item := strings.TrimSpace(value)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		normalized = append(normalized, item)
	}
	return normalized
}

func channelModelsUpstreamError(err error) error {
	var authErr *AuthError
	if errors.As(err, &authErr) {
		return authErr
	}
	var httpErr providerHTTPError
	if !errors.As(err, &httpErr) {
		return WrapAppError(http.StatusBadGateway, "连接模型服务失败，请检查渠道地址和网络", err)
	}
	switch httpErr.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return NewAppError(http.StatusBadGateway, "模型服务鉴权失败，请检查 API Key")
	case http.StatusNotFound:
		return NewAppError(http.StatusBadGateway, "模型服务未提供 /models 接口")
	case http.StatusTooManyRequests:
		return NewAppError(http.StatusBadGateway, "模型服务请求过于频繁或额度不足")
	default:
		return WrapAppError(http.StatusBadGateway, httpErr.Error(), err)
	}
}
