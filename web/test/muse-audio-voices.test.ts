import { describe, expect, spyOn, test } from "bun:test";
import { findMuseAudioVoice, museAudioVoiceOptionLabel, museAudioVoiceSearchText, normalizeMuseAudioVoiceCatalog } from "../src/lib/muse-audio-voices";
import { requestMuseAudioVoiceCatalog } from "../src/services/api/audio";
import { http } from "../src/services/api/request";
import type { CapabilitySpec, PublicLogicalModel } from "../src/services/api/logical-models";
import { logicalModelChannels } from "../src/lib/user-session";
import { defaultConfig, normalizeConfigSnapshot, PUBLIC_MODEL_CATALOG_ID } from "../src/stores/use-config-store";

describe("Muse audio voice catalog", () => {
    test("normalizes official voice metadata and supports stable menu ids", () => {
        const catalog = normalizeMuseAudioVoiceCatalog({
            object: "audio.voice.list",
            count: 1,
            official_catalog_size: 1298,
            official_catalog_checked_at: "2026-12-24",
            categories: [{ id: "narration", name_zh: "旁白解说" }],
            languages: [{ code: "zh-CN", name_zh: "中文（中国大陆）", official_name: "Chinese (China)" }],
            data: [
                {
                    id: "zh-snug-balcony",
                    name_zh: "暖阳阳台",
                    official_name: "Snug Balcony",
                    official_voice_id: "avocado_v2:MAI_01_zh_cn_2dcea7d1",
                    language: "zh-CN",
                    language_zh: "中文（中国大陆）",
                    tone: "Warm",
                    tone_zh: "温暖",
                    categories: ["narration", "short_drama"],
                    category_labels_zh: ["旁白解说", "短剧角色"],
                    scenario_zh: "温柔治愈旁白、母亲角色、情感短剧",
                },
            ],
        });
        expect(catalog.count).toBe(1);
        expect(catalog.officialCatalogSize).toBe(1298);
        expect(catalog.data[0]).toMatchObject({
            id: "zh-snug-balcony",
            name: "暖阳阳台",
            officialName: "Snug Balcony",
            officialVoiceId: "avocado_v2:MAI_01_zh_cn_2dcea7d1",
            languageZh: "中文（中国大陆）",
            toneZh: "温暖",
        });
        expect(findMuseAudioVoice(catalog, "Snug Balcony")?.id).toBe("zh-snug-balcony");
        expect(museAudioVoiceOptionLabel(catalog.data[0])).toContain("Snug Balcony");
        expect(museAudioVoiceSearchText(catalog.data[0])).toContain("avocado_v2:mai_01_zh_cn_2dcea7d1");
    });

    test("drops empty and duplicate ids and keeps camel-case responses usable", () => {
        const catalog = normalizeMuseAudioVoiceCatalog({
            data: [
                { id: "zh-one", nameZh: "一号", officialName: "One" },
                { id: "zh-one", nameZh: "重复" },
                { id: "", nameZh: "空 ID" },
            ],
        });
        expect(catalog.data).toHaveLength(1);
        expect(catalog.data[0]?.name).toBe("一号");
    });

    test("passes logical model routing metadata when loading the voice catalog", async () => {
        const audioSpec: CapabilitySpec = { version: 1, capability: "audio" };
        const logicalModel: PublicLogicalModel = {
            id: "logical-muse-audio",
            code: "muse-audio-pool",
            name: "Muse Audio Pool",
            icon: "",
            description: "",
            capability: "audio",
            protocol: "muse2api-audio",
            sortOrder: 0,
            pricePolicy: "channel",
            billingMode: "fixed_request",
            unitPriceMicrocredits: 0,
            inputPriceMicrocredits: 0,
            outputPriceMicrocredits: 0,
            cachedPriceMicrocredits: 0,
            priceTiers: [
                {
                    selector: {},
                    resolution: "*",
                    videoSeconds: 0,
                    billingMode: "fixed_request",
                    unitPriceMicrocredits: 1_000_000,
                    inputTokenPriceMicrocredits: 0,
                    outputTokenPriceMicrocredits: 0,
                    cachedTokenPriceMicrocredits: 0,
                },
            ],
            legacyModelIds: ["muse-audio-pool"],
            capabilitySpec: audioSpec,
            capabilityProfiles: [audioSpec],
            defaultOptions: {},
            available: true,
        };
        const encodedModel = `${PUBLIC_MODEL_CATALOG_ID}::muse-audio-pool`;
        const config = normalizeConfigSnapshot({
            config: {
                ...defaultConfig,
                channels: logicalModelChannels([logicalModel]),
                model: encodedModel,
                audioModel: encodedModel,
                audioModels: undefined,
            },
        }).config;
        const get = spyOn(http, "get").mockResolvedValue({ object: "audio.voice.list", count: 0, data: [] });

        await requestMuseAudioVoiceCatalog(config);

        expect(get).toHaveBeenCalledWith(
            "/audio/muse-voices",
            expect.objectContaining({
                params: {
                    channelId: PUBLIC_MODEL_CATALOG_ID,
                    modelKey: "muse-audio-pool",
                    logicalModelId: "logical-muse-audio",
                },
            }),
        );
        get.mockRestore();
    });
});
