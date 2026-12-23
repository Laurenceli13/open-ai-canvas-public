import { describe, expect, test } from "bun:test";

import { hasPriceTierForVideoSelection } from "../src/components/video-settings-panel";
import type { ModelPriceTier } from "../src/lib/model-pricing";

const tiers = [
    { selector: { vquality: "768p", videoSecondsBand: "le15" }, resolution: "768p", videoSeconds: 0, billingMode: "per_second", unitPriceMicrocredits: 5_600_002 },
    { selector: { vquality: "768p", videoSecondsBand: "gt15" }, resolution: "768p", videoSeconds: 0, billingMode: "per_second", unitPriceMicrocredits: 11_200_003 },
    { selector: { vquality: "1440p", videoSecondsBand: "le15" }, resolution: "1440p", videoSeconds: 0, billingMode: "per_second", unitPriceMicrocredits: 9_333_336 },
] as ModelPriceTier[];

describe("METASO video duration bands", () => {
    test("allows 16-30 seconds for 768P and disables it for 2K", () => {
        expect(hasPriceTierForVideoSelection(tiers, "768P", 16)).toBe(true);
        expect(hasPriceTierForVideoSelection(tiers, "768P", 30)).toBe(true);
        expect(hasPriceTierForVideoSelection(tiers, "2K", 15)).toBe(true);
        expect(hasPriceTierForVideoSelection(tiers, "2K", 16)).toBe(false);
    });
});
