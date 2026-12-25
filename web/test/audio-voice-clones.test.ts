import { describe, expect, test } from "bun:test";
import { audioVoiceCloneProvider } from "../src/services/api/audio-voice-clones";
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
});
