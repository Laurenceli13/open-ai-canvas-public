package app

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestImageResolutionFromSizeSupportsSeedream15k(t *testing.T) {
	cases := map[string]string{
		"1024x1024": "1k",
		"1424x800":  "1k",
		"1536x1536": "1.5k",
		"2048x1152": "1.5k",
		"2352x1008": "1.5k",
		"2048x2048": "2k",
		"2816x1584": "2k",
		"3840x2160": "4k",
	}
	for size, want := range cases {
		if got := imageResolutionFromSize(size); got != want {
			t.Fatalf("imageResolutionFromSize(%q) = %q, want %q", size, got, want)
		}
	}
}

func TestNormalizeImagePriceQualityKeepsSeedream15k(t *testing.T) {
	if got := normalizeImagePriceQuality("", "1536x1536"); got != "1.5k" {
		t.Fatalf("normalizeImagePriceQuality(1536x1536) = %q, want 1.5k", got)
	}
	if got := normalizeImagePriceQuality("1.5k", ""); got != "1.5k" {
		t.Fatalf("normalizeImagePriceQuality(1.5k) = %q, want 1.5k", got)
	}
}

func TestIsImageResolutionTierAccepts15k(t *testing.T) {
	if !isImageResolutionTier("1.5K") {
		t.Fatal("isImageResolutionTier(1.5K) = false, want true")
	}
}

func TestMatchSKUSelectorMatchesSeedream15kFallback(t *testing.T) {
	// 只配置了 1K / 2K 的存量价格档，仍应命中 1.5K 请求。
	for _, expected := range []string{"1k", "2k"} {
		tier := map[string]string{"imageResolution": expected}
		requested := map[string]string{"imageResolution": "1.5k"}
		matched, _ := matchSKUSelector(tier, requested)
		if !matched {
			t.Fatalf("matchSKUSelector(%v, 1.5k) = false, want true", tier)
		}
	}
	// 精确命中 1.5K 档，且 4K 档不参与回退。
	if matched, _ := matchSKUSelector(map[string]string{"imageResolution": "1.5k"}, map[string]string{"imageResolution": "1.5k"}); !matched {
		t.Fatal("exact 1.5k selector should match")
	}
	if matched, _ := matchSKUSelector(map[string]string{"imageResolution": "4k"}, map[string]string{"imageResolution": "1.5k"}); matched {
		t.Fatal("4k selector must not fall back to 1.5k")
	}
}

func TestMatchSKUSelectorMatchesSeedreamLayer15kAt1kPrice(t *testing.T) {
	requested := map[string]string{"layerDecomposition": "true", "layerSize": "1.5K"}
	if matched, _ := matchSKUSelector(map[string]string{"layerDecomposition": "true", "layerSize": "1K"}, requested); !matched {
		t.Fatal("1.5K layer size should reuse the 1K price tier")
	}
	if matched, _ := matchSKUSelector(map[string]string{"layerDecomposition": "true", "layerSize": "2K"}, requested); matched {
		t.Fatal("1.5K layer size must not fall back to the 2K price tier")
	}

	channelModel := model.ChannelModel{PriceTiers: []model.ChannelModelPriceTier{
		{ID: "layer-1k", SelectorJSON: `{"layerDecomposition":"true","layerSize":"1K"}`, Enabled: true, PriceConfigured: true},
		{ID: "layer-2k", SelectorJSON: `{"layerDecomposition":"true","layerSize":"2K"}`, Enabled: true, PriceConfigured: true},
	}}
	intent := ModelRequestIntent{Capability: "image", Options: map[string]any{"layerDecomposition": true, "layerSize": "1.5K"}}
	if tier := channelModelPriceTierForIntent(channelModel, intent); tier == nil || tier.ID != "layer-1k" {
		t.Fatalf("1.5K layer price tier = %#v, want layer-1k", tier)
	}
	if !channelModelHasCompatiblePriceTier(channelModel, intent) {
		t.Fatal("1.5K layer decomposition should be selectable when a 1K tier exists")
	}

	channelModel.PriceTiers = append(channelModel.PriceTiers, model.ChannelModelPriceTier{
		ID: "layer-15k", SelectorJSON: `{"layerDecomposition":"true","layerSize":"1.5K"}`, Enabled: true, PriceConfigured: true,
	})
	if tier := channelModelPriceTierForIntent(channelModel, intent); tier == nil || tier.ID != "layer-15k" {
		t.Fatalf("exact 1.5K layer tier = %#v, want layer-15k", tier)
	}
}

func TestVideoPriceSelectorDefaultsToTextToVideo(t *testing.T) {
	selector := skuSelectorForIntent(ModelRequestIntent{
		Capability: "video",
		Inputs:     map[string]int{},
		Options:    map[string]any{"vquality": "1080p", "videoSeconds": 5},
	})
	if selector["operation"] != "text_to_video" {
		t.Fatalf("video operation selector = %q, want text_to_video", selector["operation"])
	}
	if matched, _ := matchSKUSelector(map[string]string{"operation": "text_to_video", "vquality": "1080p"}, selector); !matched {
		t.Fatalf("default text-to-video selector did not match: %#v", selector)
	}
}
