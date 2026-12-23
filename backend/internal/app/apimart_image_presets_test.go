package app

import (
	"context"
	"testing"

	"yingce/backend/internal/protocol"
)

func TestAPIMartImagePresetsMatchOfficialModels(t *testing.T) {
	cases := []struct {
		model       string
		ratios      int
		resolutions []string
		maxOutputs  int
		quality     bool
		maxImages   int
	}{
		{model: "gemini-nano-banana-2.1-ext", ratios: 15, resolutions: []string{"1K", "2K", "4K"}, maxOutputs: 1, maxImages: 14},
		{model: "gemini-nano-banana-3", ratios: 15, resolutions: []string{"1K", "2K", "4K", "8K"}, maxOutputs: 4, maxImages: 14},
		{model: "gemini-nano-banana-3-ext", ratios: 15, resolutions: []string{"1K", "2K", "4K", "8K"}, maxOutputs: 1, maxImages: 14},
		{model: "nano-banana-3-ext", ratios: 15, resolutions: []string{"1K", "2K", "4K", "8K"}, maxOutputs: 1, maxImages: 14},
		{model: "grok-imagine-image-2.0", ratios: 14, resolutions: []string{"1K", "2K"}, maxOutputs: 10, quality: true, maxImages: 3},
		{model: "grok-imagine-image-quality", ratios: 14, resolutions: []string{"1K", "2K"}, maxOutputs: 10, maxImages: 3},
		{model: "kling-v4-image", ratios: 9, resolutions: []string{"2K", "4K", "8K"}, maxOutputs: 9, maxImages: 10},
		{model: "seedream-5-0-flash", ratios: 11, resolutions: []string{"1K", "1.5K", "2K"}, maxOutputs: 1, maxImages: 10},
		{model: "seedream-5-0-lite", ratios: 11, resolutions: []string{"2K", "3K", "4K"}, maxOutputs: 15, maxImages: 15},
		{model: "seedream-5-5", ratios: 11, resolutions: []string{"auto", "1K", "1.5K", "2K", "4K"}, maxOutputs: 1, maxImages: 10},
	}
	adapter := imageParameterTestAdapter(t, "apimart-image", "apimart-image")
	registry, err := protocol.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range cases {
		t.Run(test.model, func(t *testing.T) {
			profile := DefaultModelCapabilityConfigForModel("apimart-image", test.model)
			if profile == nil || profile.Image == nil {
				t.Fatal("missing APIMart image preset")
			}
			image := profile.Image
			if len(image.Size.Values) != test.ratios || image.Size.Parameter != "aspect_ratio" {
				t.Fatalf("size = %#v", image.Size)
			}
			if !sameStrings(image.Resolution.Values, test.resolutions) {
				t.Fatalf("resolutions = %#v, want %#v", image.Resolution.Values, test.resolutions)
			}
			if image.MaxOutputs != test.maxOutputs || image.References.MaxImages != test.maxImages {
				t.Fatalf("outputs=%d refs=%d", image.MaxOutputs, image.References.MaxImages)
			}
			if image.Quality.Supported != test.quality {
				t.Fatalf("quality supported = %v", image.Quality.Supported)
			}
			normalized, normalizeErr := NormalizeModelCapabilityConfigForModel("image", "apimart-image", test.model, profile, registry)
			if normalizeErr != nil {
				t.Fatal(normalizeErr)
			}
			if normalized.Image == nil || len(normalized.Image.Parameters) == 0 {
				t.Fatal("normalized image parameters are missing")
			}
			if test.model == "grok-imagine-image-2.0" {
				if field := imageParameterByName(normalized.Image.Parameters, "quality"); field == nil || field.Enabled == nil || !*field.Enabled {
					t.Fatalf("grok quality parameter = %#v", field)
				}
			}
			if test.model == "gemini-nano-banana-3" {
				for _, name := range []string{"mediaResolution", "generationType"} {
					if field := imageParameterByName(normalized.Image.Parameters, name); field == nil || !field.Pricing {
						t.Fatalf("Gemini Nano Banana 3 %s pricing parameter = %#v", name, field)
					}
				}
			}
			if test.model == "seedream-5-5" {
				if imageParameterByName(normalized.Image.Parameters, "layerDecomposition") == nil {
					t.Fatal("Seedream 5.5 layerDecomposition parameter is missing")
				}
				if imageParameterByName(normalized.Image.Parameters, "maxImages") == nil {
					t.Fatal("Seedream 5.5 maxImages parameter is missing")
				}
			}
		})
	}
}

func TestAPIMartImageDefaultParametersBuildForEveryModel(t *testing.T) {
	cases := []struct {
		packageID string
		provider  string
		models    []string
		path      string
	}{
		{
			packageID: "apimart-image",
			provider:  "apimart-image",
			models: []string{
				"gemini-nano-banana-2.1-ext",
				"gemini-nano-banana-3",
				"gemini-nano-banana-3-ext",
				"nano-banana-3-ext",
				"grok-imagine-image-2.0",
				"grok-imagine-image-quality",
				"kling-v4-image",
				"seedream-5-0-flash",
				"seedream-5-0-lite",
				"seedream-5-5",
			},
			path: "/v1/images/generations",
		},
		{
			packageID: "apimart-midjourney",
			provider:  "apimart-midjourney",
			models:    []string{"midjourney"},
			path:      "/v1/midjourney/generations",
		},
	}
	for _, test := range cases {
		adapter := imageParameterTestAdapter(t, test.packageID, test.provider)
		registry, err := protocol.NewRegistry(adapter)
		if err != nil {
			t.Fatal(err)
		}
		for _, modelName := range test.models {
			t.Run(test.provider+"/"+modelName, func(t *testing.T) {
				profile := DefaultModelCapabilityConfigForModel(test.provider, modelName)
				normalized, normalizeErr := NormalizeModelCapabilityConfigForModel("image", test.provider, modelName, profile, registry)
				if normalizeErr != nil {
					t.Fatal(normalizeErr)
				}
				spec, buildErr := adapter.BuildCreate(context.Background(), protocol.RequestContext{Request: protocol.GenerationRequest{
					Capability:      protocol.CapabilityImage,
					Model:           modelName,
					Prompt:          "default parameters",
					ImageParameters: imageParameterDefaults(normalized.Image.Parameters),
				}})
				if buildErr != nil {
					t.Fatal(buildErr)
				}
				if spec.Path != test.path {
					t.Fatalf("path = %q, want %q", spec.Path, test.path)
				}
			})
		}
	}
}

func TestAPIMartMidjourneyPresetAndParameterContract(t *testing.T) {
	profile := DefaultModelCapabilityConfigForModel("apimart-midjourney", "midjourney")
	if profile == nil || profile.Image == nil {
		t.Fatal("missing Midjourney preset")
	}
	if profile.Image.MaxOutputs != 1 || profile.Image.References.MaxImages != 4 || !profile.Image.Quality.Supported {
		t.Fatalf("Midjourney preset = %#v", profile.Image)
	}
	adapter := imageParameterTestAdapter(t, "apimart-midjourney", "apimart-midjourney")
	registry, err := protocol.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	normalized, err := NormalizeModelCapabilityConfigForModel("image", "apimart-midjourney", "midjourney", profile, registry)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"size", "quality", "version", "speed", "stylize", "draft", "hd"} {
		if imageParameterByName(normalized.Image.Parameters, name) == nil {
			t.Fatalf("Midjourney parameter %s is missing", name)
		}
	}
}

func imageParameterByName(parameters []protocol.ImageParameter, name string) *protocol.ImageParameter {
	for index := range parameters {
		if parameters[index].Name == name {
			return &parameters[index]
		}
	}
	return nil
}

func sameStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
