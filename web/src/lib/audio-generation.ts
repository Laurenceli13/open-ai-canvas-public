import { doubaoAudioVoiceOptions, doubaoDefaultAudioVoice } from "@/lib/doubao-audio-voices";
import { aliyunCosyVoiceOptions } from "@/lib/aliyun-cosyvoice-voices";
import { tencentAudioVoiceOptions } from "@/lib/tencent-audio-voices";
import { findMiMoAudioVoice, MIMO_AUDIO_VOICE_OPTIONS, MIMO_DEFAULT_AUDIO_VOICE, mimoAudioVoiceOptionLabel, normalizeMiMoAudioVoice } from "@/lib/mimo-audio-voices";
import { resolveModelRequestConfig } from "@/stores/use-config-store";
import type { AiConfig } from "@/stores/use-config-store";

export { doubaoAudioVoiceOptions, doubaoDefaultAudioVoice };
export { aliyunCosyVoiceOptions, tencentAudioVoiceOptions };
export { MIMO_AUDIO_VOICE_OPTIONS, MIMO_DEFAULT_AUDIO_VOICE };

export type OfficialAudioVoiceProvider = "doubao" | "aliyun" | "tencent";
export type AudioModeOption = { value: "tts" | "unified_edit"; label: string };
export type TencentAudioVoiceTier = "super_natural_2" | "super_natural_1" | "large_model" | "premium" | "clone_2" | "clone_1" | "clone_basic" | "default";

const TENCENT_TTS_UNIT_LIMIT = 150;
const TENCENT_TTS_BREAK_CHARS = new Set(["。", "！", "？", "；", "，", "、", ".", "!", "?", ";", ",", ":", "：", "\n"]);

export const openAIAudioVoiceOptions = [
    { value: "alloy", label: "Alloy" },
    { value: "ash", label: "Ash" },
    { value: "ballad", label: "Ballad" },
    { value: "coral", label: "Coral" },
    { value: "echo", label: "Echo" },
    { value: "fable", label: "Fable" },
    { value: "nova", label: "Nova" },
    { value: "onyx", label: "Onyx" },
    { value: "sage", label: "Sage" },
    { value: "shimmer", label: "Shimmer" },
    { value: "verse", label: "Verse" },
    { value: "marin", label: "Marin" },
    { value: "cedar", label: "Cedar" },
];

export const miniMaxAudioVoiceOptions = [
    { value: "male-qn-qingse", label: "青涩青年" },
    { value: "male-qn-jingying", label: "精英青年" },
    { value: "male-qn-badao", label: "霸道青年" },
    { value: "male-qn-daxuesheng", label: "青年大学生" },
    { value: "female-shaonv", label: "少女" },
    { value: "female-yujie", label: "御姐" },
    { value: "female-chengshu", label: "成熟女性" },
    { value: "female-tianmei", label: "甜美女性" },
];

export const qwenAudioVoiceOptions = [
    { value: "longanhuan_v3.1", label: "龙安欢 · 女 · 多语种" },
    { value: "xunanchuan_v3.1", label: "许南川 · 男 · 多语种" },
    { value: "anmingyuan_v3.1", label: "安明远 · 男 · 自然旁白" },
    { value: "yuxiaoyun_v3.1", label: "于小云 · 女 · 亲切自然" },
    { value: "huozhuoshi_v3.1", label: "霍拙石 · 男 · 清亮旁白" },
    { value: "longsanshu_v3.1", label: "龙三叔 · 男 · 沉稳有声书" },
];

export const qwenDefaultAudioVoice = "longanhuan_v3.1";

export const doubaoAudioLanguageOptions = [
    { value: "", label: "自动识别" },
    { value: "zh-cn", label: "中文（普通话）" },
    { value: "en", label: "英语" },
    { value: "ja", label: "日语" },
    { value: "es-mx", label: "西班牙语（墨西哥）" },
    { value: "id", label: "印尼语" },
    { value: "pt-br", label: "葡萄牙语（巴西）" },
    { value: "pt", label: "葡萄牙语" },
    { value: "ko", label: "韩语" },
    { value: "it", label: "意大利语" },
    { value: "de", label: "德语" },
    { value: "fr", label: "法语" },
    { value: "th", label: "泰语" },
    { value: "vi", label: "越南语" },
    { value: "ru", label: "俄语" },
    { value: "fil", label: "菲律宾语" },
    { value: "ms", label: "马来语" },
    { value: "ar", label: "阿拉伯语" },
    { value: "pl", label: "波兰语" },
    { value: "tr", label: "土耳其语" },
    { value: "sv", label: "瑞典语" },
    { value: "nl", label: "荷兰语" },
    { value: "no", label: "挪威语" },
    { value: "uk", label: "乌克兰语" },
    { value: "fi", label: "芬兰语" },
    { value: "da", label: "丹麦语" },
    { value: "cs", label: "捷克语" },
    { value: "hu", label: "匈牙利语" },
    { value: "el", label: "希腊语" },
    { value: "ro", label: "罗马尼亚语" },
    { value: "hi", label: "印地语" },
    { value: "es-es", label: "西班牙语（西班牙）" },
];

export const doubaoAudioDialectOptions = [
    { value: "", label: "自动" },
    { value: "beijing", label: "北京话" },
    { value: "dongbei", label: "东北话" },
    { value: "henan", label: "河南话" },
    { value: "shaanxi", label: "陕西话" },
    { value: "shanghai", label: "上海话" },
    { value: "sichuan", label: "四川话" },
    { value: "tianjin", label: "天津话" },
    { value: "yue", label: "粤语" },
];

export const openAIAudioFormatOptions = [
    { value: "mp3", label: "MP3" },
    { value: "wav", label: "WAV" },
    { value: "opus", label: "Opus" },
    { value: "aac", label: "AAC" },
    { value: "flac", label: "FLAC" },
    { value: "pcm", label: "PCM" },
];

export const doubaoAudioFormatOptions = [
    { value: "mp3", label: "MP3" },
    { value: "wav", label: "WAV" },
    { value: "ogg_opus", label: "OGG Opus" },
    { value: "pcm", label: "PCM" },
];

export const miniMaxAudioFormatOptions = [
    { value: "mp3", label: "MP3" },
    { value: "wav", label: "WAV" },
    { value: "flac", label: "FLAC" },
    { value: "pcm", label: "PCM" },
];

export const qwenAudioFormatOptions = openAIAudioFormatOptions.filter((item) => ["mp3", "wav", "opus"].includes(item.value));

export const aliyunAudioVoiceOptions = aliyunCosyVoiceOptions.filter((item) => item.model === "cosyvoice-v3-flash");

export function aliyunAudioVoiceOptionsForModel(model: string) {
    const normalized = String(model || "")
        .trim()
        .toLowerCase()
        .replace(/^models\//, "");
    return aliyunCosyVoiceOptions.filter((item) => item.model === normalized);
}

export function audioVoiceOptionSearchText(option: { value?: string; label?: string; search?: string; scene?: string; language?: string; name?: string; voiceType?: string; trait?: string; age?: string }) {
    return [option.value, option.label, option.search, option.scene, option.language, option.name, option.voiceType, option.trait, option.age].filter(Boolean).join(" ").toLowerCase();
}

export const tencentAudioFormatOptions = openAIAudioFormatOptions.filter((item) => ["mp3", "wav"].includes(item.value));
export const aliyunAudioFormatOptions = openAIAudioFormatOptions.filter((item) => ["mp3", "wav"].includes(item.value));
export const museAudioFormatOptions = [{ value: "mp3", label: "MP3" }];
export const museAudioModeOptions = [
    { value: "voice", label: "纯语音" },
    { value: "music", label: "纯音乐" },
    { value: "mix", label: "旁白 + 背景音乐" },
    { value: "auto", label: "自动判断" },
];

export function isMuse2APIAudioConfig(config: AiConfig) {
    const interfaceType = resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType;
    return interfaceType === "muse2api-audio" || interfaceType === "muse2api-audio-speech";
}

export function isMuse2APIAsyncAudioConfig(config: AiConfig) {
    return resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType === "muse2api-audio";
}

export function hasMuse2APIAudioContent(config: AiConfig, prompt = "") {
    if (!isMuse2APIAsyncAudioConfig(config)) return false;
    return [prompt, config.audioMuseBackground, config.audioMuseMusic, config.audioMuseSound, config.audioInstructions].some((value) => String(value || "").trim() !== "");
}

export function normalizeMuseAudioMode(value: string) {
    return museAudioModeOptions.some((item) => item.value === value) ? value : "voice";
}

export function normalizeMuseAudioDuration(value: string) {
    const duration = Number(String(value || "").trim());
    if (!Number.isFinite(duration) || duration <= 0) return "";
    return String(Math.max(1, Math.min(300, Math.round(duration))));
}

export function normalizeMuseAudioTimeout(value: string) {
    const timeout = Number(String(value || "").trim());
    if (!Number.isFinite(timeout) || timeout <= 0) return "300";
    return String(Math.max(30, Math.min(3600, Math.round(timeout))));
}

export function normalizeMuseAudioSpeed(value: string) {
    return String(value || "").trim() || "1";
}

export function normalizeMuseAudioVoice(value: string) {
    const voice = String(value || "").trim();
    return voice.toLowerCase() === "alloy" ? "" : voice;
}

export function normalizeMuseAudioSpeechVoice(model: string, value: string) {
    return (
        normalizeMuseAudioVoice(value) ||
        (String(model || "")
            .trim()
            .toLowerCase() === "tts-1"
            ? "alloy"
            : "")
    );
}

export function isDoubaoAudioConfig(config: AiConfig) {
    return resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType === "doubao-streaming-tts";
}

export function isMiniMaxSpeechConfig(config: AiConfig) {
    return resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType === "minimax-speech";
}

export function isEvoLinkSeedAudioConfig(config: AiConfig) {
    return resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType === "evolink-seed-audio";
}

export function isEvoLinkQwenAudioConfig(config: AiConfig) {
    return resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType === "evolink-qwen-audio-tts";
}

export function isTencentTTSConfig(config: AiConfig) {
    const interfaceType = resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType;
    return interfaceType === "tencent-tts" || interfaceType === "tencent_tts";
}

export function isAliyunCosyVoiceConfig(config: AiConfig) {
    const interfaceType = resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType;
    return interfaceType === "aliyun-cosyvoice" || interfaceType === "aliyun_cosyvoice";
}

function normalizeMiMoModel(model: string) {
    return String(model || "")
        .trim()
        .split("::")
        .pop()!
        .replace(/^models\//i, "")
        .toLowerCase();
}

export function isMiMoAudioConfig(config: AiConfig) {
    return resolveModelRequestConfig(config, config.model || config.audioModel).interfaceType === "mimo-audio";
}

export function isMiMoPresetAudioConfig(config: AiConfig) {
    return isMiMoAudioConfig(config) && normalizeMiMoModel(resolveModelRequestConfig(config, config.model || config.audioModel).model) === "mimo-v2.5-tts";
}

export function isMiMoVoiceDesignConfig(config: AiConfig) {
    return isMiMoAudioConfig(config) && normalizeMiMoModel(resolveModelRequestConfig(config, config.model || config.audioModel).model) === "mimo-v2.5-tts-voicedesign";
}

export function isMiMoVoiceCloneConfig(config: AiConfig) {
    return isMiMoAudioConfig(config) && normalizeMiMoModel(resolveModelRequestConfig(config, config.model || config.audioModel).model) === "mimo-v2.5-tts-voiceclone";
}

export function isMiMoTemporaryFreeAudioModel(model: string) {
    return ["mimo-v2.5-tts", "mimo-v2.5-tts-voicedesign", "mimo-v2.5-tts-voiceclone"].includes(normalizeMiMoModel(model));
}

export function mimoAudioModelDisplayName(model: string) {
    switch (normalizeMiMoModel(model)) {
        case "mimo-v2.5-tts":
            return "MiMo-V2.5-TTS";
        case "mimo-v2.5-tts-voicedesign":
            return "MiMo-V2.5-TTS · 音色设计";
        case "mimo-v2.5-tts-voiceclone":
            return "MiMo-V2.5-TTS · 音色复刻";
        default:
            return "";
    }
}

export function mimoAudioVoiceLabel(value: string) {
    const matched = findMiMoAudioVoice(value);
    return matched ? mimoAudioVoiceOptionLabel(matched) : String(value || "").trim();
}

export function officialAudioVoiceProvider(config: AiConfig): OfficialAudioVoiceProvider | null {
    if (isDoubaoAudioConfig(config)) return "doubao";
    if (isTencentTTSConfig(config)) return "tencent";
    if (isAliyunCosyVoiceConfig(config)) return "aliyun";
    return null;
}

export function supportsAudioUnifiedEdit(config: AiConfig) {
    return !isTencentTTSConfig(config) && !isAliyunCosyVoiceConfig(config) && !isMiMoAudioConfig(config);
}

export function audioModeOptionsForConfig(config: AiConfig): AudioModeOption[] {
    if (!supportsAudioUnifiedEdit(config)) return [{ value: "tts", label: "文本朗读" }];
    return [
        { value: "tts", label: "朗读" },
        { value: "unified_edit", label: "配音" },
    ];
}

export function normalizeAudioModeForConfig(config: AiConfig, value: string | undefined, hasReferenceAudio = false): "tts" | "unified_edit" {
    if (!supportsAudioUnifiedEdit(config)) return "tts";
    if (value === "tts" || value === "unified_edit") return value;
    return hasReferenceAudio ? "unified_edit" : "tts";
}

function tencentTTSWeight(value: string) {
    return (value.codePointAt(0) ?? 0) <= 0x7f ? 0.3 : 1;
}

/**
 * 腾讯云基础 TTS 单次最多中文 150 字或英文 500 字母。这里使用与后端一致的
 * 混合权重切分：ASCII 记 0.3，其余字符记 1，超限前优先在标点处断开。
 */
export function tencentTTSSegments(prompt: string) {
    const runes = Array.from(String(prompt || "").trim());
    if (!runes.length) return [];
    const chunks: string[] = [];
    let start = 0;
    while (start < runes.length) {
        let end = start;
        let units = 0;
        let lastBreak = -1;
        while (end < runes.length) {
            const weight = tencentTTSWeight(runes[end]);
            if (units + weight > TENCENT_TTS_UNIT_LIMIT + 1e-9) break;
            units = Math.round((units + weight) * 10) / 10;
            end += 1;
            if (TENCENT_TTS_BREAK_CHARS.has(runes[end - 1])) lastBreak = end;
        }
        if (end === start) end += 1;
        if (end < runes.length && lastBreak > start && lastBreak - start >= 15) end = lastBreak;
        const chunk = runes.slice(start, end).join("").trim();
        if (chunk) chunks.push(chunk);
        start = end;
    }
    return chunks;
}

export function audioTextStats(prompt: string, provider?: OfficialAudioVoiceProvider | string | null) {
    const text = String(prompt || "").trim();
    const characters = Array.from(text).length;
    const chunks = provider === "tencent" ? tencentTTSSegments(text) : [];
    return {
        characters,
        segments: provider === "tencent" ? Math.max(1, chunks.length) : 1,
        chunks,
    };
}

export function tencentAudioVoiceTier(value: string): TencentAudioVoiceTier {
    const raw = String(value || "").trim();
    if (!raw || raw.toLowerCase() === "alloy") return "default";
    const normalized = raw.toLowerCase().startsWith("tencent:") ? raw : /^\d+$/.test(raw) ? `tencent:${raw}` : raw;
    const parts = normalized.replace(/^tencent:/i, "").split(":");
    if (parts.length > 2) return "default";
    const id = Number(parts[0]?.trim() || "");
    if (!Number.isSafeInteger(id)) return "default";
    if (parts.length === 2) {
        if (!parts[1]?.trim()) return "default";
        if (id >= 200_000_000 && id < 300_000_000) return "clone_2";
        if (id >= 100_000_000 && id < 200_000_000) return "clone_1";
        return "clone_basic";
    }
    if (id >= 402_000 && id < 405_000) return "super_natural_2";
    if (id >= 502_000 && id < 503_000) return "super_natural_1";
    if (id >= 501_000 && id < 502_000) return "large_model";
    if (id >= 101_000 && id < 102_000) return "premium";
    if (id >= 300_000_000) return "clone_basic";
    if (id >= 200_000_000) return "clone_2";
    if (id >= 100_000_000) return "clone_1";
    return "default";
}

export function audioVoiceTierForConfig(config: AiConfig, value: string) {
    return isTencentTTSConfig(config) ? tencentAudioVoiceTier(value) : "";
}

export function audioVoiceOptionsForConfig(config: AiConfig) {
    if (isMiMoAudioConfig(config)) return isMiMoPresetAudioConfig(config) ? MIMO_AUDIO_VOICE_OPTIONS : [];
    return isMuse2APIAudioConfig(config)
        ? []
        : isEvoLinkSeedAudioConfig(config)
          ? []
          : isEvoLinkQwenAudioConfig(config)
            ? qwenAudioVoiceOptions
            : isDoubaoAudioConfig(config)
              ? doubaoAudioVoiceOptions
              : isMiniMaxSpeechConfig(config)
                ? miniMaxAudioVoiceOptions
                : isTencentTTSConfig(config)
                  ? tencentAudioVoiceOptions
                  : isAliyunCosyVoiceConfig(config)
                    ? aliyunAudioVoiceOptionsForModel(resolveModelRequestConfig(config, config.model || config.audioModel).model)
                    : openAIAudioVoiceOptions;
}

export function audioFormatOptionsForConfig(config: AiConfig) {
    if (isMiMoAudioConfig(config)) return [{ value: "wav", label: "WAV" }];
    return isMuse2APIAudioConfig(config)
        ? museAudioFormatOptions
        : isEvoLinkQwenAudioConfig(config)
          ? qwenAudioFormatOptions
          : isDoubaoAudioConfig(config) || isEvoLinkSeedAudioConfig(config)
            ? doubaoAudioFormatOptions
            : isMiniMaxSpeechConfig(config)
              ? miniMaxAudioFormatOptions
              : isTencentTTSConfig(config)
                ? tencentAudioFormatOptions
                : isAliyunCosyVoiceConfig(config)
                  ? aliyunAudioFormatOptions
                  : openAIAudioFormatOptions;
}

export function normalizeAudioVoiceForConfig(config: AiConfig, value: string) {
    if (isMiMoAudioConfig(config)) return isMiMoPresetAudioConfig(config) ? normalizeMiMoAudioVoice(value) : "";
    if (isEvoLinkSeedAudioConfig(config)) return "";
    if (isMuse2APIAudioConfig(config)) return normalizeMuseAudioVoice(value);
    const options = audioVoiceOptionsForConfig(config);
    const normalized = String(value || "").trim();
    if (isDoubaoAudioConfig(config)) {
        if (!normalized || normalized === "alloy") return "";
        return normalized;
    }
    if (isMiniMaxSpeechConfig(config)) return normalized && normalized !== "alloy" ? normalized : "male-qn-qingse";
    if (isEvoLinkQwenAudioConfig(config)) {
        if (!normalized || openAIAudioVoiceOptions.some((item) => item.value === normalized) || miniMaxAudioVoiceOptions.some((item) => item.value === normalized) || doubaoAudioVoiceOptions.some((item) => item.value === normalized))
            return qwenDefaultAudioVoice;
        return normalized;
    }
    if (isTencentTTSConfig(config)) {
        if (normalized.startsWith("tencent:")) return normalized;
        if (/^\d+$/.test(normalized)) return `tencent:${normalized}`;
        return "tencent:101001";
    }
    if (isAliyunCosyVoiceConfig(config)) {
        if (normalized.startsWith("aliyun:")) return normalized;
        if (
            normalized &&
            normalized !== "alloy" &&
            !openAIAudioVoiceOptions.some((item) => item.value === normalized) &&
            !miniMaxAudioVoiceOptions.some((item) => item.value === normalized) &&
            !doubaoAudioVoiceOptions.some((item) => item.value === normalized)
        )
            return `aliyun:${normalized}`;
        return options[0]?.value || "";
    }
    if (options.some((item) => item.value === normalized)) return normalized;
    return normalized || "alloy";
}

export function resolveOfficialAudioVoiceSelection(config: AiConfig, value: string) {
    const input = String(value || "").trim();
    const option = audioVoiceOptionsForConfig(config).find((item) => item.value === input || item.label === input);
    if (option) return { voice: option.value, input: option.label };
    const voice = normalizeAudioVoiceForConfig(config, input);
    return { voice, input: voice };
}

export function normalizeAudioFormatForConfig(config: AiConfig, value: string) {
    const options = audioFormatOptionsForConfig(config);
    return options.some((item) => item.value === value) ? value : options[0]?.value || "mp3";
}

export function audioVoiceRequest(config: AiConfig) {
    const value = config.audioVoice?.trim();
    if (isMiMoAudioConfig(config)) return isMiMoPresetAudioConfig(config) ? { audioVoice: normalizeAudioVoiceForConfig(config, value || "") } : {};
    if (value?.startsWith("profile:")) {
        if (config.audioMode === "unified_edit") return {};
        return { voiceProfileId: value.slice("profile:".length) };
    }
    return { audioVoice: normalizeAudioVoiceForConfig(config, value) };
}

export function audioVoiceLabelForConfig(config: AiConfig, value: string) {
    if (value?.startsWith("profile:")) return "已保存音色";
    if (isMiMoAudioConfig(config)) {
        if (isMiMoPresetAudioConfig(config)) return mimoAudioVoiceLabel(normalizeMiMoAudioVoice(value));
        return isMiMoVoiceDesignConfig(config) ? "文本设计音色" : "参考音频音色";
    }
    if (isEvoLinkSeedAudioConfig(config)) return "参考音频 / 提示词";
    if (isMuse2APIAudioConfig(config)) return normalizeMuseAudioVoice(value) || "默认音色";
    const normalized = normalizeAudioVoiceForConfig(config, value);
    const options = audioVoiceOptionsForConfig(config);
    return options.find((item) => item.value === normalized)?.label || normalized;
}

export function canvasAudioSource(config: AiConfig, referenceLabels: string[]) {
    const mode = normalizeAudioModeForConfig(config, config.audioMode, referenceLabels.length > 0);
    if (isMiMoVoiceCloneConfig(config)) {
        return {
            mode,
            label: referenceLabels.length ? (referenceLabels.length === 1 ? `参考音频：${referenceLabels[0]}` : `参考音频：${referenceLabels.length} 段`) : "音色复刻待连接参考音频",
        };
    }
    if (mode === "unified_edit" && referenceLabels.length) {
        return { mode, label: referenceLabels.length === 1 ? `参考音色：${referenceLabels[0]}` : `参考音色：${referenceLabels.length} 段` };
    }
    const voice = audioVoiceLabelForConfig(config, config.audioVoice);
    return { mode, label: voice ? `音色：${voice}` : mode === "tts" ? "文本朗读" : "配音待选音色" };
}

export function audioFormatLabelForConfig(config: AiConfig, value: string) {
    const normalized = normalizeAudioFormatForConfig(config, value);
    const options = audioFormatOptionsForConfig(config);
    return options.find((item) => item.value === normalized)?.label || normalized;
}

export function normalizeAudioVoiceValue(value: string) {
    const normalized = String(value || "").trim();
    return normalized || "alloy";
}

export function normalizeAudioFormatValue(value: string) {
    return openAIAudioFormatOptions.some((item) => item.value === value) ? value : "mp3";
}

export function normalizeAudioSpeedValue(value: string) {
    if (!String(value ?? "").trim()) return "1";
    const speed = Number(value);
    if (!Number.isFinite(speed)) return "1";
    return String(Math.max(0.25, Math.min(4, Number(speed.toFixed(2)))));
}

export function normalizeAudioSpeedForConfig(config: AiConfig, value: string) {
    if (isMiMoAudioConfig(config)) return "1";
    if (isMuse2APIAudioConfig(config)) return normalizeMuseAudioSpeed(value);
    const speed = Number(normalizeAudioSpeedValue(value));
    const minimum = isTencentTTSConfig(config) ? 0.6 : isAliyunCosyVoiceConfig(config) || isMiniMaxSpeechConfig(config) || isEvoLinkSeedAudioConfig(config) || isEvoLinkQwenAudioConfig(config) ? 0.5 : 0.25;
    const maximum = isTencentTTSConfig(config) ? 2.5 : isAliyunCosyVoiceConfig(config) || isMiniMaxSpeechConfig(config) || isEvoLinkSeedAudioConfig(config) || isEvoLinkQwenAudioConfig(config) ? 2 : 4;
    return String(Math.max(minimum, Math.min(maximum, Number(speed.toFixed(2)))));
}

export function audioVoiceLabel(value: string) {
    const voice = normalizeAudioVoiceValue(value);
    return openAIAudioVoiceOptions.find((item) => item.value === voice)?.label || voice;
}

export function audioFormatLabel(value: string) {
    const format = normalizeAudioFormatValue(value);
    return openAIAudioFormatOptions.find((item) => item.value === format)?.label || format;
}

export function audioSpeedLabel(value: string) {
    return `${normalizeAudioSpeedValue(value)}x`;
}

export function audioSpeedLabelForConfig(config: AiConfig, value: string) {
    if (isMiMoAudioConfig(config)) return "自然语速";
    return isMuse2APIAudioConfig(config) ? normalizeMuseAudioSpeed(value) : audioSpeedLabel(value);
}

export function audioMimeType(format: string) {
    if (format === "wav") return "audio/wav";
    if (format === "opus") return "audio/opus";
    if (format === "aac") return "audio/aac";
    if (format === "flac") return "audio/flac";
    if (format === "pcm") return "audio/pcm";
    return "audio/mpeg";
}
