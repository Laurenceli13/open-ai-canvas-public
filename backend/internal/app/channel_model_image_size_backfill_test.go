package app

import (
	"encoding/json"
	"testing"
	"time"

	"yingce/backend/internal/model"
	"yingce/backend/internal/protocol"
)

func legacyImageCapabilityJSON(t *testing.T, protocolID, modelKey string, sizeValues []string, sizeParameter, sizeEncoding string, allowCustom bool, tiers, qualityValues []string, maxOutputs int) string {
	t.Helper()
	profile := DefaultModelCapabilityConfigForModel(protocolID, modelKey)
	values := make([]any, len(sizeValues))
	for index, value := range sizeValues {
		values[index] = value
	}
	profile.Image.Size = ImageSizeConfig{
		Parameter: sizeParameter, Values: sizeValues, Default: sizeValues[0], AllowCustom: allowCustom,
	}
	profile.Image.Resolution = ImageResolutionConfig{Supported: len(tiers) > 0, Values: tiers, Default: "auto"}
	if len(tiers) > 0 {
		profile.Image.Resolution.Default = tiers[0]
	}
	profile.Image.Quality = ImageQualityConfig{Supported: len(qualityValues) > 0, Values: qualityValues, Default: "auto"}
	profile.Image.MaxOutputs = maxOutputs
	profile.Image.Parameters = []protocol.ImageParameter{{
		Name: "size", Label: "画幅 / 尺寸", Type: "string", Values: values, Default: sizeValues[0],
		Pricing: true, Binding: "aspectRatio", Encoding: sizeEncoding, Enabled: ptr(true),
	}}
	if len(tiers) > 0 {
		tierValues := make([]any, len(tiers))
		for index, value := range tiers {
			tierValues[index] = value
		}
		profile.Image.Parameters = append(profile.Image.Parameters, protocol.ImageParameter{
			Name: "imageResolution", Label: "分辨率", Type: "string", Values: tierValues, Default: tiers[0],
			Pricing: true, Binding: "resolution", Enabled: ptr(true),
		})
	}
	if len(qualityValues) > 0 {
		quality := make([]any, len(qualityValues))
		for index, value := range qualityValues {
			quality[index] = value
		}
		profile.Image.Parameters = append(profile.Image.Parameters, protocol.ImageParameter{
			Name: "quality", Label: "图片质量", Type: "string", Values: quality, Default: "auto",
			Pricing: true, Binding: "quality", Enabled: ptr(true),
		})
	}
	profile.Image.Parameters = append(profile.Image.Parameters, protocol.ImageParameter{
		Name: "count", Label: "生成数量", Type: "integer", Min: ptr(float64(1)), Max: ptr(float64(maxOutputs)),
		Step: ptr(float64(1)), Default: 1, Pricing: true, Binding: "imageCount", Enabled: ptr(true),
	})
	raw, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestEnsureSystemChannelModelsBackfillsMissingImageSizePresets(t *testing.T) {
	svc, db := newChannelModelTestService(t)
	channel := model.ModelChannel{
		ID: "channel-image-presets", Scope: model.ChannelScopeSystem, Enabled: true, Name: "Image presets",
		BaseURL: "https://example.com/v1", APIKey: "fixture", APIFormat: "openai",
	}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}

	gptRaw := legacyImageCapabilityJSON(t, "chatgpt2api-image", "gpt-image-2.6-sunburst",
		[]string{"auto", "1:1", "3:2", "2:3", "4:3", "3:4", "16:9", "9:16", "21:9", "1024x1024", "1536x1024", "1024x1536", "2048x2048", "2048x1152", "1152x2048", "3840x2160", "2160x3840"},
		"aspect_ratio", "pixels", true, []string{"1k", "2k", "4k"}, []string{"auto", "low", "medium", "high", "xhigh", "max"}, 15)
	agnesRaw := legacyImageCapabilityJSON(t, "agnes-image", "agnes-image-2.5-flash",
		[]string{"1:1", "3:4", "4:3", "16:9", "9:16", "2:3", "3:2", "21:9"},
		"aspect_ratio", "pixels", true, []string{"1k", "2k", "4k"}, nil, 15)
	museRaw := legacyImageCapabilityJSON(t, "openai-image", "muse-image",
		[]string{"1:1", "16:9", "9:16", "4:3", "3:4"},
		"aspect_ratio", "ratio", false, []string{"1k", "2k", "4k"}, nil, 4)
	unmappedRaw := legacyImageCapabilityJSON(t, "chatgpt2api-image", "unmapped-image",
		[]string{"7:5"}, "aspect_ratio", "pixels", false, []string{"1k"}, nil, 15)
	existingProfile := DefaultModelCapabilityConfigForModel("openai-image", "existing-image")
	existingRawBytes, err := json.Marshal(existingProfile)
	if err != nil {
		t.Fatal(err)
	}
	existingRaw := string(existingRawBytes)
	geminiProfile := DefaultModelCapabilityConfigForModel("gemini-image", "gemini-3.1-flash-image")
	geminiRawBytes, err := json.Marshal(geminiProfile)
	if err != nil {
		t.Fatal(err)
	}
	geminiRaw := string(geminiRawBytes)

	items := []model.ChannelModel{
		{ID: "gpt", ChannelID: channel.ID, ModelKey: "gpt-image-2.6-sunburst", Capability: "image", Protocol: "chatgpt2api-image", CapabilityConfigJSON: gptRaw, CapabilityVersion: 3, Enabled: true},
		{ID: "agnes", ChannelID: channel.ID, ModelKey: "agnes-image-2.5-flash", Capability: "image", Protocol: "agnes-image", CapabilityConfigJSON: agnesRaw, CapabilityVersion: 4, Enabled: true},
		{ID: "muse", ChannelID: channel.ID, ModelKey: "muse-image", Capability: "image", Protocol: model.ChannelInterfaceOpenAIImage, CapabilityConfigJSON: museRaw, CapabilityVersion: 5, Enabled: true},
		{ID: "unmapped", ChannelID: channel.ID, ModelKey: "unmapped-image", Capability: "image", Protocol: "chatgpt2api-image", CapabilityConfigJSON: unmappedRaw, CapabilityVersion: 6, Enabled: true},
		{ID: "existing", ChannelID: channel.ID, ModelKey: "existing-image", Capability: "image", Protocol: model.ChannelInterfaceOpenAIImage, CapabilityConfigJSON: existingRaw, CapabilityVersion: 7, Enabled: true},
		{ID: "gemini", ChannelID: channel.ID, ModelKey: "gemini-3.1-flash-image", Capability: "image", Protocol: model.ChannelInterfaceGeminiImage, CapabilityConfigJSON: geminiRaw, CapabilityVersion: 8, Enabled: true},
	}
	if err := db.Create(&items).Error; err != nil {
		t.Fatal(err)
	}

	if err := svc.EnsureSystemChannelModels(); err != nil {
		t.Fatal(err)
	}

	wantVersions := map[string]int64{"gpt": 4, "agnes": 5, "muse": 6, "unmapped": 6, "existing": 7, "gemini": 8}
	for _, want := range items {
		var got model.ChannelModel
		if err := db.First(&got, "id = ?", want.ID).Error; err != nil {
			t.Fatal(err)
		}
		if got.CapabilityVersion != wantVersions[want.ID] {
			t.Fatalf("%s capability version = %d, want %d", want.ID, got.CapabilityVersion, wantVersions[want.ID])
		}
		switch want.ID {
		case "unmapped":
			if got.CapabilityConfigJSON != unmappedRaw {
				t.Fatal("unmapped profile was changed")
			}
		case "existing":
			if got.CapabilityConfigJSON != existingRaw {
				t.Fatal("existing custom presets were overwritten")
			}
		case "gemini":
			if got.CapabilityConfigJSON != geminiRaw {
				t.Fatal("ratio-only profile was changed")
			}
		default:
			profile, err := DecodeModelCapabilityConfig(got.CapabilityConfigJSON)
			if err != nil || profile == nil || profile.Image == nil {
				t.Fatalf("%s profile = %#v, err = %v", want.ID, profile, err)
			}
			wantPresets := map[string]int{"gpt": 24, "agnes": 24, "muse": 15}[want.ID]
			if len(profile.Image.Size.Presets) != wantPresets {
				t.Fatalf("%s presets = %d, want %d", want.ID, len(profile.Image.Size.Presets), wantPresets)
			}
			if err := imageSizePresetReadyError(profile.Image, string(got.Protocol)); err != nil {
				t.Fatalf("%s preset readiness: %v", want.ID, err)
			}
			if gotSize := resolveImageTaskSize(profile.Image, string(got.Protocol), "16:9", "2k"); gotSize != "2752x1536" {
				t.Fatalf("%s resolved 16:9 2K = %q, want 2752x1536", want.ID, gotSize)
			}
		}
	}

	if err := svc.EnsureSystemChannelModels(); err != nil {
		t.Fatal(err)
	}
	for _, want := range items {
		var got model.ChannelModel
		if err := db.First(&got, "id = ?", want.ID).Error; err != nil {
			t.Fatal(err)
		}
		if got.CapabilityVersion != wantVersions[want.ID] {
			t.Fatalf("%s backfill is not idempotent: version = %d", want.ID, got.CapabilityVersion)
		}
	}
}

func TestBackfillChannelModelCapabilityPresetsUsesOptimisticVersion(t *testing.T) {
	svc, db := newChannelModelTestService(t)
	channel := model.ModelChannel{
		ID: "channel-optimistic", Scope: model.ChannelScopeSystem, Enabled: true, Name: "Optimistic",
		BaseURL: "https://example.com/v1", APIKey: "fixture", APIFormat: "openai",
	}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	item := model.ChannelModel{
		ID: "optimistic", ChannelID: channel.ID, ModelKey: "gpt-image-2.6-sunburst", Capability: "image",
		Protocol: "chatgpt2api-image", CapabilityConfigJSON: `{"version":1}`, CapabilityVersion: 2, Enabled: true,
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.ChannelModel{}).Where("id = ?", item.ID).Update("capability_version", 3).Error; err != nil {
		t.Fatal(err)
	}
	replacement := `{"version":1,"image":{"size":{"presets":[{"tier":"1k","ratio":"1:1","size":"1024x1024","width":1024,"height":1024}]}}}`
	wrote, err := svc.repo.BackfillChannelModelCapabilityPresets(item.ID, 2, replacement, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if wrote {
		t.Fatal("backfill overwrote a concurrently edited capability")
	}
	var got model.ChannelModel
	if err := db.First(&got, "id = ?", item.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.CapabilityVersion != 3 || got.CapabilityConfigJSON != `{"version":1}` {
		t.Fatalf("row changed after stale backfill: version=%d raw=%s", got.CapabilityVersion, got.CapabilityConfigJSON)
	}
	wrote, err = svc.repo.BackfillChannelModelCapabilityPresets(item.ID, 3, replacement, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !wrote {
		t.Fatal("matching capability version was not updated")
	}
	if err := db.First(&got, "id = ?", item.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.CapabilityVersion != 4 || got.CapabilityConfigJSON != replacement {
		t.Fatalf("row after matching backfill: version=%d raw=%s", got.CapabilityVersion, got.CapabilityConfigJSON)
	}
}
