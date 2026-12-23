package protocol

import (
	"context"
	"strings"
	"testing"
)

func TestAPIMartImageCreateMappings(t *testing.T) {
	adapter := officialPackageAdapter(t, "apimart-image.yingce-plugin", "apimart-image")
	t.Run("gemini ext", func(t *testing.T) {
		spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
			Capability:  CapabilityImage,
			Model:       "gemini-nano-banana-2.1-ext",
			Prompt:      "poster",
			AspectRatio: "16:9",
			Resolution:  "2K",
			ImageCount:  1,
			ProviderOptions: map[string]map[string]any{
				"apimart-image": {"official_fallback": true},
			},
		}})
		if err != nil {
			t.Fatal(err)
		}
		body := manifestTestBody(t, spec)
		if body["model"] != "gemini-nano-banana-2.1-ext" || body["size"] != "16:9" || body["resolution"] != "2K" || body["n"] != float64(1) || body["official_fallback"] != true {
			t.Fatalf("body = %#v", body)
		}
	})
	t.Run("grok text omits quality when editing", func(t *testing.T) {
		spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
			Capability:  CapabilityImage,
			Model:       "grok-imagine-image-2.0",
			Prompt:      "street",
			AspectRatio: "9:16",
			Resolution:  "2K",
			Quality:     "medium",
			Images:      []MediaReference{{URL: "https://cdn.example/a.png"}},
		}})
		if err != nil {
			t.Fatal(err)
		}
		body := manifestTestBody(t, spec)
		if body["aspect_ratio"] != "9:16" || body["resolution"] != "2k" || body["size"] != nil || body["quality"] != nil {
			t.Fatalf("body = %#v", body)
		}
	})
	t.Run("kling series", func(t *testing.T) {
		spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
			Capability:  CapabilityImage,
			Model:       "kling-v4-image",
			Prompt:      "four seasons",
			AspectRatio: "3:4",
			Resolution:  "4K",
			ImageCount:  1,
			ProviderOptions: map[string]map[string]any{
				"apimart-image": {"series": true, "series_max_images": 4},
			},
		}})
		if err != nil {
			t.Fatal(err)
		}
		body := manifestTestBody(t, spec)
		if body["sequential_image_generation"] != "auto" || body["n"] != nil {
			t.Fatalf("body = %#v", body)
		}
		options, _ := body["sequential_image_generation_options"].(map[string]any)
		if options["max_images"] != float64(4) {
			t.Fatalf("series options = %#v", options)
		}
	})
	t.Run("seedream layer decomposition", func(t *testing.T) {
		spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
			Capability:  CapabilityImage,
			Model:       "seedream-5-5",
			Prompt:      "layers",
			AspectRatio: "1K",
			Resolution:  "2K",
			Images:      []MediaReference{{URL: "https://cdn.example/source.png"}},
			ProviderOptions: map[string]map[string]any{
				"apimart-image": {"layer_decomposition": true, "max_images": 10, "text_recognition": true, "background": "transparent"},
			},
		}})
		if err != nil {
			t.Fatal(err)
		}
		body := manifestTestBody(t, spec)
		if body["layer_decomposition"] != true || body["background"] != nil {
			t.Fatalf("body = %#v", body)
		}
		options, _ := body["layer_decomposition_options"].(map[string]any)
		if options["max_images"] != float64(10) || options["text_recognition"] != true {
			t.Fatalf("layer options = %#v", options)
		}
	})
	t.Run("seedream 4k uses exact pixels", func(t *testing.T) {
		for ratio, wantSize := range map[string]string{
			"1:1": "2880x2880", "4:3": "3264x2448", "3:4": "2448x3264",
			"16:9": "3840x2160", "9:16": "2160x3840", "3:2": "3504x2336",
			"2:3": "2336x3504", "2:1": "3840x1920", "1:2": "1920x3840", "21:9": "3808x1632",
		} {
			t.Run(ratio, func(t *testing.T) {
				spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
					Capability:  CapabilityImage,
					Model:       "seedream-5-5",
					Prompt:      "poster",
					AspectRatio: ratio,
					Resolution:  "4K",
				}})
				if err != nil {
					t.Fatal(err)
				}
				body := manifestTestBody(t, spec)
				if body["size"] != wantSize {
					t.Fatalf("4K size = %#v, want %s", body["size"], wantSize)
				}
				if _, exists := body["resolution"]; exists {
					t.Fatalf("4K request must omit resolution: %#v", body)
				}
			})
		}
	})
}

func TestAPIMartImageRejectsInvalidModelParameters(t *testing.T) {
	adapter := officialPackageAdapter(t, "apimart-image.yingce-plugin", "apimart-image")
	cases := []GenerationRequest{
		{Capability: CapabilityImage, Model: "gemini-nano-banana-2.1-ext", Prompt: "x", AspectRatio: "1:8", Resolution: "2K"},
		{Capability: CapabilityImage, Model: "gemini-nano-banana-3", Prompt: "x", AspectRatio: "1:1", Resolution: "8K", ImageCount: 2},
		{Capability: CapabilityImage, Model: "gemini-nano-banana-3", Prompt: "x", AspectRatio: "1:1", Resolution: "2K", ImageCount: 2, ProviderOptions: map[string]map[string]any{"apimart-image": {"output_format": "svg"}}},
		{Capability: CapabilityImage, Model: "gemini-nano-banana-3", Prompt: "x", AspectRatio: "1:1", Resolution: "2K", ImageCount: 2, ProviderOptions: map[string]map[string]any{"apimart-image": {"generation_type": "upscale"}}},
		{Capability: CapabilityImage, Model: "gemini-nano-banana-3", Prompt: "x", AspectRatio: "1:1", Resolution: "2K", ImageCount: 2, ProviderOptions: map[string]map[string]any{"apimart-image": {"layer_decomposition": true}}},
		{Capability: CapabilityImage, Model: "gemini-nano-banana-3", Prompt: "x", AspectRatio: "1:1", Resolution: "2K", ProviderOptions: map[string]map[string]any{"apimart-image": {"google_search": true}}},
		{Capability: CapabilityImage, Model: "gemini-nano-banana-3", Prompt: "x", AspectRatio: "1:1", Resolution: "2K", ProviderOptions: map[string]map[string]any{"apimart-image": {"google_image_search": true}}},
		{Capability: CapabilityImage, Model: "seedream-5-0-lite", Prompt: "x", AspectRatio: "1:1", Resolution: "2K", ImageCount: 10, Images: make([]MediaReference, 6)},
		{Capability: CapabilityImage, Model: "kling-v4-image", Prompt: "x", AspectRatio: "1:1", Resolution: "2K", ImageCount: 2, ProviderOptions: map[string]map[string]any{"apimart-image": {"series": true}}},
		{Capability: CapabilityImage, Model: "seedream-5-5", Prompt: "x", AspectRatio: "1:1", Resolution: "4K", Images: []MediaReference{{URL: "https://cdn.example/source.png"}}, ProviderOptions: map[string]map[string]any{"apimart-image": {"layer_decomposition": true}}},
	}
	for _, request := range cases {
		if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil {
			t.Fatalf("invalid request accepted: %#v", request)
		}
	}
}

func TestAPIMartGeminiBanana3SingleOutputModes(t *testing.T) {
	adapter := officialPackageAdapter(t, "apimart-image.yingce-plugin", "apimart-image")
	for _, test := range []struct {
		name       string
		model      string
		options    map[string]any
		withImages bool
	}{
		{name: "svg", model: "gemini-nano-banana-3", options: map[string]any{"output_format": "svg"}},
		{name: "upscale", model: "gemini-nano-banana-3", options: map[string]any{"generation_type": "upscale"}, withImages: true},
		{name: "svg layering", model: "nano-banana-3-ext", options: map[string]any{"generation_type": "svg_layering"}},
		{name: "layer decomposition", model: "gemini-nano-banana-3", options: map[string]any{"layer_decomposition": true}, withImages: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := GenerationRequest{
				Capability: CapabilityImage, Model: test.model, Prompt: "x",
				AspectRatio: "1:1", Resolution: "2K", ImageCount: 1,
				ProviderOptions: map[string]map[string]any{"apimart-image": test.options},
			}
			if test.withImages {
				request.Images = []MediaReference{{URL: "https://cdn.example/source.png"}}
			}
			if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err != nil {
				t.Fatalf("single-output mode rejected: %v", err)
			}
		})
	}
}

func TestAPIMartImageAcceptsCanonicalImageParameterRequests(t *testing.T) {
	adapter := officialPackageAdapter(t, "apimart-image.yingce-plugin", "apimart-image")
	for _, test := range []struct {
		model      string
		parameters map[string]any
	}{
		{
			model: "gemini-nano-banana-3",
			parameters: map[string]any{
				"size": "16:9", "imageResolution": "2K", "count": 2, "outputFormat": "png", "background": "auto",
			},
		},
		{
			model: "grok-imagine-image-2.0",
			parameters: map[string]any{
				"size": "9:16", "imageResolution": "2K", "count": 2, "quality": "medium",
			},
		},
		{
			model: "seedream-5-5",
			parameters: map[string]any{
				"size": "1:1", "imageResolution": "2K", "count": 1, "layerDecomposition": true, "layerSize": "1K",
			},
		},
	} {
		t.Run(test.model, func(t *testing.T) {
			request := GenerationRequest{
				Capability:      CapabilityImage,
				Model:           test.model,
				Prompt:          "test",
				ImageParameters: test.parameters,
			}
			if test.model == "seedream-5-5" {
				request.Images = []MediaReference{{URL: "https://cdn.example/source.png"}}
			}
			spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
			if err != nil {
				t.Fatal(err)
			}
			if spec.Path != "/v1/images/generations" {
				t.Fatalf("path = %q", spec.Path)
			}
		})
	}
}

func TestAPIMartImageParsesCreateAndPollResults(t *testing.T) {
	adapter := officialPackageAdapter(t, "apimart-image.yingce-plugin", "apimart-image")
	for _, body := range []string{
		`{"data":{"id":"task-grok","status":"queued"}}`,
		`{"data":{"task_id":"task-grok","status":"pending"}}`,
		`{"data":[{"task_id":"task-grok","status":"submitted"}]}`,
	} {
		created, err := adapter.ParseCreate(context.Background(), []byte(body))
		if err != nil || created.TaskID != "task-grok" || created.Status != StatusPending {
			t.Fatalf("create %s = %#v, %v", body, created, err)
		}
	}
	poll, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task-grok"}, []byte(`{
		"data":{"task_id":"task-grok","status":"completed","result":{"images":[
			{"url":["https://cdn.example/1.png","https://cdn.example/2.png"]},
			{"url":["https://cdn.example/3.png"]}
		]}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if poll.Status != StatusSucceeded || poll.Result == nil || len(poll.Result.Images) != 3 {
		t.Fatalf("poll = %#v", poll)
	}
	if !poll.Result.Images[0].Ephemeral || poll.Result.Images[2].URL != "https://cdn.example/3.png" {
		t.Fatalf("images = %#v", poll.Result.Images)
	}
	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task-grok"}, []byte(`{
		"data":{"task_id":"task-grok","status":"failed","error":{"code":"content_policy","reason":"content_policy_violation","message":"unsafe"}}
	}`))
	if err != nil || failed.Status != StatusFailed || failed.Message != "unsafe" {
		t.Fatalf("failed = %#v, %v", failed, err)
	}
}

func TestAPIMartMidjourneyCreateAndQuery(t *testing.T) {
	adapter := officialPackageAdapter(t, "apimart-midjourney.yingce-plugin", "apimart-midjourney")
	spec, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityImage,
		Model:       "midjourney",
		Prompt:      "cinematic portrait",
		AspectRatio: "16:9",
		Quality:     "1",
		Images:      []MediaReference{{URL: "https://cdn.example/reference.png"}},
		ProviderOptions: map[string]map[string]any{
			"apimart-midjourney": {"version": "8.2", "speed": "fast", "stylize": 250},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Path != "/v1/midjourney/generations" {
		t.Fatalf("path = %q", spec.Path)
	}
	body := manifestTestBody(t, spec)
	if _, exists := body["model"]; exists {
		t.Fatalf("Midjourney body must not send model: %#v", body)
	}
	if body["size"] != "16:9" || body["version"] != "8.2" || body["speed"] != "fast" || body["stylize"] != float64(250) || body["quality"] != "1" {
		t.Fatalf("body = %#v", body)
	}
	images, _ := body["image_urls"].([]any)
	if len(images) != 1 || images[0] != "https://cdn.example/reference.png" {
		t.Fatalf("Midjourney image_urls = %#v", body["image_urls"])
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: "mj-1"})
	if err != nil || poll.Path != "/v1/tasks/mj-1?language=zh" {
		t.Fatalf("poll = %#v, %v", poll, err)
	}
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"data":[{"task_id":"mj-1"}]}`))
	if err != nil || created.TaskID != "mj-1" {
		t.Fatalf("created = %#v, %v", created, err)
	}
	completed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "mj-1"}, []byte(`{
		"data":{"status":"completed","result":{"images":[{"url":["https://cdn.example/mj.png"]}]}}
	}`))
	if err != nil || completed.Result == nil || len(completed.Result.Images) != 1 {
		t.Fatalf("completed = %#v, %v", completed, err)
	}
	for rawVersion, wantVersion := range map[string]string{"niji 8": "8", "niji 7": "7", "niji 6": "6"} {
		t.Run(rawVersion, func(t *testing.T) {
			niji, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
				Capability:  CapabilityImage,
				Model:       "midjourney",
				Prompt:      "niji scene",
				AspectRatio: "1:1",
				Quality:     "1",
				ProviderOptions: map[string]map[string]any{
					"apimart-midjourney": {"version": rawVersion},
				},
			}})
			if err != nil {
				t.Fatal(err)
			}
			body := manifestTestBody(t, niji)
			if body["version"] != wantVersion || body["niji"] != true {
				t.Fatalf("normalized niji body = %#v", body)
			}
			if rawVersion == "niji 8" && body["quality"] != nil {
				t.Fatalf("Niji 8 must omit quality: %#v", body)
			}
		})
	}
	_, err = adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityImage,
		Model:       "midjourney",
		Prompt:      "multiple submissions",
		AspectRatio: "1:1",
		ProviderOptions: map[string]map[string]any{
			"apimart-midjourney": {"repeat": 2},
		},
	}})
	if err == nil || !strings.Contains(err.Error(), "repeat=1") {
		t.Fatalf("repeat=2 error = %v", err)
	}
	safe, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityImage,
		Model:       "midjourney",
		Prompt:      "no raw override",
		AspectRatio: "1:1",
		ProviderOptions: map[string]map[string]any{
			"apimart-midjourney": {"extra_body": map[string]any{"repeat": 40, "model": "other"}},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if body := manifestTestBody(t, safe); body["repeat"] != nil || body["model"] != nil {
		t.Fatalf("Midjourney raw extra_body bypassed billing controls: %#v", body)
	}
	_, err = adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:  CapabilityImage,
		Model:       "midjourney",
		Prompt:      "bad",
		AspectRatio: "1:1",
		ProviderOptions: map[string]map[string]any{
			"apimart-midjourney": {"version": "8.2", "draft": true, "hd": true},
		},
	}})
	if err == nil || !strings.Contains(err.Error(), "draft") {
		t.Fatalf("draft/hd error = %v", err)
	}
	canonical, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
		Capability:      CapabilityImage,
		Model:           "midjourney",
		Prompt:          "canonical",
		ImageParameters: map[string]any{"size": "3:2", "quality": "0.5", "version": "8.2", "speed": "fast"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if body := manifestTestBody(t, canonical); body["size"] != "3:2" || body["quality"] != "0.5" {
		t.Fatalf("canonical Midjourney body = %#v", body)
	}
}
