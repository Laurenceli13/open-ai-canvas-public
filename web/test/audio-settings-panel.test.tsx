import { describe, expect, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";
import { AudioSettingsPanel } from "../src/components/audio-settings-panel";
import { buildNodeConfig } from "../src/components/canvas/canvas-node-prompt-config";
import { canvasThemes } from "../src/lib/canvas-theme";
import { createModelChannel, defaultConfig } from "../src/stores/use-config-store";
import { readNodeGenerationSpec, specFromConfig, synchronizeGenerationSpec } from "../src/lib/canvas/generation-contract";
import { CanvasNodeType, type CanvasNodeData } from "../src/types/canvas";
import { canvasAudioSource, hasMuse2APIAudioContent } from "../src/lib/audio-generation";

const theme = Object.values(canvasThemes)[0];
const config = {
    ...defaultConfig,
    interfaceType: "doubao-streaming-tts",
    model: "seed-audio-1.0",
    audioModel: "seed-audio-1.0",
    channels: [createModelChannel({ id: "doubao", models: ["seed-audio-1.0"], interfaceType: "doubao-streaming-tts" })],
    audioVoice: "",
    audioSpeed: "",
};

describe("canvas audio settings", () => {
    test("stale voice bindings remain recoverable without crashing", () => {
        const html = renderToStaticMarkup(
            <AudioSettingsPanel
                config={{ ...config, audioMode: "unified_edit", audioVoiceBindings: [{ characterNodeId: "c", audioNodeId: "removed" }] }}
                referenceAudioLabels={["音频1"]}
                references={[
                    { id: "c", nodeId: "c", kind: "character", title: "角色", label: "角色1", active: true },
                    { id: "a", nodeId: "a", kind: "audio", title: "声音", label: "音频1", active: true },
                ]}
                onBindingsChange={() => {}}
                theme={theme}
                onConfigChange={() => {}}
            />,
        );
        expect(html).toContain("引用已失效");
        expect(html).not.toContain("试听 removed");
    });
    test("summarizes the effective mode and reference voice source", () => {
        expect(canvasAudioSource({ ...config, audioMode: "auto" }, ["音频1"]).label).toBe("参考音色：音频1");
        expect(canvasAudioSource({ ...config, audioMode: "unified_edit" }, ["音频1", "音频2"]).label).toBe("参考音色：2 段");
        expect(canvasAudioSource({ ...config, audioMode: "tts" }, ["音频1"]).label).toBe("文本朗读");
        expect(canvasAudioSource({ ...config, audioMode: "unified_edit" }, []).label).toBe("配音待选音色");
    });
    test("reference voice mode explains the source and hides unused voice and speed inputs", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={{ ...config, audioMode: "unified_edit" }} referenceAudioLabels={["音频1"]} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain("当前使用参考音色");
        expect(html).toContain("音频1");
        expect(html).not.toContain('aria-label="豆包音色 ID"');
        expect(html).not.toContain('aria-label="自定义语速"');
        expect(html).toContain('aria-label="音频格式"');
    });
    test("renders Doubao voice input and prompt guidance without unsupported controls", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={config} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain('aria-label="豆包音色 ID"');
        expect(html).toContain("豆包提示词写法");
        expect(html).toContain("@Audio1");
        expect(html).toContain("1x 为正常语速");
        expect(html).not.toContain('aria-label="声音指令"');
    });

    test("renders Muse async controls with full mode and accompaniment fields", () => {
        const channel = createModelChannel({ id: "muse-audio", models: ["muse-audio"], interfaceType: "muse2api-audio", baseUrl: "https://muse.aisubroyal.ccwu.cc" });
        const muse = {
            ...defaultConfig,
            model: "muse-audio",
            audioModel: "muse-audio",
            channels: [channel],
            audioMuseMode: "mix",
            audioSpeed: "稍快",
            audioMuseDuration: "90",
            audioMuseTimeout: "300",
        };
        const html = renderToStaticMarkup(<AudioSettingsPanel config={muse} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain('aria-label="MUSE2API 音色"');
        expect(html).toContain('aria-label="MUSE2API 音频模式"');
        expect(html).toContain('aria-label="MUSE2API 语速"');
        expect(html).toContain('aria-label="MUSE2API 风格"');
        expect(html).toContain('aria-label="MUSE2API 情绪"');
        expect(html).toContain('aria-label="MUSE2API 背景音乐"');
        expect(html).toContain('aria-label="MUSE2API 音效"');
        expect(canvasAudioSource(muse, []).label).toContain("旁白 + 背景音乐");
    });

    test("uses the compact media settings layout and keeps free-form Muse voice input", () => {
        const channel = createModelChannel({ id: "muse-audio", models: ["muse-audio"], interfaceType: "muse2api-audio", baseUrl: "https://muse.aisubroyal.ccwu.cc" });
        const html = renderToStaticMarkup(<AudioSettingsPanel config={{ ...defaultConfig, model: "muse-audio", audioModel: "muse-audio", channels: [channel], audioMuseMode: "voice" }} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain("w-[304px] space-y-3");
        expect(html).toContain("media-option-card");
        expect(html).toContain("可自由输入");
        expect(html).toContain("搜索官方音色，或直接输入自定义描述");
        expect(html).not.toContain("<fieldset");
        expect(html).not.toContain("<legend");
    });

    test("keeps explicit empty node voice instead of inheriting global voice", () => {
        const global = { ...config, audioVoice: "global-speaker" };
        const node = { id: "audio", type: CanvasNodeType.Audio, metadata: { audioVoice: "" } } as CanvasNodeData;
        expect(buildNodeConfig(global, node, "audio", { capability: "audio" }).audioVoice).toBe("");
        expect(buildNodeConfig(global, { ...node, metadata: {} }, "audio", { capability: "audio" }).audioVoice).toBe("global-speaker");
        const edited = synchronizeGenerationSpec({ ...node, metadata: { audioVoice: "old-speaker" } }, { audioVoice: "" });
        expect(readNodeGenerationSpec(edited)?.options.audioVoice).toBe("");
        expect(buildNodeConfig(global, edited, "audio", { capability: "audio" }).audioVoice).toBe("");
        expect(specFromConfig("audio", "你好", config).options.audioVoice).toBe("");
    });

    test("allows pure Muse music without prompt and keeps cleared node fields empty", () => {
        const channel = createModelChannel({ id: "muse-audio", models: ["muse-audio"], interfaceType: "muse2api-audio", baseUrl: "https://muse.aisubroyal.ccwu.cc" });
        const global = {
            ...defaultConfig,
            model: "muse-audio",
            audioModel: "muse-audio",
            channels: [channel],
            audioMuseMusic: "global-piano",
            audioMuseBackground: "global-rain",
        };
        expect(hasMuse2APIAudioContent({ ...global, audioMuseMusic: "", audioMuseBackground: "", audioMuseSound: "", audioInstructions: "" }, "")).toBe(false);
        expect(hasMuse2APIAudioContent({ ...global, audioMuseMusic: "轻柔钢琴", audioMuseBackground: "" }, "")).toBe(true);
        const node = {
            id: "audio",
            type: CanvasNodeType.Audio,
            metadata: { audioMuseMusic: "", audioMuseBackground: "" },
        } as CanvasNodeData;
        const built = buildNodeConfig(global, node, "audio", { capability: "audio" });
        expect(built.audioMuseMusic).toBe("");
        expect(built.audioMuseBackground).toBe("");
        expect(buildNodeConfig(global, { ...node, metadata: {} }, "audio", { capability: "audio" }).audioMuseMusic).toBe("global-piano");
        expect(buildNodeConfig({ ...global, audioMuseMode: "mix" }, { ...node, metadata: { audioMuseMode: "" } }, "audio", { capability: "audio" }).audioMuseMode).toBe("mix");
        const edited = synchronizeGenerationSpec({ ...node, metadata: { audioMuseMusic: "old-piano", audioMuseBackground: "old-rain" } }, { audioMuseMusic: "", audioMuseBackground: "" });
        expect(readNodeGenerationSpec(edited)?.options.audioMuseMusic).toBe("");
        expect(readNodeGenerationSpec(edited)?.options.audioMuseBackground).toBe("");
        const reloaded = JSON.parse(JSON.stringify(edited)) as CanvasNodeData;
        expect(buildNodeConfig(global, reloaded, "audio", { capability: "audio" }).audioMuseMusic).toBe("");
    });
});
