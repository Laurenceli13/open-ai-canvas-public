import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import {
    filterMuseVoicePack,
    MUSE_VOICE_PACK_SOURCE_COUNT,
    MUSE_VOICE_PACK_VOICE_COUNT,
    museVoiceAccentLabel,
    museVoiceCategoryLabel,
    museVoicePackSearchText,
    museVoiceSampleUrl,
    normalizeMuseVoicePack,
    type MuseVoicePack,
} from "../src/lib/muse-voice-pack";

const rawPack = JSON.parse(readFileSync(new URL("../src/lib/muse-audio-voices-455.json", import.meta.url), "utf8")) as {
    total: number;
    chinese_dedicated: number;
    voices: Array<{ id: string; slug: string; sample: string; uses: string[]; chinese: boolean }>;
};
const pack: MuseVoicePack = normalizeMuseVoicePack(rawPack);
const sampleDir = fileURLToPath(new URL("../public/muse-voice-samples/v1/", import.meta.url));

describe("Muse voice pack", () => {
    test("normalizes the supplied 455-entry pack into 453 unique selectable voices", () => {
        expect(MUSE_VOICE_PACK_SOURCE_COUNT).toBe(455);
        expect(MUSE_VOICE_PACK_VOICE_COUNT).toBe(453);
        expect(rawPack.total).toBe(455);
        expect(rawPack.chinese_dedicated).toBe(15);
        expect(pack.sourceCount).toBe(455);
        expect(pack.voiceCount).toBe(453);
        expect(pack.duplicateCount).toBe(2);
        expect(pack.chineseDedicated).toBe(15);
        expect(pack.voices).toHaveLength(453);
        expect(new Set(pack.voices.map((voice) => voice.id)).size).toBe(453);
        expect(new Set(pack.voices.map((voice) => voice.slug)).size).toBe(453);
        expect(pack.voices.flatMap((voice) => voice.samples)).toHaveLength(455);
    });

    test("keeps both long and short samples for duplicate voice ids", () => {
        const learned = pack.voices.find((voice) => voice.id === "avocado_v2:vd_c8_zh_cn_a19351c1ad4b");
        const pillar = pack.voices.find((voice) => voice.id === "avocado_v2:vd2_exacting_pillar");

        expect(learned?.name).toBe("Learned Lamplight");
        expect(learned?.samples.map((sample) => sample.file)).toEqual(["learned-lamplight.mp3", "learned-lamplight-short.mp3"]);
        expect(learned?.samples.map((sample) => sample.short)).toEqual([false, true]);
        expect(pillar?.name).toBe("Deliberate Pillar");
        expect(pillar?.samples.map((sample) => sample.file)).toEqual(["deliberate-pillar.mp3", "deliberate-pillar-short.mp3"]);
        expect(pillar?.samples.map((sample) => sample.short)).toEqual([false, true]);
    });

    test("keeps every supplied MP3 and exposes the Mellow Saxophone sample", () => {
        const rawFiles = rawPack.voices.map((voice) => voice.sample.replace(/^samples\//, ""));
        const normalizedFiles = pack.voices.flatMap((voice) => voice.samples.map((sample) => sample.file));
        const diskFiles = readdirSync(sampleDir).filter((file) => file.endsWith(".mp3"));

        expect(rawFiles).toHaveLength(455);
        expect(new Set(rawFiles).size).toBe(455);
        expect(normalizedFiles).toHaveLength(455);
        expect(new Set(normalizedFiles).size).toBe(455);
        expect(new Set(normalizedFiles)).toEqual(new Set(rawFiles));
        expect(diskFiles).toHaveLength(455);
        expect(diskFiles.every((file) => existsSync(join(sampleDir, file)))).toBe(true);

        const mellow = pack.voices.find((voice) => voice.name === "Mellow Saxophone");
        expect(mellow).toMatchObject({
            id: "avocado_v2:Lily",
            slug: "mellow-saxophone",
            gender: "F",
            accent: "American",
            accentLabel: "美式英语",
        });
        expect(mellow?.samples[0]).toMatchObject({
            file: "mellow-saxophone.mp3",
            fileName: "mellow-saxophone.mp3",
            label: "试听",
            short: false,
        });
        expect(mellow?.toneLabel).toBe("亲切");
    });

    test("maps accents and categories into readable Chinese labels", () => {
        expect(museVoiceAccentLabel("Chinese (China)")).toBe("中文（中国大陆）");
        expect(museVoiceAccentLabel("Southern American")).toBe("美国南部英语");
        expect(museVoiceAccentLabel("Unknown Accent")).toBe("Unknown Accent");
        expect(museVoiceCategoryLabel("king", "王者/霸总")).toBe("王者/霸总");
        expect(museVoiceCategoryLabel("Professional", "Professional")).toBe("专业");
        expect(museVoiceCategoryLabel("authoritative", "Authoritative")).toBe("权威");
        expect(museVoiceCategoryLabel("custom", "自定义原型")).toBe("自定义原型");
        expect(pack.voices.find((voice) => voice.category === "king")?.categoryLabel).toBe("王者/霸总");
        expect(pack.voices.find((voice) => voice.category === "professional")?.categoryLabel).toBe("专业");
    });

    test("searches names, ids, Chinese labels and sample lines", () => {
        const mellow = pack.voices.find((voice) => voice.slug === "mellow-saxophone");
        expect(mellow ? museVoicePackSearchText(mellow) : "").toContain("avocado_v2:lily");
        expect(mellow ? museVoicePackSearchText(mellow) : "").toContain("美式英语");
        expect(filterMuseVoicePack(pack.voices, { query: "mellow saxophone" })).toHaveLength(1);
        expect(filterMuseVoicePack(pack.voices, { query: "avocado_v2:lily" })[0]?.slug).toBe("mellow-saxophone");
        expect(filterMuseVoicePack(pack.voices, { query: "霸总" })).toHaveLength(8);
        expect(filterMuseVoicePack(pack.voices, { query: "AI鞋设计" }).some((voice) => voice.slug === "mellow-saxophone")).toBe(true);
        expect(filterMuseVoicePack(pack.voices, { query: "你给我听好了" }).length).toBeGreaterThan(0);
    });

    test("filters by use, Chinese dedicated, gender, accent and category", () => {
        const drama = filterMuseVoicePack(pack.voices, { use: "短剧角色" });
        const narration = filterMuseVoicePack(pack.voices, { use: "口播讲解" });
        const commerce = filterMuseVoicePack(pack.voices, { use: "直播带货" });
        const chinese = filterMuseVoicePack(pack.voices, { use: "中文专属" });

        expect(drama).toHaveLength(223);
        expect(drama.every((voice) => voice.uses.includes("短剧角色"))).toBe(true);
        expect(narration).toHaveLength(216);
        expect(commerce).toHaveLength(121);
        expect(chinese).toHaveLength(15);
        expect(chinese.every((voice) => voice.chinese)).toBe(true);
        expect(filterMuseVoicePack(pack, { use: "中文专属" })).toHaveLength(15);
        expect(filterMuseVoicePack(pack.voices, { use: "全部" })).toHaveLength(453);
        expect(filterMuseVoicePack(pack.voices, { gender: "女声" })).toHaveLength(200);
        expect(filterMuseVoicePack(pack.voices, { accent: "中文（中国大陆）" })).toHaveLength(9);
        expect(filterMuseVoicePack(pack.voices, { category: "王者/霸总" })).toHaveLength(8);
        expect(filterMuseVoicePack(pack.voices, { category: "professional" })).toHaveLength(9);
        expect(filterMuseVoicePack(pack.voices, { query: "mellow saxophone", gender: "M" })).toHaveLength(0);
    });

    test("builds safe sample urls and rejects traversal or non-mp3 paths", () => {
        expect(museVoiceSampleUrl("samples/mellow-saxophone.mp3", "/")).toBe("/muse-voice-samples/v1/mellow-saxophone.mp3");
        expect(museVoiceSampleUrl("mellow-saxophone.mp3", "https://cdn.example.com/canvas")).toBe("https://cdn.example.com/canvas/muse-voice-samples/v1/mellow-saxophone.mp3");
        expect(museVoiceSampleUrl("../secret.mp3", "/")).toBe("");
        expect(museVoiceSampleUrl("samples/foo.mp3?download=1", "/")).toBe("");
        expect(museVoiceSampleUrl("samples/foo.wav", "/")).toBe("");
        expect(pack.voices.every((voice) => voice.samples.every((sample) => museVoiceSampleUrl(sample.file, "/").startsWith("/muse-voice-samples/v1/")))).toBe(true);
    });
});
