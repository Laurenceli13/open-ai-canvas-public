package app

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestChannelModelDefaultOptionsOmitUnsupportedVideoDimensions(t *testing.T) {
	profile := DefaultModelCapabilityConfigForModel("apimart-video", "MiniMax-H3-Regeneration")
	spec, err := CapabilitySpecFromModelCapabilityConfig(profile, "video")
	if err != nil {
		t.Fatal(err)
	}
	channelModel := model.ChannelModel{PriceTiers: []model.ChannelModelPriceTier{{
		Resolution: "*", Enabled: true, PriceConfigured: true,
	}}}
	defaults, err := channelModelDefaultOptions(channelModel, spec, profile)
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := defaults["videoSeconds"]; exists {
		t.Fatalf("defaults = %#v, duration must be omitted", defaults)
	}
	if _, exists := defaults["vquality"]; exists {
		t.Fatalf("defaults = %#v, resolution must be omitted", defaults)
	}
	if _, exists := defaults["size"]; exists {
		t.Fatalf("defaults = %#v, ratio must be omitted", defaults)
	}
}
