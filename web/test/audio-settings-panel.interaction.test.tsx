import { afterAll, afterEach, describe, expect, test } from "bun:test";
import { Window } from "happy-dom";

const dom = new Window({ url: "https://canvas.example.com/canvas/audio" });
const globals = new Map<string, PropertyDescriptor | undefined>();
for (const [key, value] of Object.entries({
    window: dom,
    document: dom.document,
    navigator: dom.navigator,
    location: dom.location,
    HTMLElement: dom.HTMLElement,
    HTMLInputElement: dom.HTMLInputElement,
    Element: dom.Element,
    Node: dom.Node,
    SVGElement: dom.SVGElement,
    Event: dom.Event,
    MouseEvent: dom.MouseEvent,
    KeyboardEvent: dom.KeyboardEvent,
    ResizeObserver: dom.ResizeObserver,
    getComputedStyle: dom.getComputedStyle.bind(dom),
    matchMedia: () => ({ matches: false, media: "", onchange: null, addListener: () => undefined, removeListener: () => undefined, addEventListener: () => undefined, removeEventListener: () => undefined, dispatchEvent: () => false }),
    IS_REACT_ACT_ENVIRONMENT: true,
})) {
    globals.set(key, Object.getOwnPropertyDescriptor(globalThis, key));
    Object.defineProperty(globalThis, key, { configurable: true, writable: true, value });
}

const { act, useState } = await import("react");
const { createRoot } = await import("react-dom/client");
const { AudioSettingsPanel } = await import("../src/components/audio-settings-panel");
const { AudioVoiceCloneModal } = await import("../src/components/audio-voice-clone-modal");
const { canvasThemes } = await import("../src/lib/canvas-theme");
const { createModelChannel, defaultConfig } = await import("../src/stores/use-config-store");
const { useUserStore } = await import("../src/stores/use-user-store");

const theme = Object.values(canvasThemes)[0];
let root: ReturnType<typeof createRoot> | undefined;
let host: HTMLDivElement;

afterEach(async () => {
    await act(async () => root?.unmount());
    root = undefined;
    host?.remove();
});

afterAll(() => {
    dom.happyDOM.abort();
    for (const [key, descriptor] of globals) {
        if (descriptor) Object.defineProperty(globalThis, key, descriptor);
        else Reflect.deleteProperty(globalThis, key);
    }
});

async function render(protocol: string, model: string, changes: Array<[string, string]>, onOpenMuseVoicePicker?: () => void) {
    const initial = {
        ...defaultConfig,
        model,
        audioModel: model,
        channels: [createModelChannel({ id: `${protocol}-system`, models: [model], interfaceType: protocol, scope: "system" })],
        audioVoice: "",
        audioSpeed: "",
    };
    function Harness() {
        const [config, setConfig] = useState(initial);
        return (
            <AudioSettingsPanel
                config={config}
                theme={theme}
                onConfigChange={(key, value) => {
                    changes.push([key, value]);
                    setConfig((current) => ({ ...current, [key]: value }));
                }}
                onOpenMuseVoicePicker={onOpenMuseVoicePicker}
            />
        );
    }
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
    await act(async () => root!.render(<Harness />));
}

async function renderClone(provider: "doubao" | "aliyun" | "tencent") {
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
    await act(async () => root!.render(<AudioVoiceCloneModal open provider={provider} config={defaultConfig} onClose={() => undefined} onCreated={() => undefined} />));
    return document.body.textContent || "";
}

async function resetClone() {
    await act(async () => root?.unmount());
    root = undefined;
    host?.remove();
}

describe("official audio voice input", () => {
    test("opens the Muse voice pack from the compact audio settings button", async () => {
        let opened = 0;
        await render("muse2api-audio", "muse-audio", [], () => {
            opened += 1;
        });
        const button = Array.from(host.querySelectorAll<HTMLButtonElement>("button")).find((item) => item.textContent?.includes("Muse 音色挑选"));
        expect(button).toBeDefined();
        await act(async () => button!.click());
        expect(opened).toBe(1);
    });

    test("shows voice cloning only for administrators", async () => {
        const previousUser = useUserStore.getState().user;
        await act(async () => useUserStore.setState({ user: { id: "admin", username: "admin", displayName: "管理员", role: "admin", status: "active" } }));
        try {
            await render("tencent-tts", "tencent-tts", []);
            expect(host.textContent).toContain("声音克隆");
        } finally {
            await act(async () => useUserStore.setState({ user: previousUser }));
        }
    });

    test("shows demo fields only for providers that return demo audio", async () => {
        const doubao = await renderClone("doubao");
        expect(doubao).toContain("试听文本（可选，可能产生上游合成费用）");
        expect(doubao).toContain("样本对应文本（可选）");

        await resetClone();
        const aliyun = await renderClone("aliyun");
        expect(aliyun).not.toContain("试听文本（可选");
        expect(aliyun).not.toContain("样本对应文本（可选）");
        expect(aliyun).toContain("阿里声音复刻只创建音色，不会生成试听音频");

        await resetClone();
        const tencent = await renderClone("tencent");
        expect(tencent).not.toContain("试听文本（可选");
        expect(tencent).not.toContain("样本对应文本（可选）");
        expect(tencent).toContain("腾讯一句话复刻只训练音色，不会生成试听音频");
    });
});
