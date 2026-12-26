import { describe, expect, test } from "bun:test";
import { audioVoiceCloneCapabilities, audioVoiceCloneProvider } from "../src/services/api/audio-voice-clones";
import { normalizeOfficialAudioVoiceCatalog } from "../src/services/api/audio";
import { createModelChannel, defaultConfig } from "../src/stores/use-config-store";

function config(protocol: string, scope: "system" | "user") {
    const model = protocol === "doubao-streaming-tts" ? "seed-audio-1.0" : protocol === "tencent-tts" ? "tencent-tts" : "cosyvoice-v3-flash";
    return {
        ...defaultConfig,
        model,
        audioModel: model,
        channels: [createModelChannel({ id: `${protocol}-${scope}`, models: [model], interfaceType: protocol, scope })],
    };
}

describe("audio voice clone provider", () => {
    test("enables cloning only for system channels with an official clone protocol", () => {
        expect(audioVoiceCloneProvider(config("doubao-streaming-tts", "system"))).toBe("doubao");
        expect(audioVoiceCloneProvider(config("tencent-tts", "system"))).toBe("tencent");
        expect(audioVoiceCloneProvider(config("aliyun-cosyvoice", "system"))).toBe("aliyun");
        expect(audioVoiceCloneProvider(config("doubao-streaming-tts", "user"))).toBeNull();
        expect(audioVoiceCloneProvider(config("openai-audio", "system"))).toBeNull();
    });

    test("exposes demo audio and sample transcript fields only for Doubao", () => {
        expect(audioVoiceCloneCapabilities("doubao")).toEqual({ demoAudio: true, sampleTranscript: true });
        expect(audioVoiceCloneCapabilities("aliyun")).toEqual({ demoAudio: false, sampleTranscript: false });
        expect(audioVoiceCloneCapabilities("tencent")).toEqual({ demoAudio: false, sampleTranscript: false });
    });

    test("normalizes versioned official voice catalogs", () => {
        const catalog = normalizeOfficialAudioVoiceCatalog(
            {
                version: 3,
                syncedAt: "2026-12-26T00:00:00Z",
                data: [{ id: "longanyang", label: "龙安洋", language: "中文", sampleUrl: "https://example.com/a.mp3" }],
            },
            "aliyun",
        );
        expect(catalog).toMatchObject({ provider: "aliyun", version: 3, syncedAt: "2026-12-26T00:00:00Z" });
        expect(catalog.data[0]).toMatchObject({ value: "aliyun:longanyang", voiceId: "longanyang", label: "龙安洋", language: "中文" });
    });
});
