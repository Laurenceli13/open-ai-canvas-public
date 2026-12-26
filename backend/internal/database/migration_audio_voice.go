package database

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
	"yingce/backend/internal/model"
)

func migrateAudioVoice(tx *gorm.DB) error {
	if err := tx.AutoMigrate(&model.VoiceProfile{}, &model.AudioVoiceCloneTask{}, &model.AudioVoiceCatalogVersion{}); err != nil {
		return err
	}
	if err := tx.Model(&model.VoiceProfile{}).Where("provider = ?", "user_upload").Update("source", "user_upload").Error; err != nil {
		return err
	}
	if err := tx.Model(&model.VoiceProfile{}).Where("provider = ?", "official_copy").Update("source", "official").Error; err != nil {
		return err
	}
	if !tx.Migrator().HasTable(&model.ChannelModel{}) || !tx.Migrator().HasTable(&model.ChannelModelPriceTier{}) {
		return nil
	}
	return seedOfficialAudioPricing(tx)
}

type audioTierSeed struct {
	Selector      map[string]string
	BillingMode   string
	SaleMicros    int64
	CostMicros    int64
	ProviderModel string
}

func seedOfficialAudioPricing(tx *gorm.DB) error {
	var items []model.ChannelModel
	if err := tx.Where("capability = ? AND protocol IN ?", "audio",
		[]string{"doubao-streaming-tts", "aliyun-cosyvoice", "tencent-tts"}).Find(&items).Error; err != nil {
		return err
	}
	for index := range items {
		item := &items[index]
		seeds := audioPriceSeeds(*item)
		if len(seeds) == 0 {
			continue
		}
		defaultTier, err := ensureAudioTier(tx, *item, seeds[0])
		if err != nil {
			return err
		}
		for _, seed := range seeds[1:] {
			if _, err := ensureAudioTier(tx, *item, seed); err != nil {
				return err
			}
		}
		cloneCost, cloneSale := audioClonePrice(item.Protocol)
		if _, err := ensureAudioTier(tx, *item, audioTierSeed{
			Selector: map[string]string{"operation": "voice_clone"}, BillingMode: "fixed_request",
			SaleMicros: cloneSale, CostMicros: cloneCost, ProviderModel: firstAudioString(item.ProviderModelKey, item.ModelKey),
		}); err != nil {
			return err
		}
		if err := tx.Model(&model.ChannelModel{}).Where("id = ?", item.ID).Updates(map[string]any{
			"billing_mode": defaultTier.BillingMode, "unit_price_microcredits": defaultTier.UnitPriceMicrocredits,
			"price_configured": true, "price_version": gorm.Expr("price_version + 1"), "updated_at": time.Now(),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func audioPriceSeeds(item model.ChannelModel) []audioTierSeed {
	providerModel := firstAudioString(item.ProviderModelKey, item.ModelKey)
	switch strings.ToLower(strings.TrimSpace(string(item.Protocol))) {
	case "doubao-streaming-tts":
		// 3 CNY / 10k chars at 100 credits per CNY => 30,000 microcredits/char cost.
		return []audioTierSeed{{Selector: map[string]string{}, BillingMode: "per_character", SaleMicros: 150_000, CostMicros: 30_000, ProviderModel: providerModel}}
	case "aliyun-cosyvoice":
		cost, sale := int64(20_000), int64(100_000)
		switch strings.ToLower(strings.TrimSpace(providerModel)) {
		case "cosyvoice-v3.5-flash":
			cost, sale = 8_000, 40_000
		case "cosyvoice-v3-flash":
			cost, sale = 10_000, 50_000
		case "cosyvoice-v3-plus", "cosyvoice-v2":
			cost, sale = 20_000, 100_000
		}
		return []audioTierSeed{{Selector: map[string]string{}, BillingMode: "per_character", SaleMicros: sale, CostMicros: cost, ProviderModel: providerModel}}
	case "tencent-tts":
		return []audioTierSeed{
			// Unknown/manual voice IDs use the most expensive official tier to avoid undercharging.
			{Selector: map[string]string{}, BillingMode: "per_character", SaleMicros: 325_000, CostMicros: 65_000, ProviderModel: providerModel},
			{Selector: map[string]string{"audioVoiceTier": "super_natural_2"}, BillingMode: "per_character", SaleMicros: 62_500, CostMicros: 12_500, ProviderModel: providerModel},
			{Selector: map[string]string{"audioVoiceTier": "super_natural_1"}, BillingMode: "per_character", SaleMicros: 325_000, CostMicros: 65_000, ProviderModel: providerModel},
			{Selector: map[string]string{"audioVoiceTier": "large_model"}, BillingMode: "per_character", SaleMicros: 60_000, CostMicros: 12_000, ProviderModel: providerModel},
			{Selector: map[string]string{"audioVoiceTier": "premium"}, BillingMode: "per_character", SaleMicros: 15_000, CostMicros: 3_000, ProviderModel: providerModel},
			{Selector: map[string]string{"audioVoiceTier": "clone_2"}, BillingMode: "per_character", SaleMicros: 62_500, CostMicros: 12_500, ProviderModel: providerModel},
			{Selector: map[string]string{"audioVoiceTier": "clone_1"}, BillingMode: "per_character", SaleMicros: 400_000, CostMicros: 80_000, ProviderModel: providerModel},
			{Selector: map[string]string{"audioVoiceTier": "clone_basic"}, BillingMode: "per_character", SaleMicros: 15_000, CostMicros: 3_000, ProviderModel: providerModel},
		}
	default:
		return nil
	}
}

func audioClonePrice(protocol model.ChannelInterfaceType) (cost int64, sale int64) {
	switch protocol {
	case model.ChannelInterfaceTencentTTS:
		// 600 CNY / 20 voices = 30 CNY => 3,000 credits at 100 credits per CNY.
		return 3_000_000_000, 15_000_000_000
	case model.ChannelInterfaceDoubaoStreamingTTS:
		// 138 CNY => 13,800 credits at 100 credits per CNY.
		return 13_800_000_000, 69_000_000_000
	default:
		return 0, 0
	}
}

func ensureAudioTier(tx *gorm.DB, item model.ChannelModel, seed audioTierSeed) (*model.ChannelModelPriceTier, error) {
	selector, selectorKey, err := model.CanonicalSKUSelector(seed.Selector)
	if err != nil {
		return nil, err
	}
	selectorJSON, err := json.Marshal(selector)
	if err != nil {
		return nil, err
	}
	var tier model.ChannelModelPriceTier
	err = tx.Where("channel_model_id = ? AND selector_key = ? AND deleted_at IS NULL", item.ID, selectorKey).First(&tier).Error
	if err == nil {
		tier.BillingMode = seed.BillingMode
		tier.UnitPriceMicrocredits = seed.SaleMicros
		tier.PriceConfigured = true
		tier.Enabled = true
		tier.CostPricing = model.CreditCostPricing{Configured: true, UnitPriceMicrocredits: seed.CostMicros}
		tier.PriceVersion++
		tier.UpdatedAt = time.Now()
		if err := tx.Save(&tier).Error; err != nil {
			return nil, err
		}
		return &tier, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	tier = model.ChannelModelPriceTier{
		ID: audioTierID(item.ID, selectorKey), ChannelModelID: item.ID,
		SelectorKey: selectorKey, SelectorJSON: string(selectorJSON), Resolution: "*",
		ProviderModelKey: seed.ProviderModel, BillingMode: seed.BillingMode,
		UnitPriceMicrocredits: seed.SaleMicros, PriceConfigured: true, Enabled: true, PriceVersion: 1,
		CostPricing: model.CreditCostPricing{Configured: true, UnitPriceMicrocredits: seed.CostMicros},
		CreatedAt:   time.Now(), UpdatedAt: time.Now(),
	}
	if err := tx.Create(&tier).Error; err != nil {
		return nil, err
	}
	return &tier, nil
}

func audioTierID(channelModelID, selectorKey string) string {
	sum := sha256.Sum256([]byte(channelModelID + "\x00" + selectorKey))
	return "PTIER_AUDIO_" + strings.ToUpper(hex.EncodeToString(sum[:8]))
}

func firstAudioString(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}
