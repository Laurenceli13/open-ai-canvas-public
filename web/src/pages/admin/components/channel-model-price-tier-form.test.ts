import assert from "node:assert/strict";
import test from "node:test";

import { ChannelModel } from "@/services/api/admin-channels";
import { ChannelModelPriceTier } from "@/services/api/admin-pricing";

// Node 原生 TypeScript 测试运行器要求保留扩展名，项目编译器不允许该写法。
// @ts-expect-error -- Node 原生 TypeScript 测试运行器需要保留扩展名。
import { defaultPriceTier, legacyPriceTierToForm, priceTierPayloadFromForm, priceTierToForm } from "./channel-model-price-tier-form.ts";

test("编辑无价格档的旧模型时不再把顶层上游键固化进统一价格档", () => {
    const legacy: ChannelModel = {
        id: "model-1",
        modelKey: "deepseek-v4.1-flash",
        providerModelKey: "deepseek-v4.1-flash",
        billingMode: "fixed_request",
        unitPriceMicrocredits: 10,
        priceConfigured: true,
        enabled: true,
    } as unknown as ChannelModel;

    const tier = legacyPriceTierToForm(legacy);

    assert.equal(tier.providerModelKey, "");
    assert.equal(tier.matchMode, "default");
});

test("已存档位键在回显时保持原值，清除与否交给管理端告警处理", () => {
    const tier = priceTierToForm({
        selector: {},
        resolution: "*",
        videoSeconds: 0,
        providerModelKey: "sku-preview",
        billingMode: "fixed_request",
        unitPriceMicrocredits: 10,
        inputTokenPriceMicrocredits: 0,
        outputTokenPriceMicrocredits: 0,
        cachedTokenPriceMicrocredits: 0,
        priceConfigured: true,
        enabled: true,
    } as unknown as ChannelModelPriceTier);

    assert.equal(tier.providerModelKey, "sku-preview");
    assert.equal(tier.matchMode, "default");
});

test("新建默认价格档不携带上游键", () => {
    assert.equal(defaultPriceTier().providerModelKey, "");
    assert.equal(defaultPriceTier("advanced").providerModelKey, "");
});

test("文本 Token 价格档回显并提交缓存写入价，旧档缺字段时按 0", () => {
    const base = {
        selector: {},
        resolution: "*",
        videoSeconds: 0,
        providerModelKey: "",
        billingMode: "token",
        unitPriceMicrocredits: 0,
        inputTokenPriceMicrocredits: 3_000_000,
        outputTokenPriceMicrocredits: 15_000_000,
        cachedTokenPriceMicrocredits: 300_000,
        priceConfigured: true,
        enabled: true,
    };
    const legacy = priceTierToForm({ ...base, costPricing: { configured: true, unitPriceMicrocredits: 0, inputTokenPriceMicrocredits: 0, outputTokenPriceMicrocredits: 0, cachedTokenPriceMicrocredits: 0 } } as unknown as ChannelModelPriceTier);
    assert.equal(legacy.cacheWriteTokenPrice, 0);
    assert.equal(legacy.costCacheWriteTokenPrice, 0);

    const tier = priceTierToForm({
        ...base,
        cacheWriteTokenPriceMicrocredits: 3_750_000,
        costPricing: { configured: true, unitPriceMicrocredits: 0, inputTokenPriceMicrocredits: 2_000_000, outputTokenPriceMicrocredits: 10_000_000, cachedTokenPriceMicrocredits: 200_000, cacheWriteTokenPriceMicrocredits: 2_500_000 },
    } as unknown as ChannelModelPriceTier);
    assert.equal(tier.cacheWriteTokenPrice, 3.75);
    const payload = priceTierPayloadFromForm("text", tier, "claude-sonnet");
    assert.equal(payload.cacheWriteTokenPriceMicrocredits, 3_750_000);
    assert.equal(payload.costPricing.cacheWriteTokenPriceMicrocredits, 2_500_000);
    // 视频 Token 只按输出计费，缓存写入价强制为 0。
    assert.equal(priceTierPayloadFromForm("video", tier, "video-model").cacheWriteTokenPriceMicrocredits, 0);
});

test("带参考视频价格只随视频按秒或视频 Token 档提交", () => {
    const perSecond = { ...defaultPriceTier(), billingMode: "per_second" as const, unitPrice: 1, referenceVideoUnitPrice: 2, referenceVideoOutputTokenPrice: 9 };
    const videoPayload = priceTierPayloadFromForm("video", perSecond, "video-model");
    assert.equal(videoPayload.referenceVideoUnitPriceMicrocredits, 2_000_000);
    assert.equal(videoPayload.referenceVideoOutputTokenPriceMicrocredits, 0);

    const token = { ...perSecond, billingMode: "token" as const, outputTokenPrice: 16, referenceVideoOutputTokenPrice: 32 };
    const tokenPayload = priceTierPayloadFromForm("video", token, "video-model");
    assert.equal(tokenPayload.referenceVideoUnitPriceMicrocredits, 0);
    assert.equal(tokenPayload.referenceVideoOutputTokenPriceMicrocredits, 32_000_000);

    // 后端拒绝非视频模型的带参考视频价格。
    const audioPayload = priceTierPayloadFromForm("audio", perSecond, "audio-model");
    assert.equal(audioPayload.referenceVideoUnitPriceMicrocredits, 0);

    // 带参考视频成本价同样只随视频按秒或视频 Token 档提交。
    const costed = { ...perSecond, costConfigured: true, costUnitPrice: 0.5, costReferenceVideoUnitPrice: 0.8, costReferenceVideoOutputTokenPrice: 7 };
    assert.equal(priceTierPayloadFromForm("video", costed, "video-model").costPricing.referenceVideoUnitPriceMicrocredits, 800_000);
    assert.equal(priceTierPayloadFromForm("video", costed, "video-model").costPricing.referenceVideoOutputTokenPriceMicrocredits, 0);
    assert.equal(priceTierPayloadFromForm("video", { ...costed, billingMode: "token" }, "video-model").costPricing.referenceVideoOutputTokenPriceMicrocredits, 7_000_000);
    assert.equal(priceTierPayloadFromForm("audio", costed, "audio-model").costPricing.referenceVideoUnitPriceMicrocredits, 0);

    const echoed = priceTierToForm({ ...(tokenPayload as unknown as ChannelModelPriceTier), selector: {}, referenceVideoOutputTokenPriceMicrocredits: 32_000_000 } as ChannelModelPriceTier);
    assert.equal(echoed.referenceVideoOutputTokenPrice, 32);
});

test("参考图片固定加价只随视频按秒档提交并保留成本价", () => {
    const perSecond = {
        ...defaultPriceTier(),
        billingMode: "per_second" as const,
        unitPrice: 1,
        referenceImageUnitPrice: 11,
        costConfigured: true,
        costUnitPrice: 0.5,
        costReferenceImageUnitPrice: 6,
    };
    const videoPayload = priceTierPayloadFromForm("video", perSecond, "video-model");
    assert.equal(videoPayload.referenceImageUnitPriceMicrocredits, 11_000_000);
    assert.equal(videoPayload.costPricing.referenceImageUnitPriceMicrocredits, 6_000_000);
    assert.equal(priceTierPayloadFromForm("video", { ...perSecond, billingMode: "token" }, "video-model").referenceImageUnitPriceMicrocredits, 0);
    assert.equal(priceTierPayloadFromForm("audio", perSecond, "audio-model").referenceImageUnitPriceMicrocredits, 0);
    const echoed = priceTierToForm({ ...(videoPayload as unknown as ChannelModelPriceTier), selector: {} } as ChannelModelPriceTier);
    assert.equal(echoed.referenceImageUnitPrice, 11);
    assert.equal(echoed.costReferenceImageUnitPrice, 6);
});

test("视频时长档进入价格选择器并在表单回显", () => {
    const tier = {
        ...defaultPriceTier("advanced"),
        resolution: "768p",
        videoSecondsBand: "gt15",
        billingMode: "per_second" as const,
        unitPrice: 11.2,
        referenceVideoUnitPrice: 11.2,
        referenceImageUnitPrice: 4.8,
    };
    const payload = priceTierPayloadFromForm("video", tier, "MiniMax-H3");
    assert.deepEqual(payload.selector, { vquality: "768p", videoSecondsBand: "gt15" });
    const echoed = priceTierToForm({ ...(payload as unknown as ChannelModelPriceTier), resolution: "768p", selector: payload.selector } as ChannelModelPriceTier);
    assert.equal(echoed.videoSecondsBand, "gt15");
});

test("音频按字符价格保留每字单价并提交音色档位选择器", () => {
    const tier = {
        ...defaultPriceTier("advanced"),
        billingMode: "per_character" as const,
        audioVoiceTier: "premium",
        unitPrice: 0.0625,
        costConfigured: true,
        costUnitPrice: 0.0125,
    };
    const payload = priceTierPayloadFromForm("audio", tier, "tencent-tts");
    assert.equal(payload.billingMode, "per_character");
    assert.equal(payload.unitPriceMicrocredits, 62_500);
    assert.equal(payload.costPricing.unitPriceMicrocredits, 12_500);
    assert.deepEqual(payload.selector, { audioVoiceTier: "premium" });

    const echoed = priceTierToForm({ ...(payload as unknown as ChannelModelPriceTier), selector: payload.selector } as ChannelModelPriceTier);
    assert.equal(echoed.billingMode, "per_character");
    assert.equal(echoed.audioVoiceTier, "premium");
    assert.equal(echoed.matchMode, "advanced");
});

test("音频默认价格不提交通配音色档位", () => {
    const payload = priceTierPayloadFromForm("audio", { ...defaultPriceTier(), billingMode: "per_character", unitPrice: 0.05 }, "cosyvoice-v3-flash");
    assert.equal(payload.billingMode, "per_character");
    assert.deepEqual(payload.selector, {});
});
