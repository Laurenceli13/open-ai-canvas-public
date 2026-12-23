package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestPerSecondReferenceImageFeeIsReservedQuotedAndCosted(t *testing.T) {
	svc, db, channel, channelModel, _ := newVideoTokenQuoteFixture(t)
	if err := db.Model(&model.ChannelModelPriceTier{}).Where("id = ?", "video-silent").Updates(map[string]any{
		"billing_mode":                                 "per_second",
		"unit_price_microcredits":                      1_000_000,
		"output_token_price_microcredits":              0,
		"reference_video_unit_price_microcredits":      2_000_000,
		"reference_image_unit_price_microcredits":      11_000_000,
		"cost_configured":                              true,
		"cost_unit_price_microcredits":                 3_000_000,
		"cost_reference_image_unit_price_microcredits": 6_000_000,
	}).Error; err != nil {
		t.Fatal(err)
	}
	intent := ModelRequestIntent{
		Capability: "video",
		Inputs:     map[string]int{"image": 2},
		Options:    map[string]any{"vquality": "720p", "size": "16:9", "videoSeconds": 5, "videoGenerateAudio": false},
	}
	order, err := svc.newBillingOrderWithPriceTier("quote-user", "task", "image-fee", channel.ID, channelModel.ModelKey, "video", "test", 5, tokenBillingEstimate{}, "", intent)
	if err != nil {
		t.Fatal(err)
	}
	// 5 秒 × 1 积分/秒 + 2 张 × 11 积分/张。
	if order.AmountMicrocredits != 27_000_000 || order.Quantity != 5 || order.UnitPriceMicrocredits != 1_000_000 {
		t.Fatalf("order = %#v", order)
	}
	if order.ReferenceImageCount != 2 || order.ReferenceImageUnitPriceMicrocredits != 11_000_000 {
		t.Fatalf("reference image snapshot = %#v", order)
	}
	if order.CostQuantity != 5 || order.CostReferenceImageCount != 2 || order.CostPricing.ReferenceImageUnitPriceMicrocredits != 6_000_000 {
		t.Fatalf("cost snapshot = %#v", order.BillingCostSnapshot)
	}
	order.Status = model.BillingStatusSettled
	cost, err := billingCreditCost(*order)
	if err != nil || cost == nil || *cost != 27_000_000 {
		t.Fatalf("billingCreditCost() = %v, %v; want 27000000", cost, err)
	}
	quote, err := svc.QuoteChannelModel(testGroupUserID(svc), ChannelModelQuoteRequest{ChannelID: channel.ID, ModelKey: channelModel.ModelKey, Intent: intent})
	if err != nil {
		t.Fatal(err)
	}
	if quote.AmountMicrocredits != 27_000_000 || quote.Quantity != 5 || quote.ReferenceImage == nil || *quote.ReferenceImage != (QuoteReferenceImage{Count: 2, UnitPriceMicrocredits: 11_000_000, AmountMicrocredits: 22_000_000}) {
		t.Fatalf("quote = %#v referenceImage = %#v", quote, quote.ReferenceImage)
	}
}

func TestReferenceImageFeeOnlyAppliesToVideoPerSecondTier(t *testing.T) {
	for _, test := range []struct {
		name       string
		capability string
		mode       string
		wantErr    bool
	}{
		{name: "video per second", capability: "video", mode: "per_second"},
		{name: "video fixed", capability: "video", mode: "fixed_request", wantErr: true},
		{name: "video token", capability: "video", mode: "token", wantErr: true},
		{name: "image per second", capability: "image", mode: "per_second", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := ChannelModelPriceTierRequest{
				BillingMode: test.mode, UnitPriceMicrocredits: 1, OutputTokenPriceMicrocredits: 1,
				ReferenceImageUnitPriceMicrocredits: 11_000_000, PriceConfigured: true,
			}
			err := validateChannelModelTierPricing(test.capability, model.ChannelInterfaceType("apimart-video"), test.mode, req)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateChannelModelTierPricing() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestReferenceImageCostIsRequiredWhenSaleFeeConfigured(t *testing.T) {
	tier := model.ChannelModelPriceTier{
		BillingMode: "per_second", UnitPriceMicrocredits: 1, ReferenceImageUnitPriceMicrocredits: 11_000_000,
		PriceConfigured: true, Enabled: true,
		CostPricing: model.CreditCostPricing{Configured: true, UnitPriceMicrocredits: 1},
	}
	if err := validateReferenceImageTierPrices([]model.ChannelModelPriceTier{tier}); err == nil || !strings.Contains(err.Error(), "成本") {
		t.Fatalf("missing reference image cost must be rejected, got %v", err)
	}
	tier.CostPricing.ReferenceImageUnitPriceMicrocredits = 6_000_000
	if err := validateReferenceImageTierPrices([]model.ChannelModelPriceTier{tier}); err != nil {
		t.Fatalf("configured reference image cost rejected: %v", err)
	}
}

func TestCatalogPublishesReferenceImageFeeForVideoPerSecondTier(t *testing.T) {
	svc, db, _, channelModel, _ := newVideoTokenQuoteFixture(t)
	if err := db.Model(&model.ChannelModelPriceTier{}).Where("channel_model_id = ?", channelModel.ID).Updates(map[string]any{
		"billing_mode":                            "per_second",
		"unit_price_microcredits":                 1_000_000,
		"output_token_price_microcredits":         0,
		"reference_image_unit_price_microcredits": 11_000_000,
	}).Error; err != nil {
		t.Fatal(err)
	}
	item, err := svc.repo.ChannelModelByKey(channelModel.ChannelID, channelModel.ModelKey)
	if err != nil {
		t.Fatal(err)
	}
	public, err := svc.sanitizeChannelModel(item)
	if err != nil {
		t.Fatal(err)
	}
	if len(public.PriceTiers) == 0 || public.PriceTiers[0].ReferenceImageUnitPriceMicrocredits != 11_000_000 {
		t.Fatalf("catalog price tiers = %#v", public.PriceTiers)
	}
}

func TestReferenceImageFeeChargesEveryInputImageWithReferenceVideo(t *testing.T) {
	svc, db, channel, channelModel, _ := newVideoTokenQuoteFixture(t)
	if err := db.Model(&model.ChannelModel{}).Where("id = ?", channelModel.ID).Update("reference_video_billing", true).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.ChannelModelPriceTier{}).Where("id = ?", "video-silent").Updates(map[string]any{
		"billing_mode":                                 "per_second",
		"unit_price_microcredits":                      5_600_002,
		"output_token_price_microcredits":              0,
		"reference_video_unit_price_microcredits":      5_600_002,
		"reference_image_unit_price_microcredits":      2_399_216,
		"cost_configured":                              true,
		"cost_unit_price_microcredits":                 3_500_001,
		"cost_reference_video_unit_price_microcredits": 3_500_001,
		"cost_reference_image_unit_price_microcredits": 1_499_510,
	}).Error; err != nil {
		t.Fatal(err)
	}
	intent := ModelRequestIntent{
		Capability:                "video",
		Inputs:                    map[string]int{"image": 7, "video": 1},
		ReferenceVideoDurationsMs: []int64{5_000},
		Options:                   map[string]any{"vquality": "720p", "size": "16:9", "videoSeconds": 5, "videoGenerateAudio": false},
	}
	quote, err := svc.QuoteChannelModel(testGroupUserID(svc), ChannelModelQuoteRequest{ChannelID: channel.ID, ModelKey: channelModel.ModelKey, Intent: intent})
	if err != nil {
		t.Fatal(err)
	}
	// 5 秒生成 + 5 秒参考视频 = 10 秒；7 张参考图片全部按张计费。
	const (
		secondsAmount   = 56_000_020
		referenceAmount = 16_794_512
		totalAmount     = secondsAmount + referenceAmount
		costSeconds     = 35_000_010
		costReference   = 10_496_570
		totalCostAmount = costSeconds + costReference
	)
	if quote.AmountMicrocredits != totalAmount || quote.Quantity != 10 || quote.ReferenceImage == nil ||
		*quote.ReferenceImage != (QuoteReferenceImage{Count: 7, UnitPriceMicrocredits: 2_399_216, AmountMicrocredits: referenceAmount}) {
		t.Fatalf("quote = %#v referenceImage = %#v", quote, quote.ReferenceImage)
	}
	order, err := svc.newBillingOrderWithPriceTier("quote-user", "task", "reference-images", channel.ID, channelModel.ModelKey, "video", "test", 5, tokenBillingEstimate{
		ReferenceVideos: referenceVideoUsage{Count: 1, RecordedMillis: 5_000, RecordedKnown: true},
	}, "", intent)
	if err != nil {
		t.Fatal(err)
	}
	if order.Quantity != 10 || order.AmountMicrocredits != totalAmount || order.ReferenceImageCount != 7 || order.CostQuantity != 10 || order.CostReferenceImageCount != 7 {
		t.Fatalf("order = %#v", order)
	}
	order.Status = model.BillingStatusSettled
	cost, err := billingCreditCost(*order)
	if err != nil || cost == nil || *cost != totalCostAmount {
		t.Fatalf("billingCreditCost() = %v, %v; want %d", cost, err, totalCostAmount)
	}
}
