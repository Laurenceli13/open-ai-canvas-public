package app

import (
	"context"
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestMetasoChannelModelCatalogUsesKnownModels(t *testing.T) {
	svc := &Service{}
	models, err := svc.FetchChannelModelCatalog(context.Background(), &model.User{ID: "admin"}, ChannelModelsRequest{
		BaseURL:   "https://metaso.cn",
		APIKey:    "synthetic",
		APIFormat: "minimax",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != "MiniMax-H3" {
		t.Fatalf("METASO static catalog = %#v", models)
	}
}

func TestChannelModelDirectoryDefaultsAndCustomNames(t *testing.T) {
	svc, db := newChannelModelTestService(t)
	channel := model.ModelChannel{ID: "directory-defaults", Scope: model.ChannelScopeSystem, Enabled: true, Name: "Test", BaseURL: "https://example.invalid/v1", APIKey: "synthetic", ModelsJSON: `[]`}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	enabled := true
	request := ChannelModelRequest{
		ModelKey: "product", ProviderModelKey: "upstream", Capability: "text", Protocol: string(model.ChannelInterfaceChatCompletion),
		CapabilityConfig: DefaultModelCapabilityConfigForModel(string(model.ChannelInterfaceChatCompletion), "upstream"),
		PriceTiers:       []ChannelModelPriceTierRequest{{BillingMode: "fixed_request", PriceConfigured: true, Enabled: &enabled}},
		Enabled:          &enabled,
	}
	saved, err := svc.SaveAdminChannelModel(admin, channel.ID, "", request)
	if err != nil {
		t.Fatal(err)
	}
	if saved.DisplayName != "未分类" {
		t.Fatalf("default group = %q", saved.DisplayName)
	}
	public, err := svc.sanitizeChannelModel(saved)
	if err != nil || public.ChannelLabel != "product" {
		t.Fatalf("default second-level label = %q, %v", public.ChannelLabel, err)
	}
	request.DisplayName, request.ChannelLabel = "product", "自定义渠道"
	request.ExpectedUpdatedAt, request.ExpectedPriceVersion = saved.UpdatedAt, saved.PriceVersion
	saved, err = svc.SaveAdminChannelModel(admin, channel.ID, saved.ID, request)
	if err != nil || saved.DisplayName != "product" || saved.ChannelLabel != "自定义渠道" {
		t.Fatalf("custom names = %#v, %v", saved, err)
	}
	// 默认名称无需写入较短的 channel_label 列，允许跟随超过 80 字的上游 ID。
	request.DisplayName = "未分类"
	request.ProviderModelKey = strings.Repeat("a", 100)
	request.ChannelLabel = request.ProviderModelKey
	request.ExpectedUpdatedAt, request.ExpectedPriceVersion = saved.UpdatedAt, saved.PriceVersion
	saved, err = svc.SaveAdminChannelModel(admin, channel.ID, saved.ID, request)
	if err != nil {
		t.Fatal(err)
	}
	public, err = svc.sanitizeChannelModel(saved)
	if err != nil || public.ChannelLabel != request.ModelKey || saved.ChannelLabel != "" {
		t.Fatalf("long default label = %q, %v", public.ChannelLabel, err)
	}
}

func TestChannelModelDirectoryDefaultsBrandIcons(t *testing.T) {
	if got := defaultChannelModelIcon(&model.ModelChannel{APIFormat: "agnes", BaseURL: "https://apihub.agnes-ai.com"}, "agnes-2.5-flash"); got != "AgnesAI" {
		t.Fatalf("Agnes icon = %q", got)
	}
	if got := defaultChannelModelIcon(&model.ModelChannel{APIFormat: "minimax", BaseURL: "https://metaso.cn"}, "MiniMax-H3-Max"); got != "Minimax" {
		t.Fatalf("MiniMax icon = %q", got)
	}
	if got := defaultChannelModelIcon(&model.ModelChannel{APIFormat: "openai", BaseURL: "https://example.com"}, "model-a"); got != "" {
		t.Fatalf("unrelated icon = %q", got)
	}
}
