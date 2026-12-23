import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";

import { defaultModelCapabilityConfig } from "../src/lib/model-capabilities.ts";
import { resolveImageParameters } from "../src/lib/image-parameters.ts";
import { imageDeclaredSizePresets } from "../src/lib/image-size-presets.ts";

test("APIMart image presets follow the official per-model contracts", () => {
    const expected = [
        ["gemini-nano-banana-2.1-ext", 14, ["1K", "2K", "4K"], 1, false],
        ["gemini-nano-banana-3", 14, ["1K", "2K", "4K", "8K"], 4, false],
        ["gemini-nano-banana-3-ext", 14, ["1K", "2K", "4K", "8K"], 1, false],
        ["grok-imagine-image-2.0", 3, ["1K", "2K"], 10, true],
        ["grok-imagine-image-quality", 3, ["1K", "2K"], 10, false],
        ["kling-v4-image", 10, ["2K", "4K", "8K"], 9, false],
        ["seedream-5-0-flash", 10, ["1K", "1.5K", "2K"], 1, false],
        ["seedream-5-0-lite", 15, ["2K", "3K", "4K"], 15, false],
        ["seedream-5-5", 10, ["auto", "1K", "1.5K", "2K", "4K"], 1, false],
    ] as const;

    for (const [model, maxImages, resolutions, maxOutputs, quality] of expected) {
        const image = defaultModelCapabilityConfig("apimart-image", model).image!;
        assert.equal(image.references.maxImages, maxImages, model);
        assert.deepEqual(image.resolution.values, resolutions, model);
        assert.equal(image.maxOutputs, maxOutputs, model);
        assert.equal(image.quality.supported, quality, model);
        assert.equal(image.size.parameter, "aspect_ratio", model);
        assert.equal(image.size.allowCustom, false, model);
        assert.equal(image.responseFormat.supported, false, model);
        assert.equal(image.outputFormat.supported, false, model);
    }
    assert.equal(defaultModelCapabilityConfig("apimart-image", "grok-imagine-image-2.0").image!.references.promptMaxChars, 8000);
    assert.equal(defaultModelCapabilityConfig("apimart-image", "grok-imagine-image-quality").image!.quality.supported, false);
});

test("APIMart Midjourney preset keeps one submission with structured controls", () => {
    const image = defaultModelCapabilityConfig("apimart-midjourney", "midjourney").image!;
    assert.equal(image.references.maxImages, 4);
    assert.equal(image.references.maskSupported, false);
    assert.equal(image.maxOutputs, 1);
    assert.equal(image.quality.supported, true);
    assert.deepEqual(image.quality.values, ["0.25", "0.5", "1", "2"]);
    assert.equal(image.size.parameter, "aspect_ratio");
    assert.ok(image.size.values.includes("9:21"));
});

test("APIMart plugin definitions resolve into model-scoped frontend controls", () => {
    const manifest = JSON.parse(readFileSync(join(import.meta.dir, "../../plugin-packages/apimart-image/manifest.json"), "utf8"));
    const provider = manifest.contributes.providers[0];
    const definitions = provider.imageParameters;

    const grok = resolveImageParameters(defaultModelCapabilityConfig("apimart-image", "grok-imagine-image-2.0").image!, definitions, "grok-imagine-image-2.0", "apimart-image", provider.create.path);
    assert.equal(grok.parameters?.find((field) => field.name === "quality")?.enabled, true);
    assert.equal(
        grok.parameters?.find((field) => field.name === "layerDecomposition"),
        undefined,
    );

    const seedream = resolveImageParameters(defaultModelCapabilityConfig("apimart-image", "seedream-5-5").image!, definitions, "seedream-5-5", "apimart-image", provider.create.path);
    assert.equal(seedream.parameters?.find((field) => field.name === "layerDecomposition")?.enabled, true);
    assert.equal(seedream.parameters?.find((field) => field.name === "maxImages")?.default, 30);
    assert.equal(seedream.parameters?.find((field) => field.name === "size")?.values?.length, 11);

    const banana = resolveImageParameters(defaultModelCapabilityConfig("apimart-image", "gemini-nano-banana-3").image!, definitions, "gemini-nano-banana-3", "apimart-image", provider.create.path);
    assert.ok(imageDeclaredSizePresets(banana).some((preset) => preset.tier === "8k" && preset.ratio === "16:9"));

    const lite = resolveImageParameters(defaultModelCapabilityConfig("apimart-image", "seedream-5-0-lite").image!, definitions, "seedream-5-0-lite", "apimart-image", provider.create.path);
    assert.ok(imageDeclaredSizePresets(lite).some((preset) => preset.tier === "3k" && preset.ratio === "1:1"));

    const seedream55 = resolveImageParameters(defaultModelCapabilityConfig("apimart-image", "seedream-5-5").image!, definitions, "seedream-5-5", "apimart-image", provider.create.path);
    assert.ok(imageDeclaredSizePresets(seedream55).some((preset) => preset.tier === "4k" && preset.ratio === "16:9" && preset.size === "3840x2160"));
});
