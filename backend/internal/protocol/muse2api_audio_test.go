package protocol

import (
	"context"
	"strings"
	"testing"
)

func TestOfficialMuse2APIAudioAsyncFlow(t *testing.T) {
	adapter := officialPackageAdapter(t, "muse2api-audio.yingce-plugin", "muse2api-audio")
	request := GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
		Prompt:     "温暖的旁白，配轻柔钢琴背景音乐",
		Extra: map[string]any{
			"audioMuseMode":       "mix",
			"audioVoice":          "narrator",
			"audioLanguage":       "zh-CN",
			"audioMuseTone":       "warm",
			"audioMuseStyle":      "documentary",
			"audioMuseEmotion":    "calm",
			"audioSpeed":          "1.1",
			"audioMuseBackground": "soft piano",
			"audioMuseMusic":      "light strings",
			"audioMuseSound":      "rain",
			"audioInstructions":   "natural",
			"audioMuseDuration":   "90",
			"audioMuseTimeout":    "300",
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Path != "/v1/audio/generations" {
		t.Fatalf("create path = %q", create.Path)
	}
	body := manifestTestBody(t, create)
	if body["model"] != "muse-audio" || body["mode"] != "mix" || body["prompt"] != request.Prompt ||
		body["voice"] != "narrator" || body["language"] != "zh-CN" || body["tone"] != "warm" ||
		body["style"] != "documentary" || body["emotion"] != "calm" || body["speed"] != float64(1.1) ||
		body["background"] != "soft piano" || body["music"] != "light strings" || body["sound"] != "rain" ||
		body["instructions"] != "natural" ||
		body["duration"] != float64(90) || body["timeout"] != float64(300) {
		t.Fatalf("create body = %#v", body)
	}

	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"audio-task-1","object":"audio.task","status":"queued","progress":0}`))
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "audio-task-1" || created.Status != StatusPending {
		t.Fatalf("created = %#v", created)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID, Request: request})
	if err != nil || poll.Path != "/v1/audio/audio-task-1" {
		t.Fatalf("poll = %#v, %v", poll, err)
	}
	completed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID, Request: request}, []byte(`{"id":"audio-task-1","status":"completed","progress":100,"result":{"storage_url":"https://cdn.example/audio.mp3","url":"https://ephemeral.example/audio.mp3","bytes":12345,"duration":90,"mime":"audio/mpeg","requested_duration":90}}`))
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != StatusSucceeded || completed.Result == nil || len(completed.Result.Audios) != 1 ||
		completed.Result.Audios[0].URL != "https://cdn.example/audio.mp3" || !completed.Result.Audios[0].Ephemeral {
		t.Fatalf("completed = %#v", completed)
	}
	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID, Request: request}, []byte(`{"id":"audio-task-1","status":"failed","error":"Muse 媒体服务暂时不可用，请稍后重试"}`))
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != StatusFailed || failed.Message != "Muse 媒体服务暂时不可用，请稍后重试" {
		t.Fatalf("failed task lost upstream error: %#v", failed)
	}
	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("MUSE2API audio adapter does not implement result download")
	}
	download, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: created.TaskID, Request: request})
	if err != nil || download.Path != "/v1/audio/audio-task-1/content" || download.Headers["Accept"] != "audio/*" {
		t.Fatalf("download = %#v, %v", download, err)
	}
}

func TestOfficialMuse2APIAudioTextSpeedAndValidation(t *testing.T) {
	adapter := officialPackageAdapter(t, "muse2api-audio.yingce-plugin", "muse2api-audio")
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
		Extra: map[string]any{
			"audioMuseMode":       "music",
			"audioSpeed":          "稍快",
			"audioMuseBackground": "雨夜",
			"audioMuseMusic":      "轻柔钢琴",
			"audioMuseSound":      "远处鸟鸣",
			"audioMuseTimeout":    "300",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["mode"] != "music" || body["speed"] != "稍快" || body["music"] != "轻柔钢琴" || body["sound"] != "远处鸟鸣" {
		t.Fatalf("text-speed body = %#v", body)
	}
	if _, exists := body["prompt"]; exists {
		t.Fatalf("empty prompt should be omitted: %#v", body)
	}
	for name, extra := range map[string]map[string]any{
		"empty content":    {},
		"duration > 300":   {"audioMuseDuration": "301"},
		"duration < 1":     {"audioMuseDuration": "0"},
		"timeout > 3600":   {"audioMuseTimeout": "3601"},
		"timeout < 30":     {"audioMuseTimeout": "29"},
		"invalid mode":     {"audioMuseMode": "voice-clone"},
		"invalid duration": {"audioMuseDuration": "abc"},
	} {
		t.Run(name, func(t *testing.T) {
			prompt := "hello"
			if name == "empty content" {
				prompt = ""
			}
			_, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
				Capability: CapabilityAudio,
				Model:      "muse-audio",
				Prompt:     prompt,
				Extra:      extra,
			}})
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestOfficialMuse2APIAudioDefaultsAndValidation(t *testing.T) {
	adapter := officialPackageAdapter(t, "muse2api-audio.yingce-plugin", "muse2api-audio")
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
		Prompt:     "hello",
	}})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["mode"] != "auto" || body["speed"] != float64(1) || body["timeout"] != float64(300) {
		t.Fatalf("default body = %#v", body)
	}
	for _, key := range []string{"voice", "language", "tone", "background", "instructions", "duration"} {
		if _, exists := body[key]; exists {
			t.Fatalf("optional %s should be omitted: %#v", key, body)
		}
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
		Prompt:     "bad mode",
		Extra:      map[string]any{"audioMuseMode": "voice-clone"},
	}}); err == nil || !strings.Contains(err.Error(), "voice、music、mix 或 auto") {
		t.Fatalf("invalid mode error = %v", err)
	}
}

func TestOfficialMuse2APIAudioSpeechCompatibility(t *testing.T) {
	adapter := officialPackageAdapter(t, "muse2api-audio.yingce-plugin", "muse2api-audio-speech")
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
		Prompt:     "你好",
		Extra: map[string]any{
			"audioVoice":        "narrator",
			"audioSpeed":        "1.2",
			"audioInstructions": "平静自然",
			"audioFormat":       "mp3",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if create.Path != "/v1/audio/speech" {
		t.Fatalf("speech path = %q", create.Path)
	}
	body := manifestTestBody(t, create)
	if body["model"] != "muse-audio" || body["input"] != "你好" || body["voice"] != "narrator" ||
		body["response_format"] != "mp3" || body["instructions"] != "平静自然" || body["speed"] != float64(1.2) {
		t.Fatalf("speech body = %#v", body)
	}
	withoutVoice, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
		Prompt:     "你好",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := manifestTestBody(t, withoutVoice)["voice"]; exists {
		t.Fatalf("muse-audio speech should omit empty voice: %#v", manifestTestBody(t, withoutVoice))
	}
	ttsDefault, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "tts-1",
		Prompt:     "你好",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := manifestTestBody(t, ttsDefault)["voice"]; got != "alloy" {
		t.Fatalf("tts-1 default voice = %#v", got)
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
	}}); err == nil || !strings.Contains(err.Error(), "输入文本不能为空") {
		t.Fatalf("empty speech prompt error = %v", err)
	}
	result, err := adapter.ParseCreate(context.Background(), []byte("ID3\x04\x00\x00\x00\x00\x00\x00"))
	if err != nil || result.Status != StatusSucceeded || result.Result == nil || len(result.Result.Audios) != 1 {
		t.Fatalf("binary speech result = %#v, %v", result, err)
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityAudio,
		Model:      "muse-audio",
		Prompt:     "hello",
		Extra:      map[string]any{"audioFormat": "wav"},
	}}); err == nil || !strings.Contains(err.Error(), "仅支持 MP3") {
		t.Fatalf("non-MP3 speech error = %v", err)
	}
}
