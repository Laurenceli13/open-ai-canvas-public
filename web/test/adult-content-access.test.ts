import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";

import { officialAssetToPickerItem } from "@/components/assets/asset-library-picker-modal";
import type { OfficialAsset } from "@/services/api/official-assets";

const readSource = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");

describe("adult content access", () => {
    test("official picker items preserve the adult rating", () => {
        const item = officialAssetToPickerItem({
            id: "official-adult-1",
            title: "后入位姿势",
            mediaType: "image",
            category: "character",
            remote: true,
            externalThumbnailUrl: "https://cdn.example/adult.png",
            externalUrl: "https://cdn.example/adult.png",
            coverStorageKey: "",
            contentRating: "adult",
            sourceName: "Deeyu AI 参考图库 · 人物姿势",
            primaryCategory: "人物姿势",
            secondaryCategory: "后入位",
            description: "",
            tags: [],
        } as OfficialAsset);

        expect(item.officialAsset?.contentRating).toBe("adult");
        expect(item.imageUrl).toBe("https://cdn.example/adult.png");
    });

    test("confirmation gate requires an explicit adult choice", () => {
        const gate = readSource("../src/components/adult-content/adult-content-gate.tsx");
        expect(gate).toContain("<h2>特殊内容确认</h2>");
        expect(gate).toContain("此区域包含特殊姿势，仅限已满18周岁以上的用户参考。");
        expect(gate).toContain("并且请勿用于非法用途，同时模型也不会协助生成。");
        expect(gate).not.toContain("成人内容确认");
        expect(gate).not.toContain("成人向姿势");
        expect(gate).toContain("我未满18周岁，返回");
        expect(gate).toContain("我已满18周岁，继续");
        expect(gate).toContain("<Button autoFocus");
    });

    test("adult access state is stored on the server session instead of browser storage", () => {
        const api = readSource("../src/services/api/adult-content.ts");
        const hook = readSource("../src/hooks/use-adult-content-access.ts");
        expect(api).toContain('"/adult-content"');
        expect(api).toContain('"/adult-content/confirm"');
        expect(api).toContain('http.delete<AdultContentStatus>("/adult-content")');
        expect(hook).not.toContain("localStorage");
        expect(hook).toContain("adultContentQueryKey(userId)");
    });

    test("official picker loads adult assets only after confirmation and clears adult selections on close", () => {
        const picker = readSource("../src/components/assets/asset-library-picker-modal.tsx");
        expect(picker).toContain("allowAdult");
        expect(picker).toContain('officialContentRating = allowAdult && adultAccess.unlocked ? "all" : "general"');
        expect(picker).toContain("contentRating: officialContentRating");
        expect(picker).toContain("特殊姿势用途确认");
        expect(picker).toContain("条特殊素材，需先确认年龄");
        expect(picker).toContain("关闭特殊内容");
        expect(picker).not.toContain("成人姿势 18+");
        expect(picker).not.toContain("成人素材");
        expect(picker).toContain("clearAdultSelections");
        expect(picker).toContain("AdultContentGate");
    });

    test("pose library uses category ratings instead of system-name guesses", () => {
        const modal = readSource("../src/components/canvas/canvas-pose-library-modal.tsx");
        expect(modal).toContain("useAdultContentAccess(open)");
        expect(modal).toContain("adultCount");
        expect(modal).toContain('pose.contentRating === "adult"');
        expect(modal).toContain("特殊姿势用途确认");
        expect(modal).toContain("关闭特殊内容");
        expect(modal).not.toContain("成人姿势 18+");
        expect(modal).toContain("clearAdultPoseSelection");
        expect(modal).not.toContain("isAdultPoseSystem");
    });
});
