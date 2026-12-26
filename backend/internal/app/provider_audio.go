package app

// 音频生成。

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"yingce/backend/internal/audiovoices"
	"yingce/backend/internal/model"
	"yingce/backend/internal/outbound"
	"yingce/backend/internal/protocol"
)

func runAudioTask(ctx context.Context, input canvasGenerationInput) (map[string]interface{}, error) {
	if resolved, ok := input.Metadata["resolvedCharacterVersions"].([]interface{}); ok && len(resolved) > 0 {
		voiceKey := metadataString(input.Metadata, "resolvedCharacterVoiceKey")
		if voiceKey == "" || strings.TrimSpace(input.Config.AudioVoice) != voiceKey {
			return nil, errors.New("角色配音缺少已解析的声音绑定")
		}
	}
	interfaceType := strings.ToLower(strings.TrimSpace(input.Config.InterfaceType))
	officialTextOnly := interfaceType == string(model.ChannelInterfaceTencentTTS) ||
		interfaceType == "tencent_tts" ||
		interfaceType == string(model.ChannelInterfaceAliyunCosyVoice) ||
		interfaceType == "aliyun_cosyvoice"
	if officialTextOnly && (strings.EqualFold(strings.TrimSpace(input.Config.AudioMode), "unified_edit") || len(input.ReferenceAudios) > 0) {
		return nil, errors.New("腾讯云 TTS 和阿里云 CosyVoice 当前仅支持文本朗读，不支持参考音频或全能配音")
	}
	switch interfaceType {
	case string(model.ChannelInterfaceTencentTTS), "tencent_tts":
		return runTencentTTSTask(ctx, input)
	case string(model.ChannelInterfaceAliyunCosyVoice), "aliyun_cosyvoice":
		return runAliyunCosyVoiceTask(ctx, input)
	}
	if _, ok := declarativeProtocolAdapterForContext(ctx, input.Config.InterfaceType); ok {
		return runDeclarativeProtocolTask(ctx, input)
	}
	format := defaultString(input.Config.AudioFormat, "mp3")
	body := map[string]interface{}{
		"model":           input.Config.Model,
		"input":           input.Prompt,
		"voice":           defaultString(input.Config.AudioVoice, "alloy"),
		"response_format": format,
		"speed":           1,
	}
	if input.Config.AudioSpeed != "" {
		body["speed"] = parseFloat(input.Config.AudioSpeed, 1)
	}
	if input.Config.AudioInstructions != "" {
		body["instructions"] = input.Config.AudioInstructions
	}
	if input.Config.InterfaceType == string(model.ChannelInterfaceAsyncAudio) {
		return runAsyncAudioTask(ctx, input, body, format)
	}
	data, mimeType, err := postBinary(ctx, input.Config, "/audio/speech", body)
	if err != nil {
		return nil, err
	}
	mimeType, err = validateGeneratedAudio(mimeType, data, format)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"mode": "audio", "audio": map[string]interface{}{"dataUrl": dataURL(mimeType, data), "mimeType": mimeType, "format": format}}, nil
}

func runTencentTTSTask(ctx context.Context, input canvasGenerationInput) (map[string]interface{}, error) {
	secretID := strings.TrimSpace(input.Config.APIKey)
	secretKey := strings.TrimSpace(input.Config.SecretKey)
	if secretID == "" || secretKey == "" {
		return nil, errors.New("腾讯云 TTS 缺少 SecretId 或 SecretKey")
	}
	voiceType, fastVoiceType, err := tencentTTSVoice(input.Config)
	if err != nil {
		return nil, err
	}
	format, err := normalizePlatformAudioFormat(input.Config.AudioFormat)
	if err != nil {
		return nil, err
	}
	region := platformHeaderValue(input.Config.Headers, "X-TC-Region")
	if region == "" {
		region = "ap-guangzhou"
	}
	chunks := splitTencentTTSText(input.Prompt)
	if len(chunks) == 0 {
		return nil, errors.New("腾讯云 TTS 合成文本不能为空")
	}
	limit, err := providerGeneratedFileLimit(ctx)
	if err != nil {
		return nil, err
	}
	audioChunks := make([][]byte, 0, len(chunks))
	totalBytes := int64(0)
	sessionBase := resumedProviderRequestID(ctx)
	if sessionBase == "" {
		sessionBase = newID()
	}
	for index, chunk := range chunks {
		audio, err := runTencentTTSChunk(ctx, input.Config, chunk, voiceType, fastVoiceType, format, region, tencentTTSSessionID(sessionBase, index))
		if err != nil {
			return nil, err
		}
		totalBytes += int64(len(audio))
		if totalBytes > limit {
			return nil, fmt.Errorf("腾讯云 TTS 音频结果超过 %s 限制", formatStorageLimit(limit))
		}
		audioChunks = append(audioChunks, audio)
	}
	audio := audioChunks[0]
	if len(audioChunks) > 1 {
		audio, err = mergeTencentTTSChunks(ctx, audioChunks, format)
		if err != nil {
			return nil, err
		}
	}
	mimeType, err := validateGeneratedAudio("", audio, format)
	if err != nil {
		return nil, fmt.Errorf("腾讯云 TTS 音频校验失败：%w", err)
	}
	result := platformAudioResult(audio, mimeType, format)
	result["segments"] = len(chunks)
	return result, nil
}

func tencentTTSSessionID(base string, index int) string {
	if index <= 0 {
		return base
	}
	return fmt.Sprintf("%s-%03d", base, index+1)
}

func runTencentTTSChunk(ctx context.Context, config providerConfig, text string, voiceType int64, fastVoiceType, format, region, sessionID string) ([]byte, error) {
	body := map[string]any{
		"Text":            text,
		"SessionId":       sessionID,
		"Volume":          0,
		"Speed":           tencentTTSSpeed(parseFloat(config.AudioSpeed, 1)),
		"ProjectId":       0,
		"ModelType":       1,
		"VoiceType":       voiceType,
		"PrimaryLanguage": 1,
		"SampleRate":      16000,
		"Codec":           format,
		"EnableSubtitle":  false,
	}
	if fastVoiceType != "" {
		body["FastVoiceType"] = fastVoiceType
	}
	spec := protocol.RequestSpec{
		Method:      http.MethodPost,
		Path:        "/",
		OriginPath:  true,
		ContentType: "application/json",
		Headers: map[string]string{
			"X-TC-Action":  "TextToVoice",
			"X-TC-Version": "2019-08-23",
			"X-TC-Region":  region,
		},
		Body: body,
		Auth: protocol.ManifestAuth{
			Type:        "tc3",
			Field:       "apiKey",
			SecretField: "secretKey",
			Service:     "tts",
			Region:      region,
		},
	}
	data, _, err := executeProtocolBinaryRequest(ctx, config, spec)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Response struct {
			Audio     string `json:"Audio"`
			RequestID string `json:"RequestId"`
			Error     *struct {
				Code    string `json:"Code"`
				Message string `json:"Message"`
			} `json:"Error"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("腾讯云 TTS 返回格式无效：%w", err)
	}
	if payload.Response.Error != nil {
		return nil, fmt.Errorf("腾讯云 TTS 失败（%s）：%s", payload.Response.Error.Code, payload.Response.Error.Message)
	}
	audio, err := base64.StdEncoding.DecodeString(strings.TrimSpace(payload.Response.Audio))
	if err != nil || len(audio) == 0 {
		return nil, errors.New("腾讯云 TTS 返回的音频无效")
	}
	mimeType, err := validateGeneratedAudio("", audio, format)
	if err != nil {
		return nil, fmt.Errorf("腾讯云 TTS 音频校验失败：%w", err)
	}
	if mimeType == "" {
		return nil, errors.New("腾讯云 TTS 音频类型无效")
	}
	return audio, nil
}

func runAliyunCosyVoiceTask(ctx context.Context, input canvasGenerationInput) (result map[string]interface{}, returnErr error) {
	apiKey := strings.TrimSpace(input.Config.APIKey)
	if apiKey == "" {
		return nil, errors.New("阿里云 CosyVoice 缺少 API Key")
	}
	wsURL, err := aliyunCosyVoiceURL(input.Config)
	if err != nil {
		return nil, err
	}
	format, err := normalizePlatformAudioFormat(input.Config.AudioFormat)
	if err != nil {
		return nil, err
	}
	headers := make(http.Header)
	for _, header := range input.Config.Headers {
		switch strings.ToLower(strings.TrimSpace(header.Name)) {
		case "", "authorization", "user-agent", "content-type":
		default:
			headers.Set(header.Name, header.Value)
		}
	}
	headers.Set("Authorization", "Bearer "+apiKey)
	headers.Set("X-DashScope-DataInspection", "enable")
	headers.Set("User-Agent", outbound.DefaultOutboundUserAgent)
	call, err := beginWebSocketProviderCall(ctx, wsURL, headers)
	if err != nil {
		return nil, err
	}
	channelFailure := false
	statusCode := http.StatusOK
	var responseSummary []byte
	defer func() {
		call.finish(statusCode, responseSummary, returnErr, channelFailure)
	}()
	proxyURL := providerProxyURL(ctx)
	client := providerRequestClient(providerHTTPTimeout, proxyURL, "audio")
	conn, response, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: headers,
	})
	if err != nil {
		channelFailure = !errors.Is(err, context.Canceled)
		if response != nil {
			statusCode = response.StatusCode
			return nil, fmt.Errorf("阿里云 CosyVoice 连接失败（HTTP %d）：%w", response.StatusCode, err)
		}
		return nil, fmt.Errorf("阿里云 CosyVoice 连接失败：%w", err)
	}
	defer conn.CloseNow()
	limit, err := providerGeneratedFileLimit(ctx)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(limit)
	taskID := newID()
	voice := platformAudioVoice(input.Config, "aliyun:", aliyunDefaultVoice(input.Config.Model))
	rate := clampPlatformFloat(parseFloat(input.Config.AudioSpeed, 1), 0.5, 2)
	runTask := map[string]any{
		"header": map[string]any{
			"action":    "run-task",
			"task_id":   taskID,
			"streaming": "duplex",
		},
		"payload": map[string]any{
			"task_group": "audio",
			"task":       "tts",
			"function":   "SpeechSynthesizer",
			"model":      input.Config.Model,
			"parameters": map[string]any{
				"text_type":   "PlainText",
				"voice":       voice,
				"format":      format,
				"sample_rate": 24000,
				"volume":      50,
				"rate":        rate,
				"pitch":       1,
				"enable_ssml": false,
			},
			"input": map[string]any{},
		},
	}
	if err := writeWebSocketJSON(ctx, conn, runTask); err != nil {
		channelFailure = !errors.Is(err, context.Canceled)
		return nil, err
	}
	var audio bytes.Buffer
	for {
		messageType, payload, readErr := conn.Read(ctx)
		if readErr != nil {
			if ctx.Err() != nil {
				channelFailure = !errors.Is(ctx.Err(), context.Canceled)
				return nil, ctx.Err()
			}
			channelFailure = true
			return nil, fmt.Errorf("阿里云 CosyVoice 读取响应失败：%w", readErr)
		}
		if messageType == websocket.MessageBinary {
			if int64(audio.Len()+len(payload)) > limit {
				channelFailure = true
				return nil, fmt.Errorf("阿里云 CosyVoice 音频结果超过 %s 限制", formatStorageLimit(limit))
			}
			_, _ = audio.Write(payload)
			continue
		}
		var event struct {
			Header struct {
				Event        string `json:"event"`
				ErrorCode    string `json:"error_code"`
				ErrorMessage string `json:"error_message"`
			} `json:"header"`
			Payload struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(payload, &event); err != nil {
			channelFailure = true
			return nil, fmt.Errorf("阿里云 CosyVoice 返回格式无效：%w", err)
		}
		switch strings.TrimSpace(event.Header.Event) {
		case "task-started":
			for _, chunk := range splitPlatformAudioText(input.Prompt, 1000) {
				if err := writeWebSocketJSON(ctx, conn, map[string]any{
					"header": map[string]any{
						"action":    "continue-task",
						"task_id":   taskID,
						"streaming": "duplex",
					},
					"payload": map[string]any{"input": map[string]any{"text": chunk}},
				}); err != nil {
					channelFailure = !errors.Is(err, context.Canceled)
					return nil, err
				}
			}
			if err := writeWebSocketJSON(ctx, conn, map[string]any{
				"header": map[string]any{
					"action":    "finish-task",
					"task_id":   taskID,
					"streaming": "duplex",
				},
				"payload": map[string]any{"input": map[string]any{}},
			}); err != nil {
				channelFailure = !errors.Is(err, context.Canceled)
				return nil, err
			}
		case "task-failed", "error":
			responseSummary = payload
			message := firstNonEmpty(event.Header.ErrorMessage, event.Header.ErrorCode, event.Payload.Message, event.Payload.Code, "阿里云 CosyVoice 合成失败")
			return nil, errors.New(message)
		case "task-finished":
			if audio.Len() == 0 {
				channelFailure = true
				return nil, errors.New("阿里云 CosyVoice 没有返回音频")
			}
			data := audio.Bytes()
			mimeType, err := validateGeneratedAudio("", data, format)
			if err != nil {
				channelFailure = true
				return nil, fmt.Errorf("阿里云 CosyVoice 音频校验失败：%w", err)
			}
			responseSummary = []byte(`{"event":"task-finished"}`)
			return platformAudioResult(data, mimeType, format), nil
		}
	}
}

func platformAudioResult(data []byte, mimeType, format string) map[string]interface{} {
	return map[string]interface{}{
		"mode": "audio",
		"audio": map[string]interface{}{
			"dataUrl":  dataURL(mimeType, data),
			"mimeType": mimeType,
			"format":   format,
		},
	}
}

func writeWebSocketJSON(ctx context.Context, conn *websocket.Conn, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
		return fmt.Errorf("阿里云 CosyVoice 发送请求失败：%w", err)
	}
	return nil
}

func splitPlatformAudioText(text string, limit int) []string {
	if limit < 1 {
		limit = 1000
	}
	runes := []rune(strings.TrimSpace(text))
	chunks := make([]string, 0, (len(runes)+limit-1)/limit)
	for len(runes) > 0 {
		size := min(limit, len(runes))
		chunks = append(chunks, string(runes[:size]))
		runes = runes[size:]
	}
	return chunks
}

func platformAudioVoice(config providerConfig, prefix, fallback string) string {
	value := strings.TrimSpace(config.AudioVoice)
	if strings.HasPrefix(strings.ToLower(value), strings.ToLower(prefix)) {
		value = strings.TrimSpace(value[len(prefix):])
	}
	if value == "" || strings.EqualFold(value, "alloy") {
		return fallback
	}
	return value
}

func aliyunDefaultVoice(modelName string) string {
	if voices, err := audiovoices.Voices("aliyun", modelName); err == nil && len(voices) > 0 {
		return voices[0].ID
	}
	return "longanyang"
}

func tencentTTSVoice(config providerConfig) (int64, string, error) {
	value := platformAudioVoice(config, "tencent:", "101001")
	parts := strings.Split(value, ":")
	if len(parts) > 2 || strings.TrimSpace(parts[0]) == "" {
		return 0, "", errors.New("腾讯云音色格式无效，请使用 tencent:音色ID 或 tencent:音色ID:快速复刻音色ID")
	}
	voiceType, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	if err != nil {
		return 0, "", errors.New("腾讯云音色 ID 必须是数字，例如 101001")
	}
	fastVoiceType := ""
	if len(parts) == 2 {
		fastVoiceType = strings.TrimSpace(parts[1])
		if fastVoiceType == "" || len(fastVoiceType) > 256 || strings.ContainsAny(fastVoiceType, "\r\n\t") {
			return 0, "", errors.New("腾讯云快速复刻音色 ID 无效")
		}
	}
	return voiceType, fastVoiceType, nil
}

func platformHeaderValue(headers []OutboundHeader, name string) string {
	for _, header := range headers {
		if strings.EqualFold(strings.TrimSpace(header.Name), name) {
			return strings.TrimSpace(header.Value)
		}
	}
	return ""
}

func normalizePlatformAudioFormat(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "mp3":
		return "mp3", nil
	case "wav":
		return "wav", nil
	case "pcm":
		return "", errors.New("PCM 原始音频暂未开放，请选择 MP3 或 WAV")
	default:
		return "", errors.New("音频格式仅支持 MP3 或 WAV")
	}
}

func tencentTTSSpeed(value float64) float64 {
	if math.IsNaN(value) {
		return 0
	}
	value = clampPlatformFloat(value, 0.6, 2.5)
	var speed float64
	switch {
	case value < 0.8:
		speed = -2 + (value-0.6)/0.2
	case value < 1:
		speed = -1 + (value-0.8)/0.2
	case value < 1.2:
		speed = (value - 1) / 0.2
	case value < 1.5:
		speed = 1 + (value-1.2)/0.3
	default:
		speed = 2 + (value-1.5)*4
	}
	return math.Round(speed*100) / 100
}

func tencentTTSTextWithinLimit(text string) bool {
	return len(splitTencentTTSText(text)) <= 1 && strings.TrimSpace(text) != ""
}

func tencentTTSTextUnits(value rune) float64 {
	if value <= 0x7f {
		// 官方限制为中文 150 字或英文 500 字母，英文按 0.3 个汉字单位估算。
		return 0.3
	}
	return 1
}

func tencentTTSBreakRune(value rune) bool {
	switch value {
	case '。', '！', '？', '；', '，', '.', '!', '?', ';', ',', ':', '：', '\n':
		return true
	default:
		return false
	}
}

// splitTencentTTSText keeps the provider's per-request limit while preferring
// punctuation boundaries so long scripts can be synthesized and merged.
func splitTencentTTSText(text string) []string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) == 0 {
		return nil
	}
	const limit = 150.0
	chunks := make([]string, 0, (len(runes)+149)/150)
	for start := 0; start < len(runes); {
		units := 0.0
		end := start
		lastBreak := -1
		for end < len(runes) {
			weight := tencentTTSTextUnits(runes[end])
			if units+weight > limit+1e-9 {
				break
			}
			units += weight
			end++
			if tencentTTSBreakRune(runes[end-1]) {
				lastBreak = end
			}
		}
		if end == start {
			end++
		}
		if end < len(runes) && lastBreak > start && lastBreak-start >= 15 {
			end = lastBreak
		}
		chunk := strings.TrimSpace(string(runes[start:end]))
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		start = end
	}
	return chunks
}

func mergeTencentTTSChunks(ctx context.Context, chunks [][]byte, format string) ([]byte, error) {
	if len(chunks) <= 1 {
		if len(chunks) == 1 {
			return chunks[0], nil
		}
		return nil, errors.New("腾讯云 TTS 没有可合并的音频")
	}
	dir, err := os.MkdirTemp("", "yingce-tencent-tts-*")
	if err != nil {
		return nil, fmt.Errorf("创建腾讯云 TTS 合并目录失败：%w", err)
	}
	defer os.RemoveAll(dir)
	var list strings.Builder
	for index, chunk := range chunks {
		name := fmt.Sprintf("part-%03d.%s", index+1, format)
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, chunk, 0o600); err != nil {
			return nil, fmt.Errorf("写入腾讯云 TTS 分段失败：%w", err)
		}
		fmt.Fprintf(&list, "file '%s'\n", filepath.ToSlash(path))
	}
	listPath := filepath.Join(dir, "concat.txt")
	if err := os.WriteFile(listPath, []byte(list.String()), 0o600); err != nil {
		return nil, fmt.Errorf("写入腾讯云 TTS 合并清单失败：%w", err)
	}
	outputPath := filepath.Join(dir, "merged."+format)
	args := []string{"-nostdin", "-v", "error", "-xerror", "-f", "concat", "-safe", "0", "-i", listPath, "-vn"}
	if format == "wav" {
		args = append(args, "-c:a", "pcm_s16le")
	} else {
		args = append(args, "-c:a", "libmp3lame", "-b:a", "128k")
	}
	args = append(args, outputPath)
	command := hideCommandWindow(exec.CommandContext(ctx, "ffmpeg", args...))
	if output, err := command.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("服务端缺少 FFmpeg，无法合并腾讯云 TTS 长文本")
		}
		message := strings.TrimSpace(string(output))
		if message != "" {
			return nil, fmt.Errorf("腾讯云 TTS 分段合并失败：%s", truncateRunes(message, 300))
		}
		return nil, fmt.Errorf("腾讯云 TTS 分段合并失败：%w", err)
	}
	data, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("读取腾讯云 TTS 合并结果失败：%w", err)
	}
	return data, nil
}

func aliyunCosyVoiceURL(config providerConfig) (string, error) {
	raw := strings.TrimSpace(config.BaseURL)
	if raw == "" {
		raw = "https://cn-beijing.maas.aliyuncs.com"
	}
	workspace := platformHeaderValue(config.Headers, "X-DashScope-WorkSpace")
	if workspace == "" {
		workspace = platformHeaderValue(config.Headers, "X-DashScope-Workspace")
	}
	raw = strings.ReplaceAll(raw, "{WorkspaceId}", workspace)
	raw = strings.ReplaceAll(raw, "{workspaceId}", workspace)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" {
		return "", errors.New("阿里云 CosyVoice Base URL 无效")
	}
	scheme := strings.ToLower(parsed.Scheme)
	switch scheme {
	case "https":
		scheme = "wss"
	case "http":
		scheme = "ws"
	case "wss", "ws":
	default:
		return "", errors.New("阿里云 CosyVoice Base URL 必须使用 https、http、wss 或 ws")
	}
	host := parsed.Host
	lowerHost := strings.ToLower(host)
	rootHosts := []string{
		"cn-beijing.maas.aliyuncs.com",
		"ap-southeast-1.maas.aliyuncs.com",
		"dashscope.aliyuncs.com",
		"dashscope-intl.aliyuncs.com",
	}
	for _, rootHost := range rootHosts {
		if lowerHost == rootHost {
			if workspace == "" {
				return "", errors.New("阿里云 CosyVoice 请在渠道请求头配置 X-DashScope-WorkSpace（百炼业务空间 ID）")
			}
			host = workspace + "." + rootHost
			break
		}
	}
	if strings.Contains(strings.ToLower(host), "{") {
		return "", errors.New("阿里云 CosyVoice 业务空间 ID 未配置")
	}
	path := strings.TrimSpace(parsed.Path)
	if !strings.Contains(path, "/api-ws/") {
		path = "/api-ws/v1/inference"
	}
	return (&url.URL{Scheme: scheme, Host: host, Path: path, RawQuery: parsed.RawQuery}).String(), nil
}

func clampPlatformFloat(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}

func validateWebSocketOutboundURL(wsURL, proxyURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(wsURL))
	if err != nil || parsed.Hostname() == "" {
		return errors.New("WebSocket 上游地址无效")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "wss":
		parsed.Scheme = "https"
	case "ws":
		parsed.Scheme = "http"
	default:
		return errors.New("WebSocket 上游地址必须使用 ws 或 wss")
	}
	_, err = ValidateOutboundURLWithProxy(parsed.String(), proxyURL)
	return err
}

func providerProxyURL(ctx context.Context) string {
	if metadata, ok := ctx.Value(providerAnalyticsKey{}).(providerAnalyticsContext); ok {
		return metadata.ProxyURL
	}
	return ""
}

type webSocketProviderCall struct {
	request   *http.Request
	startedAt time.Time
	release   func()
	service   *Service
	channelID string
}

func beginWebSocketProviderCall(ctx context.Context, rawURL string, headers http.Header) (*webSocketProviderCall, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Hostname() == "" {
		return nil, errors.New("WebSocket 上游地址无效")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "wss":
		parsed.Scheme = "https"
	case "ws":
		parsed.Scheme = "http"
	default:
		return nil, errors.New("WebSocket 上游地址必须使用 ws 或 wss")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, parsed.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header = headers.Clone()
	request.Header.Set("Content-Type", "application/json")
	call := &webSocketProviderCall{request: request, startedAt: time.Now()}
	if err := validateWebSocketOutboundURL(rawURL, providerProxyURL(ctx)); err != nil {
		recordProviderRequest(request, call.startedAt, 0, nil, err)
		return nil, err
	}
	metadata, ok := ctx.Value(providerAnalyticsKey{}).(providerAnalyticsContext)
	if !ok || metadata.Service == nil {
		return call, nil
	}
	call.service = metadata.Service
	call.channelID = metadata.ChannelID
	open, err := metadata.Service.coordinator.CircuitOpen(ctx, call.channelID)
	if err != nil {
		err = fmt.Errorf("读取渠道熔断状态失败：%w", err)
		recordProviderRequest(request, call.startedAt, 0, nil, err)
		return nil, err
	}
	if open {
		err = providerCircuitOpenError{}
		recordProviderRequest(request, call.startedAt, 0, nil, err)
		return nil, err
	}
	slotID := call.channelID
	if slotID == "" {
		slotID = "custom:" + strings.ToLower(parsed.Host)
	}
	requestTimeout := providerHTTPTimeout
	if deadline, exists := ctx.Deadline(); exists {
		if remaining := time.Until(deadline); remaining > 0 {
			requestTimeout = remaining
		}
	}
	release, concurrencyLimit, err := metadata.Service.AcquireChannelSlot(ctx, call.channelID, slotID, requestTimeout+time.Minute)
	if err != nil {
		recordProviderRequest(request, call.startedAt, 0, nil, err)
		return nil, err
	}
	metadata.ConcurrencyLimit = concurrencyLimit
	call.request = request.WithContext(context.WithValue(request.Context(), providerAnalyticsKey{}, metadata))
	call.release = release
	return call, nil
}

func (call *webSocketProviderCall) finish(statusCode int, responseBody []byte, requestErr error, channelFailure bool) {
	if call == nil {
		return
	}
	if call.release != nil {
		call.release()
	}
	recordProviderRequest(call.request, call.startedAt, statusCode, responseBody, requestErr)
	if call.service != nil {
		_ = call.service.RecordChannelResult(call.request.Context(), call.channelID, channelFailure)
	}
}

func runAsyncAudioTask(ctx context.Context, input canvasGenerationInput, body map[string]interface{}, format string) (map[string]interface{}, error) {
	id := resumedProviderRequestID(ctx)
	var state map[string]interface{}
	if id == "" {
		if err := postJSON(ctx, input.Config, "/audio/tasks", body, &state); err != nil {
			return nil, err
		}
		state = asyncAudioPayload(state)
		extracted, err := firstJSONString(state, "id", "task_id", "request_id")
		if err != nil {
			return nil, fmt.Errorf("异步音频接口任务 ID 无效：%w", err)
		}
		id = extracted
		if id == "" {
			return nil, errors.New("异步音频接口没有返回任务 ID")
		}
		if asyncAudioSucceeded(state) {
			return asyncAudioResult(ctx, input.Config, id, state, format)
		}
	}
	for deadline := providerPollingDeadline(ctx); time.Now().Before(deadline); {
		state = map[string]interface{}{}
		pollCtx := withProviderRequestKind(ctx, "poll")
		if err := getJSON(pollCtx, input.Config, "/audio/tasks/"+url.PathEscape(id), &state); err != nil {
			return nil, err
		}
		state = asyncAudioPayload(state)
		if asyncAudioSucceeded(state) {
			return asyncAudioResult(ctx, input.Config, id, state, format)
		}
		status := strings.ToLower(strings.TrimSpace(stringField(state, "status")))
		if status == "failed" || status == "cancelled" || status == "canceled" || status == "expired" || status == "error" {
			return nil, fmt.Errorf("异步音频生成失败（任务 %s）：%s", id, asyncAudioErrorMessage(state))
		}
		if err := sleepContext(ctx, 2500*time.Millisecond); err != nil {
			return nil, err
		}
	}
	return nil, fmt.Errorf("异步音频生成超时（任务 %s）", id)
}

func asyncAudioPayload(payload map[string]interface{}) map[string]interface{} {
	for _, key := range []string{"data", "result", "output"} {
		if nested, ok := payload[key].(map[string]interface{}); ok {
			for parentKey, parentValue := range payload {
				if parentKey == "data" || parentKey == "result" || parentKey == "output" {
					continue
				}
				if _, exists := nested[parentKey]; !exists {
					nested[parentKey] = parentValue
				}
			}
			return nested
		}
	}
	return payload
}

func asyncAudioSucceeded(state map[string]interface{}) bool {
	status := strings.ToLower(strings.TrimSpace(stringField(state, "status")))
	done, _ := state["done"].(bool)
	return done || status == "completed" || status == "succeeded" || status == "success" || status == "done" || (status == "" && asyncAudioResultURL(state) != "")
}

func asyncAudioResult(ctx context.Context, config providerConfig, id string, state map[string]interface{}, format string) (map[string]interface{}, error) {
	resultURL := asyncAudioResultURL(state)
	var data []byte
	var mimeType string
	var err error
	if strings.HasPrefix(resultURL, "data:") {
		mimeType, data, err = decodeProviderDataURL(resultURL)
		if err == nil {
			limit, limitErr := providerGeneratedFileLimit(ctx)
			if limitErr != nil {
				err = limitErr
			} else if int64(len(data)) > limit {
				err = fmt.Errorf("异步音频结果超过 %s 限制", formatStorageLimit(limit))
			}
		}
	} else if isPublicMediaURL(resultURL) {
		data, mimeType, err = getExternalBinary(withProviderRequestKind(ctx, "download"), resultURL)
	} else {
		data, mimeType, err = getBinary(withProviderRequestKind(ctx, "download"), config, "/audio/tasks/"+url.PathEscape(id)+"/content")
	}
	if err != nil {
		return nil, fmt.Errorf("异步音频结果下载失败（任务 %s）：%w", id, err)
	}
	mimeType, err = validateGeneratedAudio(mimeType, data, format)
	if err != nil {
		return nil, fmt.Errorf("异步音频结果无效（任务 %s）：%w", id, err)
	}
	return map[string]interface{}{"mode": "audio", "audio": map[string]interface{}{"dataUrl": dataURL(mimeType, data), "mimeType": mimeType, "format": format}}, nil
}

func asyncAudioResultURL(state map[string]interface{}) string {
	for _, key := range []string{"audio_url", "audioUrl", "result_url", "resultUrl", "output_url", "outputUrl", "url", "data"} {
		if value := strings.TrimSpace(stringField(state, key)); strings.HasPrefix(value, "data:") || isPublicMediaURL(value) {
			return value
		}
	}
	for _, key := range []string{"audio", "data", "result", "output"} {
		if nested, ok := state[key].(map[string]interface{}); ok {
			if value := asyncAudioResultURL(nested); value != "" {
				return value
			}
		}
	}
	return ""
}

func asyncAudioErrorMessage(state map[string]interface{}) string {
	_, message := providerFailureDetails(state)
	return defaultString(message, firstNonEmptyString(stringField(state, "message"), "上游返回失败状态"))
}

func decodeProviderDataURL(value string) (string, []byte, error) {
	header, encoded, ok := strings.Cut(value, ",")
	if !ok || !strings.HasPrefix(header, "data:") || !strings.HasSuffix(strings.ToLower(header), ";base64") {
		return "", nil, errors.New("data URL 格式无效")
	}
	mimeType := strings.TrimSuffix(strings.TrimPrefix(header, "data:"), ";base64")
	data, err := base64.StdEncoding.DecodeString(encoded)
	return mimeType, data, err
}

func providerGeneratedFileLimit(ctx context.Context) (int64, error) {
	metadata, ok := ctx.Value(providerAnalyticsKey{}).(providerAnalyticsContext)
	if !ok || metadata.Service == nil {
		return maxProviderResponseBytes, nil
	}
	policy, err := metadata.Service.RuntimePolicy()
	if err != nil {
		return 0, fmt.Errorf("读取生成资源限制失败：%w", err)
	}
	return megabytes(policy.Resource.GeneratedFileMB), nil
}

func validateGeneratedAudio(declared string, data []byte, format string) (string, error) {
	if len(data) == 0 {
		return "", errors.New("音频内容为空")
	}
	detected := strings.ToLower(strings.TrimSpace(strings.Split(http.DetectContentType(data), ";")[0]))
	if strings.Contains(detected, "json") || strings.HasPrefix(detected, "text/") || strings.HasPrefix(detected, "image/") || strings.HasPrefix(detected, "video/") {
		return "", fmt.Errorf("上游返回了非音频内容：%s", detected)
	}
	mimeType := strings.ToLower(strings.TrimSpace(strings.Split(declared, ";")[0]))
	resolved := ""
	if strings.HasPrefix(mimeType, "audio/") {
		resolved = mimeType
	} else if strings.HasPrefix(detected, "audio/") {
		resolved = detected
	} else if fallback := audioFormatMimeType(format); fallback != "" && (mimeType == "" || mimeType == "application/octet-stream") {
		resolved = fallback
	}
	if resolved == "" {
		return "", fmt.Errorf("上游响应类型不是音频：%s", defaultString(mimeType, detected))
	}
	if !audioSignatureMatches(resolved, data) {
		return "", fmt.Errorf("音频内容与格式不匹配：%s", resolved)
	}
	return resolved, nil
}

func audioSignatureMatches(mimeType string, data []byte) bool {
	if strings.Contains(mimeType, "pcm") || mimeType == "audio/l16" {
		return len(data) > 0
	}
	if strings.Contains(mimeType, "mpeg") || strings.Contains(mimeType, "mp3") {
		return bytes.HasPrefix(data, []byte("ID3")) || (len(data) >= 2 && data[0] == 0xff && data[1]&0xe0 == 0xe0)
	}
	if strings.Contains(mimeType, "wav") || strings.Contains(mimeType, "wave") {
		return len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WAVE"))
	}
	if strings.Contains(mimeType, "opus") || strings.Contains(mimeType, "ogg") {
		return bytes.HasPrefix(data, []byte("OggS"))
	}
	if strings.Contains(mimeType, "flac") {
		return bytes.HasPrefix(data, []byte("fLaC"))
	}
	if strings.Contains(mimeType, "aac") {
		return bytes.HasPrefix(data, []byte("ADIF")) || (len(data) >= 2 && data[0] == 0xff && data[1]&0xf0 == 0xf0)
	}
	return false
}

func audioFormatMimeType(format string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "wav":
		return "audio/wav"
	case "opus":
		return "audio/opus"
	case "aac":
		return "audio/aac"
	case "flac":
		return "audio/flac"
	case "pcm":
		return "audio/pcm"
	case "mp3":
		return "audio/mpeg"
	default:
		return ""
	}
}
