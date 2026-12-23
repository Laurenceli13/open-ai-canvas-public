package app

import (
	"encoding/json"
	"fmt"
	"testing"

	"yingce/backend/internal/model"

	"gorm.io/gorm"
)

func newKlingV26GuardFixture(t *testing.T) (*Service, *gorm.DB, model.ModelChannel, model.ChannelModel) {
	t.Helper()
	profile := DefaultModelCapabilityConfigForModel("apimart-video", "kling-v2-6")
	tier := func(id, selector string, price int64) model.ChannelModelPriceTier {
		return model.ChannelModelPriceTier{
			ID: id, SelectorKey: selector, SelectorJSON: selector, ProviderModelKey: "kling-v2-6",
			Resolution: "720p", BillingMode: "per_second", UnitPriceMicrocredits: price,
			PriceConfigured: true, Enabled: true,
		}
	}
	svc, db, channel, channelModel := createSystemChannelSelectionFixture(t, "video", model.ChannelInterfaceType("apimart-video"), profile, []model.ChannelModelPriceTier{
		tier("kling-silent", `{"vquality":"720p","videoGenerateAudio":"false"}`, 41_000_000),
		tier("kling-two-frames", `{"vquality":"720p","imageCount":"2","videoGenerateAudio":"false"}`, 69_000_000),
		tier("kling-audio", `{"vquality":"720p","videoGenerateAudio":"true"}`, 137_000_000),
	})
	if err := db.Model(&model.ChannelModel{}).Where("id = ?", channelModel.ID).Updates(map[string]any{
		"model_key": "kling-v2-6", "provider_model_key": "kling-v2-6",
	}).Error; err != nil {
		t.Fatal(err)
	}
	channelModel.ModelKey = "kling-v2-6"
	channelModel.ProviderModelKey = "kling-v2-6"
	return svc, db, channel, channelModel
}

func klingV26Intent(imageCount int, audio bool) ModelRequestIntent {
	options := map[string]any{"vquality": "720p", "size": "16:9", "videoSeconds": 5}
	if audio {
		options["videoGenerateAudio"] = true
	}
	return ModelRequestIntent{Capability: "video", Inputs: map[string]int{"image": imageCount}, Options: options}
}

func TestKlingV26QuoteForcesSilentTierForTwoImages(t *testing.T) {
	for _, test := range []struct {
		name       string
		images     int
		audio      bool
		wantTier   string
		wantAmount int64
	}{
		{name: "two images audio true", images: 2, audio: true, wantTier: "kling-two-frames", wantAmount: 345_000_000},
		{name: "two images audio false", images: 2, audio: false, wantTier: "kling-two-frames", wantAmount: 345_000_000},
		{name: "one image audio true", images: 1, audio: true, wantTier: "kling-audio", wantAmount: 685_000_000},
		{name: "text audio true", images: 0, audio: true, wantTier: "kling-audio", wantAmount: 685_000_000},
	} {
		t.Run(test.name, func(t *testing.T) {
			svc, _, channel, channelModel := newKlingV26GuardFixture(t)
			quote, err := svc.QuoteChannelModel(testGroupUserID(svc), ChannelModelQuoteRequest{
				ChannelID: channel.ID, ModelKey: channelModel.ModelKey, Intent: klingV26Intent(test.images, test.audio),
			})
			if err != nil {
				t.Fatalf("QuoteChannelModel() error = %v", err)
			}
			if quote.AmountMicrocredits != test.wantAmount || quote.Quantity != 5 {
				t.Fatalf("quote = %#v, want amount %d and quantity 5", quote, test.wantAmount)
			}
			_, resolved, err := svc.resolveTaskModelSelection(testGroupUserID(svc), map[string]any{
				"mode": "video",
				"config": map[string]any{
					"channelId": channel.ID, "model": channelModel.ModelKey,
					"size": "16:9", "vquality": "720p", "videoSeconds": "5", "videoGenerateAudio": true,
				},
				"capabilityOptions": map[string]any{
					"size": "16:9", "vquality": "720p", "videoSeconds": 5, "videoGenerateAudio": true,
				},
				"referenceImages": repeatKlingV26Images(test.images),
			}, "", "canvas_video", "", false)
			if err != nil {
				t.Fatalf("resolveTaskModelSelection() error = %v", err)
			}
			config := resolved["config"].(map[string]any)
			if config["priceTierId"] != test.wantTier {
				t.Fatalf("priceTierId = %#v, want %s", config["priceTierId"], test.wantTier)
			}
			wantAudio := "false"
			if test.images <= 1 && test.audio {
				wantAudio = "true"
			}
			if got := fmt.Sprint(config["videoGenerateAudio"]); got != wantAudio {
				t.Fatalf("videoGenerateAudio = %#v, want %s", config["videoGenerateAudio"], wantAudio)
			}
		})
	}
}

func TestKlingV26LogicalQuoteAndTaskKeepFrameAudioInSync(t *testing.T) {
	svc, db, channel, channelModel := newKlingV26GuardFixture(t)
	profile := DefaultModelCapabilityConfigForModel("apimart-video", "kling-v2-6")
	spec, err := CapabilitySpecFromModelCapabilityConfig(profile, "video")
	if err != nil {
		t.Fatal(err)
	}
	specJSON, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	logical := model.LogicalModel{
		ID: "logical-kling-v26", Code: "kling-v26", Name: "Kling 2.6", Capability: "video", Enabled: true,
		ActiveRevisionID: "revision-kling-v26", PricePolicy: "channel", BillingMode: "per_second",
	}
	revision := model.LogicalModelRevision{
		ID: logical.ActiveRevisionID, LogicalModelID: logical.ID, Version: 1,
		CapabilitySpecJSON: string(specJSON),
		DefaultOptionsJSON: `{"vquality":"720p","size":"16:9","videoSeconds":5,"videoGenerateAudio":false}`,
	}
	route := model.LogicalModelRoute{
		ID: "route-kling-v26", LogicalModelRevisionID: revision.ID, ChannelModelID: channelModel.ID,
		Enabled: true, Priority: 1, Weight: 1,
	}
	for _, row := range []any{&logical, &revision, &route} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}

	quote, err := svc.QuoteLogicalModel(testGroupUserID(svc), logical.ID, klingV26Intent(2, true))
	if err != nil {
		t.Fatalf("QuoteLogicalModel() error = %v", err)
	}
	if quote.AmountMicrocredits != 345_000_000 || quote.Quantity != 5 {
		t.Fatalf("logical quote = %#v, want 345000000 for 5 seconds", quote)
	}

	input := map[string]any{
		"mode": "video",
		"config": map[string]any{
			"size": "16:9", "vquality": "720p", "videoSeconds": "5", "videoGenerateAudio": true,
		},
		"capabilityOptions": map[string]any{
			"size": "16:9", "vquality": "720p", "videoSeconds": 5, "videoGenerateAudio": true,
		},
		"referenceImages": repeatKlingV26Images(2),
	}
	routed, resolved, err := svc.resolveTaskModelSelection(testGroupUserID(svc), input, logical.ID, "canvas_video", "", true)
	if err != nil {
		t.Fatalf("resolveTaskModelSelection() error = %v", err)
	}
	if routed == nil || routed.Intent.Options["videoGenerateAudio"] != false {
		t.Fatalf("routed intent = %#v, want silent", routed)
	}
	config := resolved["config"].(map[string]any)
	if config["channelId"] != channel.ID || config["priceTierId"] != "kling-two-frames" || config["videoGenerateAudio"] != "false" {
		t.Fatalf("resolved config = %#v", config)
	}
	if options := resolved["capabilityOptions"].(map[string]any); options["videoGenerateAudio"] != false {
		t.Fatalf("capabilityOptions = %#v, want silent", options)
	}
}

func repeatKlingV26Images(count int) []any {
	images := make([]any, count)
	for index := range images {
		images[index] = map[string]any{"id": "image-" + string(rune('a'+index)), "storageKey": "resource:image"}
	}
	return images
}
