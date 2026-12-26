package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/model"

	"gorm.io/gorm"
)

func TestAudioCharacterIntentUsesTrimmedUnicodeCount(t *testing.T) {
	intent := ModelRequestIntentFromTaskInput(map[string]any{
		"mode":   "audio",
		"prompt": "  你好🙂  ",
		"config": map[string]any{"audioVoice": "tencent:402000"},
	}, "canvas_audio", "")
	if intent.AudioCharacters != 3 {
		t.Fatalf("audio characters = %d, want 3", intent.AudioCharacters)
	}
	if got := skuSelectorForIntent(intent, model.ChannelInterfaceTencentTTS)["audioVoiceTier"]; got != "super_natural_2" {
		t.Fatalf("audio voice tier = %q, want super_natural_2", got)
	}
}

func TestAudioVoiceTierSelectorMatchesTencentCatalog(t *testing.T) {
	modelWithTiers := model.ChannelModel{Protocol: model.ChannelInterfaceTencentTTS, PriceTiers: []model.ChannelModelPriceTier{
		{ID: "premium", SelectorJSON: `{"audioVoiceTier":"premium"}`, Enabled: true, PriceConfigured: true},
		{ID: "large", SelectorJSON: `{"audioVoiceTier":"large_model"}`, Enabled: true, PriceConfigured: true},
		{ID: "super1", SelectorJSON: `{"audioVoiceTier":"super_natural_1"}`, Enabled: true, PriceConfigured: true},
		{ID: "super2", SelectorJSON: `{"audioVoiceTier":"super_natural_2"}`, Enabled: true, PriceConfigured: true},
		{ID: "clone", SelectorJSON: `{"audioVoiceTier":"clone_2"}`, Enabled: true, PriceConfigured: true},
		{ID: "default", SelectorJSON: `{}`, Enabled: true, PriceConfigured: true},
	}}
	for voice, want := range map[string]string{
		"tencent:101001":            "premium",
		"tencent:501000":            "large",
		"tencent:502001":            "super1",
		"tencent:402000":            "super2",
		"tencent:200000400":         "clone",
		"tencent:200000400:WCHN-1":  "clone",
		"tencent:999999":            "default",
		"custom-unknown-tencent-id": "default",
	} {
		intent := ModelRequestIntent{Capability: "audio", Options: map[string]any{"audioVoice": voice}}
		matched := channelModelPriceTierForIntent(modelWithTiers, intent)
		if matched == nil || matched.ID != want {
			t.Fatalf("voice %q: matched tier = %#v, want %s", voice, matched, want)
		}
	}
}

func TestAudioVoiceTierSelectorNormalizesHyphensAndRejectsUnknownValues(t *testing.T) {
	selector, _, _, err := normalizeChannelModelTierSelector("audio", ChannelModelPriceTierRequest{
		Selector: map[string]string{"audioVoiceTier": "super-natural-2"},
	})
	if err != nil || selector["audioVoiceTier"] != "super_natural_2" {
		t.Fatalf("normalized selector = %#v, err = %v", selector, err)
	}
	if alias, _, _, err := normalizeChannelModelTierSelector("audio", ChannelModelPriceTierRequest{
		Selector: map[string]string{"audioVoiceTier": "supernatural-2.0"},
	}); err != nil || alias["audioVoiceTier"] != "super_natural_2" {
		t.Fatalf("aliased selector = %#v, err = %v", alias, err)
	}
	if wildcard, _, _, err := normalizeChannelModelTierSelector("audio", ChannelModelPriceTierRequest{
		Selector: map[string]string{"audioVoiceTier": "*"},
	}); err != nil || len(wildcard) != 0 {
		t.Fatalf("wildcard selector = %#v, err = %v", wildcard, err)
	}
	if _, _, _, err := normalizeChannelModelTierSelector("audio", ChannelModelPriceTierRequest{
		Selector: map[string]string{"audioVoiceTier": "unknown"},
	}); err == nil {
		t.Fatal("unknown audio voice tier accepted")
	}
}

func TestPerCharacterBillingQuoteCostAndTierBypassProtection(t *testing.T) {
	svc, db, channel, channelModel := newAudioCharacterQuoteFixture(t)
	intent := ModelRequestIntent{
		Capability:      "audio",
		Options:         map[string]any{"audioVoice": "tencent:402000"},
		AudioCharacters: 150,
	}
	quote, err := svc.QuoteChannelModel("quote-user", ChannelModelQuoteRequest{
		ChannelID: channel.ID,
		ModelKey:  channelModel.ModelKey,
		Intent:    intent,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 62,500 microcredits/character × 150 characters = 9,375,000 microcredits (9.375 credits).
	if quote.BillingMode != "per_character" || quote.Quantity != 150 || quote.AmountMicrocredits != 9_375_000 {
		t.Fatalf("quote = %#v, want per_character 150 chars / 9375000 microcredits", quote)
	}

	order, err := svc.newBillingOrderWithPriceTier("quote-user", "task", "character-cost", channel.ID, channelModel.ModelKey, "audio", "test", 1, tokenBillingEstimate{}, "", intent)
	if err != nil {
		t.Fatal(err)
	}
	if order.Quantity != 150 || order.AmountMicrocredits != 9_375_000 || order.CostQuantity != 150 || order.CostPricing.UnitPriceMicrocredits != 12_500 {
		t.Fatalf("order = %#v, want exact character quantity and cost snapshot", order)
	}
	account := model.CreditAccount{ID: model.PersonalCreditAccountID("quote-user"), Kind: model.CreditAccountPersonal, UserID: "quote-user", AvailableMicrocredits: 10_000_000}
	if err := db.Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.ReserveBillingOrder(order); err != nil {
		t.Fatal(err)
	}
	if err := svc.repo.SettleBillingOrder(order.ID, ""); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&account, "id = ?", account.ID).Error; err != nil {
		t.Fatal(err)
	}
	if account.AvailableMicrocredits != 625_000 || account.ReservedMicrocredits != 0 {
		t.Fatalf("account after settlement = %#v, want available=625000 reserved=0", account)
	}
	order.Status = model.BillingStatusSettled
	cost, err := billingCreditCost(*order)
	if err != nil || cost == nil || *cost != 1_875_000 {
		t.Fatalf("billing cost = %v, err = %v; want 1875000", cost, err)
	}

	// A client cannot force the cheaper premium tier for a super-natural voice.
	if _, err := svc.newBillingOrderWithPriceTier("quote-user", "task", "tier-bypass", channel.ID, channelModel.ModelKey, "audio", "test", 1, tokenBillingEstimate{}, "tier-premium", intent); err == nil || !strings.Contains(err.Error(), "价格档与实际请求规格不一致") {
		t.Fatalf("tier bypass error = %v", err)
	}
}

func TestTaskBillingOrderUsesPromptCharacterCount(t *testing.T) {
	svc, db, channel, channelModel := newAudioCharacterQuoteFixture(t)
	if err := db.Create(&model.SystemSetting{Key: featureAvailabilitySettingKey, ValueJSON: `{"creditsEnabled":true}`}).Error; err != nil {
		t.Fatal(err)
	}
	task := &model.Task{ID: "audio-task", UserID: "quote-user", Type: "canvas_audio", Operation: "audio", Model: channelModel.ModelKey}
	input := map[string]any{
		"mode":   "audio",
		"prompt": "  你好🙂  ",
		"config": map[string]any{
			"channelId":   channel.ID,
			"model":       channelModel.ModelKey,
			"audioVoice":  "tencent:402000",
			"priceTierId": "tier-super2",
		},
	}
	order, err := svc.taskBillingOrder("quote-user", task, input)
	if err != nil {
		t.Fatal(err)
	}
	if order == nil || order.BillingMode != "per_character" || order.Quantity != 3 || order.AmountMicrocredits != 187_500 {
		t.Fatalf("task billing order = %#v, want 3 chars / 187500 microcredits", order)
	}
}

func TestOfficialTextOnlyAudioAdmissionRejectsUnsupportedModes(t *testing.T) {
	svc := &Service{}
	for _, interfaceType := range []string{"tencent-tts", "aliyun-cosyvoice"} {
		for _, input := range []map[string]any{
			{"mode": "audio", "prompt": "你好", "config": map[string]any{"interfaceType": interfaceType, "audioMode": "unified_edit"}},
			{"mode": "audio", "prompt": "你好", "config": map[string]any{"interfaceType": interfaceType}, "referenceAudios": []any{map[string]any{"url": "https://example.com/a.mp3"}}},
		} {
			if err := svc.ValidateTaskCapability(input); err == nil || !strings.Contains(err.Error(), "仅支持文本朗读") {
				t.Fatalf("%s unsupported mode error = %v", interfaceType, err)
			}
		}
	}
	if err := svc.ValidateTaskCapability(map[string]any{
		"mode": "audio", "prompt": "你好",
		"config": map[string]any{"interfaceType": "doubao-streaming-tts", "audioMode": "unified_edit"},
	}); err != nil {
		t.Fatalf("Doubao unified edit rejected: %v", err)
	}
}

func TestCharacterBillingOnlyAcceptsOfficialAudioProtocols(t *testing.T) {
	for _, protocol := range []model.ChannelInterfaceType{model.ChannelInterfaceTencentTTS, model.ChannelInterfaceAliyunCosyVoice, model.ChannelInterfaceDoubaoStreamingTTS} {
		if !ValidateChannelModelPrice("per_character", "audio", protocol, 1, 0, 0, 0, 0) {
			t.Fatalf("%s per_character rejected", protocol)
		}
		if err := validateChannelModelTierPricing("audio", protocol, "per_character", ChannelModelPriceTierRequest{UnitPriceMicrocredits: 1}); err != nil {
			t.Fatalf("%s per_character validation error = %v", protocol, err)
		}
	}
	if ValidateChannelModelPrice("per_character", "audio", model.ChannelInterfaceOpenAIAudio, 1, 0, 0, 0, 0) {
		t.Fatal("non-official audio protocol accepted per_character")
	}
	if !ValidateLogicalModelPrice("unified", "per_character", 1, 0, 0, 0, 0) {
		t.Fatal("unified logical audio model rejected per_character")
	}
	if err := validateChannelModelTierPricing("audio", model.ChannelInterfaceOpenAIAudio, "per_character", ChannelModelPriceTierRequest{UnitPriceMicrocredits: 1}); err == nil {
		t.Fatal("non-official audio protocol passed tier validation")
	}
}

func newAudioCharacterQuoteFixture(t *testing.T) (*Service, *gorm.DB, model.ModelChannel, model.ChannelModel) {
	t.Helper()
	svc, db := newChannelModelTestService(t)
	ensureTestUsers(t, db, "quote-user")
	if err := db.AutoMigrate(&model.CreditAccount{}, &model.CreditLedgerEntry{}, &model.BillingOrder{}); err != nil {
		t.Fatal(err)
	}
	channel := model.ModelChannel{ID: "audio-channel", Scope: model.ChannelScopeSystem, Name: "Tencent TTS", Enabled: true}
	channelModel := model.ChannelModel{
		ID: "audio-model", ChannelID: channel.ID, ModelKey: "tencent-tts", ProviderModelKey: "tencent-tts",
		Capability: "audio", Protocol: model.ChannelInterfaceTencentTTS, BillingMode: "per_character",
		UnitPriceMicrocredits: 62_500, PriceConfigured: true, Enabled: true,
	}
	tiers := []model.ChannelModelPriceTier{
		{
			ID: "tier-premium", ChannelModelID: channelModel.ID, SelectorKey: `{"audioVoiceTier":"premium"}`, SelectorJSON: `{"audioVoiceTier":"premium"}`,
			BillingMode: "per_character", UnitPriceMicrocredits: 15_000, PriceConfigured: true, Enabled: true,
			CostPricing: model.CreditCostPricing{Configured: true, UnitPriceMicrocredits: 3_000},
		},
		{
			ID: "tier-super2", ChannelModelID: channelModel.ID, SelectorKey: `{"audioVoiceTier":"super_natural_2"}`, SelectorJSON: `{"audioVoiceTier":"super_natural_2"}`,
			BillingMode: "per_character", UnitPriceMicrocredits: 62_500, PriceConfigured: true, Enabled: true,
			CostPricing: model.CreditCostPricing{Configured: true, UnitPriceMicrocredits: 12_500},
		},
		{
			ID: "tier-default", ChannelModelID: channelModel.ID, SelectorKey: `{}`, SelectorJSON: `{}`,
			BillingMode: "per_character", UnitPriceMicrocredits: 325_000, PriceConfigured: true, Enabled: true,
			CostPricing: model.CreditCostPricing{Configured: true, UnitPriceMicrocredits: 65_000},
		},
	}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&channelModel).Error; err != nil {
		t.Fatal(err)
	}
	for index := range tiers {
		if err := db.Create(&tiers[index]).Error; err != nil {
			t.Fatal(err)
		}
	}
	return svc, db, channel, channelModel
}
