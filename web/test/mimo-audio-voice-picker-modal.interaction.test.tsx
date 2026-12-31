import { afterAll, afterEach, describe, expect, test } from "bun:test";
import { Window } from "happy-dom";

const dom = new Window({ url: "https://canvas.example.com/canvas/audio" });
const originals = new Map<string, PropertyDescriptor | undefined>();
for (const [key, value] of Object.entries({
    window: dom,
    document: dom.document,
    navigator: dom.navigator,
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
        addListener: () => undefined,
        removeListener: () => undefined,
        addEventListener: () => undefined,
        removeEventListener: () => undefined,
        dispatchEvent: () => false,
    }),
});

const { act } = await import("react");
const { createRoot } = await import("react-dom/client");
const { App } = await import("antd");
const { MiMoAudioVoicePickerModal } = await import("../src/components/canvas/mimo-audio-voice-picker-modal");
const { canvasThemes } = await import("../src/lib/canvas-theme");

const theme = canvasThemes.dark;
let root: ReturnType<typeof createRoot> | undefined;
let host: HTMLDivElement | undefined;

afterEach(async () => {
    await act(async () => root?.unmount());
    root = undefined;
    host?.remove();
    host = undefined;
    document.body.innerHTML = "";
});

afterAll(() => {
    dom.happyDOM.abort();
    for (const [key, descriptor] of originals) {
        if (descriptor) Object.defineProperty(globalThis, key, descriptor);
        else Reflect.deleteProperty(globalThis, key);
    }
});

describe("MiMo audio voice picker modal", () => {
    test("shows the voice picker and writes the selected official voice id", async () => {
        let selected = "";
        host = document.createElement("div");
        document.body.append(host);
        root = createRoot(host);
        await act(async () =>
            root!.render(
                <App>
                    <MiMoAudioVoicePickerModal open value="" theme={theme} onClose={() => undefined} onSelect={(voiceId) => (selected = voiceId)} />
                </App>,
            ),
        );

        expect(document.body.textContent).toContain("MiMo 音色挑选");
        expect(document.body.textContent).not.toContain("限时免费");
        expect(document.querySelectorAll("article")).toHaveLength(9);
        expect(document.body.textContent).toContain("冰糖");
        expect(document.body.textContent).toContain("mimo_default");

        const card = Array.from(document.querySelectorAll("article")).find((item) => item.textContent?.includes("Chloe"));
        expect(card).toBeDefined();
        const useButton = Array.from(card!.querySelectorAll("button")).find((button) => button.textContent?.includes("使用此音色"));
        await act(async () => useButton!.click());
        expect(selected).toBe("Chloe");
    });
});
