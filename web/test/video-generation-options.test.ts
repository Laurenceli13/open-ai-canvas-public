import { describe, expect, test } from "bun:test";

import { defaultModelCapabilityConfig } from "../src/lib/model-capabilities";
import { formatVideoResolutionLabel, normalizeVideoResolution, videoDimensionsForRatioAndResolution, videoResolutionComparisonKey, VIDEO_RESOLUTION_CAPABILITY_OPTIONS, VIDEO_RESOLUTION_OPTIONS } from "../src/lib/video-generation-options";

describe("video generation resolution options", () => {
    test("统一档位包含 1440P 与 4K，并识别常见别名", () => {
        expect(VIDEO_RESOLUTION_OPTIONS).toEqual([480, 720, 1080, 1440, 2160]);
        expect(VIDEO_RESOLUTION_CAPABILITY_OPTIONS).toEqual(["480p", "720p", "1080p", "1440p", "2160p"]);
        expect(normalizeVideoResolution("2k")).toBe("1440");
        expect(normalizeVideoResolution("1440p")).toBe("1440");
        expect(normalizeVideoResolution("4K")).toBe("2160");
    });

    test("保留模型声明的非标准档位而不是静默降级", () => {
        expect(normalizeVideoResolution("768p")).toBe("768");
        expect(normalizeVideoResolution("768p竖")).toBe("768p竖");
        expect(normalizeVideoResolution("HD_Portrait")).toBe("HD_Portrait");
        expect(videoResolutionComparisonKey("768P竖")).toBe("768p竖");
        expect(formatVideoResolutionLabel("768p竖")).toBe("768P竖");
    });

    test("根据当前比例和分辨率推导视频尺寸", () => {
        expect(videoDimensionsForRatioAndResolution("16:9", "720p")).toEqual({ width: 1280, height: 720 });
        expect(videoDimensionsForRatioAndResolution("16:9", "1080P")).toEqual({ width: 1920, height: 1080 });
        expect(videoDimensionsForRatioAndResolution("16:9", "4K")).toEqual({ width: 3840, height: 2160 });
        expect(videoDimensionsForRatioAndResolution("9:16", "1080p")).toEqual({ width: 1080, height: 1920 });
        expect(videoDimensionsForRatioAndResolution("1:1", "1440p")).toEqual({ width: 1440, height: 1440 });
        expect(videoDimensionsForRatioAndResolution("adaptive", "1080p")).toBeUndefined();
    });

    test("按协议限制实际可选档位", () => {
        expect(defaultModelCapabilityConfig("newapi-channel-2").video?.resolutions).toEqual(["480p", "720p", "1080p", "1440p", "2160p"]);
        expect(defaultModelCapabilityConfig("volcengine-ark-video").video?.resolutions).toEqual(["480p", "720p", "1080p"]);
        expect(defaultModelCapabilityConfig("volcengine-jimeng-video").video?.resolutions).toEqual(["720p"]);
        expect(defaultModelCapabilityConfig("gemini-veo").video?.resolutions).toEqual(["720p", "1080p"]);
    });

    test("火山方舟默认开启全模态参考模式", () => {
        expect(defaultModelCapabilityConfig("volcengine-ark-video").video?.operations).toEqual(["text_to_video", "image_to_video", "reference_to_video"]);
        expect(defaultModelCapabilityConfig("volcengine-ark-seedance-25").video?.operations).toEqual(expect.arrayContaining(["reference_to_video", "audio_to_video"]));
    });

    test("MUSE2API 视频使用 Muse Video 2 的 4–30 秒和六种画幅", () => {
        for (const model of ["muse-video", "muse-video-2.0"]) {
            const video = defaultModelCapabilityConfig("muse2api-video", model).video!;
            expect(video.operations).toEqual(["text_to_video", "image_to_video", "reference_to_video", "audio_to_video"]);
            expect(video.duration).toEqual({ selection: "range", min: 4, max: 30, step: 1, default: 6 });
            expect(video.ratios).toEqual(["21:9", "16:9", "4:3", "1:1", "3:4", "9:16"]);
            expect(video.references.maxImages).toBe(10);
            expect(video.references.maxVideos).toBe(3);
            expect(video.references.maxAudios).toBe(3);
        }
    });

    test("MiniMax2API 视频按三个模型分别限制时长、分辨率和参考图", () => {
        const h3Max = defaultModelCapabilityConfig("minimax2api-video", "minimax-h3-max").video!;
        expect(h3Max.duration).toEqual({ selection: "range", min: 5, max: 15, step: 1, default: 6 });
        expect(h3Max.resolutions).toEqual(["480P", "768P", "1080P"]);
        expect(h3Max.references.maxImages).toBe(2);
        expect(h3Max.operations).toEqual(["text_to_video", "image_to_video"]);

        const h3 = defaultModelCapabilityConfig("minimax2api-video", "minimax-h3").video!;
        expect(h3.duration).toEqual({ selection: "range", min: 4, max: 30, step: 1, default: 6 });
        expect(h3.resolutions).toEqual(["768P", "2K"]);
        expect(h3.references.maxImages).toBe(9);
        expect(h3.operations).toEqual(["text_to_video", "image_to_video", "reference_to_video"]);

        const hailuo = defaultModelCapabilityConfig("minimax2api-video", "minimax-hailuo-2-3").video!;
        expect(hailuo.duration).toEqual({ selection: "range", min: 6, max: 10, step: 1, default: 6 });
        expect(hailuo.ratios).toEqual([]);
        expect(hailuo.resolutions).toEqual(["768P", "1080P"]);
        expect(hailuo.references.maxImages).toBe(1);
        expect(hailuo.operations).toEqual(["text_to_video", "image_to_video"]);
    });

    test("Flow2API 从模型名固定时长、画幅和分辨率，不再展示自由参数", () => {
        const video = defaultModelCapabilityConfig("flow2api-video", "veo-3.1-fast-6s-portrait").video!;
        expect(video.duration).toEqual({ selection: "enum", values: [6], default: 6 });
        expect(video.ratios).toEqual(["9:16"]);
        expect(video.resolutions).toEqual(["720p"]);
        expect(video.defaultResolution).toBe("720p");
        expect(video.operations).toEqual(["text_to_video"]);

        const i2v = defaultModelCapabilityConfig("flow2api-video", "veo-3.1-lite-i2v-4s-landscape").video!;
        expect(i2v.operations).toEqual(["image_to_video"]);
        expect(i2v.references.minImages).toBe(1);
        expect(i2v.ratios).toEqual(["16:9"]);
        expect(i2v.duration.values).toEqual([4]);
    });

    test("METASO H3 不展示上游未声明的 adaptive 画幅", () => {
        const video = defaultModelCapabilityConfig("metaso-h3", "MiniMax-H3").video!;
        expect(video.ratios).toEqual(["21:9", "16:9", "4:3", "1:1", "3:4", "9:16"]);
        expect(video.duration).toEqual({ selection: "range", min: 4, max: 30, step: 1, default: 5 });
    });
});
