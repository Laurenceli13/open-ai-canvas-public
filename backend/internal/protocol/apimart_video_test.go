package protocol

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func apimartVideoAdapter(t *testing.T) Adapter {
	t.Helper()
	return officialPackageAdapter(t, "apimart-video.yingce-plugin", "apimart-video")
}

func apimartVideoBody(t *testing.T, request GenerationRequest) map[string]any {
	t.Helper()
	create, err := apimartVideoAdapter(t).BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	return manifestTestBody(t, create)
}

func apimartStringValues(t *testing.T, value any) []string {
	t.Helper()
	items, ok := value.([]any)
	if !ok {
		t.Fatalf("value = %#v, want array", value)
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("array item = %#v, want string", item)
		}
		result = append(result, text)
	}
	return result
}

func apimartRoleValues(t *testing.T, value any) []string {
	t.Helper()
	items, ok := value.([]any)
	if !ok {
		t.Fatalf("value = %#v, want array", value)
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		role, ok := item.(map[string]any)["role"].(string)
		if !ok {
			t.Fatalf("role item = %#v", item)
		}
		result = append(result, role)
	}
	return result
}

func requireAPIMartFieldAbsent(t *testing.T, body map[string]any, key string) {
	t.Helper()
	if value, ok := body[key]; ok {
		t.Fatalf("%s = %#v, want absent", key, value)
	}
}

func TestOfficialAPIMartGrokOfficialAndExtMappings(t *testing.T) {
	official := apimartVideoBody(t, GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "grok-imagine-video-1.5",
		Prompt:      "Use the references",
		Operation:   "reference_to_video",
		Duration:    8,
		AspectRatio: "9:16",
		Resolution:  "1080p",
		Watermark:   true,
		Images: []MediaReference{
			{URL: "https://cdn.example/subject.png", Role: "reference_image"},
			{URL: "https://cdn.example/style.png", Role: "reference_image"},
		},
	})
	if official["aspect_ratio"] != "9:16" || official["resolution"] != "1080p" || official["duration"] != float64(8) {
		t.Fatalf("official body = %#v", official)
	}
	requireAPIMartFieldAbsent(t, official, "size")
	requireAPIMartFieldAbsent(t, official, "image_with_roles")
	requireAPIMartFieldAbsent(t, official, "watermark")
	if got := apimartStringValues(t, official["image_urls"]); !slices.Equal(got, []string{"https://cdn.example/subject.png", "https://cdn.example/style.png"}) {
		t.Fatalf("official image_urls = %#v", got)
	}

	ext := apimartVideoBody(t, GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "grok-imagine-1.5-video-ext",
		Prompt:      "Animate between the frames",
		Operation:   "image_to_video",
		Duration:    6,
		AspectRatio: "9:16",
		Resolution:  "720p",
		Images: []MediaReference{
			{URL: "https://cdn.example/first.png", Role: "first_frame"},
			{URL: "https://cdn.example/last.png", Role: "last_frame"},
		},
	})
	if ext["size"] != "9:16" || ext["resolution"] != "720p" {
		t.Fatalf("ext body = %#v", ext)
	}
	requireAPIMartFieldAbsent(t, ext, "aspect_ratio")
	requireAPIMartFieldAbsent(t, ext, "image_urls")
	if got := apimartRoleValues(t, ext["image_with_roles"]); !slices.Equal(got, []string{"first_frame", "last_frame"}) {
		t.Fatalf("ext roles = %#v", got)
	}
}

func TestOfficialAPIMartSeedanceFlashMappings(t *testing.T) {
	for _, model := range []string{"seedance-2-5-flash", "seedance-2-6-flash"} {
		t.Run(model, func(t *testing.T) {
			body := apimartVideoBody(t, GenerationRequest{
				Capability:    CapabilityVideo,
				Model:         model,
				Prompt:        "Animate the frames",
				Operation:     "image_to_video",
				Duration:      8,
				AspectRatio:   "adaptive",
				Resolution:    "720p",
				GenerateAudio: true,
				Images: []MediaReference{
					{URL: "https://cdn.example/first.png", Role: "first_frame"},
					{URL: "https://cdn.example/last.png", Role: "last_frame"},
				},
				ProviderOptions: map[string]map[string]any{
					"apimart-video": {
						"draft":             true,
						"output_format":     "mov",
						"return_last_frame": true,
						"nsfw_check":        true,
					},
				},
			})
			if body["size"] != "adaptive" || body["generate_audio"] != true || body["output_format"] != "mov" || body["return_last_frame"] != true || body["nsfw_check"] != true {
				t.Fatalf("flash body = %#v", body)
			}
			requireAPIMartFieldAbsent(t, body, "aspect_ratio")
			requireAPIMartFieldAbsent(t, body, "draft")
			requireAPIMartFieldAbsent(t, body, "draft_task_id")
			if got := apimartRoleValues(t, body["image_with_roles"]); !slices.Equal(got, []string{"first_frame", "last_frame"}) {
				t.Fatalf("roles = %#v", got)
			}
		})
	}

	reference := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "seedance-2-6-flash",
		Prompt:        "Use the references",
		Operation:     "reference_to_video",
		Duration:      10,
		AspectRatio:   "16:9",
		Resolution:    "1080p",
		GenerateAudio: false,
		Images:        []MediaReference{{URL: "https://cdn.example/ref.png", Role: "reference_image"}},
		Videos:        []MediaReference{{URL: "https://cdn.example/ref.mp4"}},
		Audios:        []MediaReference{{URL: "https://cdn.example/ref.mp3"}},
	})
	if reference["size"] != "16:9" || reference["omni_reference_task_type"] != "reference" {
		t.Fatalf("reference body = %#v", reference)
	}
	if value, ok := reference["generate_audio"]; !ok || value != false {
		t.Fatalf("generate_audio = %#v, want false", value)
	}
	if got := apimartRoleValues(t, reference["image_with_roles"]); !slices.Equal(got, []string{"reference_image"}) {
		t.Fatalf("reference roles = %#v", got)
	}
	if len(apimartStringValues(t, reference["video_urls"])) != 1 || len(apimartStringValues(t, reference["audio_urls"])) != 1 {
		t.Fatalf("reference media = %#v", reference)
	}
}

func TestOfficialAPIMartSeedance25DraftFinalization(t *testing.T) {
	draft := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "seedance-2.5",
		Prompt:        "Draft the shot",
		Operation:     "reference_to_video",
		Duration:      8,
		AspectRatio:   "adaptive",
		Resolution:    "480p",
		GenerateAudio: true,
		Images:        []MediaReference{{URL: "https://cdn.example/ref.png", Role: "reference_image"}},
		VideoDraft:    &VideoDraftRequest{Create: true},
		ProviderOptions: map[string]map[string]any{
			"apimart-video": {"seed": 42, "tools": []any{map[string]any{"type": "demo"}}},
		},
	})
	if draft["draft"] != true || draft["prompt"] != "Draft the shot" || draft["duration"] != float64(8) || draft["size"] != "adaptive" || draft["generate_audio"] != true {
		t.Fatalf("draft body = %#v", draft)
	}
	requireAPIMartFieldAbsent(t, draft, "draft_task_id")

	finalize := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "seedance-2.5",
		Prompt:        "must not be resent",
		Duration:      8,
		AspectRatio:   "16:9",
		Resolution:    "4k",
		GenerateAudio: true,
		Watermark:     true,
		Images:        []MediaReference{{URL: "https://cdn.example/ref.png", Role: "reference_image"}},
		Videos:        []MediaReference{{URL: "https://cdn.example/ref.mp4"}},
		Audios:        []MediaReference{{URL: "https://cdn.example/ref.mp3"}},
		VideoDraft:    &VideoDraftRequest{TaskID: "draft-1"},
		ProviderOptions: map[string]map[string]any{
			"apimart-video": {
				"seed":              42,
				"web_search":        true,
				"tools":             []any{map[string]any{"type": "demo"}},
				"output_format":     "mov",
				"return_last_frame": true,
				"draft":             false,
				"draft_task_id":     "client-supplied",
			},
		},
	})
	for key, want := range map[string]any{
		"model":             "seedance-2.5",
		"draft_task_id":     "draft-1",
		"resolution":        "4k",
		"output_format":     "mov",
		"return_last_frame": true,
		"watermark":         true,
	} {
		if finalize[key] != want {
			t.Fatalf("%s = %#v, want %#v; body=%#v", key, finalize[key], want, finalize)
		}
	}
	for _, key := range []string{
		"prompt", "duration", "size", "aspect_ratio", "image_urls", "image_with_roles",
		"video_urls", "audio_urls", "seed", "generate_audio", "audio",
		"omni_reference_task_type", "generation_type", "web_search", "tools", "draft",
	} {
		requireAPIMartFieldAbsent(t, finalize, key)
	}
}

func TestOfficialAPIMartSeedance25IgnoresProviderDraftOverride(t *testing.T) {
	body := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "seedance-2.5",
		Prompt:        "Normal generation",
		Operation:     "reference_to_video",
		Duration:      8,
		AspectRatio:   "16:9",
		Resolution:    "720p",
		GenerateAudio: true,
		Images:        []MediaReference{{URL: "https://cdn.example/ref.png", Role: "reference_image"}},
		ProviderOptions: map[string]map[string]any{
			"apimart-video": {
				"draft":         true,
				"draft_task_id": "client-supplied",
				"body": map[string]any{
					"model":         "client-override",
					"draft_task_id": "client-body-override",
					"resolution":    "4k",
				},
			},
		},
	})
	if body["model"] != "seedance-2.5" || body["prompt"] != "Normal generation" || body["duration"] != float64(8) || body["size"] != "16:9" || body["resolution"] != "720p" {
		t.Fatalf("body = %#v", body)
	}
	if got := apimartRoleValues(t, body["image_with_roles"]); !slices.Equal(got, []string{"reference_image"}) {
		t.Fatalf("roles = %#v", got)
	}
	requireAPIMartFieldAbsent(t, body, "draft")
	requireAPIMartFieldAbsent(t, body, "draft_task_id")
}

func TestOfficialAPIMartKlingMappings(t *testing.T) {
	kling30 := apimartVideoBody(t, GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "kling-3.0-turbo",
		Operation:   "image_to_video",
		Duration:    6,
		AspectRatio: "9:16",
		Resolution:  "1080p",
		Watermark:   true,
		Images:      []MediaReference{{URL: "https://cdn.example/first.png", Role: "first_frame"}},
		ProviderOptions: map[string]map[string]any{
			"apimart-video": {"negative_prompt": "ignored"},
		},
	})
	if kling30["first_frame_image"] != "https://cdn.example/first.png" || kling30["resolution"] != "1080p" || kling30["watermark"] != true {
		t.Fatalf("kling 3.0 body = %#v", kling30)
	}
	for _, key := range []string{"image_urls", "aspect_ratio", "negative_prompt", "mode", "audio"} {
		requireAPIMartFieldAbsent(t, kling30, key)
	}

	for _, test := range []struct {
		name       string
		resolution string
		audio      bool
		images     []MediaReference
		wantMode   string
	}{
		{name: "std silent", resolution: "720p", wantMode: "std"},
		{name: "pro silent", resolution: "1080p", wantMode: "pro"},
		{name: "audio forces pro", resolution: "720p", audio: true, wantMode: "pro"},
		{
			name:       "last frame forces pro",
			resolution: "720p",
			images: []MediaReference{
				{URL: "https://cdn.example/first.png", Role: "first_frame"},
				{URL: "https://cdn.example/last.png", Role: "last_frame"},
			},
			wantMode: "pro",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := apimartVideoBody(t, GenerationRequest{
				Capability:    CapabilityVideo,
				Model:         "kling-v2-6",
				Prompt:        "Kling shot",
				Duration:      5,
				AspectRatio:   "16:9",
				Resolution:    test.resolution,
				GenerateAudio: test.audio,
				Images:        test.images,
				ProviderOptions: map[string]map[string]any{
					"apimart-video": {"negative_prompt": "blurry"},
				},
			})
			if body["mode"] != test.wantMode || body["negative_prompt"] != "blurry" {
				t.Fatalf("body = %#v", body)
			}
			requireAPIMartFieldAbsent(t, body, "resolution")
			if test.audio {
				if body["audio"] != true {
					t.Fatalf("audio = %#v", body["audio"])
				}
			} else {
				requireAPIMartFieldAbsent(t, body, "audio")
			}
			if len(test.images) > 0 && len(apimartStringValues(t, body["image_urls"])) != len(test.images) {
				t.Fatalf("image_urls = %#v", body["image_urls"])
			}
		})
	}
}

func TestOfficialAPIMartHappyWanAndWan3Mappings(t *testing.T) {
	happy := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "happywan",
		Prompt:        "Use references",
		Operation:     "reference_to_video",
		Duration:      12,
		AspectRatio:   "adaptive",
		Resolution:    "720P",
		GenerateAudio: true,
		Watermark:     true,
		Images:        []MediaReference{{URL: "https://cdn.example/a.png", Role: "reference_image"}, {URL: "https://cdn.example/b.png", Role: "reference_image"}},
		Videos:        []MediaReference{{URL: "https://cdn.example/a.mp4"}},
		Audios:        []MediaReference{{URL: "https://cdn.example/a.mp3"}},
		ProviderOptions: map[string]map[string]any{
			"apimart-video": {
				"negative_prompt": "ignored",
				"output_format":   "mov",
				"dynamic_range":   "hdr",
			},
		},
	})
	if happy["size"] != "adaptive" || happy["audio"] != true || happy["generation_type"] != "reference" || happy["omni_reference_task_type"] != "reference" || happy["watermark"] != true {
		t.Fatalf("happywan body = %#v", happy)
	}
	requireAPIMartFieldAbsent(t, happy, "generate_audio")
	requireAPIMartFieldAbsent(t, happy, "negative_prompt")
	requireAPIMartFieldAbsent(t, happy, "output_format")
	requireAPIMartFieldAbsent(t, happy, "dynamic_range")
	if got := apimartRoleValues(t, happy["image_with_roles"]); !slices.Equal(got, []string{"reference_image", "reference_image"}) {
		t.Fatalf("happywan roles = %#v", got)
	}

	standard := apimartVideoBody(t, GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "happywan",
		Prompt:      "Standard",
		AspectRatio: "16:9",
		Resolution:  "720P",
		ProviderOptions: map[string]map[string]any{
			"apimart-video": {"dynamic_range": "hdr"},
		},
	})
	requireAPIMartFieldAbsent(t, standard, "dynamic_range")

	wan := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "wan3.0-video",
		Prompt:        "Animate the frames",
		Operation:     "image_to_video",
		Duration:      8,
		AspectRatio:   "adaptive",
		Resolution:    "1080P",
		GenerateAudio: true,
		Watermark:     true,
		Images: []MediaReference{
			{URL: "https://cdn.example/first.png", Role: "first_frame"},
			{URL: "https://cdn.example/last.png", Role: "last_frame"},
		},
		ProviderOptions: map[string]map[string]any{
			"apimart-video": {"prompt_extend": false, "seed": 42},
		},
	})
	if wan["size"] != "adaptive" || wan["audio"] != true || wan["generation_type"] != "frame" || wan["prompt_extend"] != false || wan["seed"] != float64(42) || wan["watermark"] != true {
		t.Fatalf("wan body = %#v", wan)
	}
	requireAPIMartFieldAbsent(t, wan, "generate_audio")
	requireAPIMartFieldAbsent(t, wan, "omni_reference_task_type")
	if got := apimartRoleValues(t, wan["image_with_roles"]); !slices.Equal(got, []string{"first_frame", "last_frame"}) {
		t.Fatalf("wan roles = %#v", got)
	}
}

func TestOfficialAPIMartLegacySeedanceKeepsCompatibility(t *testing.T) {
	body := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "seedance-2.0-fast",
		Prompt:        "Legacy",
		Duration:      5,
		AspectRatio:   "16:9",
		Resolution:    "720p",
		GenerateAudio: true,
		Images:        []MediaReference{{URL: "https://cdn.example/a.png"}},
		Videos:        []MediaReference{{URL: "https://cdn.example/a.mp4"}},
		Audios:        []MediaReference{{URL: "https://cdn.example/a.mp3"}},
	})
	if body["aspect_ratio"] != "16:9" || len(apimartStringValues(t, body["image_urls"])) != 1 || len(apimartStringValues(t, body["video_urls"])) != 1 || len(apimartStringValues(t, body["audio_urls"])) != 1 {
		t.Fatalf("legacy body = %#v", body)
	}
	requireAPIMartFieldAbsent(t, body, "generate_audio")
	requireAPIMartFieldAbsent(t, body, "image_with_roles")
}

func TestOfficialAPIMartSeedanceFrameModesRequireAdaptive(t *testing.T) {
	adapter := apimartVideoAdapter(t)
	_, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "seedance-2-5-flash",
		Prompt:      "Animate the frames",
		Operation:   "image_to_video",
		Duration:    5,
		AspectRatio: "16:9",
		Resolution:  "720p",
		Images: []MediaReference{
			{URL: "https://cdn.example/first.png", Role: "first_frame"},
			{URL: "https://cdn.example/last.png", Role: "last_frame"},
		},
	}})
	if err == nil {
		t.Fatal("fixed aspect ratio was accepted for Seedance first/last-frame mode")
	}
	body := apimartVideoBody(t, GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "seedance-2-5-flash",
		Prompt:      "Animate the frames",
		Operation:   "image_to_video",
		Duration:    5,
		AspectRatio: "adaptive",
		Resolution:  "720p",
		Images: []MediaReference{
			{URL: "https://cdn.example/first.png", Role: "first_frame"},
			{URL: "https://cdn.example/last.png", Role: "last_frame"},
		},
	})
	if body["size"] != "adaptive" {
		t.Fatalf("adaptive body = %#v", body)
	}
}

func TestOfficialAPIMartKlingRejectsAudioWithLastFrame(t *testing.T) {
	adapter := apimartVideoAdapter(t)
	_, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "kling-v2-6",
		Prompt:        "Kling shot",
		Operation:     "image_to_video",
		Duration:      5,
		AspectRatio:   "16:9",
		Resolution:    "1080p",
		GenerateAudio: true,
		Images: []MediaReference{
			{URL: "https://cdn.example/first.png", Role: "first_frame"},
			{URL: "https://cdn.example/last.png", Role: "last_frame"},
		},
	}})
	if err == nil || !strings.Contains(err.Error(), "音频生成与尾帧") {
		t.Fatalf("audio+last-frame error = %v", err)
	}
}

func TestOfficialAPIMartSeedance25RejectsUnsupportedExtend(t *testing.T) {
	adapter := apimartVideoAdapter(t)
	_, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "seedance-2.5",
		Prompt:     "Extend",
		Operation:  "extend",
		Videos:     []MediaReference{{URL: "https://cdn.example/source.mp4"}},
	}})
	if err == nil {
		t.Fatal("unsupported extend operation was accepted")
	}
}

func TestOfficialAPIMartHappyWanPrimeAcceptsReferenceVideo(t *testing.T) {
	body := apimartVideoBody(t, GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "happywan-prime",
		Prompt:        "Use reference video",
		Operation:     "reference_to_video",
		Duration:      5,
		AspectRatio:   "adaptive",
		Resolution:    "1080P",
		GenerateAudio: true,
		Videos:        []MediaReference{{URL: "https://cdn.example/source.mp4"}},
	})
	if body["generation_type"] != "reference" || body["omni_reference_task_type"] != "reference" {
		t.Fatalf("HappyWan Prime reference video body = %#v", body)
	}
	if got := apimartStringValues(t, body["video_urls"]); !slices.Equal(got, []string{"https://cdn.example/source.mp4"}) {
		t.Fatalf("HappyWan Prime video_urls = %#v", got)
	}
}

func TestOfficialAPIMartGrokExtRestricts1080WithReferenceMedia(t *testing.T) {
	adapter := apimartVideoAdapter(t)
	_, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "grok-imagine-1.5-video-apimart",
		Prompt:      "Use a reference",
		Operation:   "reference_to_video",
		Duration:    5,
		AspectRatio: "16:9",
		Resolution:  "1080p",
		Images:      []MediaReference{{URL: "https://cdn.example/ref.png", Role: "reference_image"}},
	}})
	if err == nil || !strings.Contains(err.Error(), "1080p 仅支持文生视频或单张首帧") {
		t.Fatalf("Grok Ext 1080p reference error = %v", err)
	}

	body := apimartVideoBody(t, GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "grok-imagine-1.5-video-apimart",
		Prompt:      "Text to video",
		Operation:   "text_to_video",
		Duration:    5,
		AspectRatio: "16:9",
		Resolution:  "1080p",
	})
	if body["resolution"] != "1080p" {
		t.Fatalf("Grok Ext 1080p text body = %#v", body)
	}
}

func TestOfficialAPIMartReferenceContractReadsRoleAndPlainImages(t *testing.T) {
	adapter := apimartVideoAdapter(t)
	tests := []struct {
		model  string
		images []MediaReference
	}{
		{
			model: "seedance-2-5-flash",
			images: []MediaReference{
				{ID: "one", URL: "https://cdn.example/one.png", Role: "reference_image"},
				{ID: "two", URL: "https://cdn.example/two.png", Role: "reference_image"},
			},
		},
		{
			model: "grok-imagine-video-1.5",
			images: []MediaReference{
				{ID: "one", URL: "https://cdn.example/one.png"},
				{ID: "two", URL: "https://cdn.example/two.png"},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.model, func(t *testing.T) {
			request := GenerationRequest{
				Capability: CapabilityVideo,
				Model:      test.model,
				Prompt:     "Use 参考图1 and 参考图2",
				Operation:  "reference_to_video",
				Images:     test.images,
			}
			spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
			if err != nil {
				t.Fatal(err)
			}
			bound, err := adapter.Metadata().VideoReferences.Bind(request, &spec)
			if err != nil {
				t.Fatal(err)
			}
			if bound.Tokens["one"] != "参考图1" || bound.Tokens["two"] != "参考图2" {
				t.Fatalf("tokens = %#v", bound.Tokens)
			}
		})
	}
}

func TestOfficialAPIMartNestedVideoResultParsing(t *testing.T) {
	adapter := apimartVideoAdapter(t)
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"code":200,"data":[{"task_id":"task-1","status":"submitted"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "task-1" || created.Status != StatusPending {
		t.Fatalf("create result = %#v", created)
	}
	completed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"code":200,"data":{"status":"completed","progress":100,"result":{"videos":[{"url":["https://cdn.example/out.mp4"]}]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != StatusSucceeded || completed.Result == nil || len(completed.Result.Videos) != 1 || completed.Result.Videos[0].URL != "https://cdn.example/out.mp4" {
		t.Fatalf("poll result = %#v", completed)
	}
}

func TestOfficialAPIMartPollMapsUsageAndCost(t *testing.T) {
	adapter := apimartVideoAdapter(t)
	completed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task-usage"}, []byte(`{
		"code": 200,
		"data": {
			"status": "completed",
			"progress": 100,
			"result": {"videos": [{"url": ["https://cdn.example/out.mp4"]}]},
			"usage": {"completion_tokens": 12345, "total_tokens": 13000},
			"cost": 0.42,
			"credits_cost": 7
		}
	}`))
	if err != nil || completed.Result == nil {
		t.Fatalf("poll result = %#v, err = %v", completed, err)
	}
	usage := completed.Result.Usage
	if usage["completion_tokens"] != float64(12345) || usage["total_tokens"] != float64(13000) || usage["cost"] != 0.42 || usage["credits_cost"] != float64(7) {
		t.Fatalf("usage = %#v", usage)
	}
}
