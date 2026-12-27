import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";

import { inspirationCategorySearchText, type CreationInspiration } from "../src/lib/inspirations/catalog";
import { hasInspirationPreview, orderInspirationsForToday } from "../src/lib/inspirations/daily-order";

function inspiration(index: number, image: string, addedAt?: string): CreationInspiration {
    return {
        id: `fixture:${index}`,
        title: `Fixture ${index}`,
        description: "",
        image,
        mode: "video",
        prompt: `Prompt ${index}`,
        sourceId: "muse-video-prompts",
        ...(addedAt ? { addedAt } : {}),
    };
}

test("default inspiration ordering keeps preview items ahead of empty covers even when empty items are fresh", () => {
    const now = Date.parse("2026-12-27T12:00:00Z");
    const fresh = "2026-12-27T11:00:00Z";
    const items = [inspiration(1, "", fresh), inspiration(2, "https://img.example/older.webp"), inspiration(3, "https://img.example/fresh.webp", fresh), inspiration(4, "")];

    const ordered = orderInspirationsForToday(items, "2026-12-27", now);

    expect(ordered.slice(0, 2).every((item) => hasInspirationPreview(item))).toBe(true);
    expect(ordered.slice(2).every((item) => !hasInspirationPreview(item))).toBe(true);
    expect(ordered[0].id).toBe("fixture:3");
});

test("the default first three 30-item pages contain only items with preview images", () => {
    const items = [...Array.from({ length: 100 }, (_, index) => inspiration(index + 1, `https://img.example/${index + 1}.webp`)), ...Array.from({ length: 20 }, (_, index) => inspiration(index + 101, ""))];

    const firstThreePages = orderInspirationsForToday(items, "2026-12-27", Date.parse("2026-12-27T12:00:00Z")).slice(0, 90);

    expect(firstThreePages).toHaveLength(90);
    expect(firstThreePages.every((item) => hasInspirationPreview(item))).toBe(true);
    expect(
        orderInspirationsForToday(items, "2026-12-27", Date.parse("2026-12-27T12:00:00Z"))
            .slice(100)
            .every((item) => !hasInspirationPreview(item)),
    ).toBe(true);
});

test("browser-failed covers are moved behind valid previews even when their image URLs are non-empty", () => {
    const items = [...Array.from({ length: 100 }, (_, index) => inspiration(index + 1, `https://img.example/${index + 1}.webp`)), ...Array.from({ length: 20 }, (_, index) => inspiration(index + 101, `https://broken.example/${index + 1}.webp`))];
    const brokenIds = new Set(items.slice(100).map((item) => item.id!));

    const ordered = orderInspirationsForToday(items, "2026-12-27", Date.parse("2026-12-27T12:00:00Z"), brokenIds);

    expect(ordered.slice(0, 90).every((item) => hasInspirationPreview(item, brokenIds))).toBe(true);
    expect(ordered.slice(100).every((item) => brokenIds.has(item.id!))).toBe(true);
});

test("the inspiration hall marks failed covers and eagerly loads the first three default pages", () => {
    const source = readFileSync(new URL("../src/pages/inspirations/index.tsx", import.meta.url), "utf8");
    expect(source).toContain("orderInspirationsForToday(builtIn, dayKey, Date.now(), unavailableCovers)");
    expect(source).toContain('const previewPriorityActive = sort === "daily" && view !== "hidden" && currentPage <= 3');
    expect(source).toContain("deferCover={!previewPriorityActive}");
    expect(source).toContain("onCoverError={previewPriorityActive ? () => markCoverUnavailable(id) : undefined}");
});

test("category search matches Muse source aliases as well as the visible category label", () => {
    const searchText = inspirationCategorySearchText("selfie-vlog-video", "自拍Vlog", ["museaigen"]);
    expect(searchText).toContain("自拍Vlog");
    expect(searchText.toLowerCase()).toContain("muse");
    expect(searchText).toContain("museaigen");

    const source = readFileSync(new URL("../src/pages/inspirations/index.tsx", import.meta.url), "utf8");
    expect(source).toContain('optionFilterProp="searchText"');
    expect(source).toContain("inspirationCategorySearchText(value, label, sources)");
});

test("unified select search text and caret remain visible while filtering", () => {
    const globals = readFileSync(new URL("../src/styles/globals.css", import.meta.url), "utf8");
    expect(globals).toContain(".ant-select.app-unified-select .ant-select-input {");
    expect(globals).toContain("color: var(--user-ink, var(--foreground)) !important;");
    expect(globals).toContain("caret-color: currentColor !important;");
});
