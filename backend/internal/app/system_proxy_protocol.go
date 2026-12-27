package app

// 系统代理（/api/{channelId}/...）按模型协议做路径白名单和出站鉴权。
// 内置协议沿用宿主自己的合同；其余协议只认已安装插件的声明，不再按协议 ID 放行或拼请求头。

import (
	"net/http"
	"strings"

	"yingce/backend/internal/model"
	"yingce/backend/internal/protocol"
)

type SystemProxyContract struct {
	protocolID model.ChannelInterfaceType
	metadata   protocol.Metadata
}

func apiCallProtocol(metadata protocol.Metadata) model.APICallProtocol {
	if metadata.PluginID == "" {
		return model.APICallProtocol{}
	}
	return model.APICallProtocol{
		ProtocolPluginID: metadata.PluginID, ProtocolPluginName: metadata.Name,
		ProtocolPluginVersion: metadata.Version, ProtocolProviderID: metadata.ID,
	}
}

func (contract SystemProxyContract) LogProtocol() model.APICallProtocol {
	return apiCallProtocol(contract.metadata)
}

func (contract SystemProxyContract) Capabilities() []protocol.Capability {
	return append([]protocol.Capability(nil), contract.metadata.Categories...)
}

func (s *Service) ResolveSystemProxyContract(protocolID model.ChannelInterfaceType, digest string) (SystemProxyContract, error) {
	contract := SystemProxyContract{protocolID: protocolID}
	if protocolID == "" {
		return contract, nil
	}
	release, err := selectModelRelease(s.protocolRegistry(), string(protocolID), digest)
	if err != nil {
		return contract, err
	}
	adapter, ok := release.Registry.Resolve(string(protocolID))
	if !ok {
		return contract, BadAuthRequest("系统模型的请求协议不可用")
	}
	contract.metadata = adapter.Metadata()
	return contract, nil
}

func (contract SystemProxyContract) DeclaredPostPaths() []string {
	return contract.declaredPaths(http.MethodPost)
}

// DeclaredGetPaths 返回插件明确声明的轮询与结果下载路径。路径中的 {{taskId}}/{task_id}
// 等模板段由 DeclaredGetPathMatches 按单段匹配，浏览器请求会替换为真实任务 ID。
func (contract SystemProxyContract) DeclaredGetPaths() []string {
	return contract.declaredPaths(http.MethodGet)
}

func (contract SystemProxyContract) declaredPaths(wantMethod string) []string {
	metadata := contract.metadata
	// 托管音色必须经过任务入口的归属校验，原始代理正文不能直接指定私有 ID。
	if metadata.Execution != "declarative" || metadata.Voices != nil {
		return nil
	}
	operations := []string{metadata.Create, metadata.Agent}
	if wantMethod == http.MethodGet {
		operations = []string{metadata.Poll, metadata.Result}
	}
	paths := make([]string, 0, len(operations))
	for _, summary := range operations {
		method, path, found := strings.Cut(strings.TrimSpace(summary), " ")
		if !found || !strings.EqualFold(strings.TrimSpace(method), wantMethod) {
			continue
		}
		if normalized := systemProxyComparablePath(path); normalized != "" && !containsCapabilityString(paths, normalized) {
			paths = append(paths, normalized)
		}
	}
	return paths
}

func (contract SystemProxyContract) DeclaredGetPathMatches(requestPath string) bool {
	return declaredProxyPathMatches(contract.DeclaredGetPaths(), requestPath)
}

func declaredProxyPathMatches(patterns []string, requestPath string) bool {
	requestPath = systemProxyComparablePath(requestPath)
	requestSegments := splitProxyPathSegments(requestPath)
	if len(requestSegments) == 0 {
		return false
	}
	for _, pattern := range patterns {
		patternSegments := splitProxyPathSegments(pattern)
		if len(patternSegments) != len(requestSegments) {
			continue
		}
		matched := true
		for index, segment := range patternSegments {
			if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") && len(segment) > 2 {
				if requestSegments[index] == "" {
					matched = false
					break
				}
				continue
			}
			if segment != requestSegments[index] {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func splitProxyPathSegments(value string) []string {
	value = strings.Trim(strings.TrimSpace(value), "/")
	if value == "" {
		return nil
	}
	return strings.Split(value, "/")
}

// systemProxyComparablePath 去掉声明路径开头的版本前缀和查询串。浏览器只发 /chat/completions 这类
// 协议路径，版本由 ChannelAPIURLForProtocol 按渠道 Base URL 补齐；带模板变量的路径保持原样，
// 因为系统代理不会替插件展开模板，这类路径不会和任何浏览器路径相等。
func systemProxyComparablePath(path string) string {
	path = strings.TrimSpace(path)
	if index := strings.IndexAny(path, "?#"); index >= 0 {
		path = path[:index]
	}
	if path == "" || !strings.HasPrefix(path, "/") {
		return ""
	}
	if prefix := requestAPIPathPrefix(path); prefix != "" {
		path = strings.TrimPrefix(path, path[:len(prefix)])
	}
	path = "/" + strings.Trim(path, "/")
	if path == "/" {
		return ""
	}
	return path
}

func (contract SystemProxyContract) ApplyAuth(req *http.Request, channel *model.ModelChannel) error {
	protocolID, metadata := contract.protocolID, contract.metadata
	if metadata.Execution == "declarative" && strings.TrimSpace(metadata.Auth.Type) != "" {
		config := providerConfig{APIKey: channel.APIKey, SecretKey: channel.SecretKey, APIFormat: channelAPIFormatForProtocol(channel.APIFormat, protocolID)}
		return applyProtocolAuth(req, config, metadata.Auth)
	}
	applySystemProxyBuiltinAuth(req, channel.APIKey, protocolID)
	return nil
}

// ApplyPathHeaders 为系统代理补齐插件声明中由路径决定的固定请求头。
// Gemini Image 2.2 的 Interactions 路径必须携带 Api-Revision，generateContent 路径则不能携带。
func (contract SystemProxyContract) ApplyPathHeaders(req *http.Request) {
	if req == nil || req.URL == nil {
		return
	}
	isGeminiImage := contract.protocolID == model.ChannelInterfaceGeminiImage || contract.metadata.PluginID == "google-gemini-image"
	if isGeminiImage && strings.HasSuffix(strings.ToLower(req.URL.Path), "/interactions") {
		req.Header.Set("Api-Revision", "2026-05-20")
	}
}

func applySystemProxyBuiltinAuth(req *http.Request, apiKey string, protocolID model.ChannelInterfaceType) {
	switch protocolID {
	case model.ChannelInterfaceGeminiVeo, model.ChannelInterfaceGeminiImage:
		req.Header.Set("x-goog-api-key", apiKey)
	case model.ChannelInterfaceClaudeAPI:
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	default:
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
}

// SystemProxyChatCompletionPath 判断代理路径是不是 Chat Completions 请求，决定是否补 stream usage。
// 依据是实际转发的路径，而不是协议 ID：白名单已保证该路径属于模型协议的声明。
func SystemProxyChatCompletionPath(path string) bool {
	return protocol.TextWireForPath(path) == protocol.TextWireChatCompletion
}
