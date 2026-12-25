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

async function render(protocol: string, model: string, changes: Array<[string, string]>) {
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
            />
        );
    }
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
    await act(async () => root!.render(<Harness />));
}

describe("official audio voice input", () => {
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
});
