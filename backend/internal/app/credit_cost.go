package app

import (
	"math"

	"yingce/backend/internal/imagebilling"
	"yingce/backend/internal/kernel"
	"yingce/backend/internal/model"
)

func validateCreditCostPricing(capability, billingMode string, cost model.CreditCostPricing) error {
	if cost.Configured && billingMode == imagebilling.Mode {
		if capability != "image" {
			return BadAuthRequest("图片用量成本仅适用于图片模型")
		}
		if err := imagebilling.Validate(cost.ImagePricing); err != nil {
			return BadAuthRequest(err.Error())
		}
	}
	for _, price := range []int64{cost.UnitPriceMicrocredits, cost.InputTokenPriceMicrocredits, cost.OutputTokenPriceMicrocredits, cost.CachedTokenPriceMicrocredits, cost.CacheWriteTokenPriceMicrocredits, cost.ReferenceVideoUnitPriceMicrocredits, cost.ReferenceVideoOutputTokenPriceMicrocredits, cost.ReferenceImageUnitPriceMicrocredits} {
		if price < 0 || price > 1_000_000_000_000 {
			return BadAuthRequest("积分成本价必须在 0 到 1000000 积分之间")
		}
	}
	if cost.ReferenceImageUnitPriceMicrocredits != 0 && (capability != "video" || billingMode != "per_second") {
		return BadAuthRequest("参考图片固定成本仅适用于视频模型的按秒价格档")
	}
	if !cost.Configured {
		return nil
	}
	if billingMode != "token" {
		capability = ""
	}
	return validateTokenPrices(capability, cost.InputTokenPriceMicrocredits, cost.OutputTokenPriceMicrocredits, cost.CachedTokenPriceMicrocredits, cost.CacheWriteTokenPriceMicrocredits)
}

func snapshotCreditCost(order *model.BillingOrder, tier *model.ChannelModelPriceTier, quantity int64, estimate tokenBillingEstimate) {
	if tier == nil {
		return
	}
	order.CostPricing = tier.CostPricing
	order.CostBillingMode = tier.BillingMode
	order.CostQuantity = 1
	order.CostReferenceImageCount = order.ReferenceImageCount
	if tier.BillingMode == "per_second" || tier.BillingMode == "per_character" {
		order.CostQuantity = quantity
	}
	if tier.BillingMode == "token" && estimate.Video != nil {
		order.CostVideoFormulaTokens = estimate.Video.FormulaTokens
	}
	// 参考视频按带参考视频价格计费的订单，成本也换成带参考视频成本价；按秒数量与售价一致，
	// 含参考视频秒数。快照保存实际生效的成本价，结算和日志成本无需再判断参考视频。
	if order.ReferenceVideoBilled {
		switch tier.BillingMode {
		case "per_second":
			order.CostPricing.UnitPriceMicrocredits = order.CostPricing.ReferenceVideoUnitPriceMicrocredits
			order.CostQuantity = order.Quantity
		case "token":
			order.CostPricing.OutputTokenPriceMicrocredits = order.CostPricing.ReferenceVideoOutputTokenPriceMicrocredits
		}
	}
}

// 成本使用下单快照和真实用量，不套用销售倍率或用户扣费上限。
// 未结算、未配置或无法确定用量时不编造金额，历史订单也不反查当前价格。
func billingCreditCost(order model.BillingOrder) (*int64, error) {
	if !order.CostPricing.Configured || order.Status != model.BillingStatusSettled {
		return nil, nil
	}
	cost := order.CostPricing
	var amount int64
	var err error
	switch order.CostBillingMode {
	case imagebilling.Mode:
		amount, err = imagebilling.Amount(cost.ImagePricing, order.ImageUsage, 10_000)
	case "fixed_request", "per_second", "per_character":
		amount, err = creditAmount(cost.UnitPriceMicrocredits, order.CostQuantity, 10_000)
		if err == nil && order.CostReferenceImageCount > 0 && cost.ReferenceImageUnitPriceMicrocredits > 0 {
			var referenceAmount int64
			referenceAmount, err = creditAmount(cost.ReferenceImageUnitPriceMicrocredits, order.CostReferenceImageCount, 10_000)
			if err == nil {
				if referenceAmount > math.MaxInt64-amount {
					return nil, BadAuthRequest("参考图片成本金额溢出")
				}
				amount += referenceAmount
			}
		}
	case "token":
		input, output, cached, cacheWrite := order.InputTokens, order.OutputTokens, order.CachedTokens, order.CacheWriteTokens
		if !order.UsageAvailable {
			if order.Capability != "video" || order.CostVideoFormulaTokens <= 0 {
				return nil, nil
			}
			input, cached, cacheWrite, output = 0, 0, 0, order.CostVideoFormulaTokens
		}
		amount, err = kernel.TokenBillingAmount(10_000,
			kernel.TokenBillingTerm{Tokens: max(0, input-cached-cacheWrite), PriceMicrocredits: cost.InputTokenPriceMicrocredits},
			kernel.TokenBillingTerm{Tokens: output, PriceMicrocredits: cost.OutputTokenPriceMicrocredits},
			kernel.TokenBillingTerm{Tokens: cached, PriceMicrocredits: cost.CachedTokenPriceMicrocredits},
			kernel.TokenBillingTerm{Tokens: cacheWrite, PriceMicrocredits: cost.CacheWriteTokenPriceMicrocredits},
		)
	default:
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &amount, nil
}
