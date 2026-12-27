import { expect, test } from "bun:test";

import type { CreationInspiration } from "../src/lib/inspirations/catalog";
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

    expect(ordered.slice(0, 2).every(hasInspirationPreview)).toBe(true);
    expect(ordered.slice(2).every((item) => !hasInspirationPreview(item))).toBe(true);
    expect(ordered[0].id).toBe("fixture:3");
});

test("the default first three 30-item pages contain only items with preview images", () => {
    const items = [...Array.from({ length: 100 }, (_, index) => inspiration(index + 1, `https://img.example/${index + 1}.webp`)), ...Array.from({ length: 20 }, (_, index) => inspiration(index + 101, ""))];

    const firstThreePages = orderInspirationsForToday(items, "2026-12-27", Date.parse("2026-12-27T12:00:00Z")).slice(0, 90);

    expect(firstThreePages).toHaveLength(90);
    expect(firstThreePages.every(hasInspirationPreview)).toBe(true);
    expect(
        orderInspirationsForToday(items, "2026-12-27", Date.parse("2026-12-27T12:00:00Z"))
            .slice(100)
            .every((item) => !hasInspirationPreview(item)),
    ).toBe(true);
});
