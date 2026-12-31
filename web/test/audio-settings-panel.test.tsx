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

const systemConfig = (protocol: string, model: string) => ({
    ...defaultConfig,
    model,
    audioModel: model,
    channels: [createModelChannel({ id: `${protocol}-system`, models: [model], interfaceType: protocol, scope: "system" })],
    audioVoice: "",
    audioSpeed: "",
});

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
    test("renders Doubao official voices as a compact autocomplete without unsupported controls", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={config} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain('aria-label="渠道音色 ID"');
        expect(html).toContain("301 个官方音色");
        expect(html).not.toContain('aria-label="常用音色"');
        expect(html).not.toContain("<datalist");
        expect(html).not.toContain("声音克隆");
        expect(html).toContain("豆包提示词写法");
        expect(html).toContain("@Audio1");
        expect(html).toContain("1x 为正常语速");
        expect(html).not.toContain('aria-label="声音指令"');
    });

    test("offers official voices for configured system channels", () => {
        for (const [protocol, model, count] of [
            ["doubao-streaming-tts", "seed-audio-1.0", 301],
            ["tencent-tts", "tencent-tts", 61],
            ["aliyun-cosyvoice", "cosyvoice-v3-flash", 85],
        ] as const) {
            const html = renderToStaticMarkup(<AudioSettingsPanel config={systemConfig(protocol, model)} theme={theme} onConfigChange={() => {}} />);
            expect(html).toContain('aria-label="渠道音色 ID"');
            expect(html).toContain(`${count} 个官方音色`);
            expect(html).not.toContain('aria-label="常用音色"');
            expect(html).not.toContain("<datalist");
        }
    });

    test("shows the official sample player for a selected Aliyun voice", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={{ ...systemConfig("aliyun-cosyvoice", "cosyvoice-v3-flash"), audioVoice: "aliyun:longanyang" }} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain("试听");
        expect(html).toContain("龙安洋");
    });

    test("hides unsupported dubbing mode and exposes the voice library for official TTS", () => {
        for (const [protocol, model] of [
            ["aliyun-cosyvoice", "cosyvoice-v3-flash"],
            ["tencent-tts", "tencent-tts"],
        ] as const) {
            const html = renderToStaticMarkup(<AudioSettingsPanel config={systemConfig(protocol, model)} theme={theme} onConfigChange={() => {}} />);
            expect(html).toContain("文本朗读");
            expect(html).not.toContain(">配音<");
            expect(html).toContain("音色库");
        }
    });

    test("shows prompt character count, Tencent split count and estimated credits", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={systemConfig("tencent-tts", "tencent-tts")} prompt={"中".repeat(151)} estimatedCredits={9.375} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain("正文 151 字");
        expect(html).toContain("自动分成 2 段合成并合并");
        expect(html).toContain("预计 9.375 积分");
    });

    test("keeps character billing details scoped to the three official audio providers", () => {
        const museChannel = createModelChannel({ id: "muse-audio", models: ["muse-audio"], interfaceType: "muse2api-audio", baseUrl: "https://muse.aisubroyal.ccwu.cc" });
        const muse = {
            ...defaultConfig,
            model: "muse-audio",
            audioModel: "muse-audio",
            channels: [museChannel],
        };
        const html = renderToStaticMarkup(<AudioSettingsPanel config={muse} prompt={"中".repeat(151)} estimatedCredits={12.5} theme={theme} onConfigChange={() => {}} />);
        expect(html).not.toContain('aria-label="音频计费信息"');
        expect(html).not.toContain("正文 151 字");
        expect(html).not.toContain("预计 12.5 积分");
    });

    test("keeps voice cloning hidden for non-admin accounts", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={systemConfig("tencent-tts", "tencent-tts")} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain("61 个官方音色");
        expect(html).not.toContain("声音克隆");
    });

    test("renders Muse voices as a compact autocomplete inside the original audio settings structure", () => {
        const channel = createModelChannel({ id: "muse-audio", models: ["muse-audio"], interfaceType: "muse2api-audio", baseUrl: "https://muse.aisubroyal.ccwu.cc" });
        const muse = {
            ...defaultConfig,
            model: "muse-audio",
            audioModel: "muse-audio",
            channels: [channel],
            audioVoice: "ko-wry-tugboat",
        };
        const html = renderToStaticMarkup(<AudioSettingsPanel config={muse} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain("w-[var(--panel-width-compact)] space-y-4");
        expect(html).toContain("<fieldset");
        expect(html).toContain("<legend");
        expect(html).toContain("font-size:var(--fs-caption)");
        expect(html).toContain('aria-label="音频生成模式"');
        expect(html).toContain('aria-label="渠道音色 ID"');
        expect(html).not.toContain('aria-label="常用音色"');
        expect(html).not.toContain("<datalist");
        expect(html).toContain('aria-label="音频格式"');
        expect(html).toContain('aria-label="常用语速"');
        expect(html).toContain('aria-label="自定义语速"');
        expect(html).toContain('aria-label="声音指令"');
        expect(html).toContain("自由生成");
        expect(html).toContain("正在加载官方音色");
        expect(html).toContain("留空为自由生成");
        expect(html).toContain("试听");
        expect(html).not.toContain("MUSE2API 音频模式");
        expect(html).not.toContain("MUSE2API 语言");
        expect(html).not.toContain("MUSE2API 背景音乐");
        expect(canvasAudioSource(muse, []).label).toBe("音色：ko-wry-tugboat");
        const freeHtml = renderToStaticMarkup(<AudioSettingsPanel config={{ ...muse, audioVoice: "" }} theme={theme} onConfigChange={() => {}} />);
        expect(freeHtml).toContain("自由生成");
        expect(freeHtml).toContain("搜索官方音色，或输入自定义描述");
        expect(freeHtml).not.toContain('value="alloy"');
    });

    test("plays the v4 curated sample for selected Muse menu ids and official voice ids", () => {
        const channel = createModelChannel({ id: "muse-audio", models: ["muse-audio"], interfaceType: "muse2api-audio", baseUrl: "https://muse.aisubroyal.ccwu.cc" });
        const muse = {
            ...defaultConfig,
            model: "muse-audio",
            audioModel: "muse-audio",
            channels: [channel],
        };
        const menuHtml = renderToStaticMarkup(<AudioSettingsPanel config={{ ...muse, audioVoice: "en-mellow-saxophone" }} theme={theme} onConfigChange={() => {}} />);
        const officialHtml = renderToStaticMarkup(<AudioSettingsPanel config={{ ...muse, audioVoice: "avocado_v2:Lily" }} theme={theme} onConfigChange={() => {}} />);
        const extendedHtml = renderToStaticMarkup(<AudioSettingsPanel config={{ ...muse, audioVoice: "avocado_v2:MAI_01" }} theme={theme} onConfigChange={() => {}} />);

        expect(menuHtml).toContain("试听");
        expect(officialHtml).toContain("试听");
        expect(extendedHtml).not.toContain('aria-label="试听');
    });

    test("adds one Muse voice pack entry without changing other audio providers", () => {
        const channel = createModelChannel({ id: "muse-audio", models: ["muse-audio"], interfaceType: "muse2api-audio", baseUrl: "https://muse.aisubroyal.ccwu.cc" });
        const muse = {
            ...defaultConfig,
            model: "muse-audio",
            audioModel: "muse-audio",
            channels: [channel],
        };
        const museHtml = renderToStaticMarkup(<AudioSettingsPanel config={muse} theme={theme} onConfigChange={() => {}} onOpenMuseVoicePicker={() => {}} />);
        expect(museHtml).toContain("Muse 音色挑选");
        expect(museHtml).toContain("留空为自由生成");
        const doubaoHtml = renderToStaticMarkup(<AudioSettingsPanel config={config} theme={theme} onConfigChange={() => {}} onOpenMuseVoicePicker={() => {}} />);
        expect(doubaoHtml).not.toContain("Muse 音色挑选");
    });

    test("keeps the upstream voice controls for non-Muse audio providers", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={{ ...defaultConfig, audioMode: "tts", audioVoice: "alloy" }} theme={theme} onConfigChange={() => {}} />);
        expect(html).toContain('aria-label="渠道音色 ID"');
        expect(html).toContain('aria-label="常用音色"');
        expect(html).toContain("<datalist");
        expect(html).toContain("Alloy");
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

    test("renders MiMo preset voices, WAV output and limited-time-free status without numeric speed controls", () => {
        const html = renderToStaticMarkup(<AudioSettingsPanel config={systemConfig("mimo-audio", "mimo-v2.5-tts")} prompt="(温柔)[轻笑]你好，欢迎来到影策。" theme={theme} onConfigChange={() => {}} onOpenMiMoVoicePicker={() => {}} />);
        expect(html).toContain('aria-label="MiMo 预置音色"');
        expect(html).toContain("9 个官方预置音色");
        expect(html).toContain("限时免费");
        expect(html).toContain("MiMo 音色挑选");
        expect(html).toContain("试听");
        expect(html).toContain('aria-label="音频格式"');
        expect(html).toContain("WAV");
        expect(html).not.toContain("MP3");
        expect(html).not.toContain('aria-label="常用语速"');
        expect(html).not.toContain('aria-label="自定义语速"');
        expect(html).toContain('aria-label="MiMo 风格指令"');
        expect(html).toContain("MiMo 风格与标签写法");
        expect(html).toContain("正文 18 字");
    });

    test("shows MiMo voice design requirements and voice clone reference audio guidance", () => {
        const designHtml = renderToStaticMarkup(<AudioSettingsPanel config={systemConfig("mimo-audio", "mimo-v2.5-tts-voicedesign")} theme={theme} onConfigChange={() => {}} />);
        expect(designHtml).toContain("音色设计描述（必填）");
        expect(designHtml).toContain('aria-label="MiMo 音色设计描述"');
        expect(designHtml).toContain("请填写音色设计描述后再生成");
        expect(designHtml).not.toContain("MiMo 音色挑选");

        const cloneHtml = renderToStaticMarkup(<AudioSettingsPanel config={systemConfig("mimo-audio", "mimo-v2.5-tts-voiceclone")} referenceAudioLabels={["参考.mp3"]} theme={theme} onConfigChange={() => {}} />);
        expect(cloneHtml).toContain("将使用参考音频：参考.mp3");
        expect(cloneHtml).toContain("Data URI");
        expect(cloneHtml).not.toContain('aria-label="MiMo 预置音色"');
        expect(cloneHtml).not.toContain("MiMo 音色挑选");
    });
});
