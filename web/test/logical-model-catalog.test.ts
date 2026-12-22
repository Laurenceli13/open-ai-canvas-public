import { expect, test } from "bun:test";

import { logicalModelChannels } from "../src/lib/user-session";
import type { CapabilitySpec, PublicLogicalModel } from "../src/services/api/logical-models";
import { defaultConfig, normalizeConfigSnapshot, PUBLIC_MODEL_CATALOG_ID, selectableModelsByCapability } from "../src/stores/use-config-store";

const imageSpec: CapabilitySpec = {
    version: 1,
    capability: "image",
    inputs: { image: { min: 0, max: 9 } },
    options: {
        size: { values: ["1:1", "16:9"] },
        imageResolution: { values: ["1k", "2k"] },
        count: { min: 1, max: 4, step: 1 },
    },
    imageSize: { parameter: "aspect_ratio", allowCustom: false, presets: [] },
};

const model: PublicLogicalModel = {
    id: "logical-agnes-image",
    code: "agnes-image-2.5-flash",
    name: "Agnes Image 2.5 Flash",
    icon: "AgnesAI",
    description: "Agnes 图片线路池",
    capability: "image",
    protocol: "agnes-image",
    sortOrder: 4,
    pricePolicy: "channel",
    billingMode: "fixed_request",
    unitPriceMicrocredits: 0,
    inputPriceMicrocredits: 0,
    outputPriceMicrocredits: 0,
    cachedPriceMicrocredits: 0,
    priceTiers: [
        {
            selector: { imageResolution: "1k" },
            resolution: "1k",
            videoSeconds: 0,
            billingMode: "fixed_request",
            unitPriceMicrocredits: 5_000_000,
            inputTokenPriceMicrocredits: 0,
            outputTokenPriceMicrocredits: 0,
            cachedTokenPriceMicrocredits: 0,
        },
    ],
    legacyModelIds: ["agnes-image-2.5-flash"],
    capabilitySpec: imageSpec,
    capabilityProfiles: [imageSpec],
    defaultOptions: { size: "1:1", imageResolution: "1k", count: 1 },
    available: true,
};

test("logical model catalog projects one managed entry instead of per-channel duplicates", () => {
    const channels = logicalModelChannels([model]);
    expect(channels).toHaveLength(1);
    expect(channels[0]!.id).toBe(PUBLIC_MODEL_CATALOG_ID);
    expect(channels[0]!.models).toEqual(["agnes-image-2.5-flash"]);
    expect(channels[0]!.modelCosts?.[0]).toMatchObject({
        model: "agnes-image-2.5-flash",
        displayName: "Agnes Image 2.5 Flash",
        logicalModelId: "logical-agnes-image",
        protocol: "agnes-image",
        capability: "image",
        pricePolicy: "channel",
        billingMode: "fixed_request",
        unitPriceMicrocredits: 5_000_000,
    });

    const config = normalizeConfigSnapshot({
        config: {
            ...defaultConfig,
            channels,
            imageModel: `${PUBLIC_MODEL_CATALOG_ID}::agnes-image-2.5-flash`,
            imageModels: undefined,
        },
    }).config;
    expect(selectableModelsByCapability(config, "image")).toEqual([`${PUBLIC_MODEL_CATALOG_ID}::agnes-image-2.5-flash`]);
    expect(config.imageModel).toBe(`${PUBLIC_MODEL_CATALOG_ID}::agnes-image-2.5-flash`);
});
