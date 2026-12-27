import { afterAll, expect, test } from "bun:test";
import { Window } from "happy-dom";

const dom = new Window({ url: "http://localhost/" });
const originals = new Map<string, PropertyDescriptor | undefined>();
for (const [key, value] of Object.entries({
    window: dom,
    document: dom.document,
    navigator: dom.navigator,
    HTMLElement: dom.HTMLElement,
    SVGElement: dom.SVGElement,
    Element: dom.Element,
    Node: dom.Node,
    Event: dom.Event,
    CustomEvent: dom.CustomEvent,
    ShadowRoot: dom.ShadowRoot,
    MutationObserver: dom.MutationObserver,
    ResizeObserver: dom.ResizeObserver,
    getComputedStyle: dom.getComputedStyle.bind(dom),
    requestAnimationFrame: dom.requestAnimationFrame.bind(dom),
    cancelAnimationFrame: dom.cancelAnimationFrame.bind(dom),
    IS_REACT_ACT_ENVIRONMENT: true,
})) {
    originals.set(key, Object.getOwnPropertyDescriptor(globalThis, key));
    Object.defineProperty(globalThis, key, { configurable: true, writable: true, value });
}
Object.defineProperty(dom.window, "matchMedia", {
    configurable: true,
    value: () => ({
        matches: false,
        media: "",
        onchange: null,
        addListener: () => {},
        removeListener: () => {},
        addEventListener: () => {},
        removeEventListener: () => {},
        dispatchEvent: () => false,
    }),
});

const { act } = await import("react");
const { createRoot } = await import("react-dom/client");
const { App } = await import("antd");
const { CanvasConfigComposer } = await import("../src/components/canvas/canvas-config-composer");
const { readFileSync } = await import("node:fs");

afterAll(() => {
    dom.happyDOM.abort();
    for (const [key, value] of originals) value ? Object.defineProperty(globalThis, key, value) : Reflect.deleteProperty(globalThis, key);
});

test("selecting a Muse Audio preset fills the prompt and applies executable audio settings", async () => {
    const host = document.createElement("div");
    document.body.append(host);
    const root = createRoot(host);
    let prompt = "";
    let patch: Record<string, unknown> | undefined;
    const button = (text: string) => Array.from(document.querySelectorAll("button")).find((node) => node.textContent?.includes(text));
    try {
        await act(async () =>
            root.render(
                <App>
                    <CanvasConfigComposer
                        nodeId="node-audio"
                        canvasId="canvas-audio"
                        value=""
                        inputs={[]}
                        generationMode="audio"
                        onChange={(value) => {
                            prompt = value;
                            return true;
                        }}
                        onMetadataChange={(value) => {
                            patch = value;
                        }}
                        onClose={() => undefined}
                    />
                </App>,
            ),
        );
        await act(async () => button("预设")!.click());
        expect(document.body.textContent).toContain("温暖治愈旁白");
        await act(async () => button("温暖治愈旁白")!.click());
        expect(prompt).toContain("【Muse Audio 参数建议】");
        expect(patch).toMatchObject({
            audioFormat: "mp3",
            audioVoice: "zh-snug-balcony",
            audioLanguage: "zh-CN",
            audioSpeed: "1.0",
            audioInstructions: "温暖自然、近距离、句间保留呼吸",
            audioMuseMode: "voice",
            audioMuseDuration: "30",
            audioMuseTone: "Warm",
            audioMuseBackground: "无音乐",
            audioMuseTimeout: "300",
        });
    } finally {
        await act(async () => root.unmount());
        host.remove();
    }
});

test("audio-node prompt panel forwards preset parameters to node configuration", () => {
    const source = readFileSync(new URL("../src/components/canvas/canvas-node-prompt-panel.tsx", import.meta.url), "utf8");
    expect(source).toContain("if (preset.audioConfig) onConfigChange(node.id, preset.audioConfig)");
    expect(source).toContain('const showPromptTemplates = !simpleMode && mode !== "image"');
});
