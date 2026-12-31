// 来源：小米 MiMo-V2.5 TTS 官方音色列表与官方试听素材。

export const MIMO_AUDIO_VOICE_SAMPLE_ROOT = "mimo-voice-samples/20261231";
export const MIMO_DEFAULT_AUDIO_VOICE = "mimo_default";
export const MIMO_AUDIO_VOICE_COUNT = 9;

export type MiMoAudioVoiceGender = "F" | "M" | "N";
export type MiMoAudioVoiceLanguage = "中文" | "英文";

export type MiMoAudioVoice = {
    voiceId: string;
    name: string;
    nameZh: string;
    language: MiMoAudioVoiceLanguage;
    gender: MiMoAudioVoiceGender;
    genderLabel: string;
    description: string;
    sampleFile: string;
    searchText: string;
};

export type MiMoAudioVoiceFilter = {
    query?: string;
    language?: string;
    gender?: string;
};

const genderLabel = (gender: MiMoAudioVoiceGender) => (gender === "F" ? "女声" : gender === "M" ? "男声" : "中性");
const searchText = (voice: Omit<MiMoAudioVoice, "searchText">) => [voice.voiceId, voice.name, voice.nameZh, voice.language, voice.gender, voice.genderLabel, voice.description, voice.sampleFile].filter(Boolean).join(" ").toLowerCase();

function voice(entry: Omit<MiMoAudioVoice, "genderLabel" | "searchText">): MiMoAudioVoice {
    const item = { ...entry, genderLabel: genderLabel(entry.gender) };
    return { ...item, searchText: searchText(item) };
}

export const MIMO_AUDIO_VOICES: readonly MiMoAudioVoice[] = [
    voice({
        voiceId: MIMO_DEFAULT_AUDIO_VOICE,
        name: "MiMo Default",
        nameZh: "MiMo 默认",
        language: "中文",
        gender: "N",
        description: "中国集群默认冰糖，其他集群默认 Mia",
        sampleFile: "bingtang.mp3",
    }),
    voice({
        voiceId: "冰糖",
        name: "Bingtang",
        nameZh: "冰糖",
        language: "中文",
        gender: "F",
        description: "中文女声，默认中文音色",
        sampleFile: "bingtang.mp3",
    }),
    voice({
        voiceId: "茉莉",
        name: "Moli",
        nameZh: "茉莉",
        language: "中文",
        gender: "F",
        description: "中文女声",
        sampleFile: "moli.mp3",
    }),
    voice({
        voiceId: "苏打",
        name: "Suda",
        nameZh: "苏打",
        language: "中文",
        gender: "M",
        description: "中文男声",
        sampleFile: "suda.mp3",
    }),
    voice({
        voiceId: "白桦",
        name: "Baihua",
        nameZh: "白桦",
        language: "中文",
        gender: "M",
        description: "中文男声",
        sampleFile: "baihua.mp3",
    }),
    voice({
        voiceId: "Mia",
        name: "Mia",
        nameZh: "Mia",
        language: "英文",
        gender: "F",
        description: "英文女声",
        sampleFile: "mia.mp3",
    }),
    voice({
        voiceId: "Chloe",
        name: "Chloe",
        nameZh: "Chloe",
        language: "英文",
        gender: "F",
        description: "英文女声",
        sampleFile: "chloe.mp3",
    }),
    voice({
        voiceId: "Milo",
        name: "Milo",
        nameZh: "Milo",
        language: "英文",
        gender: "M",
        description: "英文男声",
        sampleFile: "milo.mp3",
    }),
    voice({
        voiceId: "Dean",
        name: "Dean",
        nameZh: "Dean",
        language: "英文",
        gender: "M",
        description: "英文男声",
        sampleFile: "dean.mp3",
    }),
];

const voiceByIdentifier = new Map<string, MiMoAudioVoice>();
for (const item of MIMO_AUDIO_VOICES) {
    for (const identifier of [item.voiceId, item.name, item.nameZh, item.sampleFile, item.sampleFile.replace(/\.mp3$/i, "")]) {
        voiceByIdentifier.set(identifier.trim().toLowerCase(), item);
    }
}

export function findMiMoAudioVoice(identifier: string) {
    const normalized = String(identifier || "")
        .trim()
        .toLowerCase();
    return normalized ? voiceByIdentifier.get(normalized) : undefined;
}

export function mimoAudioVoiceOptionLabel(item: MiMoAudioVoice) {
    return [item.nameZh, item.language, item.genderLabel].filter(Boolean).join(" · ");
}

export function normalizeMiMoAudioVoice(value: string) {
    const matched = findMiMoAudioVoice(value);
    return matched?.voiceId || MIMO_DEFAULT_AUDIO_VOICE;
}

export function filterMiMoAudioVoices(filters: MiMoAudioVoiceFilter = {}, voices: readonly MiMoAudioVoice[] = MIMO_AUDIO_VOICES) {
    const query = String(filters.query || "")
        .trim()
        .toLowerCase();
    const queryTokens = query.split(/\s+/).filter(Boolean);
    const language = String(filters.language || "").trim();
    const gender = String(filters.gender || "")
        .trim()
        .toLowerCase();
    const normalizedGender = ["f", "female", "女", "女声"].includes(gender) ? "F" : ["m", "male", "男", "男声"].includes(gender) ? "M" : ["n", "neutral", "中性"].includes(gender) ? "N" : "";
    return voices.filter((item) => {
        if (queryTokens.some((token) => !item.searchText.includes(token))) return false;
        if (language && item.language !== language) return false;
        if (normalizedGender && item.gender !== normalizedGender) return false;
        return true;
    });
}

export function mimoAudioVoiceSampleUrl(identifier: string, baseUrl?: string) {
    const matched = findMiMoAudioVoice(identifier);
    if (!matched) return "";
    const configured = baseUrl ?? import.meta.env?.BASE_URL ?? "/";
    const base = String(configured || "/").trim() || "/";
    return `${base.endsWith("/") ? base : `${base}/`}${MIMO_AUDIO_VOICE_SAMPLE_ROOT}/${matched.sampleFile}`;
}

export const MIMO_AUDIO_VOICE_OPTIONS = MIMO_AUDIO_VOICES.map((item) => ({
    value: item.voiceId,
    label: mimoAudioVoiceOptionLabel(item),
    search: item.searchText,
}));
