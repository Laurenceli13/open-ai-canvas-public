import { describe, expect, test } from "bun:test";
import { audioReferenceCapacity, modelCompatibilityError } from "../src/lib/model-selection";
import {
    aliyunAudioFormatOptions,
    aliyunAudioVoiceOptions,
    aliyunAudioVoiceOptionsForModel,
    aliyunCosyVoiceOptions,
    audioFormatOptionsForConfig,
    audioModeOptionsForConfig,
    audioTextStats,
    audioVoiceLabelForConfig,
    audioVoiceOptionSearchText,
    audioVoiceOptionsForConfig,
    audioVoiceRequest,
    canvasAudioSource,
    doubaoAudioVoiceOptions,
    isAliyunCosyVoiceConfig,
    isDoubaoAudioConfig,
    isMiMoAudioConfig,
    isMiMoPresetAudioConfig,
    isMiMoVoiceCloneConfig,
    isMiMoVoiceDesignConfig,
    isMiMoTemporaryFreeAudioModel,
    isMuse2APIAudioConfig,
    isTencentTTSConfig,
    normalizeAudioFormatForConfig,
    normalizeAudioModeForConfig,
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
    mimoAudioModelDisplayName,
    mimoAudioVoiceLabel,
    resolveOfficialAudioVoiceSelection,
    tencentAudioVoiceTier,
    tencentTTSSegments,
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
    test("keeps local profile references separate from provider voice IDs and reference audio", () => {
        const saved = { ...config("minimax-speech"), audioVoice: "profile:mine", audioMode: "tts" };
        expect(audioVoiceLabelForConfig(saved, saved.audioVoice)).toBe("已保存音色");
        expect(audioVoiceRequest(saved)).toEqual({ voiceProfileId: "mine" });
        expect(audioVoiceRequest({ ...saved, audioMode: "unified_edit" })).toEqual({});
        expect(audioVoiceRequest({ ...saved, audioVoice: "male-qn-qingse" })).toEqual({ audioVoice: "male-qn-qingse" });
    });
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

    test("never falls back to another Aliyun model voice catalog", () => {
        const v35 = { ...config("aliyun-cosyvoice"), model: "cosyvoice-v3.5-flash", audioModel: "cosyvoice-v3.5-flash" } as any;
        expect(aliyunAudioVoiceOptionsForModel("cosyvoice-v3.5-flash")).toEqual([]);
        expect(audioVoiceOptionsForConfig(v35)).toEqual([]);
        expect(normalizeAudioVoiceForConfig(v35, "alloy")).toBe("");
        expect(normalizeAudioVoiceForConfig(v35, "custom_voice")).toBe("aliyun:custom_voice");
    });

    test("keeps Aliyun and Tencent text-only while Doubao supports dubbing", () => {
        const aliyun = { ...config("aliyun-cosyvoice"), model: "cosyvoice-v3-flash", audioModel: "cosyvoice-v3-flash" } as any;
        const tencent = { ...config("tencent-tts"), model: "tencent-tts", audioModel: "tencent-tts" } as any;
        const doubao = { ...config("doubao-streaming-tts"), model: "seed-audio-1.0", audioModel: "seed-audio-1.0" } as any;
        expect(audioModeOptionsForConfig(aliyun).map((item) => item.value)).toEqual(["tts"]);
        expect(audioModeOptionsForConfig(tencent).map((item) => item.value)).toEqual(["tts"]);
        expect(normalizeAudioModeForConfig(aliyun, "unified_edit", true)).toBe("tts");
        expect(normalizeAudioModeForConfig(tencent, "auto", true)).toBe("tts");
        expect(audioModeOptionsForConfig(doubao).map((item) => item.value)).toEqual(["tts", "unified_edit"]);
        expect(normalizeAudioModeForConfig(doubao, "auto", true)).toBe("unified_edit");
    });

    test("calculates Tencent auto-splitting with Chinese and ASCII limits", () => {
        expect(tencentTTSSegments("中".repeat(150))).toHaveLength(1);
        expect(tencentTTSSegments("中".repeat(151))).toHaveLength(2);
        expect(tencentTTSSegments("a".repeat(500))).toHaveLength(1);
        expect(tencentTTSSegments("a".repeat(501))).toHaveLength(2);
        expect(tencentTTSSegments(`${"中".repeat(100)}。${"中".repeat(100)}`)[0].endsWith("。")).toBe(true);
        expect(audioTextStats("你好，世界", "tencent")).toMatchObject({ characters: 5, segments: 1 });
        expect(audioTextStats("中".repeat(151), "tencent").segments).toBe(2);
    });

    test("maps Tencent official voice tiers and cloned voices", () => {
        expect(tencentAudioVoiceTier("tencent:402000")).toBe("super_natural_2");
        expect(tencentAudioVoiceTier("tencent:101001")).toBe("premium");
        expect(tencentAudioVoiceTier("tencent:200000400:WCHN-demo")).toBe("clone_2");
        expect(tencentAudioVoiceTier("tencent:100000001")).toBe("clone_1");
        expect(tencentAudioVoiceTier("tencent:300000001")).toBe("clone_basic");
        expect(tencentAudioVoiceTier("unknown")).toBe("default");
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

describe("MiMo-V2.5 TTS audio protocol handling", () => {
    const mimo = (model: string, voice = "alloy") =>
        ({
            ...config("mimo-audio"),
            model,
            audioModel: model,
            audioVoice: voice,
        }) as any;

    test("uses the nine official preset voices, WAV output and text-only mode", () => {
        const preset = mimo("mimo-v2.5-tts");
        expect(isMiMoAudioConfig(preset)).toBe(true);
        expect(isMiMoPresetAudioConfig(preset)).toBe(true);
        expect(isMiMoVoiceDesignConfig(preset)).toBe(false);
        expect(isMiMoVoiceCloneConfig(preset)).toBe(false);
        expect(audioVoiceOptionsForConfig(preset)).toHaveLength(9);
        expect(normalizeAudioVoiceForConfig(preset, "alloy")).toBe("mimo_default");
        expect(normalizeAudioVoiceForConfig(preset, "冰糖")).toBe("冰糖");
        expect(audioVoiceRequest(preset)).toEqual({ audioVoice: "mimo_default" });
        expect(audioFormatOptionsForConfig(preset).map((item) => item.value)).toEqual(["wav"]);
        expect(normalizeAudioFormatForConfig(preset, "mp3")).toBe("wav");
        expect(normalizeAudioFormatForConfig(preset, "wav")).toBe("wav");
        expect(normalizeAudioFormatForConfig(preset, "flac")).toBe("wav");
        expect(audioModeOptionsForConfig(preset).map((item) => item.value)).toEqual(["tts"]);
        expect(normalizeAudioModeForConfig(preset, "unified_edit", true)).toBe("tts");
        expect(normalizeAudioSpeedForConfig(preset, "4")).toBe("1");
    });

    test("distinguishes voice design and voice clone models", () => {
        const design = mimo("mimo-v2.5-tts-voicedesign");
        const clone = mimo("mimo-v2.5-tts-voiceclone");
        expect(isMiMoVoiceDesignConfig(design)).toBe(true);
        expect(isMiMoVoiceCloneConfig(clone)).toBe(true);
        expect(audioVoiceOptionsForConfig(design)).toEqual([]);
        expect(audioVoiceOptionsForConfig(clone)).toEqual([]);
        expect(normalizeAudioVoiceForConfig(design, "冰糖")).toBe("");
        expect(normalizeAudioVoiceForConfig(clone, "冰糖")).toBe("");
        expect(audioVoiceRequest(design)).toEqual({});
        expect(audioVoiceRequest(clone)).toEqual({});
        expect(canvasAudioSource({ ...clone, audioMode: "tts" }, ["参考.mp3"]).label).toBe("参考音频：参考.mp3");
        expect(canvasAudioSource({ ...clone, audioMode: "tts" }, []).label).toBe("音色复刻待连接参考音频");
    });

    test("shows the official model names and limited-time-free status", () => {
        expect(mimoAudioModelDisplayName("mimo-v2.5-tts")).toBe("MiMo-V2.5-TTS");
        expect(mimoAudioModelDisplayName("channel::mimo-v2.5-tts-voicedesign")).toBe("MiMo-V2.5-TTS · 音色设计");
        expect(mimoAudioModelDisplayName("mimo-v2.5-tts-voiceclone")).toBe("MiMo-V2.5-TTS · 音色复刻");
        expect(isMiMoTemporaryFreeAudioModel("mimo-v2.5-tts")).toBe(true);
        expect(isMiMoTemporaryFreeAudioModel("mimo-v2.5-tts-voicedesign")).toBe(true);
        expect(isMiMoTemporaryFreeAudioModel("mimo-v2.5-tts-voiceclone")).toBe(true);
        expect(isMiMoTemporaryFreeAudioModel("other-tts")).toBe(false);
        expect(mimoAudioVoiceLabel("冰糖")).toBe("冰糖 · 中文 · 女声");
    });

    test("only voice clone accepts one connected reference audio", () => {
        const clone = mimo("mimo-v2.5-tts-voiceclone");
        const preset = mimo("mimo-v2.5-tts");
        expect(audioReferenceCapacity(clone, "mimo-v2.5-tts-voiceclone")).toBe(1);
        expect(audioReferenceCapacity(preset, "mimo-v2.5-tts")).toBe(0);
        expect(modelCompatibilityError(clone, "mimo-v2.5-tts-voiceclone", { capability: "audio", input: { textCount: 1, imageCount: 0, videoCount: 0, audioCount: 0, characterCount: 0 } })).toContain("1 段参考音频");
        expect(modelCompatibilityError(clone, "mimo-v2.5-tts-voiceclone", { capability: "audio", input: { textCount: 1, imageCount: 0, videoCount: 0, audioCount: 1, characterCount: 0 } })).toBe("");
        expect(modelCompatibilityError(preset, "mimo-v2.5-tts", { capability: "audio", input: { textCount: 1, imageCount: 0, videoCount: 0, audioCount: 1, characterCount: 0 } })).toContain("不支持参考音频");
    });
});
