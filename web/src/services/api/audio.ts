import {
    audioMimeType,
    normalizeAudioFormatForConfig,
    normalizeAudioFormatValue,
    normalizeAudioSpeedValue,
    normalizeAudioVoiceForConfig,
    normalizeAudioVoiceValue,
    normalizeMuseAudioDuration,
    normalizeMuseAudioMode,
    normalizeMuseAudioSpeechVoice,
    normalizeMuseAudioSpeed,
    normalizeMuseAudioTimeout,
    normalizeMuseAudioVoice,
    officialAudioVoiceProvider,
    type OfficialAudioVoiceProvider,
} from "@/lib/audio-generation";
import { createChannelTransport } from "@/services/api/channel-transport";
import { http } from "@/services/api/request";
import { uploadMediaFile, type UploadedFile } from "@/services/file-storage";
import { normalizeMuseAudioVoiceCatalog, type MuseAudioVoiceCatalog } from "@/lib/muse-audio-voices";
import { buildApiUrl, resolveModelRequestConfig, type AiConfig } from "@/stores/use-config-store";

type RequestOptions = { signal?: AbortSignal };
const museAudioVoiceCache = new Map<string, { expiresAt: number; catalog: MuseAudioVoiceCatalog }>();
const MUSE_AUDIO_VOICE_CACHE_TTL = 10 * 60 * 1000;
const officialAudioVoiceCache = new Map<string, { expiresAt: number; catalog: OfficialAudioVoiceCatalog }>();
const OFFICIAL_AUDIO_VOICE_CACHE_TTL = 10 * 60 * 1000;

export type OfficialAudioVoice = {
    provider: OfficialAudioVoiceProvider;
    model?: string;
    value: string;
    voiceId?: string;
    label: string;
    name?: string;
    scene?: string;
    language?: string;
    gender?: string;
    age?: string;
    trait?: string;
    voiceType?: string;
    tier?: string;
    sampleUrl?: string;
    region?: string;
    sampleRate?: string;
    emotion?: string;
    search?: string;
};

export type OfficialAudioVoiceCatalog = {
    provider: OfficialAudioVoiceProvider;
    version: number;
    syncedAt?: string;
    data: OfficialAudioVoice[];
};

function aiApiUrl(config: AiConfig, path: string) {
    return buildApiUrl(config.baseUrl, path);
}

function audioTransport(config: AiConfig) {
    return createChannelTransport(config, "audio");
}

export function normalizeOfficialAudioVoiceCatalog(payload: unknown, provider: OfficialAudioVoiceProvider): OfficialAudioVoiceCatalog {
    const source = payload && typeof payload === "object" && !Array.isArray(payload) ? (payload as Record<string, unknown>) : {};
    const rawItems = Array.isArray(payload) ? payload : Array.isArray(source.data) ? source.data : Array.isArray(source.voices) ? source.voices : [];
    const data = rawItems.flatMap((item): OfficialAudioVoice[] => {
        if (!item || typeof item !== "object" || Array.isArray(item)) return [];
        const raw = item as Record<string, unknown>;
        const voiceId = String(raw.voiceId || raw.id || "").trim();
        const explicitValue = String(raw.value || "").trim();
        const value = explicitValue || (voiceId ? (provider === "doubao" ? voiceId : `${provider}:${voiceId}`) : "");
        const label = String(raw.label || raw.name || voiceId || value).trim();
        if (!value || !label) return [];
        return [
            {
                provider,
                model: String(raw.model || "").trim() || undefined,
                value,
                voiceId: voiceId || undefined,
                label,
                name: String(raw.name || "").trim() || undefined,
                scene: String(raw.scene || "").trim() || undefined,
                language: String(raw.language || "").trim() || undefined,
                gender: String(raw.gender || "").trim() || undefined,
                age: String(raw.age || "").trim() || undefined,
                trait: String(raw.trait || "").trim() || undefined,
                voiceType: String(raw.voiceType || "").trim() || undefined,
                tier: String(raw.tier || "").trim() || undefined,
                sampleUrl: String(raw.sampleUrl || raw.previewUrl || "").trim() || undefined,
                region: String(raw.region || "").trim() || undefined,
                sampleRate: String(raw.sampleRate || "").trim() || undefined,
                emotion: String(raw.emotion || "").trim() || undefined,
                search: String(raw.search || "").trim() || undefined,
            },
        ];
    });
    return {
        provider,
        version: Number(source.version) || 1,
        syncedAt: typeof source.syncedAt === "string" ? source.syncedAt : undefined,
        data,
    };
}

export function requestOfficialAudioVoiceCatalog(config: AiConfig, options?: RequestOptions): Promise<OfficialAudioVoiceCatalog> {
    const provider = officialAudioVoiceProvider(config);
    if (!provider) return Promise.reject(new Error("当前模型不是官方音频音色协议"));
    const requestConfig = resolveModelRequestConfig(config, config.model || config.audioModel);
    const modelKey = String(requestConfig.model || "")
        .trim()
        .replace(/^models\//i, "");
    const cacheKey = `${provider}:${modelKey}`;
    const cached = officialAudioVoiceCache.get(cacheKey);
    if (cached && cached.expiresAt > Date.now()) return Promise.resolve(cached.catalog);
    const promise = http
        .get<unknown>("/audio/official-voices", {
            params: { provider, ...(modelKey ? { modelKey } : {}) },
            signal: options?.signal,
        })
        .then((payload) => normalizeOfficialAudioVoiceCatalog(payload, provider));
    promise.then((catalog) => officialAudioVoiceCache.set(cacheKey, { expiresAt: Date.now() + OFFICIAL_AUDIO_VOICE_CACHE_TTL, catalog })).catch(() => {});
    return promise;
}

export function requestMuseAudioVoiceCatalog(config: AiConfig, options?: RequestOptions): Promise<MuseAudioVoiceCatalog> {
    const requestConfig = resolveModelRequestConfig(config, config.model || config.audioModel);
    if (requestConfig.interfaceType !== "muse2api-audio" && requestConfig.interfaceType !== "muse2api-audio-speech") {
        return Promise.reject(new Error("当前模型不是 MUSE2API 音频协议"));
    }
    const channelId = String(requestConfig.channelId || "").trim();
    const modelKey = String(requestConfig.model || "").trim();
    const resolvedChannel = channelId ? config.channels.find((channel) => channel.id === channelId && channel.scope === "system") : undefined;
    const logicalModelId = String(resolvedChannel?.modelCosts?.find((item) => item.model === modelKey)?.logicalModelId || "").trim();
    const cacheKey = channelId ? `system:${channelId}:${logicalModelId}:${modelKey}` : `custom:${requestConfig.baseUrl.trim()}:${modelKey}`;
    const cached = museAudioVoiceCache.get(cacheKey);
    if (cached && cached.expiresAt > Date.now()) return Promise.resolve(cached.catalog);
    const promise = (async () => {
        const payload = channelId
            ? await http.get<unknown>("/audio/muse-voices", {
                  params: {
                      channelId,
                      modelKey,
                      ...(logicalModelId ? { logicalModelId } : {}),
                  },
                  signal: options?.signal,
              })
            : await audioTransport(requestConfig).get<unknown>(aiApiUrl(requestConfig, "/audio/voices"), { signal: options?.signal });
        return normalizeMuseAudioVoiceCatalog(payload);
    })();
    promise.then((catalog) => museAudioVoiceCache.set(cacheKey, { expiresAt: Date.now() + MUSE_AUDIO_VOICE_CACHE_TTL, catalog })).catch(() => {});
    return promise;
}

export async function requestAudioGeneration(config: AiConfig, prompt: string, options?: RequestOptions): Promise<Blob> {
    const requestConfig = resolveModelRequestConfig(config, config.model || config.audioModel);
    const model = requestConfig.model.trim();
    assertAudioConfig(requestConfig, model);
    if (["tencent-tts", "tencent_tts", "aliyun-cosyvoice", "aliyun_cosyvoice"].includes(requestConfig.interfaceType || "")) {
        throw new Error("该官方语音协议仅支持服务端系统渠道，请由管理员在后台渠道中使用");
    }
    if (requestConfig.interfaceType === "minimax-speech") {
        return requestMiniMaxSpeech(requestConfig, model, prompt, options);
    }
    if (requestConfig.interfaceType === "evolink-seed-audio" || requestConfig.interfaceType === "evolink-qwen-audio-tts") {
        return requestEvoLinkAudio(requestConfig, model, prompt, requestConfig.interfaceType === "evolink-qwen-audio-tts", options);
    }
    if (requestConfig.interfaceType === "muse2api-audio") {
        return requestMuse2APIAudioGeneration(requestConfig, buildMuse2APIAudioPayload(requestConfig, model, prompt), options);
    }
    if (requestConfig.interfaceType === "muse2api-audio-speech") {
        const blob = await audioTransport(requestConfig).postBlob(aiApiUrl(requestConfig, "/audio/speech"), buildMuse2APISpeechPayload(requestConfig, model, prompt), { signal: options?.signal });
        await assertAudioBlob(blob);
        return blob.type.startsWith("audio/") ? blob : new Blob([blob], { type: "audio/mpeg" });
    }
    const format = normalizeAudioFormatValue(config.audioFormat);
    const instructions = config.audioInstructions.trim();
    const payload = {
        model,
        input: prompt,
        voice: normalizeAudioVoiceValue(config.audioVoice),
        response_format: format,
        speed: Number(normalizeAudioSpeedValue(config.audioSpeed)),
        ...(instructions ? { instructions } : {}),
    };

    try {
        if (requestConfig.interfaceType === "async-audio") {
            return await requestAsyncAudioGeneration(requestConfig, payload, format, options);
        }
        const blob = await audioTransport(requestConfig).postBlob(aiApiUrl(requestConfig, "/audio/speech"), payload, { signal: options?.signal });
        await assertAudioBlob(blob);
        return blob.type.startsWith("audio/") ? blob : new Blob([blob], { type: audioMimeType(format) });
    } catch (error) {
        throw new Error(readAxiosError(error, "音频生成失败"));
    }
}

function buildMuse2APIAudioPayload(config: AiConfig, model: string, prompt: string) {
    const voice = normalizeMuseAudioVoice(config.audioVoice);
    const language = String(config.audioLanguage || "").trim();
    const tone = String(config.audioMuseTone || "").trim();
    const style = String(config.audioMuseStyle || "").trim();
    const emotion = String(config.audioMuseEmotion || "").trim();
    const background = String(config.audioMuseBackground || "").trim();
    const music = String(config.audioMuseMusic || "").trim();
    const sound = String(config.audioMuseSound || "").trim();
    const instructions = String(config.audioInstructions || "").trim();
    const duration = normalizeMuseAudioDuration(config.audioMuseDuration);
    const speedValue = normalizeMuseAudioSpeed(config.audioSpeed);
    const numericSpeed = Number(speedValue);
    return {
        model,
        mode: normalizeMuseAudioMode(config.audioMuseMode),
        ...(prompt.trim() ? { prompt: prompt.trim() } : {}),
        ...(voice ? { voice } : {}),
        ...(language ? { language } : {}),
        ...(tone ? { tone } : {}),
        ...(style ? { style } : {}),
        ...(emotion ? { emotion } : {}),
        speed: Number.isFinite(numericSpeed) && speedValue !== "" ? numericSpeed : speedValue,
        ...(background ? { background } : {}),
        ...(music ? { music } : {}),
        ...(sound ? { sound } : {}),
        ...(instructions ? { instructions } : {}),
        ...(duration ? { duration: Number(duration) } : {}),
        timeout: Number(normalizeMuseAudioTimeout(config.audioMuseTimeout)),
        response_format: "mp3",
    };
}

function buildMuse2APISpeechPayload(config: AiConfig, model: string, prompt: string) {
    const voice = normalizeMuseAudioSpeechVoice(model, config.audioVoice);
    const instructions = String(config.audioInstructions || "").trim();
    const speedValue = normalizeMuseAudioSpeed(config.audioSpeed);
    const numericSpeed = Number(speedValue);
    return {
        model,
        input: prompt,
        ...(voice ? { voice } : {}),
        speed: Number.isFinite(numericSpeed) && speedValue !== "" ? numericSpeed : speedValue,
        ...(instructions ? { instructions } : {}),
        response_format: "mp3",
    };
}

async function requestMuse2APIAudioGeneration(config: AiConfig, payload: Record<string, unknown>, options?: RequestOptions) {
    const timeoutSeconds = Math.max(30, Number(payload.timeout) || 300);
    const created = await audioTransport(config).postJson<Record<string, unknown>>(aiApiUrl(config, "/audio/generations"), payload, options);
    let state = asyncAudioPayload(created);
    const taskId = asyncAudioTaskId(state);
    if (!taskId) throw new Error("MUSE2API 音频接口没有返回任务 ID");
    const attempts = Math.max(1, Math.ceil(timeoutSeconds / 2.5) + 4);
    for (let attempt = 0; attempt < attempts; attempt += 1) {
        if (asyncAudioSucceeded(state)) return downloadMuse2APIAudio(config, taskId, state, options);
        if (["failed", "cancelled", "canceled", "expired", "error"].includes(String(state.status || "").toLowerCase())) {
            throw new Error(asyncAudioError(state));
        }
        await waitForAudioPoll(options?.signal);
        state = asyncAudioPayload(await getMuse2APIAudioState(config, taskId, options));
    }
    throw new Error(`MUSE2API 音频生成超时（任务 ${taskId}）`);
}

async function getMuse2APIAudioState(config: AiConfig, taskId: string, options?: RequestOptions) {
    const encoded = encodeURIComponent(taskId);
    const paths = [`/audio/${encoded}`, `/audio/generations/${encoded}`, `/audio/tasks/${encoded}`];
    let lastError: unknown;
    for (const path of paths) {
        try {
            return await audioTransport(config).get<Record<string, unknown>>(aiApiUrl(config, path), options);
        } catch (error) {
            lastError = error;
            const status = typeof error === "object" && error && "response" in error ? Number((error as { response?: { status?: number } }).response?.status) : undefined;
            if (status !== 404 && status !== 405) throw error;
        }
    }
    throw lastError;
}

async function downloadMuse2APIAudio(config: AiConfig, taskId: string, state: Record<string, unknown>, options?: RequestOptions) {
    const resultUrl = asyncAudioResultUrl(state);
    let blob: Blob | undefined;
    try {
        // 优先走同源 /content：后端会跟随 WebDAV/ImgBed 的 302，浏览器无需承担跨域下载。
        blob = await audioTransport(config).getBlob(aiApiUrl(config, `/audio/${encodeURIComponent(taskId)}/content`), { signal: options?.signal, headers: { Accept: "audio/*" } });
    } catch (contentError) {
        if (resultUrl.startsWith("data:audio/")) {
            blob = await (await fetch(resultUrl, { signal: options?.signal })).blob();
        } else if (/^https?:\/\//i.test(resultUrl)) {
            blob = await audioTransport(config).getExternalBlob(resultUrl, undefined, options);
        } else {
            throw contentError;
        }
    }
    await assertAudioBlob(blob);
    return blob.type.startsWith("audio/") ? blob : new Blob([blob], { type: "audio/mpeg" });
}

async function requestMiniMaxSpeech(config: AiConfig, model: string, text: string, options?: RequestOptions): Promise<Blob> {
    const format = normalizeAudioFormatForConfig(config, config.audioFormat);
    const speed = Math.max(0.5, Math.min(2, Number(normalizeAudioSpeedValue(config.audioSpeed))));
    try {
        const response = await audioTransport(config).postJson<{ base_resp?: { status_code?: number; status_msg?: string }; data?: { audio?: string } }>(
            aiApiUrl(config, "/t2a_v2"),
            {
                model,
                text,
                stream: false,
                output_format: "hex",
                voice_setting: { voice_id: normalizeAudioVoiceForConfig(config, config.audioVoice), speed },
                audio_setting: { format },
            },
            options,
        );
        if (response.base_resp?.status_code !== 0) throw new Error(response.base_resp?.status_msg || "MiniMax 语音合成失败");
        const hex = response.data?.audio;
        if (!hex || hex.length % 2 !== 0 || !/^[0-9a-f]+$/i.test(hex)) throw new Error("MiniMax 未返回有效音频");
        const bytes = new Uint8Array(hex.length / 2);
        for (let index = 0; index < bytes.length; index += 1) bytes[index] = Number.parseInt(hex.slice(index * 2, index * 2 + 2), 16);
        return new Blob([bytes], { type: audioMimeType(format) });
    } catch (error) {
        throw new Error(readAxiosError(error, "MiniMax 语音合成失败"));
    }
}

async function requestEvoLinkAudio(config: AiConfig, model: string, prompt: string, qwenTTS: boolean, options?: RequestOptions): Promise<Blob> {
    const format = normalizeAudioFormatForConfig(config, config.audioFormat);
    const speed = Math.max(0.5, Math.min(2, Number(normalizeAudioSpeedValue(config.audioSpeed))));
    const instructions = config.audioInstructions.trim();
    const payload = qwenTTS
        ? {
              model,
              prompt,
              voice: normalizeAudioVoiceForConfig(config, config.audioVoice),
              response_format: format,
              speech_rate: speed,
              sample_rate: 24000,
              ...(instructions ? { instruction: instructions } : {}),
          }
        : { model, prompt, format, speech_rate: speed };
    try {
        const created = await audioTransport(config).postJson<Record<string, unknown>>(aiApiUrl(config, "/audios/generations"), payload, options);
        const taskId = asyncAudioTaskId(created);
        if (!taskId) throw new Error("EvoLink 未返回任务 ID");
        for (let attempt = 0; attempt < 120; attempt += 1) {
            await waitForAudioPoll(options?.signal);
            const state = await audioTransport(config).get<Record<string, unknown>>(aiApiUrl(config, `/tasks/${encodeURIComponent(taskId)}`), options);
            if (["failed", "cancelled", "canceled", "expired", "error"].includes(String(state.status || "").toLowerCase())) {
                throw new Error(asyncAudioError(state));
            }
            if (asyncAudioSucceeded(state)) {
                if (!asyncAudioResultUrl(state)) throw new Error("EvoLink 已完成任务，但未返回音频地址");
                return downloadAsyncAudio(config, taskId, state, format, options);
            }
        }
        throw new Error(`EvoLink 音频生成超时（任务 ${taskId}）`);
    } catch (error) {
        throw new Error(readAxiosError(error, "EvoLink 音频生成失败"));
    }
}

async function requestAsyncAudioGeneration(config: AiConfig, payload: Record<string, unknown>, format: string, options?: RequestOptions) {
    const created = await audioTransport(config).postJson<Record<string, unknown>>(aiApiUrl(config, "/audio/tasks"), payload, options);
    let state = asyncAudioPayload(created);
    const taskId = asyncAudioTaskId(state);
    if (!taskId) throw new Error("异步音频接口没有返回任务 ID");
    for (let attempt = 0; attempt < 120; attempt += 1) {
        const status = String(state.status || "").toLowerCase();
        if (["failed", "cancelled", "canceled", "expired", "error"].includes(status)) {
            throw new Error(asyncAudioError(state));
        }
        if (asyncAudioSucceeded(state)) return downloadAsyncAudio(config, taskId, state, format, options);
        await waitForAudioPoll(options?.signal);
        const polled = await audioTransport(config).get<Record<string, unknown>>(aiApiUrl(config, `/audio/tasks/${encodeURIComponent(taskId)}`), options);
        state = asyncAudioPayload(polled);
    }
    throw new Error(`异步音频生成超时（任务 ${taskId}）`);
}

function asyncAudioPayload(payload: Record<string, unknown>): Record<string, unknown> {
    for (const key of ["data", "result", "output"]) {
        const nested = payload[key];
        if (nested && typeof nested === "object" && !Array.isArray(nested)) return { ...payload, ...(nested as Record<string, unknown>) };
    }
    return payload;
}

function asyncAudioTaskId(payload: Record<string, unknown>) {
    for (const value of [payload.id, payload.task_id, payload.request_id]) {
        if (typeof value === "string" && value.trim()) return value.trim();
    }
    return undefined;
}

function asyncAudioSucceeded(payload: Record<string, unknown>) {
    const status = String(payload.status || "").toLowerCase();
    return payload.done === true || ["completed", "succeeded", "success", "done"].includes(status) || (!status && Boolean(asyncAudioResultUrl(payload)));
}

function asyncAudioResultUrl(payload: Record<string, unknown>): string {
    for (const key of ["storage_url", "storageUrl", "audio_url", "audioUrl", "result_url", "resultUrl", "output_url", "outputUrl", "url", "data"]) {
        const value = payload[key];
        if (typeof value === "string" && (/^https?:\/\//i.test(value) || value.startsWith("data:audio/"))) return value;
    }
    for (const key of ["result_data", "results"]) {
        const value = payload[key];
        if (Array.isArray(value)) {
            for (const item of value) {
                if (typeof item === "string" && /^https?:\/\//i.test(item)) return item;
                if (item && typeof item === "object" && !Array.isArray(item)) {
                    const nested = asyncAudioResultUrl(item as Record<string, unknown>);
                    if (nested) return nested;
                }
            }
        }
    }
    for (const key of ["audio", "data", "result", "output"]) {
        const value = payload[key];
        if (value && typeof value === "object" && !Array.isArray(value)) {
            const nested = asyncAudioResultUrl(value as Record<string, unknown>);
            if (nested) return nested;
        }
    }
    return "";
}

async function downloadAsyncAudio(config: AiConfig, taskId: string, state: Record<string, unknown>, format: string, options?: RequestOptions) {
    const resultUrl = asyncAudioResultUrl(state);
    let blob: Blob;
    if (resultUrl.startsWith("data:audio/")) {
        const response = await fetch(resultUrl, { signal: options?.signal });
        if (!response.ok) throw new Error(`音频下载失败（HTTP ${response.status}）`);
        blob = await response.blob();
    } else if (/^https?:\/\//i.test(resultUrl)) {
        blob = await audioTransport(config).getExternalBlob(resultUrl, undefined, options);
    } else {
        blob = await audioTransport(config).getBlob(aiApiUrl(config, `/audio/tasks/${encodeURIComponent(taskId)}/content`), { signal: options?.signal, headers: { Accept: "audio/*" } });
    }
    await assertAudioBlob(blob);
    return blob.type.startsWith("audio/") ? blob : new Blob([blob], { type: audioMimeType(format) });
}

function asyncAudioError(payload: Record<string, unknown>) {
    const error = payload.error;
    if (typeof error === "string" && error.trim()) return error;
    if (error && typeof error === "object" && !Array.isArray(error)) {
        const message = (error as Record<string, unknown>).message;
        if (typeof message === "string" && message.trim()) return message;
    }
    return typeof payload.message === "string" && payload.message.trim() ? payload.message : "异步音频生成失败";
}

function waitForAudioPoll(signal?: AbortSignal) {
    return new Promise<void>((resolve, reject) => {
        if (signal?.aborted) {
            reject(new DOMException("Aborted", "AbortError"));
            return;
        }
        const onAbort = () => {
            window.clearTimeout(timer);
            reject(new DOMException("Aborted", "AbortError"));
        };
        const timer = window.setTimeout(() => {
            signal?.removeEventListener("abort", onAbort);
            resolve();
        }, 2500);
        signal?.addEventListener("abort", onAbort, { once: true });
    });
}

export async function storeGeneratedAudio(blob: Blob, format = "mp3"): Promise<UploadedFile> {
    await assertAudioBlob(blob);
    const audio = blob.type.startsWith("audio/") ? blob : new Blob([blob], { type: audioMimeType(format) });
    return uploadMediaFile(audio, "audio");
}

function assertAudioConfig(config: AiConfig, model: string) {
    if (!model) throw new Error("请先配置音频模型");
    if (!config.baseUrl.trim()) throw new Error("请先配置 Base URL");
    if (!config.apiKey.trim()) throw new Error("请先配置 API Key");
    if (config.apiFormat === "gemini") throw new Error("Gemini 调用格式暂不支持音频生成，请使用 OpenAI 格式渠道");
}

async function assertAudioBlob(blob: Blob) {
    const mimeType = blob.type.toLowerCase();
    if (blob.size === 0) throw new Error("音频响应为空");
    if (mimeType.startsWith("image/") || mimeType.startsWith("video/") || mimeType.startsWith("text/")) throw new Error(`上游返回了非音频内容：${mimeType}`);
    const prefix = new TextDecoder()
        .decode(await blob.slice(0, 128).arrayBuffer())
        .trimStart()
        .toLowerCase();
    if (prefix.startsWith("<!doctype html") || prefix.startsWith("<html")) throw new Error("上游返回了网页，而不是音频文件");
    if (mimeType.includes("xml") || prefix.startsWith("<?xml") || prefix.startsWith("<error")) throw new Error("上游返回了 XML 错误响应，而不是音频文件");
    if (!mimeType.includes("json") && !prefix.startsWith("{") && !prefix.startsWith("[")) return;
    let payload: { code?: number; msg?: string; error?: { message?: string } } | null;
    try {
        payload = JSON.parse(await blob.text()) as { code?: number; msg?: string; error?: { message?: string } };
    } catch (cause) {
        throw new Error("音频错误响应格式无效", { cause });
    }
    if (!payload || typeof payload !== "object") throw new Error("音频响应只返回了 JSON，缺少音频文件");
    if (typeof payload.code === "number" && payload.code !== 0) throw new Error(payload.msg || "音频生成失败");
    if (payload.error?.message) throw new Error(payload.error.message);
    throw new Error(payload.msg || "音频响应只返回了 JSON，缺少音频文件");
}

function readAxiosError(error: unknown, fallback: string) {
    if (error instanceof DOMException && error.name === "AbortError") return "请求已取消";
    return error instanceof Error ? error.message : fallback;
}
