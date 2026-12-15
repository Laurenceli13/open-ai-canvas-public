package app

import (
	"encoding/json"
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestEnsureSystemChannelModelsBackfillsMissingCapabilities(t *testing.T) {
	svc, db := newChannelModelTestService(t)
	channel := model.ModelChannel{
		ID: "channel", Scope: model.ChannelScopeSystem, Enabled: true, Name: "Configured channel",
		BaseURL: "https://example.com/v1", APIKey: "fixture", APIFormat: "apimart",
	}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	custom, err := json.Marshal(DefaultModelCapabilityConfigForModel("chat-completion", "custom-text"))
	if err != nil {
		t.Fatal(err)
	}
	items := []model.ChannelModel{
		{ID: "text", ChannelID: channel.ID, ModelKey: "text-model", Capability: "text", Protocol: model.ChannelInterfaceChatCompletion, CapabilityVersion: 0},
		{ID: "image", ChannelID: channel.ID, ModelKey: "gpt-image-2.5", Capability: "image", Protocol: model.ChannelInterfaceOpenAIImage, CapabilityVersion: 3},
		{ID: "video", ChannelID: channel.ID, ModelKey: "agnes-video-2.5-flash", Capability: "video", Protocol: model.ChannelInterfaceAgnesVideo, CapabilityVersion: 1},
		{ID: "audio", ChannelID: channel.ID, ModelKey: "speech", Capability: "audio", Protocol: model.ChannelInterfaceOpenAIAudio},
		{ID: "custom", ChannelID: channel.ID, ModelKey: "custom-text", Capability: "text", Protocol: model.ChannelInterfaceChatCompletion, CapabilityConfigJSON: string(custom), CapabilityVersion: 7},
		{ID: "null-config", ChannelID: channel.ID, ModelKey: "null-text", Capability: "text", Protocol: model.ChannelInterfaceChatCompletion, CapabilityConfigJSON: "null", CapabilityVersion: 2},
		{ID: "no-protocol", ChannelID: channel.ID, ModelKey: "unknown", Capability: "video"},
	}
	if err := db.Create(&items).Error; err != nil {
		t.Fatal(err)
	}

	if err := svc.EnsureSystemChannelModels(); err != nil {
		t.Fatal(err)
	}

	wantVersions := map[string]int64{"text": 1, "image": 4, "video": 2, "custom": 7, "null-config": 3, "audio": 0, "no-protocol": 0}
	for _, want := range items {
		var got model.ChannelModel
		if err := db.First(&got, "id = ?", want.ID).Error; err != nil {
			t.Fatal(err)
		}
		if got.CapabilityVersion != wantVersions[want.ID] {
			t.Fatalf("%s capability version = %d, want %d", want.ID, got.CapabilityVersion, wantVersions[want.ID])
		}
		switch want.ID {
		case "audio", "no-protocol":
			if strings.TrimSpace(got.CapabilityConfigJSON) != "" {
				t.Fatalf("%s should not be backfilled", want.ID)
			}
		case "custom":
			if got.CapabilityConfigJSON != string(custom) {
				t.Fatal("existing custom profile was overwritten")
			}
		default:
			profile, err := DecodeModelCapabilityConfig(got.CapabilityConfigJSON)
			if err != nil || profile == nil {
				t.Fatalf("%s profile = %#v, %v", want.ID, profile, err)
			}
			switch want.ID {
			case "text", "null-config":
				if profile.Text == nil || profile.Text.ContextWindowTokens != 128000 {
					t.Fatalf("text profile = %#v", profile.Text)
				}
			case "image":
				if profile.Image == nil || profile.Image.References.MaxImages != 16 || !containsCapabilityString(profile.Image.Size.Values, "1:1") {
					t.Fatalf("image profile = %#v", profile.Image)
				}
			case "video":
				if profile.Video == nil || profile.Video.References.MaxImages != 5 || !containsCapabilityString(profile.Video.Resolutions, "720P") {
					t.Fatalf("video profile = %#v", profile.Video)
				}
			}
		}
	}

	if err := svc.EnsureSystemChannelModels(); err != nil {
		t.Fatal(err)
	}
	var unchanged model.ChannelModel
	if err := db.First(&unchanged, "id = ?", "image").Error; err != nil {
		t.Fatal(err)
	}
	if unchanged.CapabilityVersion != 4 {
		t.Fatal("backfill is not idempotent")
	}
}
