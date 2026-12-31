import { describe, expect, test } from "bun:test";
import { existsSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { filterMiMoAudioVoices, findMiMoAudioVoice, MIMO_AUDIO_VOICE_COUNT, MIMO_AUDIO_VOICES, MIMO_DEFAULT_AUDIO_VOICE, mimoAudioVoiceOptionLabel, mimoAudioVoiceSampleUrl, normalizeMiMoAudioVoice } from "../src/lib/mimo-audio-voices";

const sampleDir = fileURLToPath(new URL("../public/mimo-voice-samples/20261231/", import.meta.url));

describe("MiMo audio voice catalog", () => {
    test("exposes all nine official preset voice ids with complete metadata", () => {
        expect(MIMO_AUDIO_VOICE_COUNT).toBe(9);
        expect(MIMO_AUDIO_VOICES).toHaveLength(9);
        expect(MIMO_AUDIO_VOICES.map((voice) => voice.voiceId)).toEqual(["mimo_default", "冰糖", "茉莉", "苏打", "白桦", "Mia", "Chloe", "Milo", "Dean"]);
        expect(new Set(MIMO_AUDIO_VOICES.map((voice) => voice.voiceId)).size).toBe(9);
        expect(MIMO_AUDIO_VOICES.every((voice) => voice.name && voice.description && voice.sampleFile.endsWith(".mp3"))).toBe(true);
        expect(MIMO_AUDIO_VOICES.find((voice) => voice.voiceId === MIMO_DEFAULT_AUDIO_VOICE)).toMatchObject({
            language: "中文",
            gender: "N",
            sampleFile: "bingtang.mp3",
        });
    });

    test("keeps the eight supplied MP3 samples on disk and reuses bingtang for the default voice", () => {
        const uniqueFiles = new Set(MIMO_AUDIO_VOICES.map((voice) => voice.sampleFile));
        const diskFiles = readdirSync(sampleDir).filter((file) => file.endsWith(".mp3"));
        expect(uniqueFiles).toEqual(new Set(["bingtang.mp3", "moli.mp3", "suda.mp3", "baihua.mp3", "mia.mp3", "chloe.mp3", "milo.mp3", "dean.mp3"]));
        expect(diskFiles).toHaveLength(8);
        expect(new Set(diskFiles)).toEqual(uniqueFiles);
        expect(diskFiles.every((file) => existsSync(join(sampleDir, file)))).toBe(true);
    });

    test("looks up voices by official id, display name and sample file", () => {
        expect(findMiMoAudioVoice("冰糖")?.name).toBe("Bingtang");
        expect(findMiMoAudioVoice("bingtang")?.voiceId).toBe("冰糖");
        expect(findMiMoAudioVoice("chloe.mp3")?.voiceId).toBe("Chloe");
        expect(findMiMoAudioVoice("mimo_default")?.voiceId).toBe("mimo_default");
        expect(findMiMoAudioVoice("unknown")).toBeUndefined();
        expect(findMiMoAudioVoice("")).toBeUndefined();
    });

    test("filters by query, language and gender", () => {
        expect(filterMiMoAudioVoices({ language: "中文" })).toHaveLength(5);
        expect(filterMiMoAudioVoices({ language: "英文" })).toHaveLength(4);
        expect(filterMiMoAudioVoices({ gender: "女声" }).map((voice) => voice.voiceId)).toEqual(["冰糖", "茉莉", "Mia", "Chloe"]);
        expect(filterMiMoAudioVoices({ gender: "M" }).map((voice) => voice.voiceId)).toEqual(["苏打", "白桦", "Milo", "Dean"]);
        expect(filterMiMoAudioVoices({ query: "chloe" })[0]?.voiceId).toBe("Chloe");
        expect(filterMiMoAudioVoices({ query: "中文 男声" }).map((voice) => voice.voiceId)).toEqual(["苏打", "白桦"]);
        expect(filterMiMoAudioVoices({ query: "chloe", language: "中文" })).toHaveLength(0);
    });

    test("normalizes unknown values to the official default and formats option labels", () => {
        expect(normalizeMiMoAudioVoice("Chloe")).toBe("Chloe");
        expect(normalizeMiMoAudioVoice("alloy")).toBe("mimo_default");
        expect(normalizeMiMoAudioVoice("")).toBe("mimo_default");
        expect(mimoAudioVoiceOptionLabel(MIMO_AUDIO_VOICES[0])).toBe("MiMo 默认 · 中文 · 中性");
        expect(mimoAudioVoiceOptionLabel(findMiMoAudioVoice("冰糖")!)).toBe("冰糖 · 中文 · 女声");
    });

    test("builds safe versioned sample URLs and rejects unknown or traversal input", () => {
        expect(mimoAudioVoiceSampleUrl("冰糖", "/")).toBe("/mimo-voice-samples/20261231/bingtang.mp3");
        expect(mimoAudioVoiceSampleUrl("Chloe", "https://cdn.example.com/canvas")).toBe("https://cdn.example.com/canvas/mimo-voice-samples/20261231/chloe.mp3");
        expect(mimoAudioVoiceSampleUrl("milo.mp3", "https://cdn.example.com/canvas/")).toBe("https://cdn.example.com/canvas/mimo-voice-samples/20261231/milo.mp3");
        expect(mimoAudioVoiceSampleUrl("../secret.mp3", "/")).toBe("");
        expect(mimoAudioVoiceSampleUrl("mimo-v2.5-tts-voicedesign", "/")).toBe("");
        expect(mimoAudioVoiceSampleUrl("", "/")).toBe("");
    });
});
