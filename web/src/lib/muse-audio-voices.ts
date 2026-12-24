export type MuseAudioVoice = {
    id: string;
    name: string;
    nameZh: string;
    officialName: string;
    officialVoiceId: string;
    language: string;
    languageZh: string;
    officialLanguage: string;
    tone: string;
    toneZh: string;
    categories: string[];
    categoryLabelsZh: string[];
    scenarioZh: string;
};

export type MuseAudioVoiceCatalog = {
    object: string;
    count: number;
    officialCatalogSize: number;
    officialCatalogCheckedAt: string;
    categories: Array<{ id: string; nameZh: string }>;
    languages: Array<{ code: string; nameZh: string; officialName: string }>;
    data: MuseAudioVoice[];
};

type RawRecord = Record<string, unknown>;

const record = (value: unknown): RawRecord => (value && typeof value === "object" && !Array.isArray(value) ? (value as RawRecord) : {});
const text = (value: unknown) => (typeof value === "string" ? value.trim() : "");
const number = (value: unknown) => (typeof value === "number" && Number.isFinite(value) ? value : 0);
const textList = (value: unknown, limit = 12) => (Array.isArray(value) ? value.map(text).filter(Boolean).slice(0, limit) : []);
const firstText = (...values: unknown[]) => values.map(text).find(Boolean) || "";

export function normalizeMuseAudioVoiceCatalog(value: unknown): MuseAudioVoiceCatalog {
    const payload = record(value);
    const voices: MuseAudioVoice[] = [];
    const seen = new Set<string>();
    for (const raw of Array.isArray(payload.data) ? payload.data.slice(0, 500) : []) {
        const item = record(raw);
        const id = text(item.id);
        if (!id || seen.has(id)) continue;
        seen.add(id);
        const nameZh = text(item.nameZh) || text(item.name_zh);
        const officialName = text(item.officialName) || text(item.official_name);
        voices.push({
            id,
            name: firstText(item.name, nameZh, officialName, id),
            nameZh,
            officialName,
            officialVoiceId: text(item.officialVoiceId) || text(item.official_voice_id),
            language: text(item.language),
            languageZh: text(item.languageZh) || text(item.language_zh),
            officialLanguage: text(item.officialLanguage) || text(item.official_language),
            tone: text(item.tone),
            toneZh: text(item.toneZh) || text(item.tone_zh),
            categories: textList(item.categories),
            categoryLabelsZh: textList(item.categoryLabelsZh ?? item.category_labels_zh),
            scenarioZh: text(item.scenarioZh) || text(item.scenario_zh),
        });
    }
    const categories = (Array.isArray(payload.categories) ? payload.categories : [])
        .map((raw) => {
            const item = record(raw);
            return { id: text(item.id), nameZh: text(item.nameZh) || text(item.name_zh) };
        })
        .filter((item) => item.id);
    const languages = (Array.isArray(payload.languages) ? payload.languages : [])
        .map((raw) => {
            const item = record(raw);
            return { code: text(item.code), nameZh: text(item.nameZh) || text(item.name_zh), officialName: text(item.officialName) || text(item.official_name) };
        })
        .filter((item) => item.code);
    return {
        object: text(payload.object) || "audio.voice.list",
        count: voices.length,
        officialCatalogSize: number(payload.officialCatalogSize ?? payload.official_catalog_size),
        officialCatalogCheckedAt: text(payload.officialCatalogCheckedAt) || text(payload.official_catalog_checked_at),
        categories,
        languages,
        data: voices,
    };
}

export function museAudioVoiceSearchText(voice: MuseAudioVoice) {
    return [voice.id, voice.name, voice.nameZh, voice.officialName, voice.officialVoiceId, voice.language, voice.languageZh, voice.officialLanguage, voice.tone, voice.toneZh, voice.scenarioZh, ...voice.categories, ...voice.categoryLabelsZh]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
}

export function museAudioVoiceOptionLabel(voice: MuseAudioVoice) {
    return [voice.name, voice.officialName, voice.languageZh || voice.language, voice.toneZh || voice.tone].filter(Boolean).join(" · ");
}

export function findMuseAudioVoice(catalog: MuseAudioVoiceCatalog | null, value: string) {
    const normalized = value.trim().toLowerCase();
    if (!normalized) return undefined;
    return catalog?.data.find((voice) => [voice.id, voice.name, voice.nameZh, voice.officialName, voice.officialVoiceId].some((item) => item.trim().toLowerCase() === normalized));
}
