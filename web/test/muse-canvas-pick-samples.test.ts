import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { findMuseCanvasPickSample, MUSE_CANVAS_PICK_SAMPLE_COUNT, MUSE_CANVAS_PICK_SAMPLES, museCanvasPickSampleUrl } from "../src/lib/muse-canvas-pick-samples";

type RawCanvasPick = {
    id: string;
    name: string;
    name_zh: string;
    language: string;
    uses: string[];
    sample: string;
};

const rawPack = JSON.parse(readFileSync(new URL("../src/lib/muse-audio-voices-486-v4.json", import.meta.url), "utf8")) as {
    canvas_picks: number;
    voices: RawCanvasPick[];
};
const rawPicks = rawPack.voices.filter((voice) => voice.uses.includes("画布精选"));
const sampleDir = fileURLToPath(new URL("../public/muse-voice-samples/v4/", import.meta.url));

const expectedMenuIds = [
    "zh-snug-balcony",
    "zh-reassuring-glider",
    "zh-delightful-riverboat",
    "zh-even-snowfall",
    "zh-learned-lamplight",
    "zh-jocular-seesaw",
    "zh-drifting-riverside",
    "zh-imposing-redwood",
    "zh-rustling-orchard",
    "ja-articulate-podium",
    "ja-tender-chime",
    "ja-affirming-bookmark",
    "ja-chipper-confetti",
    "ja-impish-jellybean",
    "ja-eloquent-lamp",
    "ko-measured-overpass",
    "ko-affable-sailboat",
    "ko-vibrant-xylophone",
    "ko-clipped-bookmark",
    "ko-buoyant-ribbon",
    "ko-wry-tugboat",
    "en-confident-trumpet",
    "en-intense-cymbal",
    "en-ethereal-star",
    "en-coppery-crown",
    "en-satiny-moon",
    "en-warm-pebble",
    "en-spirited-firecracker",
    "en-lively-cave",
    "en-soothing-ribbon",
    "en-mellow-saxophone",
];

describe("Muse canvas pick samples", () => {
    test("maps all 31 canvas picks to unique menu ids, official voice ids and v4 files", () => {
        expect(rawPack.canvas_picks).toBe(31);
        expect(rawPicks).toHaveLength(31);
        expect(MUSE_CANVAS_PICK_SAMPLE_COUNT).toBe(31);
        expect(MUSE_CANVAS_PICK_SAMPLES).toHaveLength(31);
        expect(MUSE_CANVAS_PICK_SAMPLES.map((sample) => sample.menuId)).toEqual(expectedMenuIds);
        expect(new Set(MUSE_CANVAS_PICK_SAMPLES.map((sample) => sample.menuId)).size).toBe(31);
        expect(new Set(MUSE_CANVAS_PICK_SAMPLES.map((sample) => sample.officialVoiceId)).size).toBe(31);
        expect(new Set(MUSE_CANVAS_PICK_SAMPLES.map((sample) => sample.sampleFile)).size).toBe(31);
    });

    test("matches every curated v4 record by official voice id and file", () => {
        const byVoiceId = new Map(MUSE_CANVAS_PICK_SAMPLES.map((sample) => [sample.officialVoiceId, sample]));
        for (const raw of rawPicks) {
            const mapped = byVoiceId.get(raw.id);
            const expectedFile = raw.sample.replace(/^samples\//, "");
            expect(mapped).toMatchObject({
                officialVoiceId: raw.id,
                nameZh: raw.name_zh,
                officialName: raw.name,
                language: raw.language,
                sampleFile: expectedFile,
            });
            expect(mapped?.sampleFile).toMatch(/^canvas-[a-z0-9-]+\.mp3$/);
        }
    });

    test("keeps all 31 curated MP3 files present and unique in the v4 directory", () => {
        const diskFiles = new Set(readdirSync(sampleDir).filter((file) => file.endsWith(".mp3")));
        expect(diskFiles.size).toBe(486);
        for (const sample of MUSE_CANVAS_PICK_SAMPLES) {
            expect(sample.sampleFile.startsWith("canvas-")).toBe(true);
            expect(existsSync(join(sampleDir, sample.sampleFile))).toBe(true);
            expect(diskFiles.has(sample.sampleFile)).toBe(true);
        }
    });

    test("looks up curated samples by menu id, official voice id and display names", () => {
        expect(findMuseCanvasPickSample("en-mellow-saxophone")).toMatchObject({
            officialVoiceId: "avocado_v2:Lily",
            nameZh: "醇厚萨克斯",
            officialName: "Mellow Saxophone",
            sampleFile: "canvas-mellow-saxophone.mp3",
        });
        expect(findMuseCanvasPickSample("avocado_v2:Lily")?.menuId).toBe("en-mellow-saxophone");
        expect(findMuseCanvasPickSample("醇厚萨克斯")?.menuId).toBe("en-mellow-saxophone");
        expect(findMuseCanvasPickSample("mellow saxophone")?.menuId).toBe("en-mellow-saxophone");
        expect(findMuseCanvasPickSample("avocado_v2:missing")).toBeUndefined();
        expect(findMuseCanvasPickSample("")).toBeUndefined();
    });

    test("builds versioned v4 URLs from menu ids and official voice ids", () => {
        expect(museCanvasPickSampleUrl("zh-snug-balcony", "/")).toBe("/muse-voice-samples/v4/canvas-snug-balcony.mp3");
        expect(museCanvasPickSampleUrl("avocado_v2:Lily", "https://cdn.example.com/canvas")).toBe("https://cdn.example.com/canvas/muse-voice-samples/v4/canvas-mellow-saxophone.mp3");
        expect(museCanvasPickSampleUrl("en-mellow-saxophone", "https://cdn.example.com/canvas/")).toBe("https://cdn.example.com/canvas/muse-voice-samples/v4/canvas-mellow-saxophone.mp3");
        expect(museCanvasPickSampleUrl("../secret.mp3", "/")).toBe("");
        expect(museCanvasPickSampleUrl("avocado_v2:missing", "/")).toBe("");
        expect(museCanvasPickSampleUrl("", "/")).toBe("");
    });
});
