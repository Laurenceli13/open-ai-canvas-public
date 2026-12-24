package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"yingce/backend/internal/model"
)

func TestMuseAudioVoiceCatalogNormalizesOfficialFields(t *testing.T) {
	catalog := normalizeMuseAudioVoiceCatalog(rawMuseAudioVoiceCatalog{
		Count:                    2,
		OfficialCatalogSize:      1298,
		OfficialCatalogCheckedAt: "2026-12-24",
		Categories:               []rawMuseAudioVoiceCategory{{ID: "narration", NameZH: "旁白解说"}},
		Languages:                []rawMuseAudioVoiceLanguage{{Code: "zh-CN", NameZH: "中文（中国大陆）", OfficialName: "Chinese (China)"}},
		Data: []rawMuseAudioVoice{
			{ID: "zh-snug-balcony", NameZH: "暖阳阳台", OfficialName: "Snug Balcony", OfficialVoiceID: "avocado_v2:MAI_01_zh_cn_2dcea7d1", Language: "zh-CN", LanguageZH: "中文（中国大陆）", Tone: "Warm", ToneZH: "温暖", Categories: []string{"narration", "short_drama"}, CategoryLabelsZH: []string{"旁白解说", "短剧角色"}, ScenarioZH: "温柔治愈旁白"},
			{ID: "zh-snug-balcony", NameZH: "重复条目"},
			{ID: "zh-empty-name", OfficialName: "Fallback Name"},
		},
	})
	if catalog.Count != 2 || len(catalog.Data) != 2 || catalog.OfficialCatalogSize != 1298 {
		t.Fatalf("catalog = %#v", catalog)
	}
	first := catalog.Data[0]
	if first.ID != "zh-snug-balcony" || first.Name != "暖阳阳台" || first.OfficialName != "Snug Balcony" || first.OfficialVoiceID == "" || first.ScenarioZH == "" {
		t.Fatalf("first voice = %#v", first)
	}
	if catalog.Data[1].Name != "Fallback Name" {
		t.Fatalf("fallback name = %q", catalog.Data[1].Name)
	}
}

func TestMuseAudioVoiceCatalogFetchAndCache(t *testing.T) {
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "true")
	t.Setenv("CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS", "")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		hits.Add(1)
		if request.URL.Path != "/v1/audio/voices" {
			t.Errorf("path = %q", request.URL.Path)
		}
		if request.Header.Get("Authorization") != "Bearer test-muse-key" {
			t.Errorf("authorization = %q", request.Header.Get("Authorization"))
		}
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"object": "audio.voice.list",
			"count":  1,
			"data": []map[string]any{{
				"id": "zh-snug-balcony", "name": "暖阳阳台", "name_zh": "暖阳阳台",
				"official_name": "Snug Balcony", "official_voice_id": "avocado_v2:MAI_01_zh_cn_2dcea7d1",
				"language": "zh-CN", "language_zh": "中文（中国大陆）", "tone_zh": "温暖",
				"scenario_zh": "温柔治愈旁白",
			}},
		})
	}))
	defer server.Close()

	service := &Service{}
	channel := &model.ModelChannel{ID: "muse-channel", BaseURL: server.URL, APIKey: "test-muse-key", HeadersJSON: "[]"}
	first, err := service.cachedMuseAudioVoiceCatalog(context.Background(), channel, model.ChannelInterfaceMuse2APIAudio)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.cachedMuseAudioVoiceCatalog(context.Background(), channel, model.ChannelInterfaceMuse2APIAudio)
	if err != nil {
		t.Fatal(err)
	}
	if first.Count != 1 || second.Count != 1 || hits.Load() != 1 {
		t.Fatalf("first=%#v second=%#v hits=%d", first, second, hits.Load())
	}
}

func TestMuseAudioVoiceCatalogResolvesLogicalModelChannel(t *testing.T) {
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "true")
	t.Setenv("CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS", "")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		hits.Add(1)
		if request.URL.Path != "/v1/audio/voices" {
			t.Errorf("path = %q", request.URL.Path)
		}
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"object": "audio.voice.list",
			"count":  1,
			"data":   []map[string]any{{"id": "zh-snug-balcony", "name_zh": "暖阳阳台"}},
		})
	}))
	defer server.Close()

	svc, db := newChannelModelTestService(t)
	if err := db.AutoMigrate(&model.AdminAuditEvent{}); err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "voice-admin", Role: model.UserRoleAdmin}
	channel := model.ModelChannel{ID: "muse-logical-channel", Scope: model.ChannelScopeSystem, Enabled: true, Name: "Muse", BaseURL: server.URL, APIKey: "test-muse-key", HeadersJSON: "[]"}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	profile := DefaultModelCapabilityConfigForModel(string(model.ChannelInterfaceMuse2APIAudio), "muse-audio")
	rawProfile := mustEncodeModelCapabilityConfig(t, profile)
	channelModel := model.ChannelModel{
		ID: "cm-muse-audio", ChannelID: channel.ID, ModelKey: "muse-audio", ProviderModelKey: "muse-audio",
		DisplayName: "Muse Audio", Capability: "audio", Protocol: model.ChannelInterfaceMuse2APIAudio,
		CapabilityConfigJSON: rawProfile, BillingMode: "fixed_request", UnitPriceMicrocredits: 1_000_000,
		PriceConfigured: true, Enabled: true, PriceVersion: 1,
	}
	if err := db.Create(&channelModel).Error; err != nil {
		t.Fatal(err)
	}
	tier := model.ChannelModelPriceTier{
		ID: "tier-muse-audio", ChannelModelID: channelModel.ID, SelectorKey: "{}", SelectorJSON: "{}",
		Resolution: "*", BillingMode: "fixed_request", UnitPriceMicrocredits: 1_000_000,
		PriceConfigured: true, Enabled: true, PriceVersion: 1,
	}
	if err := db.Create(&tier).Error; err != nil {
		t.Fatal(err)
	}
	spec, err := CapabilitySpecFromModelCapabilityConfig(profile, "audio")
	if err != nil {
		t.Fatal(err)
	}
	logical, err := svc.SaveAdminLogicalModel(admin, "", LogicalModelRequest{
		Code: "muse-audio-pool", Name: "Muse Audio Pool", Capability: "audio", Enabled: true,
		PricePolicy: "channel", CapabilitySpec: spec,
		Routes: []LogicalRouteRequest{{ChannelModelID: channelModel.ID, Enabled: true, Priority: 100, Weight: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	user := &model.User{ID: "muse-voice-user", Username: "muse-voice-user", Role: model.UserRoleUser, Status: model.UserStatusActive}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}

	catalog, err := svc.MuseAudioVoiceCatalog(context.Background(), user, "managed", "muse-audio-pool", logical.ID)
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Count != 1 || catalog.Data[0].ID != "zh-snug-balcony" || hits.Load() != 1 {
		t.Fatalf("logical catalog=%#v hits=%d", catalog, hits.Load())
	}
}
