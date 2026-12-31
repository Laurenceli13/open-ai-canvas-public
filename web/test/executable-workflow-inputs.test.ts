import { describe, expect, test } from "bun:test";

import { buildNodeGenerationContext } from "../src/components/canvas/canvas-node-generation";
import { CanvasNodeType, type CanvasConnection, type CanvasNodeData } from "../src/types/canvas";

const node = (id: string, type: CanvasNodeType, metadata: CanvasNodeData["metadata"]): CanvasNodeData => ({ id, type, title: id, position: { x: 0, y: 0 }, width: 320, height: 240, metadata });
const edge = (fromNodeId: string, toNodeId: string): CanvasConnection => ({ id: `${fromNodeId}-${toNodeId}`, fromNodeId, toNodeId });

describe("executable workflow inputs", () => {
    test("optional empty upload slots are ignored and populated slots are passed", () => {
        const text = node("text", CanvasNodeType.Text, { content: "角色站在雨夜街头" });
        const empty = node("image-empty", CanvasNodeType.Image, { optionalReference: true, content: "" });
        const filled = node("image-filled", CanvasNodeType.Image, { optionalReference: true, content: "data:image/png;base64,AA==" });
        const target = node("target", CanvasNodeType.Image, { prompt: "根据 @[node:text] 生成", generationMode: "image", executableTemplate: true });
        const context = buildNodeGenerationContext(target.id, [text, empty, filled, target], [edge(text.id, target.id), edge(empty.id, target.id), edge(filled.id, target.id)], target.metadata?.prompt || "", []);
        expect(context.prompt).toContain("角色站在雨夜街头");
        expect(context.referenceImages.map((item) => item.id)).toEqual([filled.id]);
    });

    test("audio template reads connected text as plain speech text", () => {
        const text = node("text", CanvasNodeType.Text, { content: "第一班渡轮离开了码头。" });
        const audio = node("audio", CanvasNodeType.Audio, { prompt: "@[node:text]", generationMode: "audio" });
        const context = buildNodeGenerationContext(audio.id, [text, audio], [edge(text.id, audio.id)], audio.metadata?.prompt || "", []);
        expect(context.prompt).toBe("第一班渡轮离开了码头。");
        expect(context.textCount).toBe(1);
    });

    test("MineAgent media templates resolve text and optional references", async () => {
        const catalog = await Bun.file(new URL("../../backend/builtin/mineagent/discover_catalog.json", import.meta.url)).json();
        expect(catalog.items).toHaveLength(35);
        const modes: Record<string, number> = {};
        for (const item of catalog.items) {
            const project = JSON.parse(item.snapshotPayloadJson);
            const nodes = project.nodes as CanvasNodeData[];
            const connections = project.connections as CanvasConnection[];
            const generation = nodes.find((candidate) => candidate.metadata?.executableTemplate === true);
            expect(generation).toBeDefined();
            if (!generation) continue;
            const input = nodes.find((candidate) => candidate.type === CanvasNodeType.Text && candidate.metadata?.executableTemplate !== true);
            expect(input?.metadata?.content?.trim()).toBeTruthy();
            const context = buildNodeGenerationContext(generation.id, nodes, connections, generation.metadata?.prompt || "", []);
            expect(context.prompt).toContain(input?.metadata?.content?.trim() || "");
            expect(context.textCount).toBe(1);
            expect(context.referenceImages).toHaveLength(0);
            expect(context.referenceVideos).toHaveLength(0);
            expect(context.referenceAudios).toHaveLength(0);
            const mode = generation.metadata?.generationMode || "";
            modes[mode] = (modes[mode] || 0) + 1;
        }
        expect(modes).toEqual({ image: 18, video: 15, audio: 2 });
    });
});
