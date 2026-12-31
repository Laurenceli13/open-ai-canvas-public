export const MUSE_VOICE_PACK_SOURCE_COUNT = 486;
export const MUSE_VOICE_PACK_VOICE_COUNT = 459;
export const MUSE_VOICE_PACK_CANVAS_PICK_COUNT = 31;
export const MUSE_VOICE_PACK_STARTER_COUNT = 37;
export const MUSE_VOICE_SAMPLE_ROOT = "muse-voice-samples/v4";
export const MUSE_VOICE_USES = ["短剧角色", "口播讲解", "直播带货", "画布精选"] as const;

export type MuseVoiceUse = (typeof MUSE_VOICE_USES)[number];
export type MuseVoiceGender = "F" | "M" | "N" | "";
export type MuseVoiceSampleKind = "canvas_pick" | "short" | "general";

export type MuseVoiceSample = {
    file: string;
    fileName: string;
    label: string;
    line: string;
    short: boolean;
    kind: MuseVoiceSampleKind;
    category: string;
};

export type MuseVoicePackVoice = {
    id: string;
    slug: string;
    name: string;
    nameZh: string;
    gender: MuseVoiceGender;
    genderLabel: string;
    accent: string;
    accentLabel: string;
    language: string;
    languageLabel: string;
    tone: string;
    toneZh: string;
    toneLabel: string;
    description: string;
    chinese: boolean;
    uses: MuseVoiceUse[];
    starter: boolean;
    starterGroup: string;
    starterOrder: number;
    canvasPick: boolean;
    canvasPickOrder: number;
    category: string;
    categoryLabel: string;
    archetype: string;
    archetypeLabel: string;
    samples: MuseVoiceSample[];
};

export type MuseVoicePack = {
    sourceCount: number;
    voiceCount: number;
    chineseDedicated: number;
    canvasPickCount: number;
    starterCount: number;
    duplicateCount: number;
    voices: MuseVoicePackVoice[];
};

export type MuseVoicePackFilter = {
    query?: string;
    use?: string;
    gender?: string;
    accent?: string;
    category?: string;
};

export type MuseVoice = MuseVoicePackVoice;
export type MuseVoiceFilter = MuseVoicePackFilter;

type RawRecord = Record<string, unknown>;

const record = (value: unknown): RawRecord => (value && typeof value === "object" && !Array.isArray(value) ? (value as RawRecord) : {});
const text = (value: unknown) => (typeof value === "string" ? value.trim() : "");
const number = (value: unknown) => (typeof value === "number" && Number.isFinite(value) ? value : 0);
const truthy = (value: unknown) => value === true || value === "true" || value === 1;
const hasCjk = (value: string) => /[\u3400-\u9fff]/u.test(value);
const useSet = new Set<string>(MUSE_VOICE_USES);

const MUSE_VOICE_ACCENT_LABELS: Readonly<Record<string, string>> = {
    american: "美式英语",
    australian: "澳大利亚英语",
    brazilian: "巴西口音",
    "brazilian portuguese": "巴西葡萄牙语",
    british: "英式英语",
    californian: "加州英语",
    canadian: "加拿大英语",
    chinese: "中文",
    "chinese (china)": "中文（中国大陆）",
    "dutch (netherlands)": "荷兰语（荷兰）",
    english: "英语",
    "european portuguese": "欧洲葡萄牙语",
    "european spanish": "欧洲西班牙语",
    filipino: "菲律宾英语",
    finnish: "芬兰语",
    french: "法语",
    "french (france)": "法语（法国）",
    "french canadian": "加拿大法语",
    "german (germany)": "德语（德国）",
    "hindi (india)": "印地语（印度）",
    indian: "印度英语",
    indonesian: "印尼语",
    irish: "爱尔兰英语",
    italian: "意大利语",
    jamaican: "牙买加英语",
    japanese: "日语",
    kenyan: "肯尼亚英语",
    korean: "韩语",
    "korean (south korea)": "韩语（韩国）",
    london: "伦敦英语",
    malaysian: "马来西亚英语",
    "mexican spanish": "墨西哥西班牙语",
    "middle eastern": "中东口音",
    "midwestern american": "美国中西部英语",
    "new york": "纽约英语",
    "new zealand": "新西兰英语",
    nigerian: "尼日利亚英语",
    "polish (poland)": "波兰语（波兰）",
    "portuguese (brazil)": "葡萄牙语（巴西）",
    "portuguese (portugal)": "葡萄牙语（葡萄牙）",
    russian: "俄语",
    scottish: "苏格兰英语",
    singaporean: "新加坡英语",
    "south african": "南非英语",
    "southern american": "美国南部英语",
    spanish: "西班牙语",
    "spanish (mexico)": "西班牙语（墨西哥）",
    "spanish (spain)": "西班牙语（西班牙）",
    "tamil (india)": "泰米尔语（印度）",
    thai: "泰语",
    trinidadian: "特立尼达英语",
    vietnamese: "越南语",
    zimbabwean: "津巴布韦英语",
};

const MUSE_VOICE_CATEGORY_LABELS: Readonly<Record<string, string>> = {
    angry: "愤怒",
    animated: "生动",
    announcer: "播音员",
    authoritative: "权威",
    boy: "少年",
    breathy: "气声",
    bright: "明亮",
    calm: "平静",
    cheerful: "开朗",
    clear: "清晰",
    commanding: "威严",
    composed: "沉稳",
    confident: "自信",
    conversational: "对话感",
    cool: "冷静",
    crisp: "清脆",
    dark: "阴沉",
    deep: "低沉",
    dramatic: "戏剧感",
    elderly: "年长",
    emotional: "富有情感",
    energetic: "有活力",
    excited: "兴奋",
    expressive: "表现力强",
    father: "父亲",
    fearful: "怯懦",
    friendly: "友好",
    gentle: "温柔",
    gravelly: "粗粝沙哑",
    gruff: "粗犷",
    happy: "开朗",
    hero: "英雄",
    host: "主持人",
    husky: "沙哑",
    intense: "强烈",
    kind: "慈祥",
    king: "王者/霸总",
    light: "轻盈",
    lively: "活泼",
    mature: "成熟",
    mellow: "醇厚",
    narrator: "旁白",
    old: "老者",
    playful: "俏皮",
    powerful: "有力",
    professional: "专业",
    raspy: "沙哑",
    relaxed: "松弛",
    resonant: "共鸣感",
    rich: "醇厚",
    sad: "悲伤",
    serious: "严肃",
    sincere: "真诚",
    smooth: "顺滑",
    soft: "柔和",
    soothing: "舒缓",
    stern: "严厉",
    storytelling: "叙事感",
    strong: "强有力",
    sweet: "甜美",
    theatrical: "舞台腔",
    upbeat: "活泼",
    warm: "温暖",
    whisper: "低语",
    wise: "睿智",
    young: "年轻",
    youthful: "青春",
};

export function museVoiceAccentLabel(value: string) {
    const accent = text(value);
    if (!accent) return "";
    return MUSE_VOICE_ACCENT_LABELS[accent.toLowerCase()] || accent;
}

export function museVoiceCategoryLabel(category: string, archetype = "") {
    const archetypeText = text(archetype);
    if (archetypeText && hasCjk(archetypeText)) return archetypeText;
    const categoryKey = text(category).toLowerCase();
    const archetypeKey = archetypeText.toLowerCase();
    return MUSE_VOICE_CATEGORY_LABELS[categoryKey] || MUSE_VOICE_CATEGORY_LABELS[archetypeKey] || archetypeText || (categoryKey ? categoryKey.replace(/\b\w/g, (letter) => letter.toUpperCase()) : "");
}

function normalizeGender(value: unknown): MuseVoiceGender {
    const gender = text(value).toUpperCase();
    return gender === "F" || gender === "M" || gender === "N" ? gender : "";
}

function genderLabel(gender: MuseVoiceGender) {
    return gender === "F" ? "女声" : gender === "M" ? "男声" : gender === "N" ? "中性" : "";
}

function normalizeUseFilter(value: string) {
    const normalized = value.trim();
    const lower = normalized.toLowerCase();
    if (!normalized || lower === "all" || normalized === "全部") return "";
    if (normalized === "首选" || normalized.replace(/\s+/g, "") === "首选37" || lower === "starter" || lower === "starter37" || lower === "starter_pack") return "首选";
    if (normalized === "中文专属" || lower === "chinese") return "中文专属";
    if (normalized === "画布精选" || normalized === "精选" || lower === "canvas" || lower === "canvas_pick" || lower === "featured") return "画布精选";
    return normalized;
}

function normalizeGenderFilter(value: string) {
    const normalized = value.trim().toLowerCase();
    if (["f", "female", "女", "女声"].includes(normalized)) return "F";
    if (["m", "male", "男", "男声"].includes(normalized)) return "M";
    if (["n", "neutral", "中", "中性"].includes(normalized)) return "N";
    return "";
}

function sampleFile(value: unknown) {
    const raw = text(value);
    const match = /^(?:samples\/)?([a-z0-9][a-z0-9-]*\.mp3)$/i.exec(raw);
    return match?.[1]?.toLowerCase() || "";
}

function sampleKind(file: string, slug: string, uses: MuseVoiceUse[]): MuseVoiceSampleKind {
    if (uses.includes("画布精选") || slug.startsWith("canvas-") || file.startsWith("canvas-")) return "canvas_pick";
    return slug.endsWith("-short") || file.endsWith("-short.mp3") ? "short" : "general";
}

function sampleLabel(kind: MuseVoiceSampleKind) {
    if (kind === "canvas_pick") return "画布精选试听";
    if (kind === "short") return "短版试听";
    return "试听";
}

function normalizeUses(value: unknown) {
    const uses: MuseVoiceUse[] = [];
    for (const item of Array.isArray(value) ? value : []) {
        const use = text(item);
        if (useSet.has(use) && !uses.includes(use as MuseVoiceUse)) uses.push(use as MuseVoiceUse);
    }
    return uses;
}

export function normalizeMuseVoicePack(value: unknown, starterValue?: unknown): MuseVoicePack {
    const payload = record(value);
    const rawVoices = Array.isArray(payload.voices) ? payload.voices.slice(0, 1000) : [];
    const starterPayload = record(starterValue);
    const starterVoices = Array.isArray(starterPayload.voices) ? starterPayload.voices.slice(0, 1000) : [];
    const starterBySlug = new Map<string, { order: number; group: string }>();
    for (const [index, raw] of starterVoices.entries()) {
        const item = record(raw);
        const slug = text(item.slug);
        if (slug && !starterBySlug.has(slug)) starterBySlug.set(slug, { order: index + 1, group: text(item.starter_group) });
    }
    const voices: MuseVoicePackVoice[] = [];
    const indexById = new Map<string, number>();
    let canvasPickOrder = 0;

    for (const raw of rawVoices) {
        const item = record(raw);
        const id = text(item.id);
        if (!id) continue;
        const file = sampleFile(item.sample);
        const slug = text(item.slug) || file.replace(/\.mp3$/i, "");
        const name = text(item.name) || slug || id;
        const nameZh = text(item.name_zh);
        const accent = text(item.accent);
        const language = text(item.language);
        const category = text(item.category).toLowerCase();
        const archetype = text(item.archetype_zh);
        const tone = text(item.tone);
        const toneZh = text(item.tone_zh);
        const description = text(item.desc);
        const chinese = truthy(item.chinese);
        const uses = normalizeUses(item.uses);
        const starter = starterBySlug.get(slug);
        const canvasPick = uses.includes("画布精选");
        const currentCanvasPickOrder = canvasPick ? ++canvasPickOrder : 0;
        const kind = sampleKind(file, slug, uses);
        const sample: MuseVoiceSample | null = file
            ? {
                  file,
                  fileName: file,
                  label: sampleLabel(kind),
                  line: text(item.sample_line),
                  short: kind === "short",
                  kind,
                  category: text(item.sample_category),
              }
            : null;
        const existingIndex = indexById.get(id);
        if (existingIndex !== undefined) {
            const existing = voices[existingIndex];
            if (sample && !existing.samples.some((item) => item.file === sample.file)) {
                if (sample.kind === "canvas_pick") existing.samples.unshift(sample);
                else existing.samples.push(sample);
            }
            for (const use of uses) {
                if (!existing.uses.includes(use)) existing.uses.push(use);
            }
            existing.chinese ||= chinese;
            existing.nameZh ||= nameZh;
            existing.language ||= language;
            existing.languageLabel ||= language;
            existing.accent ||= accent;
            existing.accentLabel ||= museVoiceAccentLabel(accent);
            existing.description ||= description;
            existing.tone ||= tone;
            existing.toneZh ||= toneZh;
            existing.toneLabel ||= toneZh || tone;
            existing.category ||= category;
            existing.categoryLabel ||= museVoiceCategoryLabel(category, archetype);
            existing.archetype ||= archetype;
            existing.archetypeLabel ||= archetype || existing.categoryLabel;
            if (starter && (!existing.starter || starter.order < existing.starterOrder)) {
                existing.starter = true;
                existing.starterGroup = starter.group;
                existing.starterOrder = starter.order;
            }
            if (canvasPick) {
                existing.canvasPick = true;
                existing.canvasPickOrder = currentCanvasPickOrder;
            }
            continue;
        }
        indexById.set(id, voices.length);
        const categoryLabel = museVoiceCategoryLabel(category, archetype);
        const gender = normalizeGender(item.gender);
        voices.push({
            id,
            slug,
            name,
            nameZh,
            gender,
            genderLabel: genderLabel(gender),
            accent,
            accentLabel: museVoiceAccentLabel(accent),
            language,
            languageLabel: language,
            tone,
            toneZh,
            toneLabel: toneZh || tone,
            description,
            chinese,
            uses,
            starter: Boolean(starter),
            starterGroup: starter?.group || "",
            starterOrder: starter?.order || 0,
            canvasPick,
            canvasPickOrder: currentCanvasPickOrder,
            category,
            categoryLabel,
            archetype,
            archetypeLabel: archetype || categoryLabel,
            samples: sample ? [sample] : [],
        });
    }

    return {
        sourceCount: number(payload.total) || rawVoices.length,
        voiceCount: voices.length,
        chineseDedicated: voices.filter((voice) => voice.chinese).length,
        canvasPickCount: voices.filter((voice) => voice.canvasPick).length,
        starterCount: voices.filter((voice) => voice.starter).length,
        duplicateCount: Math.max(0, rawVoices.length - voices.length),
        voices,
    };
}

export function museVoicePackSearchText(voice: MuseVoicePackVoice) {
    return [
        voice.id,
        voice.name,
        voice.nameZh,
        voice.slug,
        voice.gender,
        voice.genderLabel,
        voice.accent,
        voice.accentLabel,
        voice.language,
        voice.languageLabel,
        voice.tone,
        voice.toneZh,
        voice.description,
        voice.category,
        voice.categoryLabel,
        voice.archetype,
        ...voice.uses,
        voice.starterGroup,
        ...voice.samples.flatMap((sample) => [sample.file, sample.label, sample.line, sample.kind, sample.category]),
    ]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
}

export function filterMuseVoicePack(input: MuseVoicePack | MuseVoicePackVoice[], filters: MuseVoicePackFilter = {}) {
    const voices = Array.isArray(input) ? input : input.voices;
    const query = text(filters.query).toLowerCase();
    const use = normalizeUseFilter(text(filters.use));
    const starterOnly = use === "首选";
    const gender = normalizeGenderFilter(text(filters.gender));
    const accent = text(filters.accent);
    const category = text(filters.category);
    const categoryKey = category.toLowerCase();
    const filtered = voices.filter((voice) => {
        if (query && !museVoicePackSearchText(voice).includes(query)) return false;
        if (use === "中文专属") {
            if (!voice.chinese) return false;
        } else if (starterOnly) {
            if (!voice.starter) return false;
        } else if (use && !voice.uses.includes(use as MuseVoiceUse)) {
            return false;
        }
        if (gender && voice.gender !== gender) return false;
        if (accent && voice.accent !== accent && voice.accentLabel !== accent) return false;
        if (category && voice.category !== categoryKey && voice.categoryLabel !== category && voice.archetype !== category) return false;
        return true;
    });
    if (starterOnly) return filtered.sort((left, right) => left.starterOrder - right.starterOrder);
    return use === "画布精选" ? filtered.sort((left, right) => left.canvasPickOrder - right.canvasPickOrder) : filtered;
}

export function museVoiceSampleUrl(sample: string, baseUrl?: string) {
    const file = sampleFile(sample);
    if (!file) return "";
    const configured = baseUrl ?? import.meta.env?.BASE_URL ?? "/";
    const base = String(configured || "/").trim() || "/";
    return `${base.endsWith("/") ? base : `${base}/`}${MUSE_VOICE_SAMPLE_ROOT}/${file}`;
}
