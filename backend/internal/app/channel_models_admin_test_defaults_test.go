package app

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/platform"
	"yingce/backend/internal/protocol"
)

func TestAdminChannelModelSendsDeclaredVideoDefaults(t *testing.T) {
	allowLoopbackProviderTest(t)
	t.Setenv("REDIS_URL", "")
	service, db := newMediaRecoveryTestService(t)
	var err error
	service.coordinator, err = platform.NewCoordinator("sqlite")
	if err != nil {
		t.Fatal(err)
	}
	var requests []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		requests = append(requests, body)
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"status":"succeeded","video_url":"data:video/mp4;base64,dmlkZW8="}`))
	}))
	defer upstream.Close()
	channel := model.ModelChannel{ID: "admin-test", Scope: model.ChannelScopeSystem, Enabled: true, BaseURL: upstream.URL, APIKey: "fixture"}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	req := ChannelModelRequest{ModelKey: "doubao-seedance-2-0-mini-260615", Capability: "video", Protocol: "volcengine-ark-video"}
	if _, err := service.TestAdminChannelModel(t.Context(), admin, channel.ID, req); err == nil {
		t.Fatal("missing video profile accepted")
	}
	req.CapabilityConfig = DefaultModelCapabilityConfigForModel(req.Protocol, req.ModelKey)
	video := req.CapabilityConfig.Video
	video.DefaultRatio, video.DefaultResolution, video.Duration.Default = "9:16", "480p", 8
	if _, err := service.TestAdminChannelModel(t.Context(), admin, channel.ID, req); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || requests[0]["ratio"] != "9:16" || requests[0]["resolution"] != "480p" || requests[0]["duration"] != float64(8) {
		t.Fatalf("upstream requests: %v", requests)
	}
	var logged model.ApiCallLog
	if err := db.Where("user_id = ? AND request_id LIKE ?", admin.ID, "admin-model-test:%").First(&logged).Error; err != nil {
		t.Fatal(err)
	}
	if logged.TaskID != "" || logged.Status != model.ApiCallStatusSucceeded || logged.ProviderStatus != "succeeded" {
		t.Fatalf("admin model test log = %#v", logged)
	}
}

func TestAdminChannelModelUsesDoubaoPromptOnlyTestRequest(t *testing.T) {
	allowLoopbackProviderTest(t)
	t.Setenv("REDIS_URL", "")
	service, db := newMediaRecoveryTestService(t)
	var err error
	service.coordinator, err = platform.NewCoordinator("sqlite")
	if err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/api/v3/tts/create" {
			t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
			http.NotFound(response, request)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
			response.WriteHeader(http.StatusBadRequest)
			return
		}
		response.Header().Set("Content-Type", "application/json")
		if references, ok := body["references"]; ok && references != nil {
			_, _ = response.Write([]byte(`{"code":30000001,"message":"speaker alloy not found"}`))
			return
		}
		if body["model"] != "seed-audio-1.0" || body["text_prompt"] != "Model test." || body["audio_mode"] != "tts" {
			t.Errorf("unexpected request body: %#v", body)
			response.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = response.Write([]byte(`{"code":0,"audio":"//uQZAAA"}`))
	}))
	defer upstream.Close()
	channel := model.ModelChannel{ID: "doubao-audio-test", Scope: model.ChannelScopeSystem, Enabled: true, BaseURL: upstream.URL, APIKey: "fixture"}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	req := ChannelModelRequest{
		ModelKey: "seed-audio-1.0", Capability: "audio", Protocol: "doubao-streaming-tts",
		CapabilityConfig: DefaultModelCapabilityConfigForModel("doubao-streaming-tts", "seed-audio-1.0"),
	}
	if _, err := service.TestAdminChannelModel(t.Context(), admin, channel.ID, req); err != nil {
		t.Fatal(err)
	}
}

func TestAdminChannelModelAudioTestVoices(t *testing.T) {
	for protocol, want := range map[string]string{
		"doubao-streaming-tts":     "",
		"evolink-seed-audio":       "",
		"tencent-tts":              "tencent:101001",
		"aliyun-cosyvoice":         "aliyun:longanyang",
		"minimax-speech":           "male-qn-qingse",
		"evolink-qwen-audio-tts":   "longanhuan_v3.1",
		"mimo-audio":               "mimo_default",
		"openai-audio":             "alloy",
		"some-other-audio-adapter": "alloy",
	} {
		if got := audioTestVoice(protocol); got != want {
			t.Errorf("audioTestVoice(%q) = %q, want %q", protocol, got, want)
		}
	}
}

func TestAdminChannelModelMiMoUsesModelSpecificRequests(t *testing.T) {
	allowLoopbackProviderTest(t)
	t.Setenv("REDIS_URL", "")
	service, db := newMediaRecoveryTestService(t)
	var err error
	service.coordinator, err = platform.NewCoordinator("sqlite")
	if err != nil {
		t.Fatal(err)
	}
	var requests []map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
			http.NotFound(response, request)
			return
		}
		if got := request.Header.Get("api-key"); got != "fixture" {
			t.Errorf("api-key = %q, want fixture", got)
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
			response.WriteHeader(http.StatusBadRequest)
			return
		}
		requests = append(requests, body)
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"choices":[{"message":{"audio":{"data":"` + base64.StdEncoding.EncodeToString(buildSilentWAVProbe()) + `"}}}]}`))
	}))
	defer upstream.Close()
	channel := model.ModelChannel{ID: "mimo-test", Scope: model.ChannelScopeSystem, Enabled: true, BaseURL: upstream.URL, APIKey: "fixture"}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	for _, modelKey := range []string{"mimo-v2.5-tts", "mimo-v2.5-tts-voicedesign", "mimo-v2.5-tts-voiceclone"} {
		req := ChannelModelRequest{
			ModelKey: modelKey, Capability: "audio", Protocol: "mimo-audio",
			CapabilityConfig: DefaultModelCapabilityConfigForModel("mimo-audio", modelKey),
		}
		if _, err := service.TestAdminChannelModel(t.Context(), admin, channel.ID, req); err != nil {
			t.Fatalf("%s: %v", modelKey, err)
		}
	}
	if len(requests) != 3 {
		t.Fatalf("requests = %d, want 3", len(requests))
	}
	preset := requests[0]
	presetAudio := preset["audio"].(map[string]any)
	if preset["model"] != "mimo-v2.5-tts" || presetAudio["format"] != "wav" || presetAudio["voice"] != "mimo_default" || len(preset["messages"].([]any)) != 1 {
		t.Fatalf("preset request = %#v", preset)
	}
	design := requests[1]
	designAudio := design["audio"].(map[string]any)
	designMessages := design["messages"].([]any)
	if design["model"] != "mimo-v2.5-tts-voicedesign" || designAudio["format"] != "wav" || designAudio["voice"] != nil || len(designMessages) != 2 || designMessages[0].(map[string]any)["role"] != "user" {
		t.Fatalf("voice design request = %#v", design)
	}
	clone := requests[2]
	cloneAudio := clone["audio"].(map[string]any)
	if clone["model"] != "mimo-v2.5-tts-voiceclone" || cloneAudio["format"] != "wav" || cloneAudio["voice"] == nil {
		t.Fatalf("voice clone request = %#v", clone)
	}
	if voice, _ := cloneAudio["voice"].(string); len(voice) <= len("data:audio/wav;base64,") || voice[:len("data:audio/wav;base64,")] != "data:audio/wav;base64," {
		t.Fatalf("voice clone reference = %#v", cloneAudio["voice"])
	}
}

func TestAdminChannelModelAcceptsDetachedVideoSubmission(t *testing.T) {
	allowLoopbackProviderTest(t)
	t.Setenv("REDIS_URL", "")
	service, db := newMediaRecoveryTestService(t)
	var err error
	service.coordinator, err = platform.NewCoordinator("sqlite")
	if err != nil {
		t.Fatal(err)
	}
	var requests []map[string]any
	status := http.StatusOK
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		requests = append(requests, body)
		response.Header().Set("Content-Type", "application/json")
		response.WriteHeader(status)
		_, _ = response.Write([]byte(`{"id":"task-1","status":"queued"}`))
	}))
	defer upstream.Close()
	channel := model.ModelChannel{ID: "detached-test", Scope: model.ChannelScopeSystem, Enabled: true, BaseURL: upstream.URL, APIKey: "fixture"}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	req := ChannelModelRequest{ModelKey: "kling-4.5-preview", Capability: "video", Protocol: "haryai-kling-preview"}
	req.CapabilityConfig = DefaultModelCapabilityConfigForModel(req.Protocol, req.ModelKey)
	req.CapabilityConfig.Video.References.PromptMaxChars = DefaultVideoPromptMaxChars
	if req.CapabilityConfig.Video.DefaultResolution != "1080p" {
		t.Fatalf("fixture no longer defaults above its lowest resolution: %v", req.CapabilityConfig.Video)
	}
	if _, err := service.TestAdminChannelModel(t.Context(), admin, channel.ID, req); err != nil {
		t.Fatalf("accepted submission reported as a failure: %v", err)
	}
	if len(requests) != 1 || requests[0]["resolution"] != "480p" {
		t.Fatalf("upstream requests: %v", requests)
	}
	// 上游拒绝时仍须报告失败。
	status = http.StatusUnauthorized
	if _, err := service.TestAdminChannelModel(t.Context(), admin, channel.ID, req); err == nil {
		t.Fatal("rejected submission reported as a pass")
	}
}

func TestVideoTestResolutionPicksLowestTier(t *testing.T) {
	for _, scenario := range []struct {
		resolutions    []string
		fallback, want string
	}{
		{[]string{"1080p", "480p", "720p"}, "1080p", "480p"},
		{[]string{"4k", "2K", "768P"}, "2K", "768P"},
		{[]string{"768p竖", "480p"}, "768p竖", "768p竖"},
		{nil, "", ""},
	} {
		if got := videoTestResolution(&VideoCapabilityConfig{Resolutions: scenario.resolutions, DefaultResolution: scenario.fallback}); got != scenario.want {
			t.Errorf("%v: got %q, want %q", scenario.resolutions, got, scenario.want)
		}
	}
}

func TestAdminManchuangUpgradeAndManualModelRequests(t *testing.T) {
	const provider = "manchuang-seedance"
	const previousDigest = "f80c5a9f27564048b4a1e2b57959e76316d69687dc57bfa5d5024d2216726ffd"
	allowLoopbackProviderTest(t)
	t.Setenv("REDIS_URL", "")
	service, db := newMediaRecoveryTestService(t)
	var err error
	service.coordinator, err = platform.NewCoordinator("sqlite")
	if err != nil {
		t.Fatal(err)
	}
	requests := make(chan map[string]any, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/v1/videos" {
			t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
			http.NotFound(response, request)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		requests <- body
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"status":"succeeded","metadata":{"url":"data:video/mp4;base64,dmlkZW8="}}`))
	}))
	defer upstream.Close()
	channel := model.ModelChannel{ID: "manchuang-test", Scope: model.ChannelScopeSystem, Enabled: true, BaseURL: upstream.URL, APIKey: "fixture"}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	t.Setenv("CANVAS_OFFICIAL_PLUGIN_DIR", filepath.Join("testdata", "manchuang-1.0.0"))
	service.pluginRuntime, err = newPluginRuntime(service.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	oldModel := "seedance2.0-mini（极速特价）"
	req := ChannelModelRequest{
		ModelKey: oldModel, Protocol: provider, Capability: "video", CapabilityConfig: DefaultModelCapabilityConfigForModel(provider, oldModel),
		PriceTiers: []ChannelModelPriceTierRequest{{BillingMode: "fixed_request", PriceConfigured: true, Enabled: ptr(true)}},
	}
	previousModel, err := service.SaveAdminChannelModel(admin, channel.ID, "", req)
	if err != nil || previousModel.ProtocolRelease != previousDigest {
		t.Fatalf("could not save original release: %v, %v", previousModel, err)
	}
	t.Setenv("CANVAS_OFFICIAL_PLUGIN_DIR", filepath.Join("..", "..", "..", "plugin-packages"))
	service.pluginRuntime, err = newPluginRuntime(service.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	registry := service.protocolRegistry()
	current, err := selectModelRelease(registry, provider, "")
	if err != nil || current.Version != "1.1.0" || current.SHA256 == previousDigest {
		t.Fatalf("expected current 1.1.0: %v, %v", current, err)
	}
	previous, err := registry.BoundRelease(provider, previousDigest)
	if err != nil || previous.Version != "1.0.0" {
		t.Fatalf("original binding unavailable: %v, %v", previous, err)
	}
	archived, ok := previous.Registry.Resolve(provider)
	if !ok {
		t.Fatal("original provider unavailable")
	}
	if _, err := archived.BuildCreate(t.Context(), protocol.RequestContext{Request: protocol.GenerationRequest{Model: "seedance2.5-flash", Operation: "text_to_video", Prompt: "test"}}); err == nil {
		t.Fatal("old task digest no longer uses the original model contract")
	}
	for _, scenario := range []struct {
		model, ratio, resolution string
		duration                 int
	}{
		{oldModel, "4:5", "1440p", 8},
		{"seedance2.5-flash", "7:5", "2K", 23},
		{"partner/视频-vNext", "3:1", "1088p", 19},
		{"partner/defaults", "", "", 0},
	} {
		t.Run(scenario.model, func(t *testing.T) {
			request := req
			request.ModelKey = scenario.model
			request.CapabilityConfig = DefaultModelCapabilityConfigForModel(provider, scenario.model)
			video := request.CapabilityConfig.Video
			video.Duration = VideoDurationConfig{Selection: "enum", Values: []int{scenario.duration}, Default: scenario.duration}
			video.Ratios, video.DefaultRatio = []string{scenario.ratio}, scenario.ratio
			video.Resolutions, video.DefaultResolution = []string{scenario.resolution}, scenario.resolution
			if scenario.duration == 0 {
				video.DurationSupported, video.Duration = ptr(false), VideoDurationConfig{}
				video.Ratios, video.Resolutions = nil, nil
			}
			video.References.MaxTotalVideoDuration, video.References.MaxTotalAudioDuration = nil, nil
			modelID := ""
			if scenario.model == oldModel {
				modelID, request.ProtocolRelease = previousModel.ID, current.SHA256
				request.ExpectedPriceVersion, request.ExpectedUpdatedAt = previousModel.PriceVersion, previousModel.UpdatedAt
			}
			saved, err := service.SaveAdminChannelModel(admin, channel.ID, modelID, request)
			if err != nil || saved.ProtocolRelease != current.SHA256 {
				t.Fatalf("save: %v, %v", saved, err)
			}
			persisted, err := service.SystemChannelModel(channel.ID, scenario.model)
			if err != nil {
				t.Fatal(err)
			}
			profile, err := normalizedChannelModelCapability(persisted, registry)
			if err != nil || profile.Video.References.MaxTotalVideoDuration != nil || profile.Video.References.MaxTotalAudioDuration != nil {
				t.Fatalf("manual reference limits changed: %v, %v", profile, err)
			}
			if scenario.duration == 0 {
				spec, err := CapabilitySpecFromModelCapabilityConfig(profile, "video")
				if err != nil {
					t.Fatal(err)
				}
				if _, exists := spec.Options["videoSeconds"]; exists {
					t.Fatal("routing still advertises a disabled duration")
				}
				input := canvasGenerationInput{Mode: "video", Prompt: "海边", Config: providerConfig{CapabilityConfig: profile}}
				if err := validateResolvedVideoCapability(&input); err != nil {
					t.Fatal(err)
				}
				input.Config.VideoSeconds = "6"
				if generated := protocolRequestFromInput(input); generated.Output.Duration != 0 || generated.Extra["videoSeconds"] != "" {
					t.Fatal("worker forwarded a stale duration")
				}
			}
			request.CapabilityConfig, request.ProtocolRelease = profile, persisted.ProtocolRelease
			if _, err := service.TestAdminChannelModel(t.Context(), admin, channel.ID, request); err != nil {
				t.Fatal(err)
			}
			select {
			case body := <-requests:
				metadata, _ := body["metadata"].(map[string]any)
				if body["model"] != scenario.model || scenario.duration == 0 && len(metadata) != 0 || scenario.duration > 0 && (metadata["duration"] != float64(scenario.duration) || metadata["ratio"] != scenario.ratio || metadata["resolution"] != scenario.resolution) {
					t.Fatalf("wire body: %v", body)
				}
			default:
				t.Fatal("test did not issue the video request")
			}
		})
	}
}
