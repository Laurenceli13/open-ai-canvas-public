import { describe, expect, test } from "bun:test";
import {
    aliyunAudioFormatOptions,
    aliyunAudioVoiceOptions,
    aliyunAudioVoiceOptionsForModel,
    aliyunCosyVoiceOptions,
    audioVoiceOptionSearchText,
    audioVoiceOptionsForConfig,
    doubaoAudioVoiceOptions,
    isAliyunCosyVoiceConfig,
    isDoubaoAudioConfig,
    isMuse2APIAudioConfig,
    isTencentTTSConfig,
    normalizeAudioFormatForConfig,
    normalizeAudioSpeedForConfig,
    normalizeAudioSpeedValue,
    normalizeAudioVoiceForConfig,
    normalizeAudioVoiceValue,
    normalizeMuseAudioDuration,
    normalizeMuseAudioMode,
    normalizeMuseAudioSpeechVoice,
    normalizeMuseAudioSpeed,
    normalizeMuseAudioTimeout,
    normalizeMuseAudioVoice,
    resolveOfficialAudioVoiceSelection,
    tencentAudioFormatOptions,
    tencentAudioVoiceOptions,
} from "../src/lib/audio-generation";

const config = (protocol: string) =>
    ({
        provider: "custom",
        model: "models/index-tts",
        audioModel: "models/index-tts",
        apiKey: "",
        baseUrl: "",
        channels: [{ models: ["index-tts"], modelCosts: [], interfaceType: protocol, baseUrl: "", apiKey: "" }],
    }) as any;

describe("audio speed normalization", () => {
    test("uses normal speed for missing or blank values", () => {
        for (const value of ["", "   ", undefined, null, "invalid"]) {
            expect(normalizeAudioSpeedValue(value as any)).toBe("1");
        }
    });

    test("preserves explicit speeds and clamps numeric limits", () => {
        expect(normalizeAudioSpeedValue("0.8")).toBe("0.8");
        expect(normalizeAudioSpeedValue("1")).toBe("1");
        expect(normalizeAudioSpeedValue("1.25")).toBe("1.25");
        expect(normalizeAudioSpeedValue("0")).toBe("0.25");
        expect(normalizeAudioSpeedValue("5")).toBe("4");
    });
});

describe("audio voice protocol handling", () => {
    test("keeps custom voice identifiers for non-OpenAI channels", () => {
        expect(normalizeAudioVoiceValue("voice_001")).toBe("voice_001");
    });

    test("uses provider-specific Doubao defaults instead of OpenAI alloy", () => {
        const doubao = { ...config("doubao-streaming-tts"), model: "seed-audio-1.0", audioModel: "seed-audio-1.0" } as any;
        expect(isDoubaoAudioConfig(doubao)).toBe(true);
        expect(normalizeAudioVoiceForConfig(doubao, "alloy")).toBe("");
    });

    test("lists the official Doubao TTS 2.0 voices for seed-audio-1.0", () => {
        const values = doubaoAudioVoiceOptions.map((item) => item.value);
        expect(doubaoAudioVoiceOptions).toHaveLength(301);
        expect(new Set(values).size).toBe(values.length);
        expect(values).toContain("zh_female_shuangkuaisisi_uranus_bigtts");
        expect(values).toContain("zh_female_vv_uranus_bigtts");
        expect(values).toContain("zh_female_xiaohe_uranus_bigtts");
        expect(values).not.toContain("zh_female_shuangkuaisisi_moon_bigtts");
        expect(doubaoAudioVoiceOptions.every((item) => item.label && item.scene && item.language)).toBe(true);
    });

    test("preserves manually entered official Doubao speaker IDs", () => {
        const doubao = { ...config("doubao-streaming-tts"), model: "seed-audio-1.0", audioModel: "seed-audio-1.0" } as any;
        expect(normalizeAudioVoiceForConfig(doubao, "zh_male_custom_official_speaker")).toBe("zh_male_custom_official_speaker");
    });

    test("uses Tencent official voices and formats", () => {
        const tencent = { ...config("tencent-tts"), model: "tencent-tts", audioModel: "tencent-tts" } as any;
        expect(isTencentTTSConfig(tencent)).toBe(true);
        expect(tencentAudioVoiceOptions).toHaveLength(61);
        expect(new Set(tencentAudioVoiceOptions.map((item) => item.value)).size).toBe(61);
        expect(tencentAudioVoiceOptions.every((item) => item.value.startsWith("tencent:") && item.label && item.search)).toBe(true);
        expect(normalizeAudioVoiceForConfig(tencent, "alloy")).toBe("tencent:101001");
        expect(normalizeAudioVoiceForConfig(tencent, "101004")).toBe("tencent:101004");
        expect(normalizeAudioVoiceForConfig(tencent, "tencent:200000400:WCHN-demo")).toBe("tencent:200000400:WCHN-demo");
        expect(normalizeAudioFormatForConfig(tencent, "pcm")).toBe("mp3");
        expect(normalizeAudioSpeedForConfig(tencent, "4")).toBe("2.5");
        expect(normalizeAudioSpeedForConfig(tencent, "0.25")).toBe("0.6");
        expect(tencentAudioFormatOptions.map((item) => item.value)).toEqual(["mp3", "wav"]);
    });

    test("uses Aliyun CosyVoice official voices and formats", () => {
        const aliyun = { ...config("aliyun-cosyvoice"), model: "cosyvoice-v3-flash", audioModel: "cosyvoice-v3-flash" } as any;
        expect(isAliyunCosyVoiceConfig(aliyun)).toBe(true);
        expect(aliyunCosyVoiceOptions).toHaveLength(190);
        expect(aliyunAudioVoiceOptions).toHaveLength(85);
        expect(aliyunAudioVoiceOptionsForModel("cosyvoice-v3-plus")).toHaveLength(2);
        expect(aliyunAudioVoiceOptionsForModel("cosyvoice-v2")).toHaveLength(103);
        expect(audioVoiceOptionsForConfig(aliyun)).toHaveLength(85);
        expect(aliyunAudioVoiceOptions.every((item) => item.sampleUrl.startsWith("https://") && item.search)).toBe(true);
        expect(normalizeAudioVoiceForConfig(aliyun, "alloy")).toBe("aliyun:longanyang");
        expect(normalizeAudioVoiceForConfig(aliyun, "longanhuan_v3")).toBe("aliyun:longanhuan_v3");
        expect(normalizeAudioFormatForConfig(aliyun, "wav")).toBe("wav");
        expect(normalizeAudioSpeedForConfig(aliyun, "4")).toBe("2");
        expect(aliyunAudioFormatOptions.map((item) => item.value)).toEqual(["mp3", "wav"]);
    });

    test("searches official voice metadata", () => {
        const tencent = tencentAudioVoiceOptions.find((item) => item.value === "tencent:101001")!;
        const aliyun = aliyunAudioVoiceOptions.find((item) => item.value === "aliyun:longanyang")!;
        expect(audioVoiceOptionSearchText(tencent)).toContain("智瑜");
        expect(audioVoiceOptionSearchText(aliyun)).toContain("阳光大男孩");
    });

    test("commits manually typed official voice IDs without rewriting them while typing", () => {
        const tencent = { ...config("tencent-tts"), model: "tencent-tts", audioModel: "tencent-tts" } as any;
        const aliyun = { ...config("aliyun-cosyvoice"), model: "cosyvoice-v3-flash", audioModel: "cosyvoice-v3-flash" } as any;
        expect(resolveOfficialAudioVoiceSelection(tencent, "101004")).toEqual({ voice: "tencent:101004", input: "tencent:101004" });
        expect(resolveOfficialAudioVoiceSelection(tencent, "智云 · 通用男声 · 精品音色 · 中文")).toEqual({ voice: "tencent:101004", input: "智云 · 通用男声 · 精品音色 · 中文" });
        expect(resolveOfficialAudioVoiceSelection(aliyun, "myvoice")).toEqual({ voice: "aliyun:myvoice", input: "aliyun:myvoice" });
    });
});

describe("Muse2API audio protocol handling", () => {
    const muse = {
        ...config("muse2api-audio"),
        model: "muse-audio",
        audioModel: "muse-audio",
        audioSpeed: "稍快",
        audioMuseMode: "mix",
    } as any;

    test("detects Muse audio and preserves text speed", () => {
        expect(isMuse2APIAudioConfig(muse)).toBe(true);
        expect(normalizeAudioSpeedForConfig(muse, "稍快")).toBe("稍快");
        expect(normalizeMuseAudioSpeed("自然")).toBe("自然");
    });

    test("normalizes Muse mode, voice and timing limits", () => {
        expect(normalizeMuseAudioMode("tts")).toBe("voice");
        expect(normalizeMuseAudioMode("unified_edit")).toBe("voice");
        expect(normalizeMuseAudioMode("mix")).toBe("mix");
        expect(normalizeMuseAudioVoice("alloy")).toBe("");
        expect(normalizeMuseAudioSpeechVoice("tts-1", "alloy")).toBe("alloy");
        expect(normalizeMuseAudioSpeechVoice("tts-1", "")).toBe("alloy");
        expect(normalizeMuseAudioSpeechVoice("muse-audio", "")).toBe("");
        expect(normalizeMuseAudioSpeechVoice("muse-audio", "narrator")).toBe("narrator");
        expect(normalizeMuseAudioDuration("300")).toBe("300");
        expect(normalizeMuseAudioDuration("301")).toBe("300");
        expect(normalizeMuseAudioTimeout("3600")).toBe("3600");
        expect(normalizeMuseAudioTimeout("9000")).toBe("3600");
    });
});
