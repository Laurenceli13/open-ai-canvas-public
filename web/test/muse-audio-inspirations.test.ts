import { describe, expect, test } from "bun:test";
import { existsSync } from "node:fs";
import { resolve } from "node:path";

import { curatedInspirations, inspirationSources } from "../src/lib/inspirations/catalog";
import { museAudioCategoryLabels, museAudioInspirations, museAudioPresetConfigs } from "../src/lib/inspirations/muse-audio";
import { CANVAS_AUDIO_PRESETS, canvasPromptPresetsForMode } from "../src/lib/prompts/catalog";
import { groupInspirationsBySource } from "../src/services/inspiration-catalog";

describe("Muse Audio prompt library", () => {
    test("ships complete original templates with parameter mapping and local covers", () => {
        expect(museAudioInspirations.length).toBeGreaterThanOrEqual(12);
        expect(new Set(museAudioInspirations.map((item) => item.id)).size).toBe(museAudioInspirations.length);
        expect(new Set(museAudioInspirations.map((item) => item.category))).toEqual(new Set(Object.keys(museAudioCategoryLabels)));
        for (const item of museAudioInspirations) {
            expect(item.mode).toBe("text");
            expect(item.sourceId).toBe("muse-audio");
            expect(item.prompt).toContain("Muse Audio 参数建议");
            expect(item.prompt).toMatch(/mode=(voice|music|mix|auto)/);
            expect(item.prompt).toContain("instructions=");
            if (/mode=(voice|mix|auto)/.test(item.prompt)) expect(item.prompt).toContain("voice=");
            expect(existsSync(resolve(import.meta.dir, "../public", item.image.slice(1)))).toBe(true);
        }
        expect(inspirationSources["muse-audio"].license).toBe("影策原创");
        expect(inspirationSources["muse-video-prompts"].license).toBe("CC BY 4.0");
        expect(inspirationSources["muse-video-prompts"].notice).toContain("原作者");
        expect(inspirationSources["muse-video-prompts"].notice).toContain("原帖");
        expect(inspirationSources.museaigen.license).toBe("MIT");
        expect(inspirationSources.museaigen.notice).toContain("原帖");
        expect(curatedInspirations.filter((item) => item.sourceId === "muse-audio")).toHaveLength(museAudioInspirations.length);
    });

    test("groups static entries under their real source so category labels resolve", () => {
        const grouped = groupInspirationsBySource(curatedInspirations);
        expect(grouped.get("muse-audio")).toHaveLength(museAudioInspirations.length);
        expect(grouped.get("muse-audio")?.every((item) => item.category && museAudioCategoryLabels[item.category])).toBe(true);
        expect(grouped.get("chatgpt-prompts")?.length).toBeGreaterThan(0);
        expect(grouped.get("original")?.some((item) => item.sourceId === "muse-audio")).toBe(false);
    });

    test("exposes every Muse Audio template as an executable audio-node preset", () => {
        expect(CANVAS_AUDIO_PRESETS).toHaveLength(museAudioInspirations.length);
        expect(new Set(CANVAS_AUDIO_PRESETS.map((preset) => preset.id))).toEqual(new Set(museAudioInspirations.map((item) => item.id)));
        expect(new Set(Object.keys(museAudioPresetConfigs))).toEqual(new Set(museAudioInspirations.map((item) => item.id)));
        expect(canvasPromptPresetsForMode("audio")).toEqual(expect.arrayContaining(CANVAS_AUDIO_PRESETS));

        for (const preset of CANVAS_AUDIO_PRESETS) {
            const source = museAudioInspirations.find((item) => item.id === preset.id)!;
            const header = source.prompt.split("\n")[1] || "";
            const params = Object.fromEntries(
                header.split("；").map((entry) => {
                    const separator = entry.indexOf("=");
                    return [entry.slice(0, separator), entry.slice(separator + 1)];
                }),
            );
            const config = preset.audioConfig!;
            expect(preset.modes).toEqual(["audio"]);
            expect(preset.audioConfig).toBe(museAudioPresetConfigs[preset.id]);
            expect(config.audioFormat).toBe("mp3");
            expect(config.audioMuseMode).toBe(params.mode);
            expect(config.audioMuseDuration).toBe(params.duration);
            expect(config.audioMuseTone).toBe(params.tone || "");
            expect(config.audioLanguage).toBe(params.language || "");
            expect(config.audioSpeed).toBe(params.speed || "1");
            expect(config.audioMuseBackground).toBe(params.background || "");
            expect(config.audioInstructions).toBe(params.instructions || "");
            expect(config.audioMuseTimeout).toBe(params.timeout);
            expect(config.audioVoice).toBe(header.includes("（zh-snug-balcony）") ? "zh-snug-balcony" : "");
        }
    });
});
