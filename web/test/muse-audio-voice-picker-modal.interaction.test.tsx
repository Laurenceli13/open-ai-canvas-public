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
const { MuseAudioVoicePickerModal } = await import("../src/components/canvas/muse-audio-voice-picker-modal");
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

describe("Muse audio voice picker modal", () => {
    test("searches the lazy voice pack and writes the selected official voice id", async () => {
        let selected = "";
        host = document.createElement("div");
        document.body.append(host);
        root = createRoot(host);
        await act(async () =>
            root!.render(
                <App>
                    <MuseAudioVoicePickerModal open value="" theme={theme} onClose={() => undefined} onSelect={(voiceId) => (selected = voiceId)} />
                </App>,
            ),
        );

        expect(document.body.textContent).toContain("Muse 音色挑选");
        expect(document.body.textContent).toContain("源包 486 条，合并 27 个重复 ID");
        expect(document.body.textContent).toContain("首选 37 个，画布精选 31 个均保留独立试听");

        const starter = Array.from(document.querySelectorAll<HTMLInputElement>('input[type="radio"]')).find((item) => item.closest("label")?.textContent?.includes("首选 37"));
        expect(starter).toBeDefined();
        await act(async () => starter!.click());
        expect(document.body.textContent).toContain("筛选到 37 个");
        expect(document.querySelectorAll("article")).toHaveLength(36);
        expect(document.body.textContent).toContain("Deliberate Pillar");
        expect(document.body.textContent).toContain("第 1 / 2 页");

        expect(document.body.textContent).toContain("画布精选 31");

        const canvasPicks = Array.from(document.querySelectorAll<HTMLInputElement>('input[type="radio"]')).find((item) => item.closest("label")?.textContent?.includes("画布精选 31"));
        expect(canvasPicks).toBeDefined();
        await act(async () => canvasPicks!.click());
        expect(document.querySelectorAll("article")).toHaveLength(31);
        expect(document.body.textContent).toContain("暖阳阳台");

        const input = document.querySelector<HTMLInputElement>('[aria-label="搜索 Muse 音色"]');
        expect(input).not.toBeNull();
        const setValue = Object.getOwnPropertyDescriptor(dom.HTMLInputElement.prototype, "value")?.set;
        await act(async () => {
            setValue?.call(input, "mellow saxophone");
            input!.dispatchEvent(new dom.Event("input", { bubbles: true }));
        });
        await act(async () => new Promise((resolve) => setTimeout(resolve, 0)));

        const card = Array.from(document.querySelectorAll("article")).find((item) => item.textContent?.includes("Mellow Saxophone"));
        expect(card).toBeDefined();
        expect(card?.textContent).toContain("avocado_v2:Lily");
        const useButton = Array.from(card!.querySelectorAll("button")).find((button) => button.textContent?.includes("使用此音色"));
        await act(async () => useButton!.click());
        expect(selected).toBe("avocado_v2:Lily");
    });
});
