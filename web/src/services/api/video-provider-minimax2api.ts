import { modelCapabilityConfigFor, resolveVideoRatioValue, resolveVideoResolutionValue } from "@/lib/model-capabilities";
import { getResourceInputURL } from "@/services/api/resources";
import { modelOptionName } from "@/stores/use-config-store";
import type { ReferenceImage } from "@/types/image";

import type { MiniMax2APIVideoResponse, RequestOptions, ResolvedAiConfig, VideoGenerationTask, VideoGenerationTaskState } from "./video-contracts";
import type { VideoProviderDeps } from "./video-provider-deps";
import { resolveVideoImageReferences } from "./video-reference-roles";
import { isPublicMediaUrl } from "./video-validation";

const MINIMAX2API_MODELS = new Set(["minimax-h3-max", "minimax-h3", "minimax-hailuo-2-3"]);

export async function createMiniMax2APIVideoTask(
    deps: VideoProviderDeps,
    config: ResolvedAiConfig,
    model: string,
    prompt: string,
    references: ReferenceImage[],
    videoReferences: unknown[],
    audioReferences: unknown[],
    options?: RequestOptions,
): Promise<VideoGenerationTask> {
    if (videoReferences.length || audioReferences.length) throw new Error("MiniMax2API 视频接口不支持参考视频或参考音频");
    const modelName = modelOptionName(model).trim();
    const normalizedModel = modelName.toLowerCase();
    if (!MINIMAX2API_MODELS.has(normalizedModel)) throw new Error("MiniMax2API 视频模型必须是 minimax-h3-max、minimax-h3 或 minimax-hailuo-2-3");
    if (!prompt.trim()) throw new Error("视频提示词不能为空");

    const profile = modelCapabilityConfigFor(config, model).video!;
    if (references.length > profile.references.maxImages) throw new Error(`MiniMax2API ${modelName} 最多支持 ${profile.references.maxImages} 张图片`);
    const operation = options?.videoEditOperation?.trim() || (references.length ? (normalizedModel === "minimax-h3" && references.length > 2 ? "reference_to_video" : "image_to_video") : "text_to_video");
    const imagePlan = resolveVideoImageReferences(references, { ...options, videoEditOperation: operation }, {});
    const imageUrls = await Promise.all(imagePlan.map(({ image }) => resolveMiniMax2APIImageUrl(image)));
    const firstFrame = imagePlan.findIndex(({ role }) => role === "first_frame");
    const lastFrame = imagePlan.findIndex(({ role }) => role === "last_frame");
    const referenceUrls = imagePlan.flatMap(({ role }, index) => (role === "reference_image" ? [imageUrls[index]!] : []));
    if (referenceUrls.length && (firstFrame >= 0 || lastFrame >= 0)) throw new Error("MiniMax2API 参考图集合不能与首帧或尾帧混用");
    if (lastFrame >= 0 && firstFrame < 0) throw new Error("MiniMax2API 使用尾帧时必须同时提供首帧");
    if (normalizedModel === "minimax-h3-max" && referenceUrls.length) throw new Error("minimax-h3-max 不支持 reference_images 参考图集合");
    if (normalizedModel === "minimax-hailuo-2-3") {
        if (lastFrame >= 0) throw new Error("minimax-hailuo-2-3 不支持尾帧图片");
        if (references.length > 1) throw new Error("minimax-hailuo-2-3 最多支持 1 张图片");
        if (referenceUrls.length) throw new Error("minimax-hailuo-2-3 当前画布只支持首帧图片，不支持参考图集合");
    }

    const duration = Math.min(profile.duration.max || profile.duration.default, Math.max(profile.duration.min || 1, Math.floor(Number(config.videoSeconds) || profile.duration.default)));
    const ratio = resolveVideoRatioValue(profile, config.size);
    const resolution = resolveVideoResolutionValue(profile, config.vquality);
    const payload = {
        model: modelName,
        prompt: prompt.trim(),
        duration,
        ...(normalizedModel !== "minimax-hailuo-2-3" && ratio ? { ratio } : {}),
        ...(resolution ? { resolution } : {}),
        ...(firstFrame >= 0 ? { input_image: imageUrls[firstFrame] } : {}),
        ...(lastFrame >= 0 ? { last_frame_image: imageUrls[lastFrame] } : {}),
        ...(referenceUrls.length ? { reference_images: referenceUrls } : {}),
        ...(firstFrame >= 0 ? { reference_type: "first_frame" } : {}),
    };

    try {
        const created = await deps.transport.post<MiniMax2APIVideoResponse>(deps.transport.apiUrl("/videos/generations"), payload, options);
        const id = created.id || created.task_id || created.taskId || created.request_id || "";
        if (!id) throw new Error("MiniMax2API 视频接口没有返回任务 ID");
        return { id, provider: "minimax2api", model };
    } catch (error) {
        throw new Error(deps.response.readAxiosError(error, "MiniMax2API 视频任务创建失败"));
    }
}

export async function pollMiniMax2APIVideoTask(deps: VideoProviderDeps, task: VideoGenerationTask, options?: RequestOptions): Promise<VideoGenerationTaskState> {
    try {
        const response = await deps.transport.get<MiniMax2APIVideoResponse>(deps.transport.apiUrl(`/videos/${encodeURIComponent(task.id)}`), options);
        const status = String(response.status || "").toLowerCase();
        if (status === "completed" || status === "succeeded" || status === "success") {
            try {
                const blob = await deps.transport.getBlob(deps.transport.apiUrl(`/videos/${encodeURIComponent(task.id)}/content`), options);
                await deps.response.assertVideoBlob(blob);
                return { status: "completed", result: { blob } };
            } catch (contentError) {
                if (options?.signal?.aborted) throw contentError;
                const url = response.url || response.data?.[0]?.url || response.video_url || response.result_url || "";
                if (!url) throw new Error(deps.response.readAxiosError(contentError, "MiniMax2API 视频下载失败"));
                return { status: "completed", result: await deps.response.videoResultFromUrl(url, options) };
            }
        }
        if (status === "failed" || status === "cancelled" || status === "canceled") {
            return { status: "failed", error: miniMax2APIErrorMessage(response) };
        }
        return { status: "pending" };
    } catch (error) {
        throw new Error(deps.response.readAxiosError(error, "MiniMax2API 视频任务查询失败"));
    }
}

async function resolveMiniMax2APIImageUrl(image: ReferenceImage) {
    if (image.storageKey?.startsWith("resource:")) {
        const resolved = await getResourceInputURL(image.storageKey);
        if (isPublicMediaUrl(resolved)) return resolved;
        throw new Error("MiniMax2API 参考图需要公网可访问地址，请确认对象存储已启用可公开读取的 CDN 或 OSS 地址");
    }
    if (isPublicMediaUrl(image.url || "")) return image.url!;
    throw new Error("MiniMax2API 参考图需要公网 HTTP(S) 地址，请先将本地图片保存到启用了公网访问的对象存储");
}

function miniMax2APIErrorMessage(response: MiniMax2APIVideoResponse) {
    if (typeof response.error === "string" && response.error.trim()) return response.error.trim();
    if (response.error && typeof response.error === "object" && response.error.message?.trim()) return response.error.message.trim();
    if (response.message?.trim()) return response.message.trim();
    return "MiniMax2API 视频生成失败";
}
