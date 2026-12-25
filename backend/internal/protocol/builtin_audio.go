package protocol

// 官方语音合成协议的宿主元数据。
//
// 腾讯云使用 TC3 签名 HTTP 接口，阿里 CosyVoice 使用 DashScope WebSocket
// 双向流。两者都由 app/provider_audio.go 的专用执行器完成真实请求，
// 这里只提供目录、鉴权和参数声明，避免把敏感密钥或 WebSocket 状态放进 manifest。

func tencentTTSAdapter() Adapter {
	info := metadata(
		"tencent-tts",
		"腾讯云 TTS",
		"Tencent Cloud",
		CapabilityAudio,
		"POST /",
		"",
		"application/json",
	)
	info.Execution = "host:tencent-tts"
	info.Auth = ManifestAuth{
		Type:        "tc3",
		Field:       "apiKey",
		SecretField: "secretKey",
		Service:     "tts",
		Region:      "ap-guangzhou",
	}
	info.Parameters = []Parameter{
		{Name: "model", Type: "string", Required: true, Mapping: "model", Description: "固定模型标识 tencent-tts。"},
		{Name: "prompt", Type: "string", Required: true, Mapping: "Text", Description: "待合成文本，中文单次最多 150 字或英文最多 500 字母。"},
		{Name: "audioVoice", Type: "string", Mapping: "VoiceType", Description: "腾讯云音色 ID，例如 101001；一句话复刻音色使用 tencent:<VoiceType>:<FastVoiceType>。"},
		{Name: "audioFormat", Type: "string", Mapping: "Codec", Description: "输出格式：mp3 或 wav。"},
		{Name: "audioSpeed", Type: "number", Mapping: "Speed", Description: "语速倍率，支持 0.6-2.5。"},
	}
	return builtinAdapter{info: info}
}

func aliyunCosyVoiceAdapter() Adapter {
	info := metadata(
		"aliyun-cosyvoice",
		"阿里云 CosyVoice",
		"Alibaba Cloud",
		CapabilityAudio,
		"WS /api-ws/v1/inference",
		"",
		"application/json",
	)
	info.Execution = "host:aliyun-cosyvoice"
	info.Auth = ManifestAuth{
		Type:  "bearer",
		Field: "apiKey",
	}
	info.Parameters = []Parameter{
		{Name: "model", Type: "string", Required: true, Mapping: "model", Description: "CosyVoice 模型 ID，例如 cosyvoice-v3-flash。"},
		{Name: "prompt", Type: "string", Required: true, Mapping: "input.text", Description: "待合成文本，按 1000 字分片发送。"},
		{Name: "audioVoice", Type: "string", Mapping: "parameters.voice", Description: "官方音色 ID，例如 longanyang。"},
		{Name: "audioFormat", Type: "string", Mapping: "parameters.format", Description: "输出格式：mp3 或 wav。"},
		{Name: "audioSpeed", Type: "number", Mapping: "parameters.rate", Description: "语速倍率，支持 0.5-2。"},
	}
	return builtinAdapter{info: info}
}
