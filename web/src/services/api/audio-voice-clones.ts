import { http } from "@/services/api/request";
import { resolveModelRequestConfig, type AiConfig } from "@/stores/use-config-store";

export type AudioVoiceCloneProvider = "doubao" | "aliyun" | "tencent";

export type AudioVoiceCloneResult = {
    provider: AudioVoiceCloneProvider;
    status: "processing" | "ready" | "failed";
    taskId?: string;
    voiceId?: string;
    voiceValue?: string;
    customSpeakerId?: string;
    voiceType?: number;
    fastVoiceType?: string;
    demoAudioUrl?: string;
    message?: string;
};

export type AudioVoiceCloneInput = {
    name: string;
    language?: string;
    gender?: string;
    engine?: string;
    sampleRate?: string;
    demoText?: string;
    promptText?: string;
    consent: boolean;
};

export function audioVoiceCloneCapabilities(provider: AudioVoiceCloneProvider) {
    const doubao = provider === "doubao";
    return { demoAudio: doubao, sampleTranscript: doubao };
}

export function audioVoiceCloneProvider(config: AiConfig): AudioVoiceCloneProvider | null {
    const requestConfig = resolveModelRequestConfig(config, config.model || config.audioModel);
    if (!String(requestConfig.channelId || "").trim()) return null;
    const interfaceType = requestConfig.interfaceType;
    if (interfaceType === "doubao-streaming-tts") return "doubao";
    if (interfaceType === "aliyun-cosyvoice" || interfaceType === "aliyun_cosyvoice") return "aliyun";
    if (interfaceType === "tencent-tts" || interfaceType === "tencent_tts") return "tencent";
    return null;
}

function cloneRoute(config: AiConfig) {
    const requestConfig = resolveModelRequestConfig(config, config.model || config.audioModel);
    const channelId = String(requestConfig.channelId || "").trim();
    const modelKey = String(requestConfig.model || "").trim();
    const resolvedChannel = channelId ? config.channels.find((channel) => channel.id === channelId && channel.scope === "system") : undefined;
    const logicalModelId = String(resolvedChannel?.modelCosts?.find((item) => item.model === modelKey)?.logicalModelId || "").trim();
    return { channelId, modelKey, logicalModelId };
}

export function createAudioVoiceClone(config: AiConfig, input: AudioVoiceCloneInput, file: File) {
    const provider = audioVoiceCloneProvider(config);
    if (!provider) return Promise.reject(new Error("当前模型不支持声音克隆"));
    const body = new FormData();
    body.append("provider", provider);
    body.append("file", file, file.name);
    body.append("name", input.name.trim());
    body.append("consent", String(input.consent));
    for (const [key, value] of Object.entries(input)) {
        if (key === "name" || key === "consent" || value === undefined || value === "") continue;
        body.append(key, String(value));
    }
    for (const [key, value] of Object.entries(cloneRoute(config))) {
        if (value) body.append(key, value);
    }
    return http.post<AudioVoiceCloneResult>("/audio/voice-clones", body);
}

export function getAudioVoiceCloneStatus(config: AiConfig, result: AudioVoiceCloneResult) {
    const provider = audioVoiceCloneProvider(config);
    if (!provider) return Promise.reject(new Error("当前模型不支持声音克隆"));
    return http.post<AudioVoiceCloneResult>("/audio/voice-clones/status", {
        provider,
        ...cloneRoute(config),
        taskId: result.taskId || "",
        voiceId: result.voiceId || "",
        speakerId: result.voiceId || "",
        customSpeakerId: result.customSpeakerId || "",
    });
}
