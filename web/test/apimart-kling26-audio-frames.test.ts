import { expect, test } from "bun:test";
import React from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { VideoSettingsPanel } from "../src/components/video-settings-panel";
import { canvasThemes } from "../src/lib/canvas-theme";
import { defaultModelCapabilityConfig } from "../src/lib/model-capabilities";
import { resolvedMediaConfig } from "../src/lib/media-settings";
import { modelQuoteRequest, requestCreditCost } from "../src/lib/model-pricing";
import type { ModelRequirements } from "../src/lib/model-selection";
import { prepareBackendGenerationTask } from "../src/services/api/generation-task";
import { createModelChannel, defaultConfig, type AiConfig } from "../src/stores/use-config-store";

function klingConfig(): AiConfig {
    const capabilityConfig = defaultModelCapabilityConfig("apimart-video", "kling-v2-6");
    capabilityConfig.video = {
        ...capabilityConfig.video!,
        references: { ...capabilityConfig.video!.references, maxImages: 2 },
        duration: { selection: "enum", values: [5, 10], default: 5 },
        ratios: ["16:9", "9:16", "1:1"],
        defaultRatio: "16:9",
        resolutions: ["720p", "1080p"],
        defaultResolution: "720p",
        generateAudio: { supported: true, default: false },
        watermark: { supported: false, default: false },
        operations: ["text_to_video", "image_to_video"],
        defaultOperation: "text_to_video",
    };
    const tier = (id: string, selector: Record<string, string>, unitPriceMicrocredits: number) => ({
        id,
        selector,
        resolution: selector.vquality || "*",
        videoSeconds: 0,
        billingMode: "per_second" as const,
        unitPriceMicrocredits,
        inputTokenPriceMicrocredits: 0,
        outputTokenPriceMicrocredits: 0,
        cachedTokenPriceMicrocredits: 0,
    });
    const channel = createModelChannel({
        id: "apimart",
        name: "APIMart",
        scope: "system",
        baseUrl: "https://api.apimart.ai",
        apiKey: "system",
        apiFormat: "openai",
        interfaceType: "apimart-video",
        models: ["kling-v2-6"],
        modelCosts: [
            {
                model: "kling-v2-6",
                capability: "video",
                protocol: "apimart-video",
                pricePolicy: "channel",
                billingMode: "per_second",
                unitPriceMicrocredits: 41_000_000,
                capabilityConfig,
                logicalPriceTiers: [
                    tier("silent", { vquality: "720p" }, 41_000_000),
                    tier("two-frames", { vquality: "720p", imageCount: "2", videoGenerateAudio: "false" }, 69_000_000),
                    tier("audio", { vquality: "720p", videoGenerateAudio: "true" }, 137_000_000),
                ],
            },
        ],
    });
    return {
        ...defaultConfig,
        channels: [channel],
        model: "apimart::kling-v2-6",
        videoModel: "apimart::kling-v2-6",
        size: "16:9",
        vquality: "720p",
        videoSeconds: "5",
        videoGenerateAudio: "true",
        videoWatermark: "false",
    };
}

const twoFrames: ModelRequirements = {
    capability: "video",
    input: { textCount: 1, imageCount: 2, videoCount: 0, audioCount: 0, characterCount: 0 },
    videoSeconds: "5",
    options: { size: "16:9", vquality: "720p", videoSeconds: 5, videoGenerateAudio: true },
};

test("Kling 2.6 两张首尾帧时报价、客户端价格和实际提交统一使用静音档", async () => {
    const config = klingConfig();
    expect(resolvedMediaConfig(config, "video", config.model, 1).videoGenerateAudio).toBe("true");
    expect(resolvedMediaConfig(config, "video", config.model, 2).videoGenerateAudio).toBe("false");

    const quote = modelQuoteRequest(config, config.model, "video", twoFrames);
    expect(quote?.intent.options?.videoGenerateAudio).toBe(false);
    expect(quote?.intent.inputs?.image).toBe(2);
    expect(
        requestCreditCost({
            channelMode: "remote",
            modelCosts: config.channels[0].modelCosts,
            model: "kling-v2-6",
            capability: "video",
            config,
            requirements: twoFrames,
            seconds: 5,
        }),
    ).toBe(345);

    const task = await prepareBackendGenerationTask({
        mode: "video",
        prompt: "首尾帧生成",
        config,
        referenceImages: [
            { id: "first", name: "first.png", type: "image/png", storageKey: "resource:first", url: "https://example.com/first.png" },
            { id: "last", name: "last.png", type: "image/png", storageKey: "resource:last", url: "https://example.com/last.png" },
        ],
    });
    expect(task.input.config).toMatchObject({ videoGenerateAudio: "false", vquality: "720p", videoSeconds: "5" });
});

test("Kling 2.6 两张首尾帧时声音开关立即显示关闭并禁用", () => {
    const html = renderToStaticMarkup(
        React.createElement(VideoSettingsPanel, {
            config: klingConfig(),
            operation: "image_to_video",
            inputImageCount: 2,
            theme: canvasThemes.dark,
            onConfigChange: () => undefined,
        }),
    );
    const audioSwitch = html.match(/<button[^>]*role="switch"[^>]*>/)?.[0] || "";
    expect(audioSwitch).toContain('data-state="off"');
    expect(audioSwitch).toContain("disabled");
});
