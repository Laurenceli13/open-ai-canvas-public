package database

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"yingce/backend/internal/model"
)

func newAudioVoiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "audio-voice.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}

func TestMigrateAudioVoiceSeedsCharacterPricesAndCloneTiers(t *testing.T) {
	db := newAudioVoiceTestDB(t)
	if err := db.AutoMigrate(&model.ModelChannel{}, &model.ChannelModel{}, &model.ChannelModelPriceTier{}, &model.VoiceProfile{}, &model.AudioVoiceCloneTask{}, &model.AudioVoiceCatalogVersion{}); err != nil {
		t.Fatal(err)
	}
	channel := model.ModelChannel{ID: "channel-tts", Scope: model.ChannelScopeSystem, Name: "Tencent", Enabled: true}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	item := model.ChannelModel{ID: "model-tts", ChannelID: channel.ID, ModelKey: "tencent-tts", ProviderModelKey: "tencent-tts", Capability: "audio", Protocol: model.ChannelInterfaceTencentTTS, Enabled: true}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}
	defaultTier := model.ChannelModelPriceTier{ID: "default-tier", ChannelModelID: item.ID, SelectorKey: "{}", SelectorJSON: "{}", BillingMode: "fixed_request", UnitPriceMicrocredits: 1_000_000, PriceConfigured: true, Enabled: true, PriceVersion: 1}
	if err := db.Create(&defaultTier).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateAudioVoice(db); err != nil {
		t.Fatal(err)
	}
	var tiers []model.ChannelModelPriceTier
	if err := db.Where("channel_model_id = ?", item.ID).Order("selector_key").Find(&tiers).Error; err != nil {
		t.Fatal(err)
	}
	if len(tiers) != 9 {
		t.Fatalf("tencent tiers = %d, want default + 7 voice tiers + clone", len(tiers))
	}
	find := func(selector string) model.ChannelModelPriceTier {
		t.Helper()
		for _, tier := range tiers {
			if tier.SelectorKey == selector {
				return tier
			}
		}
		t.Fatalf("missing tier %s", selector)
		return model.ChannelModelPriceTier{}
	}
	super2 := find(`{"audioVoiceTier":"super_natural_2"}`)
	if super2.BillingMode != "per_character" || super2.UnitPriceMicrocredits != 62_500 || super2.CostPricing.UnitPriceMicrocredits != 12_500 {
		t.Fatalf("super natural 2 tier = %#v", super2)
	}
	if sale, cost := super2.UnitPriceMicrocredits, super2.CostPricing.UnitPriceMicrocredits; cost <= 0 || sale != cost*5 {
		t.Fatalf("margin mismatch: cost=%d sale=%d", cost, sale)
	}
	for _, tier := range tiers {
		if tier.BillingMode == "per_character" && (tier.CostPricing.UnitPriceMicrocredits <= 0 || tier.UnitPriceMicrocredits != tier.CostPricing.UnitPriceMicrocredits*5) {
			t.Fatalf("character tier %s margin mismatch: cost=%d sale=%d", tier.SelectorKey, tier.CostPricing.UnitPriceMicrocredits, tier.UnitPriceMicrocredits)
		}
	}
	clone := find(`{"operation":"voice_clone"}`)
	if clone.BillingMode != "fixed_request" || clone.CostPricing.UnitPriceMicrocredits != 3_000_000_000 || clone.UnitPriceMicrocredits != 15_000_000_000 {
		t.Fatalf("clone tier = %#v", clone)
	}
	var updated model.ChannelModel
	if err := db.First(&updated, "id = ?", item.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.BillingMode != "per_character" || !updated.PriceConfigured || updated.PriceVersion != 1 {
		t.Fatalf("updated model = %#v", updated)
	}
}

func TestMigrateAudioVoiceBackfillsVoiceProfileSources(t *testing.T) {
	db := newAudioVoiceTestDB(t)
	if err := db.AutoMigrate(&model.VoiceProfile{}, &model.AudioVoiceCloneTask{}, &model.AudioVoiceCatalogVersion{}, &model.ModelChannel{}, &model.ChannelModel{}, &model.ChannelModelPriceTier{}); err != nil {
		t.Fatal(err)
	}
	for _, profile := range []model.VoiceProfile{
		{ID: "upload", UserID: "u", Provider: "user_upload", VoiceKey: "sample:a", Status: "active"},
		{ID: "official", UserID: "u", Provider: "official_copy", VoiceKey: "copy", Status: "active"},
	} {
		if err := db.Create(&profile).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := migrateAudioVoice(db); err != nil {
		t.Fatal(err)
	}
	var upload model.VoiceProfile
	if err := db.First(&upload, "id = ?", "upload").Error; err != nil {
		t.Fatal(err)
	}
	if upload.Source != "user_upload" {
		t.Fatalf("upload source = %q", upload.Source)
	}
	var official model.VoiceProfile
	if err := db.First(&official, "id = ?", "official").Error; err != nil {
		t.Fatal(err)
	}
	if official.Source != "official" {
		t.Fatalf("official source = %q", official.Source)
	}
}
