import { describe, expect, test } from "bun:test";

import { prepareBackendImageReference } from "@/services/api/generation-task";
import type { OfficialAsset } from "@/services/api/official-assets";
import type { WorkbenchTool } from "@/services/api/workbench";
import { pickedResource } from "../src/pages/workbench/workbench-asset-picker";
import { missingWorkbenchInput } from "../src/pages/workbench/workbench-input";
import { officialAssetRemoteReferenceDisabledReason, officialReferenceCompatibilityError, workbenchReferenceSnapshot } from "../src/pages/workbench/workbench-official-references";

describe("official workbench references", () => {
    test("maps a remote official image to an official reference without uploading it", async () => {
        const official: OfficialAsset = {
            id: "official-pose-1",
            resourceId: "",
            externalUrl: "https://cdn.example/pair60_P040_low.png",
            externalThumbnailUrl: "https://cdn.example/pair60_P040_low-thumb.png",
            remote: true,
            remoteReferencePolicy: "on_demand",
            contentRating: "general",
            title: "人物姿势 · pair60_P040_low",
            description: "",
            mediaType: "image",
            category: "character",
            primaryCategory: "人物姿势",
            secondaryCategory: "正常位",
            tags: [],
            sourceName: "DEEYU",
            sourceUrl: "",
            licenseNote: "",
            usageNote: "",
            status: "published",
            sortOrder: 0,
            coverStorageKey: "",
            width: 720,
            height: 1280,
            durationMs: 0,
            size: 100,
            publishedAt: null,
            updatedAt: "2027-01-02T00:00:00Z",
            imported: false,
        };

        expect(
            await pickedResource(
                {
                    id: `official:${official.id}`,
                    title: official.title,
                    category: official.category,
                    kindLabel: "图片",
                    mediaKind: "image",
                    imageUrl: official.externalThumbnailUrl,
                    officialAsset: official,
                },
                ["image"],
            ),
        ).toEqual({
            officialAssetId: official.id,
            kind: "image",
            name: official.title,
            previewUrl: official.externalThumbnailUrl,
            officialRemote: true,
            remoteReferencePolicy: "on_demand",
        });
    });

    test("submits only officialAssetId and never uploads the remote image", async () => {
        const reference = await prepareBackendImageReference({
            id: "ref-1",
            name: "官方人物姿势",
            type: "image/*",
            dataUrl: "",
            officialAssetId: "official-pose-1",
            role: "reference",
            slotKey: "product",
        });

        expect(reference).toEqual({
            id: "ref-1",
            name: "官方人物姿势",
            type: "image/*",
            dataUrl: "",
            officialAssetId: "official-pose-1",
            role: "reference",
            slotKey: "product",
        });
    });

    test("keeps resource and official snapshots mutually exclusive", () => {
        expect(workbenchReferenceSnapshot({ resourceId: "resource-1", kind: "image", role: "reference" })).toEqual({
            resourceId: "resource-1",
            kind: "image",
            role: "reference",
        });
        expect(workbenchReferenceSnapshot({ officialAssetId: "official-pose-1", kind: "image", slotKey: "subject" })).toEqual({
            officialAssetId: "official-pose-1",
            kind: "image",
            slotKey: "subject",
        });
    });

    test("allows on-demand official images on byte protocols but restricts URL-only official images", () => {
        expect(officialReferenceCompatibilityError([{ officialAssetId: "deeyu-1", officialRemote: true, remoteReferencePolicy: "on_demand" }], "openai-image")).toBeUndefined();
        expect(officialReferenceCompatibilityError([{ officialAssetId: "openpose-1", name: "Open Pose · 人物形象 · faa41cb8657", officialRemote: true, remoteReferencePolicy: "url_only" }], "openai-image")).toContain(
            "“Open Pose · 人物形象 · faa41cb8657”仅支持远程 URL",
        );
        expect(officialReferenceCompatibilityError([{ officialAssetId: "openpose-1", officialRemote: true, remoteReferencePolicy: "url_only" }], "grok-image")).toBeUndefined();
    });

    test("disables URL-only official cards when the selected model cannot receive remote URLs", () => {
        expect(officialAssetRemoteReferenceDisabledReason({ remote: true, remoteReferencePolicy: "on_demand" }, false)).toBeUndefined();
        expect(officialAssetRemoteReferenceDisabledReason({ remote: true, remoteReferencePolicy: "url_only" }, true)).toBeUndefined();
        expect(officialAssetRemoteReferenceDisabledReason({ remote: true, remoteReferencePolicy: "url_only" }, false)).toContain("当前模型需要读取图片文件");
    });

    test("treats official assets as satisfying required workbench slots", () => {
        const tool = {
            inputContract: {
                promptRequired: false,
                minTextReferences: 0,
                slots: [{ key: "product", name: "商品图", mediaTypes: ["image"], maxCount: 1, minCount: 1, required: true }],
            },
        } as WorkbenchTool;

        expect(missingWorkbenchInput(tool, [{ slotKey: "product", officialAssetId: "official-pose-1", uploading: false }])).toBeUndefined();
        expect(missingWorkbenchInput(tool, [{ slotKey: "product", officialAssetId: "official-pose-1", error: "官方素材已不可用" }])?.key).toBe("product");
    });
});
