import { http } from "@/services/api/request";
import { resolveModelRequestConfig, type AiConfig } from "@/stores/use-config-store";

export type AudioVoiceCloneProvider = "doubao" | "aliyun" | "tencent";

export type AudioVoiceCloneResult = {
    id?: string;
    name?: string;
    provider: AudioVoiceCloneProvider;
    status: "processing" | "ready" | "failed";
    cloneTaskId?: string;
    taskId?: string;
    voiceId?: string;
    voiceValue?: string;
    voiceProfileId?: string;
    customSpeakerId?: string;
    voiceType?: number;
    fastVoiceType?: string;
    demoAudioUrl?: string;
    billingOrderId?: string;
    billingStatus?: string;
    priceMicrocredits?: number;
    chargedMicrocredits?: number;
    refundedMicrocredits?: number;
    message?: string;
    createdAt?: string;
    updatedAt?: string;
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
    idempotencyKey?: string;
};

export type AudioVoiceCloneProviderPolicy = {
    enabled: boolean;
    adminOnly?: boolean;
    maxVoicesPerUser?: number;
    usedVoices?: number;
    remaining?: number;
    remainingVoices?: number;
    priceMicrocredits?: number;
    estimatedCredits?: number;
    availableCredits?: number;
    requiresPayment?: boolean;
};

export type AudioVoiceCloneConfig = {
    providers: Partial<Record<AudioVoiceCloneProvider, AudioVoiceCloneProviderPolicy>>;
    isAdmin?: boolean;
};

export type AudioVoiceCloneTask = {
    id: string;
    provider: AudioVoiceCloneProvider;
    name: string;
    status: "processing" | "ready" | "failed";
    voiceValue?: string;
    voiceProfileId?: string;
    demoAudioUrl?: string;
    message?: string;
    error?: string;
    billingOrderId?: string;
    billingStatus?: string;
    priceMicrocredits?: number;
    chargedMicrocredits?: number;
    refundedMicrocredits?: number;
    createdAt?: string;
    updatedAt?: string;
};

export type AudioVoiceProfile = {
    id: string;
    name: string;
    provider: string;
    voiceKey: string;
    language?: string;
    timbre?: string;
    sampleResourceId?: string;
    demoAudioUrl?: string;
    compatibleModels: string[];
    targetModel?: string;
    channelId?: string;
    channelModelId?: string;
    source?: string;
    status: string;
    gender?: string;
    scene?: string;
    age?: string;
    tier?: string;
    favorite?: boolean;
    lastUsedAt?: string;
    expiresAt?: string;
    createdAt?: string;
    updatedAt?: string;
    providerData?: Record<string, unknown>;
};

export type AudioVoiceProfileFilters = {
    source?: string;
    provider?: string;
    model?: string;
    favorite?: boolean;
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

function cloneIdempotencyKey() {
    const randomUUID = globalThis.crypto && "randomUUID" in globalThis.crypto ? globalThis.crypto.randomUUID : undefined;
    return typeof randomUUID === "function" ? randomUUID.call(globalThis.crypto) : `clone-${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

export function getAudioVoiceCloneConfig(config?: AiConfig) {
    const route = config ? cloneRoute(config) : { channelId: "", modelKey: "", logicalModelId: "" };
    return http.get<AudioVoiceCloneConfig>("/audio/voice-clones/config", {
        params: {
            ...(config ? { provider: audioVoiceCloneProvider(config) || "" } : {}),
            ...(route.channelId ? { channelId: route.channelId } : {}),
            ...(route.modelKey ? { modelKey: route.modelKey } : {}),
            ...(route.logicalModelId ? { logicalModelId: route.logicalModelId } : {}),
        },
    });
}

export function createAudioVoiceClone(config: AiConfig, input: AudioVoiceCloneInput, file: File) {
    const provider = audioVoiceCloneProvider(config);
    if (!provider) return Promise.reject(new Error("当前模型不支持声音克隆"));
    const body = new FormData();
    body.append("provider", provider);
    body.append("file", file, file.name);
    body.append("name", input.name.trim());
    body.append("consent", String(input.consent));
    body.append("idempotencyKey", input.idempotencyKey?.trim() || cloneIdempotencyKey());
    for (const [key, value] of Object.entries(input)) {
        if (key === "name" || key === "consent" || key === "idempotencyKey" || value === undefined || value === "") continue;
        body.append(key, String(value));
    }
    for (const [key, value] of Object.entries(cloneRoute(config))) {
        if (value) body.append(key, value);
    }
    return http.post<AudioVoiceCloneResult>("/audio/voice-clones", body);
}

export function getAudioVoiceCloneStatus(config: AiConfig, result: AudioVoiceCloneResult) {
    if (result.cloneTaskId) {
        return http.post<unknown>(`/audio/voice-clones/tasks/${encodeURIComponent(result.cloneTaskId)}/refresh`).then((payload) => {
            const task = normalizeAudioVoiceCloneTask(payload);
            if (!task) throw new Error("声音复刻状态返回格式无效");
            return { ...task, cloneTaskId: task.id, taskId: task.id } satisfies AudioVoiceCloneResult & AudioVoiceCloneTask;
        });
    }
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

function normalizeAudioVoiceCloneTask(value: unknown): AudioVoiceCloneTask | null {
    if (!value || typeof value !== "object" || Array.isArray(value)) return null;
    const raw = value as Record<string, unknown>;
    const id = String(raw.id || raw.cloneTaskId || raw.taskId || "").trim();
    const provider = String(raw.provider || "").trim() as AudioVoiceCloneProvider;
    const rawStatus = String(raw.status || "")
        .trim()
        .toLowerCase();
    const status = ["ready", "succeeded", "success", "completed", "done"].includes(rawStatus)
        ? "ready"
        : ["failed", "error", "cancelled", "canceled", "expired"].includes(rawStatus)
          ? "failed"
          : rawStatus === "processing" || rawStatus === "running" || rawStatus === "queued" || rawStatus === "pending"
            ? "processing"
            : "";
    if (!id || !["doubao", "aliyun", "tencent"].includes(provider) || !status) return null;
    return {
        id,
        provider,
        name: String(raw.name || raw.displayName || "未命名音色").trim(),
        status: status as AudioVoiceCloneTask["status"],
        voiceValue: String(raw.voiceValue || "").trim() || undefined,
        voiceProfileId: String(raw.voiceProfileId || "").trim() || undefined,
        demoAudioUrl: String(raw.demoAudioUrl || raw.demoAudioURL || "").trim() || undefined,
        message: String(raw.message || "").trim() || undefined,
        error: String(raw.error || "").trim() || undefined,
        billingOrderId: String(raw.billingOrderId || "").trim() || undefined,
        billingStatus: String(raw.billingStatus || "").trim() || undefined,
        priceMicrocredits: Number.isFinite(Number(raw.priceMicrocredits)) ? Number(raw.priceMicrocredits) : undefined,
        chargedMicrocredits: Number.isFinite(Number(raw.chargedMicrocredits)) ? Number(raw.chargedMicrocredits) : undefined,
        refundedMicrocredits: Number.isFinite(Number(raw.refundedMicrocredits)) ? Number(raw.refundedMicrocredits) : undefined,
        createdAt: String(raw.createdAt || "").trim() || undefined,
        updatedAt: String(raw.updatedAt || "").trim() || undefined,
    };
}

export function getAudioVoiceCloneTask(id: string) {
    return http.get<unknown>(`/audio/voice-clones/tasks/${encodeURIComponent(id)}`).then((payload) => {
        const task = normalizeAudioVoiceCloneTask(payload);
        if (!task) throw new Error("声音复刻任务返回格式无效");
        return { ...task, cloneTaskId: task.id, taskId: task.id } satisfies AudioVoiceCloneResult & AudioVoiceCloneTask;
    });
}

export function listAudioVoiceCloneTasks() {
    return http.get<{ tasks?: unknown[] }>("/audio/voice-clones/tasks").then((payload) => ({
        tasks: (Array.isArray(payload?.tasks) ? payload.tasks : []).map(normalizeAudioVoiceCloneTask).filter((task): task is AudioVoiceCloneTask => Boolean(task)),
    }));
}

export function refreshAudioVoiceCloneTask(task: AudioVoiceCloneTask) {
    return http.post<unknown>(`/audio/voice-clones/tasks/${encodeURIComponent(task.id)}/refresh`).then((payload) => {
        const refreshed = normalizeAudioVoiceCloneTask(payload);
        if (!refreshed) throw new Error("声音复刻状态返回格式无效");
        return { ...refreshed, cloneTaskId: refreshed.id, taskId: refreshed.id } satisfies AudioVoiceCloneResult & AudioVoiceCloneTask;
    });
}

export function listAudioVoiceProfiles(filters: AudioVoiceProfileFilters = {}, signal?: AbortSignal) {
    return http
        .get<{ profiles?: AudioVoiceProfile[] }>("/voice-profiles", {
            params: {
                ...(filters.source ? { source: filters.source } : {}),
                ...(filters.provider ? { provider: filters.provider } : {}),
                ...(filters.model ? { model: filters.model } : {}),
                ...(filters.favorite !== undefined ? { favorite: filters.favorite } : {}),
            },
            signal,
        })
        .then((payload) => ({ profiles: Array.isArray(payload?.profiles) ? payload.profiles : [] }));
}

export function updateAudioVoiceProfile(id: string, input: { name?: string; favorite?: boolean; markUsed?: boolean }) {
    return http.patch<{ profile?: AudioVoiceProfile } | AudioVoiceProfile>(`/voice-profiles/${encodeURIComponent(id)}`, input).then((payload) => {
        if (payload && typeof payload === "object" && "profile" in payload && payload.profile) return payload.profile;
        return payload as AudioVoiceProfile;
    });
}

export function deleteAudioVoiceProfile(id: string) {
    return http.delete<{ ok?: boolean; id?: string }>(`/voice-profiles/${encodeURIComponent(id)}`);
}
