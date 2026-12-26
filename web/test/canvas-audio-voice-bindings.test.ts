import { describe, expect, test } from "bun:test";
import { canvasReferenceDisplayName } from "../src/lib/canvas/canvas-resource-references";
import { compileCanvasAudioVoiceBindings, normalizeCanvasAudioVoiceBindings, previewCanvasAudioPrompt } from "../src/lib/canvas/canvas-audio-voice-bindings";

describe("canvas audio voice bindings", () => {
    test("uses live titles without changing stable node identities", () => {
        const references = [
            { nodeId: "character", kind: "character", title: "陈默", label: "角色1" },
            { nodeId: "audio", kind: "audio", title: "老余", label: "音频2" },
        ];
        expect(canvasReferenceDisplayName({ ...references[1], id: "audio", active: true })).toBe("老余 · 音频2");
        expect(compileCanvasAudioVoiceBindings("台词", [{ characterNodeId: "character", audioNodeId: "audio" }], references)).toContain("陈默 → @音频2");
    });

    test("rejects stale references and duplicate characters", () => {
        expect(() => compileCanvasAudioVoiceBindings("台词", [{ characterNodeId: "character", audioNodeId: "missing" }], [{ nodeId: "character", kind: "character", label: "角色1" }])).toThrow("重新确认");
        expect(
            normalizeCanvasAudioVoiceBindings([
                { characterNodeId: "character", audioNodeId: "audio1" },
                { characterNodeId: "character", audioNodeId: "audio2" },
            ]),
        ).toHaveLength(1);
    });

    test("includes connected text and compiled voice bindings in the billing preview", () => {
        const references = [
            { nodeId: "text", kind: "text", label: "文本1", text: "上游旁白", active: true },
            { nodeId: "character", kind: "character", title: "陈默", label: "角色1", active: true },
            { nodeId: "audio", kind: "audio", label: "音频2", active: true },
        ];
        expect(previewCanvasAudioPrompt("台词", references, [{ characterNodeId: "character", audioNodeId: "audio" }])).toBe("台词\n\n上游旁白\n\n【角色音色对应】陈默 → @音频2");
        expect(previewCanvasAudioPrompt("参考 @文本1", references, [])).toBe("参考 @文本1\n\n【文本1】\n上游旁白");
        expect(previewCanvasAudioPrompt("台词", references, [{ characterNodeId: "character", audioNodeId: "missing" }])).toBe("台词\n\n上游旁白");
    });
});
