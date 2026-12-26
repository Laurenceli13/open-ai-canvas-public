package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

func TestDoubaoAudioVoiceCloneCreateAndQuery(t *testing.T) {
	allowLoopbackProviderTest(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.Header.Get("X-Api-Key") != "doubao-key" || request.Header.Get("X-Api-Custom") != "enabled" {
			t.Errorf("unexpected headers: %s %#v", request.Method, request.Header)
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/api/v3/tts/voice_clone":
			if body["speaker_id"] != "custom_speaker_id" || body["custom_speaker_id"] != "StudioVoice_01" || body["text"] != "样本文本" {
				t.Errorf("create body = %#v", body)
			}
			extra, _ := body["extra_params"].(map[string]any)
			if extra["demo_text"] != "试听文本" || extra["prompt_text"] != nil {
				t.Errorf("extra params = %#v", extra)
			}
			_, _ = writer.Write([]byte(`{"status":1,"message":"training"}`))
		case "/api/v3/tts/get_voice":
			if body["speaker_id"] != "custom_speaker_id" || body["custom_speaker_id"] != "StudioVoice_01" {
				t.Errorf("query body = %#v", body)
			}
			_, _ = writer.Write([]byte(`{"status":2,"speaker_id":"S_actual","speaker_status":[{"demo_audio":"https://example.com/demo.mp3"}]}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	config := providerConfig{
		BaseURL: server.URL + "/api/v3",
		APIKey:  "doubao-key",
		Headers: []OutboundHeader{{Name: "X-Api-Custom", Value: "enabled"}},
	}
	input := AudioVoiceCloneInput{
		Name: "StudioVoice_01", Language: "0", PromptText: "样本文本", DemoText: "试听文本",
		FileName: "sample.wav", MIMEType: "audio/wav", Data: []byte("audio"),
	}
	created, err := createDoubaoAudioVoiceClone(context.Background(), config, input)
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != "processing" || created.CustomSpeakerID != "StudioVoice_01" {
		t.Fatalf("created = %#v", created)
	}
	queried, err := queryDoubaoAudioVoiceClone(context.Background(), config, AudioVoiceCloneStatusInput{
		SpeakerID: created.VoiceID, CustomSpeakerID: created.CustomSpeakerID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if queried.Status != "ready" || queried.VoiceValue != "S_actual" || queried.DemoAudioURL != "https://example.com/demo.mp3" {
		t.Fatalf("queried = %#v", queried)
	}
	if !doubaoVoiceCloneUsesPromptTextExtra("https://voice.cn-beijing.volces.com") || doubaoVoiceCloneUsesPromptTextExtra("https://openspeech.bytedance.com") {
		t.Fatal("Doubao prompt field host detection is incorrect")
	}
}

func TestDoubaoCustomSpeakerIDValidation(t *testing.T) {
	for _, value := range []string{"StudioVoice_01", "Voice1234", "A_BCDEFG"} {
		if err := validateDoubaoCustomSpeakerID(value); err != nil {
			t.Errorf("valid ID %q rejected: %v", value, err)
		}
	}
	for _, value := range []string{"", "short", "S_StudioVoice", "zh_StudioVoice", "BVStudioVoice", "StudioVoice_bigtts", "1StudioVoice", "StudioVoice-", "Studio Voice"} {
		if err := validateDoubaoCustomSpeakerID(value); err == nil {
			t.Errorf("invalid ID %q accepted", value)
		}
	}
}

func TestAliyunAudioVoiceCloneCreateAndQuery(t *testing.T) {
	allowLoopbackProviderTest(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/api/v1/services/audio/tts/customization" || request.Header.Get("Authorization") != "Bearer dashscope-key" {
			t.Errorf("unexpected request: %s %s %#v", request.Method, request.URL.Path, request.Header)
		}
		var body struct {
			Model string `json:"model"`
			Input struct {
				Action        string   `json:"action"`
				TargetModel   string   `json:"target_model"`
				Prefix        string   `json:"prefix"`
				Audio         string   `json:"audio"`
				LanguageHints []string `json:"language_hints"`
				VoiceID       string   `json:"voice_id"`
			} `json:"input"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		switch body.Input.Action {
		case "create_voice":
			if body.Model != "voice-enrollment" || body.Input.TargetModel != "cosyvoice-v3-flash" || body.Input.Prefix != "myvoice" || len(body.Input.LanguageHints) != 1 || body.Input.LanguageHints[0] != "zh" || !strings.HasPrefix(body.Input.Audio, "data:audio/wav;base64,") {
				t.Errorf("create body = %#v", body)
			}
			_, _ = writer.Write([]byte(`{"output":{"voice_id":"cosyvoice-v3-flash-myvoice-abc","status":"DEPLOYING"}}`))
		case "query_voice":
			if body.Input.VoiceID != "cosyvoice-v3-flash-myvoice-abc" {
				t.Errorf("query body = %#v", body)
			}
			_, _ = writer.Write([]byte(`{"output":{"status":"OK","resource_link":"https://example.com/aliyun-demo.mp3"}}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	config := providerConfig{BaseURL: server.URL, APIKey: "dashscope-key"}
	created, err := createAliyunAudioVoiceClone(context.Background(), config, "cosyvoice-v3-flash", AudioVoiceCloneInput{
		Name: "myvoice", Language: "zh", FileName: "sample.wav", MIMEType: "audio/wav", Data: []byte("audio"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != "processing" || created.VoiceValue != "aliyun:cosyvoice-v3-flash-myvoice-abc" {
		t.Fatalf("created = %#v", created)
	}
	queried, err := queryAliyunAudioVoiceClone(context.Background(), config, AudioVoiceCloneStatusInput{VoiceID: created.VoiceID})
	if err != nil {
		t.Fatal(err)
	}
	if queried.Status != "ready" || queried.DemoAudioURL != "" {
		t.Fatalf("queried = %#v", queried)
	}
	if aliyunVoiceCloneSupportsLanguageHints("cosyvoice-v2") || !aliyunVoiceCloneSupportsLanguageHints("cosyvoice-v3-plus") {
		t.Fatal("Aliyun language hint support is incorrect")
	}
}

func TestTencentAudioVoiceCloneCreateAndQuery(t *testing.T) {
	allowLoopbackProviderTest(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/" || !strings.HasPrefix(request.Header.Get("Authorization"), "TC3-HMAC-SHA256 ") {
			t.Errorf("unexpected request: %s %s %#v", request.Method, request.URL.Path, request.Header)
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		switch request.Header.Get("X-TC-Action") {
		case "DetectEnvAndSoundQuality":
			if body["TypeId"] != float64(2) || body["TaskType"] != float64(5) || body["SampleRate"] != float64(24000) || body["Codec"] != "wav" {
				t.Errorf("detect body = %#v", body)
			}
			_, _ = writer.Write([]byte(`{"Response":{"Data":{"AudioId":"audio-1","DetectionCode":0}}}`))
		case "CreateVRSTask":
			if body["SampleRate"] != float64(16000) || body["EngineType"] != "YTLX_V2" || body["VoiceLanguage"] != float64(1) || body["AudioIdList"] == nil {
				t.Errorf("create body = %#v", body)
			}
			_, _ = writer.Write([]byte(`{"Response":{"Data":{"TaskId":"task-1"}}}`))
		case "DescribeVRSTaskStatus":
			if body["TaskId"] != "task-1" {
				t.Errorf("query body = %#v", body)
			}
			_, _ = writer.Write([]byte(`{"Response":{"Data":{"TaskId":"task-1","Status":2,"StatusStr":"success","VoiceType":200000400,"FastVoiceType":"WCHN-demo"}}}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	previousBaseURL := tencentVoiceCloneBaseURL
	tencentVoiceCloneBaseURL = server.URL
	t.Cleanup(func() { tencentVoiceCloneBaseURL = previousBaseURL })

	config := providerConfig{APIKey: "secret-id", SecretKey: "secret-key", Headers: []OutboundHeader{{Name: "X-TC-Region", Value: "ap-guangzhou"}}}
	created, err := createTencentAudioVoiceClone(context.Background(), config, AudioVoiceCloneInput{
		Name: "我的声音", Language: "1", Gender: "2", Engine: "YTLX_V2", SampleRate: "24000",
		FileName: "sample.wav", MIMEType: "audio/wav", Data: []byte("audio"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != "processing" || created.TaskID != "task-1" {
		t.Fatalf("created = %#v", created)
	}
	queried, err := queryTencentAudioVoiceClone(context.Background(), config, AudioVoiceCloneStatusInput{TaskID: created.TaskID})
	if err != nil {
		t.Fatal(err)
	}
	if queried.Status != "ready" || queried.VoiceValue != "tencent:200000400:WCHN-demo" {
		t.Fatalf("queried = %#v", queried)
	}
	if _, err := createTencentAudioVoiceClone(context.Background(), config, AudioVoiceCloneInput{
		Name: "我的声音", Language: "1", Gender: "2", Engine: "YTLX_V2", SampleRate: "16000",
		FileName: "sample.ogg", MIMEType: "audio/ogg", Data: []byte("audio"),
	}); err == nil || !strings.Contains(err.Error(), "WAV、MP3、AAC 或 M4A") {
		t.Fatalf("unsupported Tencent codec error = %v", err)
	}
}

func TestTencentTTSUsesClonedFastVoiceType(t *testing.T) {
	allowLoopbackProviderTest(t)
	audio := []byte{0xff, 0xfb, 0x90, 0x64, 0x00, 0x00}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if body["VoiceType"] != float64(200000400) || body["FastVoiceType"] != "WCHN-demo" {
			t.Errorf("request body = %#v", body)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"Response":{"Audio":"` + base64.StdEncoding.EncodeToString(audio) + `","RequestId":"req-1"}}`))
	}))
	defer server.Close()

	result, err := runTencentTTSTask(context.Background(), canvasGenerationInput{
		Mode: "audio", Prompt: "你好",
		Config: providerConfig{
			BaseURL: server.URL, APIKey: "secret-id", SecretKey: "secret-key",
			InterfaceType: string(model.ChannelInterfaceTencentTTS), Model: "tencent-tts",
			AudioVoice: "tencent:200000400:WCHN-demo", AudioFormat: "mp3", AudioSpeed: "1",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result["mode"] != "audio" {
		t.Fatalf("result = %#v", result)
	}
}

func TestAudioVoiceCloneFormat(t *testing.T) {
	for _, test := range []struct {
		name, mimeType, want string
	}{
		{"sample.mp3", "audio/mpeg", "mp3"},
		{"sample.m4a", "audio/x-m4a", "m4a"},
		{"", "audio/vnd.wave", "wav"},
	} {
		got, err := audioVoiceCloneFormat(test.name, test.mimeType)
		if err != nil || got != test.want {
			t.Errorf("format(%q, %q) = %q, %v", test.name, test.mimeType, got, err)
		}
	}
	if _, err := audioVoiceCloneFormat("sample.flac", "audio/flac"); err == nil {
		t.Fatal("unsupported FLAC sample accepted")
	}
}

func TestAudioVoiceCloneDefaultPolicyOpensAliyunFirst(t *testing.T) {
	policy := defaultAudioVoiceClonePolicy()
	if !policy.Providers["aliyun"].Enabled {
		t.Fatal("Aliyun should be the first provider open to ordinary users")
	}
	if policy.Providers["tencent"].Enabled || policy.Providers["doubao"].Enabled {
		t.Fatalf("expensive providers should stay admin-only by default: %#v", policy.Providers)
	}
}

func TestAudioVoiceCloneIdempotencyReturnsBeforeQuotaAndRouting(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.AutoMigrate(&model.AudioVoiceCloneTask{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	existing := model.AudioVoiceCloneTask{
		ID: "existing-task", UserID: "user-1", IdempotencyKey: "same-key", Provider: "tencent",
		Name: "已有音色", Status: model.AudioVoiceCloneStatusReady, CreatedAt: now, UpdatedAt: now,
	}
	if err := db.Create(&existing).Error; err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: repository.New(db)}
	result, err := svc.CreateAudioVoiceClone(context.Background(), &model.User{ID: "user-1", Role: model.UserRoleUser}, AudioVoiceCloneInput{
		Consent: true, Data: []byte("audio"), Provider: "tencent", Name: "新请求", IdempotencyKey: "same-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ID != existing.ID || result.Name != existing.Name {
		t.Fatalf("idempotent result = %#v", result)
	}
}
