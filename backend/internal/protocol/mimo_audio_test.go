package protocol

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
)

func TestMiMoAudioPresetBuildAndParse(t *testing.T) {
	adapter := officialPackageAdapter(t, "mimo-audio.yingce-plugin", "mimo-audio")
	metadata := adapter.Metadata()
	if metadata.Execution != "declarative" || metadata.Auth.Type != "header" || metadata.Auth.Header != "api-key" || metadata.Auth.Field != "apiKey" {
		t.Fatalf("metadata auth = %#v, execution = %q", metadata.Auth, metadata.Execution)
	}
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "mimo-v2.5-tts",
		Prompt:     "(温柔)[轻笑]你好，欢迎来到影策。",
		Extra: map[string]any{
			"audioVoice":        "冰糖",
			"audioInstructions": "用轻快、亲近的语气自然地说",
			"audioFormat":       "wav",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Method != "POST" || spec.Path != "/chat/completions" || spec.ContentType != "application/json" {
		t.Fatalf("spec = %#v", spec)
	}
	body := manifestTestBody(t, spec)
	if body["model"] != "mimo-v2.5-tts" || body["stream"] != false {
		t.Fatalf("body = %#v", body)
	}
	messages := body["messages"].([]any)
	if len(messages) != 2 || messages[0].(map[string]any)["role"] != "user" || messages[0].(map[string]any)["content"] != "用轻快、亲近的语气自然地说" ||
		messages[1].(map[string]any)["role"] != "assistant" || messages[1].(map[string]any)["content"] != "(温柔)[轻笑]你好，欢迎来到影策。" {
		t.Fatalf("messages = %#v", messages)
	}
	audio := body["audio"].(map[string]any)
	if audio["format"] != "wav" || audio["voice"] != "冰糖" {
		t.Fatalf("audio = %#v", audio)
	}
	if _, exists := audio["optimize_text_preview"]; exists {
		t.Fatalf("preset audio must not send optimize_text_preview: %#v", audio)
	}

	raw := []byte("wav-bytes")
	response := `{"choices":[{"message":{"audio":{"data":"` + base64.StdEncoding.EncodeToString(raw) + `"}}}],"usage":{"total_tokens":12}}`
	created, err := adapter.ParseCreate(context.Background(), []byte(response))
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != StatusSucceeded || created.Result == nil || len(created.Result.Audios) != 1 ||
		!strings.HasPrefix(created.Result.Audios[0].DataURL, "data:audio/wav;base64,") ||
		created.Result.Audios[0].MIMEType != "audio/wav" {
		t.Fatalf("created = %#v", created)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(created.Result.Audios[0].DataURL, "data:audio/wav;base64,"))
	if err != nil || string(decoded) != string(raw) {
		t.Fatalf("decoded audio = %q, error = %v", decoded, err)
	}
	failed, err := adapter.ParseCreate(context.Background(), []byte(`{"error":{"type":"invalid_request_error","message":"bad voice"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != StatusFailed || failed.Result != nil || failed.Message != "bad voice" {
		t.Fatalf("failed = %#v", failed)
	}
}

func TestMiMoAudioVoiceDesignBuildAndValidation(t *testing.T) {
	adapter := officialPackageAdapter(t, "mimo-audio.yingce-plugin", "mimo-audio")
	request := GenerationRequest{
		Model:  "mimo-v2.5-tts-voicedesign",
		Prompt: "Yes, I had a sandwich.",
		Extra: map[string]any{
			"audioVoice":        "alloy",
			"audioInstructions": "青年女性，声音清亮温柔，语速偏慢，自然播音风格。",
			"audioFormat":       "wav",
		},
		ProviderOptions: map[string]map[string]any{"mimo-audio": {"optimize_text_preview": true}},
	}
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, spec)
	audio := body["audio"].(map[string]any)
	if _, exists := audio["voice"]; exists || audio["format"] != "wav" || audio["optimize_text_preview"] != true {
		t.Fatalf("audio = %#v", audio)
	}
	if messages := body["messages"].([]any); len(messages) != 2 || messages[0].(map[string]any)["role"] != "user" || messages[1].(map[string]any)["role"] != "assistant" {
		t.Fatalf("messages = %#v", messages)
	}

	request.Extra["audioInstructions"] = ""
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil || !strings.Contains(err.Error(), "音色设计描述") {
		t.Fatalf("missing voice design description error = %v", err)
	}
}

func TestMiMoAudioVoiceCloneBuildAndValidation(t *testing.T) {
	adapter := officialPackageAdapter(t, "mimo-audio.yingce-plugin", "mimo-audio")
	dataURL := "data:audio/mpeg;base64,YXVkaW8="
	request := GenerationRequest{
		Model:  "mimo-v2.5-tts-voiceclone",
		Prompt: "(温柔)你好，这是复刻音色。",
		Audios: []MediaReference{{Kind: "audio", Order: 1, DataURL: dataURL, MIMEType: "audio/mpeg"}},
		Extra: map[string]any{
			"audioInstructions": "自然、平静地说",
			"audioFormat":       "wav",
		},
	}
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, spec)
	audio := body["audio"].(map[string]any)
	if audio["voice"] != dataURL || audio["format"] != "wav" {
		t.Fatalf("audio = %#v", audio)
	}
	if messages := body["messages"].([]any); len(messages) != 2 || messages[0].(map[string]any)["role"] != "user" || messages[1].(map[string]any)["role"] != "assistant" {
		t.Fatalf("messages = %#v", messages)
	}

	request.Audios = nil
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil || !strings.Contains(err.Error(), "1 段参考音频") {
		t.Fatalf("missing reference audio error = %v", err)
	}
	request.Audios = []MediaReference{{Kind: "audio", DataURL: dataURL, MIMEType: "image/png"}}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil || !strings.Contains(err.Error(), "MP3 或 WAV") {
		t.Fatalf("invalid reference MIME error = %v", err)
	}
	request.Audios = []MediaReference{{Kind: "audio", DataURL: dataURL, MIMEType: "audio/mpeg"}, {Kind: "audio", DataURL: dataURL, MIMEType: "audio/mpeg"}}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil || !strings.Contains(err.Error(), "1 段参考音频") {
		t.Fatalf("too many reference audios error = %v", err)
	}
}

func TestMiMoAudioRejectsNonWAVAndReferenceOnPreset(t *testing.T) {
	adapter := officialPackageAdapter(t, "mimo-audio.yingce-plugin", "mimo-audio")
	request := GenerationRequest{
		Model:  "mimo-v2.5-tts",
		Prompt: "你好",
		Extra:  map[string]any{"audioFormat": "mp3", "audioVoice": "冰糖"},
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil || !strings.Contains(err.Error(), "WAV") {
		t.Fatalf("non-WAV error = %v", err)
	}
	request.Extra["audioFormat"] = "wav"
	request.Audios = []MediaReference{{Kind: "audio", DataURL: "data:audio/wav;base64,YXVkaW8=", MIMEType: "audio/wav"}}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil || !strings.Contains(err.Error(), "只有 mimo-v2.5-tts-voiceclone") {
		t.Fatalf("reference audio on preset error = %v", err)
	}
}
