import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import {
    filterMuseVoicePack,
    MUSE_VOICE_PACK_CANVAS_PICK_COUNT,
    MUSE_VOICE_PACK_SOURCE_COUNT,
    MUSE_VOICE_PACK_STARTER_COUNT,
    MUSE_VOICE_PACK_VOICE_COUNT,
    museVoiceAccentLabel,
    museVoiceCategoryLabel,
    museVoicePackSearchText,
    museVoiceSampleUrl,
    normalizeMuseVoicePack,
    type MuseVoicePack,
} from "../src/lib/muse-voice-pack";

const rawPack = JSON.parse(readFileSync(new URL("../src/lib/muse-audio-voices-486-v4.json", import.meta.url), "utf8")) as {
    total: number;
    chinese_dedicated: number;
    canvas_picks: number;
    voices: Array<{ id: string; slug: string; sample: string; uses: string[]; chinese: boolean; sample_category?: string }>;
};
const rawStarterPack = JSON.parse(readFileSync(new URL("../src/lib/muse-audio-voices-starter-37-v2.json", import.meta.url), "utf8")) as {
    total: number;
    version: string;
    voices: Array<{ id: string; slug: string; sample: string; sample_line: string; starter_group: string; sample_category: string }>;
};
const pack: MuseVoicePack = normalizeMuseVoicePack(rawPack, rawStarterPack);
const sampleDir = fileURLToPath(new URL("../public/muse-voice-samples/v4/", import.meta.url));

describe("Muse voice pack v4", () => {
    test("normalizes the supplied 486-entry pack into 459 unique selectable voices", () => {
        expect(MUSE_VOICE_PACK_SOURCE_COUNT).toBe(486);
        expect(MUSE_VOICE_PACK_VOICE_COUNT).toBe(459);
        expect(MUSE_VOICE_PACK_CANVAS_PICK_COUNT).toBe(31);
        expect(MUSE_VOICE_PACK_STARTER_COUNT).toBe(37);
        expect(rawPack.total).toBe(486);
        expect(rawPack.chinese_dedicated).toBe(15);
        expect(rawPack.canvas_picks).toBe(31);
        expect(pack.sourceCount).toBe(486);
        expect(pack.voiceCount).toBe(459);
        expect(pack.duplicateCount).toBe(27);
        expect(pack.chineseDedicated).toBe(15);
        expect(pack.canvasPickCount).toBe(31);
        expect(pack.starterCount).toBe(37);
        expect(pack.voices).toHaveLength(459);
        expect(new Set(pack.voices.map((voice) => voice.id)).size).toBe(459);
        expect(new Set(pack.voices.map((voice) => voice.slug)).size).toBe(459);
        expect(pack.voices.flatMap((voice) => voice.samples)).toHaveLength(486);
    });

    test("keeps every duplicate-ID sample group required by the v4 dedupe patch", () => {
        const duplicateGroups = pack.voices.filter((voice) => voice.samples.length > 1);
        expect(duplicateGroups).toHaveLength(26);
        expect(duplicateGroups.reduce((count, voice) => count + voice.samples.length - 1, 0)).toBe(27);
        expect(duplicateGroups.filter((voice) => voice.canvasPick)).toHaveLength(25);
        expect(duplicateGroups.every((voice) => new Set(voice.samples.map((sample) => sample.file)).size === voice.samples.length)).toBe(true);
    });

    test("adds the v2 starter pack in source order without losing merged samples", () => {
        const starter = filterMuseVoicePack(pack, { use: "首选" });
        expect(rawStarterPack.total).toBe(37);
        expect(rawStarterPack.version).toBe("v2-2026-12-29");
        expect(rawStarterPack.voices).toHaveLength(37);
        expect(starter).toHaveLength(37);
        expect(starter.map((voice) => voice.starterOrder)).toEqual(Array.from({ length: 37 }, (_, index) => index + 1));
        expect(new Set(starter.map((voice) => voice.id)).size).toBe(37);
        expect(starter.every((voice) => voice.starter)).toBe(true);
        expect(starter[0]).toMatchObject({
            id: "avocado_v2:vd2_exacting_pillar",
            slug: "deliberate-pillar",
            starterGroup: "中文专属15（口播/直播优先）",
        });
        expect(starter[36]).toMatchObject({
            slug: "heartfelt-boot",
            starterGroup: "短剧原型·少年",
        });
        expect(filterMuseVoicePack(pack, { use: "starter" })).toHaveLength(37);
        expect(filterMuseVoicePack(pack, { use: "首选 37" })).toHaveLength(37);

        const bySlug = new Map(pack.voices.map((voice) => [voice.slug, voice]));
        for (const raw of rawStarterPack.voices) {
            const voice = bySlug.get(raw.slug);
            const file = raw.sample.replace(/^samples\//, "");
            expect(voice?.id).toBe(raw.id);
            expect(voice?.samples.find((sample) => sample.file === file)).toMatchObject({
                file,
                line: raw.sample_line,
                category: raw.sample_category,
            });
        }
    });

    test("merges old long/short samples and puts curated samples first", () => {
        const learned = pack.voices.find((voice) => voice.id === "avocado_v2:vd_c8_zh_cn_a19351c1ad4b");
        const pillar = pack.voices.find((voice) => voice.id === "avocado_v2:vd2_exacting_pillar");

        expect(learned?.nameZh).toBe("博学灯火");
        expect(learned?.canvasPick).toBe(true);
        expect(learned?.samples.map((sample) => sample.file)).toEqual(["canvas-learned-lamplight.mp3", "learned-lamplight.mp3", "learned-lamplight-short.mp3"]);
        expect(learned?.samples.map((sample) => sample.kind)).toEqual(["canvas_pick", "general", "short"]);
        expect(learned?.samples.map((sample) => sample.label)).toEqual(["画布精选试听", "试听", "短版试听"]);
        expect(pillar?.name).toBe("Deliberate Pillar");
        expect(pillar?.canvasPick).toBe(false);
        expect(pillar?.samples.map((sample) => sample.file)).toEqual(["deliberate-pillar.mp3", "deliberate-pillar-short.mp3"]);
        expect(pillar?.samples.map((sample) => sample.short)).toEqual([false, true]);
    });

    test("keeps every supplied v4 MP3 and exposes the new curated Mellow Saxophone sample", () => {
        const rawFiles = rawPack.voices.map((voice) => voice.sample.replace(/^samples\//, ""));
        const normalizedFiles = pack.voices.flatMap((voice) => voice.samples.map((sample) => sample.file));
        const diskFiles = readdirSync(sampleDir).filter((file) => file.endsWith(".mp3"));

        expect(rawFiles).toHaveLength(486);
        expect(new Set(rawFiles).size).toBe(486);
        expect(normalizedFiles).toHaveLength(486);
        expect(new Set(normalizedFiles).size).toBe(486);
        expect(new Set(normalizedFiles)).toEqual(new Set(rawFiles));
        expect(diskFiles).toHaveLength(486);
        expect(diskFiles.every((file) => existsSync(join(sampleDir, file)))).toBe(true);

        const mellow = pack.voices.find((voice) => voice.id === "avocado_v2:Lily");
        expect(mellow).toMatchObject({
            name: "Mellow Saxophone",
            nameZh: "醇厚萨克斯",
            slug: "mellow-saxophone",
            gender: "F",
            language: "英语",
            accent: "American",
            accentLabel: "美式英语",
            canvasPick: true,
        });
        expect(mellow?.samples[0]).toMatchObject({
            file: "canvas-mellow-saxophone.mp3",
            fileName: "canvas-mellow-saxophone.mp3",
            label: "画布精选试听",
            kind: "canvas_pick",
            short: false,
            category: "画布精选",
        });
        expect(mellow?.samples[1]).toMatchObject({
            file: "mellow-saxophone.mp3",
            label: "试听",
            kind: "general",
        });
        expect(mellow?.toneLabel).toBe("亲切");
    });

    test("supports curated-only voices and neutral gender", () => {
        const elven = pack.voices.find((voice) => voice.id === "avocado_v2:ElvenWizard");
        expect(elven).toMatchObject({
            name: "Ethereal Star",
            nameZh: "空灵之星",
            slug: "canvas-ethereal-star",
            gender: "N",
            genderLabel: "中性",
            language: "英语",
            canvasPick: true,
        });
        expect(elven?.samples.map((sample) => sample.file)).toEqual(["canvas-ethereal-star.mp3"]);

        const korean = pack.voices.filter((voice) => voice.language === "韩语" && voice.canvasPick);
        expect(korean).toHaveLength(6);
        expect(korean.every((voice) => voice.samples[0]?.kind === "canvas_pick")).toBe(true);
    });

    test("maps accents and categories into readable Chinese labels", () => {
        expect(museVoiceAccentLabel("Chinese (China)")).toBe("中文（中国大陆）");
        expect(museVoiceAccentLabel("Southern American")).toBe("美国南部英语");
        expect(museVoiceAccentLabel("English")).toBe("英语");
        expect(museVoiceAccentLabel("Unknown Accent")).toBe("Unknown Accent");
        expect(museVoiceCategoryLabel("king", "王者/霸总")).toBe("王者/霸总");
        expect(museVoiceCategoryLabel("Professional", "Professional")).toBe("专业");
        expect(museVoiceCategoryLabel("authoritative", "Authoritative")).toBe("权威");
        expect(museVoiceCategoryLabel("custom", "自定义原型")).toBe("自定义原型");
        expect(pack.voices.find((voice) => voice.category === "king")?.categoryLabel).toBe("王者/霸总");
        expect(pack.voices.find((voice) => voice.category === "professional")?.categoryLabel).toBe("专业");
    });

    test("searches names, Chinese names, ids, languages, sample categories and new sample lines", () => {
        const mellow = pack.voices.find((voice) => voice.id === "avocado_v2:Lily");
        const searchText = mellow ? museVoicePackSearchText(mellow) : "";
        expect(searchText).toContain("avocado_v2:lily");
        expect(searchText).toContain("美式英语");
        expect(searchText).toContain("醇厚萨克斯");
        expect(searchText).toContain("画布精选");
        expect(filterMuseVoicePack(pack, { query: "mellow saxophone" })[0]?.id).toBe("avocado_v2:Lily");
        expect(filterMuseVoicePack(pack, { query: "醇厚萨克斯" })[0]?.id).toBe("avocado_v2:Lily");
        expect(filterMuseVoicePack(pack, { query: "暖阳阳台" })[0]?.id).toBe("avocado_v2:MAI_01_zh_cn_2dcea7d1");
        expect(filterMuseVoicePack(pack, { query: "霸总" })).toHaveLength(8);
        expect(filterMuseVoicePack(pack, { query: "八百标兵" }).some((voice) => voice.chinese)).toBe(true);
        expect(filterMuseVoicePack(pack, { query: "我知天高" })).toHaveLength(31);
        expect(filterMuseVoicePack(pack, { query: "口播带货" }).length).toBeGreaterThan(0);
    });

    test("filters curated picks in the live 31-voice menu order", () => {
        const picks = filterMuseVoicePack(pack, { use: "画布精选" });
        expect(picks).toHaveLength(31);
        expect(picks.every((voice) => voice.canvasPick)).toBe(true);
        expect(picks.map((voice) => voice.canvasPickOrder)).toEqual(Array.from({ length: 31 }, (_, index) => index + 1));
        expect(picks[0]).toMatchObject({ id: "avocado_v2:MAI_01_zh_cn_2dcea7d1", nameZh: "暖阳阳台", language: "中文" });
        expect(picks[30]).toMatchObject({ id: "avocado_v2:Lily", nameZh: "醇厚萨克斯", language: "英语" });
        expect(filterMuseVoicePack(pack, { use: "canvas" })).toHaveLength(31);
    });

    test("filters by existing uses, Chinese dedicated, gender, accent and category", () => {
        const drama = filterMuseVoicePack(pack, { use: "短剧角色" });
        const narration = filterMuseVoicePack(pack, { use: "口播讲解" });
        const commerce = filterMuseVoicePack(pack, { use: "直播带货" });
        const chinese = filterMuseVoicePack(pack, { use: "中文专属" });

        expect(drama).toHaveLength(223);
        expect(drama.every((voice) => voice.uses.includes("短剧角色"))).toBe(true);
        expect(narration).toHaveLength(216);
        expect(commerce).toHaveLength(121);
        expect(chinese).toHaveLength(15);
        expect(chinese.every((voice) => voice.chinese)).toBe(true);
        expect(filterMuseVoicePack(pack, { use: "全部" })).toHaveLength(459);
        expect(filterMuseVoicePack(pack, { gender: "中性" })).toHaveLength(1);
        expect(filterMuseVoicePack(pack, { accent: "中文（中国大陆）" }).length).toBeGreaterThanOrEqual(9);
        expect(filterMuseVoicePack(pack, { category: "王者/霸总" })).toHaveLength(8);
        expect(filterMuseVoicePack(pack, { category: "professional" })).toHaveLength(9);
        expect(filterMuseVoicePack(pack, { query: "mellow saxophone", gender: "M" })).toHaveLength(0);
    });

    test("builds safe v4 sample urls and rejects traversal or non-mp3 paths", () => {
        expect(museVoiceSampleUrl("samples/canvas-mellow-saxophone.mp3", "/")).toBe("/muse-voice-samples/v4/canvas-mellow-saxophone.mp3");
        expect(museVoiceSampleUrl("mellow-saxophone.mp3", "https://cdn.example.com/canvas")).toBe("https://cdn.example.com/canvas/muse-voice-samples/v4/mellow-saxophone.mp3");
        expect(museVoiceSampleUrl("../secret.mp3", "/")).toBe("");
        expect(museVoiceSampleUrl("samples/foo.mp3?download=1", "/")).toBe("");
        expect(museVoiceSampleUrl("samples/foo.wav", "/")).toBe("");
        expect(pack.voices.every((voice) => voice.samples.every((sample) => museVoiceSampleUrl(sample.file, "/").startsWith("/muse-voice-samples/v4/")))).toBe(true);
    });
});
