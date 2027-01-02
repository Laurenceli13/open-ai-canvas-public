import { describe, expect, test } from "bun:test";
import axios from "axios";

import { createMiniMax2APIVideoTask, pollMiniMax2APIVideoTask } from "../src/services/api/video-provider-minimax2api";
import type { VideoProviderDeps } from "../src/services/api/video-provider-deps";
import { videoResponseTools } from "../src/services/api/video-response";
import { modelMatchesCapability } from "../src/stores/use-config-store";

function configFor(model: string) {
    return {
        channels: [{ id: "minimax2api", models: [model], interfaceType: "minimax2api-video" }],
        videoSeconds: "6",
        vquality: "768P",
        size: "16:9",
    } as never;
}

describe("MiniMax2API video provider", () => {
    test("H3 参考图模式创建、轮询并通过中转下载结果", async () => {
        let requestUrl = "";
        let requestBody: Record<string, unknown> = {};
        const blob = new Blob(["video"], { type: "video/mp4" });
        const deps = {
            transport: {
                apiUrl: (path: string) => `https://mini.linkfoai.com/v1${path}`,
                post: async (url: string, body: unknown) => {
                    requestUrl = url;
                    requestBody = body as Record<string, unknown>;
                    return { id: "video_123", status: "queued" };
                },
                get: async () => ({ id: "video_123", status: "completed", url: "https://cdn.example.com/result.mp4", data: [{ url: "https://cdn.example.com/result.mp4" }] }),
                getBlob: async () => blob,
            },
            response: videoResponseTools,
        } as unknown as VideoProviderDeps;

        const task = await createMiniMax2APIVideoTask(deps, configFor("minimax-h3"), "minimax-h3", "保持角色一致", [{ id: "character", name: "character.png", type: "image/png", dataUrl: "", url: "https://cdn.example.com/character.png" }], [], [], {
            videoEditOperation: "reference_to_video",
        });

        expect(task).toEqual({ id: "video_123", provider: "minimax2api", model: "minimax-h3" });
        expect(requestUrl).toBe("https://mini.linkfoai.com/v1/videos/generations");
        expect(requestBody).toEqual({
            model: "minimax-h3",
            prompt: "保持角色一致",
            duration: 6,
            ratio: "16:9",
            resolution: "768P",
            reference_images: ["https://cdn.example.com/character.png"],
        });
        expect(await pollMiniMax2APIVideoTask(deps, task)).toEqual({ status: "completed", result: { blob } });
    });

    test("H3 Max 首尾帧映射到 input_image 和 last_frame_image", async () => {
        let requestBody: Record<string, unknown> = {};
        const deps = {
            transport: {
                apiUrl: (path: string) => path,
                post: async (_url: string, body: unknown) => {
                    requestBody = body as Record<string, unknown>;
                    return { id: "video_456", status: "queued" };
                },
            },
            response: videoResponseTools,
        } as unknown as VideoProviderDeps;

        await createMiniMax2APIVideoTask(
            deps,
            configFor("minimax-h3-max"),
            "minimax-h3-max",
            "首尾帧过渡",
            [
                { id: "first", name: "first.png", type: "image/png", dataUrl: "", url: "https://cdn.example.com/first.png" },
                { id: "last", name: "last.png", type: "image/png", dataUrl: "", url: "https://cdn.example.com/last.png" },
            ],
            [],
            [],
            { videoEditOperation: "image_to_video", videoStartFrameNodeId: "first", videoEndFrameNodeId: "last" },
        );

        expect(requestBody.input_image).toBe("https://cdn.example.com/first.png");
        expect(requestBody.last_frame_image).toBe("https://cdn.example.com/last.png");
        expect(requestBody.reference_type).toBe("first_frame");
        expect(requestBody).not.toHaveProperty("reference_images");
    });

    test("Hailuo 2.3 不发送 ratio 且拒绝多图和尾帧", async () => {
        let requestBody: Record<string, unknown> = {};
        const deps = {
            transport: {
                apiUrl: (path: string) => path,
                post: async (_url: string, body: unknown) => {
                    requestBody = body as Record<string, unknown>;
                    return { id: "video_789", status: "queued" };
                },
            },
            response: videoResponseTools,
        } as unknown as VideoProviderDeps;
        const image = { id: "first", name: "first.png", type: "image/png", dataUrl: "", url: "https://cdn.example.com/first.png" };

        await createMiniMax2APIVideoTask(deps, configFor("minimax-hailuo-2-3"), "minimax-hailuo-2-3", "小球滚动", [image], [], [], { videoEditOperation: "image_to_video" });
        expect(requestBody).toEqual({
            model: "minimax-hailuo-2-3",
            prompt: "小球滚动",
            duration: 6,
            resolution: "768P",
            input_image: "https://cdn.example.com/first.png",
            reference_type: "first_frame",
        });

        await expect(createMiniMax2APIVideoTask(deps, configFor("minimax-hailuo-2-3"), "minimax-hailuo-2-3", "两张图", [image, { ...image, id: "second", url: "https://cdn.example.com/second.png" }], [], [])).rejects.toThrow("最多支持 1 张");
    });

    test("H3 Max 拒绝 reference_images，失败响应读取字符串错误", async () => {
        const deps = {
            transport: { apiUrl: (path: string) => path, post: async () => ({ id: "unused" }) },
            response: videoResponseTools,
        } as unknown as VideoProviderDeps;
        await expect(
            createMiniMax2APIVideoTask(deps, configFor("minimax-h3-max"), "minimax-h3-max", "参考图", [{ id: "ref", name: "ref.png", type: "image/png", dataUrl: "", url: "https://cdn.example.com/ref.png" }], [], [], {
                videoEditOperation: "reference_to_video",
            }),
        ).rejects.toThrow("不支持 reference_images");

        const failed = await pollMiniMax2APIVideoTask(
            {
                transport: { apiUrl: (path: string) => path, get: async () => ({ id: "video_fail", status: "failed", error: "account credits exhausted" }) },
                response: videoResponseTools,
            } as unknown as VideoProviderDeps,
            { id: "video_fail", provider: "minimax2api", model: "minimax-h3" },
        );
        expect(failed).toEqual({ status: "failed", error: "account credits exhausted" });

        const readAxiosError = videoResponseTools.readAxiosError;
        const axiosError = new axios.AxiosError("Request failed", "ERR_BAD_REQUEST", undefined, undefined, {
            data: { error: "invalid video parameters" },
            status: 400,
            statusText: "Bad Request",
            headers: {},
            config: {} as never,
        });
        expect(readAxiosError(axiosError, "fallback")).toBe("invalid video parameters");
    });

    test("MiniMax 模型按名称区分文本、图片和视频", () => {
        expect(modelMatchesCapability("minimax-m3", "text")).toBe(true);
        expect(modelMatchesCapability("minimax-m3", "video")).toBe(false);
        expect(modelMatchesCapability("minimax-image", "image")).toBe(true);
        expect(modelMatchesCapability("minimax-h3-max", "video")).toBe(true);
        expect(modelMatchesCapability("minimax-hailuo-2-3", "video")).toBe(true);
    });
});
