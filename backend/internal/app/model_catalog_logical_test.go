package app

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestModelCatalogPublishesLogicalModelOnceAndHidesDirectRoutes(t *testing.T) {
	svc, db := newChannelModelTestService(t)
	if err := db.AutoMigrate(&model.AdminAuditEvent{}); err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	const agnesImageProtocol model.ChannelInterfaceType = "agnes-image"
	profile := DefaultModelCapabilityConfigForModel(string(agnesImageProtocol), "agnes-image-2.5-flash")
	rawProfile := mustEncodeModelCapabilityConfig(t, profile)
	routeIDs := make([]string, 0, 2)
	for _, suffix := range []string{"a", "b"} {
		channel := model.ModelChannel{ID: "channel-" + suffix, Scope: model.ChannelScopeSystem, Enabled: true, Name: "Agnes " + suffix, BaseURL: "https://example.invalid/v1", APIKey: "synthetic"}
		if err := db.Create(&channel).Error; err != nil {
			t.Fatal(err)
		}
		channelModel := model.ChannelModel{
			ID: "cm-" + suffix, ChannelID: channel.ID, ModelKey: "agnes-image-2.5-flash", DisplayName: "Agnes Image 2.5 Flash",
			Capability: "image", Protocol: agnesImageProtocol, CapabilityConfigJSON: rawProfile,
			BillingMode: "fixed_request", UnitPriceMicrocredits: 5_000_000, PriceConfigured: true, Enabled: true, PriceVersion: 1,
		}
		if err := db.Create(&channelModel).Error; err != nil {
			t.Fatal(err)
		}
		tier := model.ChannelModelPriceTier{
			ID: "tier-" + suffix, ChannelModelID: channelModel.ID, SelectorKey: "{}", SelectorJSON: "{}", Resolution: "*",
			BillingMode: "fixed_request", UnitPriceMicrocredits: 5_000_000, PriceConfigured: true, Enabled: true, PriceVersion: 1,
		}
		if err := db.Create(&tier).Error; err != nil {
			t.Fatal(err)
		}
		routeIDs = append(routeIDs, channelModel.ID)
	}
	_, err := svc.SaveAdminLogicalModel(admin, "", LogicalModelRequest{
		Code: "agnes-image-2.5-flash", Name: "Agnes Image 2.5 Flash", Capability: "image", Enabled: true,
		PricePolicy: "channel",
		Routes: []LogicalRouteRequest{
			{ChannelModelID: routeIDs[0], Enabled: true, Priority: 100, Weight: 1},
			{ChannelModelID: routeIDs[1], Enabled: true, Priority: 100, Weight: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	catalog, err := svc.ModelCatalog(testGroupAccess(svc), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Models) != 1 || catalog.Models[0].Code != "agnes-image-2.5-flash" {
		t.Fatalf("logical models = %#v", catalog.Models)
	}
	if catalog.Models[0].Protocol != agnesImageProtocol {
		t.Fatalf("logical model protocol = %q", catalog.Models[0].Protocol)
	}
	if len(catalog.Channels) != 0 {
		t.Fatalf("direct duplicate channels were not hidden: %#v", catalog.Channels)
	}
}

func TestExplicitLogicalModelRoutesWhenFrontendModelsFlagIsOff(t *testing.T) {
	svc, _, _, _ := creationTestService(t)
	admin := &model.User{ID: "admin", Role: model.UserRoleAdmin}
	spec, err := CapabilitySpecFromModelCapabilityConfig(DefaultModelCapabilityConfigForModel(string(model.ChannelInterfaceChatCompletion), "text-test"), "text")
	if err != nil {
		t.Fatal(err)
	}
	logical, err := svc.SaveAdminLogicalModel(admin, "", LogicalModelRequest{
		Code: "pooled-text", Name: "Pooled Text", Capability: "text", Enabled: true, PricePolicy: "channel",
		CapabilitySpec: spec, Routes: []LogicalRouteRequest{{ChannelModelID: "cm", Enabled: true, Priority: 100, Weight: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Frontend models flag is intentionally false: explicit logicalModelId must still
	// use the existing routed task path instead of falling back to a mismatch error.
	routed, input, err := svc.resolveTaskModelSelection("user", map[string]any{
		"mode": "text", "prompt": "hello", "config": map[string]any{"model": "text-test"},
	}, logical.ID, "canvas_text", "text", false)
	if err != nil {
		t.Fatal(err)
	}
	if routed == nil || routed.ChannelModel.ID != "cm" {
		t.Fatalf("routed = %#v", routed)
	}
	config, _ := input["config"].(map[string]any)
	if config["channelId"] != "channel" || config["channelModelKey"] != "text-test" {
		t.Fatalf("routed config = %#v", config)
	}
}
