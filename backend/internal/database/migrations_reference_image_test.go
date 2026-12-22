package database

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestMigrateReferenceImageFeeIsIdempotentAndPreservesSnapshots(t *testing.T) {
	db, err := Open(Config{Driver: "sqlite", DSN: "file:migration-reference-image-fee-v129?mode=memory&cache=shared"})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.ChannelModelPriceTier{}, &model.BillingOrder{}); err != nil {
		t.Fatal(err)
	}
	tier := model.ChannelModelPriceTier{
		ID: "tier", ChannelModelID: "model", SelectorKey: "{}", SelectorJSON: "{}",
		BillingMode: "per_second", UnitPriceMicrocredits: 5_000_000,
		ReferenceImageUnitPriceMicrocredits: 11_000_000,
		CostPricing: model.CreditCostPricing{
			Configured: true, UnitPriceMicrocredits: 3_000_000,
			ReferenceImageUnitPriceMicrocredits: 6_000_000,
		},
	}
	order := model.BillingOrder{
		ID: "order", BillingMode: "per_second", UnitPriceMicrocredits: 5_000_000,
		AmountMicrocredits: 61_000_000, ReservedAmountMicrocredits: 61_000_000,
		ReferenceImageCount: 1, ReferenceImageUnitPriceMicrocredits: 11_000_000,
		BillingCostSnapshot: model.BillingCostSnapshot{
			CostBillingMode: "per_second", CostQuantity: 10, CostReferenceImageCount: 1,
			CostPricing: model.CreditCostPricing{
				Configured: true, UnitPriceMicrocredits: 3_000_000,
				ReferenceImageUnitPriceMicrocredits: 6_000_000,
			},
		},
	}
	if err := db.Create(&tier).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := migrateReferenceImageFee(db); err != nil {
			t.Fatalf("migrateReferenceImageFee() run %d error = %v", i+1, err)
		}
	}
	for _, target := range []struct {
		entity  any
		columns []string
	}{
		{&model.ChannelModelPriceTier{}, []string{"reference_image_unit_price_microcredits", "cost_reference_image_unit_price_microcredits"}},
		{&model.BillingOrder{}, []string{"reference_image_count", "reference_image_unit_price_microcredits", "cost_reference_image_count", "cost_reference_image_unit_price_microcredits"}},
	} {
		for _, column := range target.columns {
			if !db.Migrator().HasColumn(target.entity, column) {
				t.Fatalf("missing migration column %s", column)
			}
		}
	}
	var savedTier model.ChannelModelPriceTier
	if err := db.First(&savedTier, "id = ?", tier.ID).Error; err != nil {
		t.Fatal(err)
	}
	if savedTier.ReferenceImageUnitPriceMicrocredits != 11_000_000 || savedTier.CostPricing.ReferenceImageUnitPriceMicrocredits != 6_000_000 {
		t.Fatalf("tier reference image prices changed: %#v", savedTier)
	}
	var savedOrder model.BillingOrder
	if err := db.First(&savedOrder, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	if savedOrder.ReferenceImageCount != 1 || savedOrder.ReferenceImageUnitPriceMicrocredits != 11_000_000 || savedOrder.CostReferenceImageCount != 1 || savedOrder.CostPricing.ReferenceImageUnitPriceMicrocredits != 6_000_000 {
		t.Fatalf("order reference image snapshot changed: %#v", savedOrder)
	}
}
