package app

import (
	"encoding/json"
	"testing"

	"yingce/backend/internal/model"
)

func videoCapabilityJSON(t *testing.T, video VideoCapabilityConfig) string {
	t.Helper()
	raw, err := json.Marshal(&ModelCapabilityConfig{Version: 1, Video: &video})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestEnsureSystemChannelModelsBackfillsLegacyVideoPresets(t *testing.T) {
	svc, db := newChannelModelTestService(t)
	channel := model.ModelChannel{
		ID: "channel-video-presets", Scope: model.ChannelScopeSystem, Enabled: true, Name: "Video presets",
		BaseURL: "https://example.com/v1", APIKey: "fixture", APIFormat: "openai",
	}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}

	customLegacy := legacyGenericVideoCapabilityConfig()
	customLegacy.Resolutions = []string{"1440p"}
	customLegacy.DefaultResolution = "1440p"
	items := []model.ChannelModel{
		{ID: "muse", ChannelID: channel.ID, ModelKey: "muse-video", Capability: "video", Protocol: "muse2api-video", CapabilityConfigJSON: videoCapabilityJSON(t, legacyMuseVideoCapabilityConfig()), CapabilityVersion: 3, Enabled: true},
		{ID: "muse2", ChannelID: channel.ID, ModelKey: "muse-video-2.0", Capability: "video", Protocol: "muse2api-video", CapabilityConfigJSON: videoCapabilityJSON(t, legacyGenericVideoCapabilityConfig()), CapabilityVersion: 2, Enabled: true},
		{ID: "flow", ChannelID: channel.ID, ModelKey: "veo-3.1-fast-6s-portrait", Capability: "video", Protocol: "flow2api-video", CapabilityConfigJSON: videoCapabilityJSON(t, legacyGenericVideoCapabilityConfig()), CapabilityVersion: 5, Enabled: true},
		{ID: "metaso", ChannelID: channel.ID, ModelKey: "MiniMax-H3", Capability: "video", Protocol: "metaso-h3", CapabilityConfigJSON: videoCapabilityJSON(t, legacyMetasoH3VideoCapabilityConfig()), CapabilityVersion: 1, Enabled: true},
		{ID: "custom", ChannelID: channel.ID, ModelKey: "seedance-2.0-fast", Capability: "video", Protocol: "apimart-video", CapabilityConfigJSON: videoCapabilityJSON(t, customLegacy), CapabilityVersion: 7, Enabled: true},
		{ID: "unmapped", ChannelID: channel.ID, ModelKey: "unknown-video", Capability: "video", Protocol: "apimart-video", CapabilityConfigJSON: videoCapabilityJSON(t, legacyGenericVideoCapabilityConfig()), CapabilityVersion: 1, Enabled: true},
	}
	if err := db.Create(&items).Error; err != nil {
		t.Fatal(err)
	}

	if err := svc.EnsureSystemChannelModels(); err != nil {
		t.Fatal(err)
	}

	wantVersions := map[string]int64{"muse": 4, "muse2": 3, "flow": 6, "metaso": 2, "custom": 7, "unmapped": 1}
	for _, want := range items {
		var got model.ChannelModel
		if err := db.First(&got, "id = ?", want.ID).Error; err != nil {
			t.Fatal(err)
		}
		if got.CapabilityVersion != wantVersions[want.ID] {
			t.Fatalf("%s capability version = %d, want %d", want.ID, got.CapabilityVersion, wantVersions[want.ID])
		}
		profile, err := DecodeModelCapabilityConfig(got.CapabilityConfigJSON)
		if err != nil || profile == nil || profile.Video == nil {
			t.Fatalf("%s profile = %#v, err = %v", want.ID, profile, err)
		}
		switch want.ID {
		case "muse", "muse2":
			if profile.Video.Duration.Min != 4 || profile.Video.Duration.Max != 30 || len(profile.Video.Ratios) != 6 || profile.Video.References.MaxImages != 10 || !containsCapabilityString(profile.Video.Operations, "audio_to_video") {
				t.Fatalf("%s Muse profile = %#v", want.ID, profile.Video)
			}
		case "flow":
			if len(profile.Video.Duration.Values) != 1 || profile.Video.Duration.Values[0] != 6 || len(profile.Video.Ratios) != 1 || profile.Video.Ratios[0] != "9:16" || len(profile.Video.Resolutions) != 1 || profile.Video.Resolutions[0] != "720p" {
				t.Fatalf("flow profile = %#v", profile.Video)
			}
		case "metaso":
			if len(profile.Video.Ratios) != 6 || containsCapabilityString(profile.Video.Ratios, "adaptive") || !containsCapabilityString(profile.Video.Resolutions, "2K") {
				t.Fatalf("metaso profile = %#v", profile.Video)
			}
		case "custom", "unmapped":
			if got.CapabilityConfigJSON != want.CapabilityConfigJSON {
				t.Fatalf("%s was unexpectedly changed", want.ID)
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
