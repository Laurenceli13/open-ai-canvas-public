import { describe, expect, test } from "bun:test";
import type { ChannelModel } from "../src/services/api/wallet";
import { capabilitySpecFromChannelModel } from "../src/pages/admin/logical-models/model-routing-capabilities";

describe("logical audio capability defaults", () => {
    test("only the asynchronous Muse protocol exposes Muse-only options", () => {
        const asyncSpec = capabilitySpecFromChannelModel({ capability: "audio", protocol: "muse2api-audio" } as ChannelModel)!;
        const speechSpec = capabilitySpecFromChannelModel({ capability: "audio", protocol: "muse2api-audio-speech" } as ChannelModel)!;
        expect(asyncSpec.options?.audioMuseMode).toBeDefined();
        expect(asyncSpec.options?.audioMuseMusic).toBeDefined();
        expect(speechSpec.options?.audioMuseMode).toBeUndefined();
        expect(speechSpec.options?.audioMuseMusic).toBeUndefined();
        expect(speechSpec.options?.audioInstructions).toBeDefined();
        expect(speechSpec.options?.audioFormat?.values).toEqual(["mp3"]);
        expect(speechSpec.options?.audioLanguage).toBeUndefined();
    });
});
