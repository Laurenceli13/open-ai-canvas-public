import assert from "node:assert/strict";
import { mock } from "bun:test";
import { Window } from "happy-dom";
import type { AiConfig } from "../../src/stores/use-config-store";

const dom = new Window({ url: "http://localhost/" });
for (const [key, value] of Object.entries({
    window: dom,
    document: dom.document,
    navigator: dom.navigator,
    HTMLElement: dom.HTMLElement,
    Element: dom.Element,
    Node: dom.Node,
    SVGElement: dom.SVGElement,
    ShadowRoot: dom.ShadowRoot,
    ResizeObserver: dom.ResizeObserver,
    getComputedStyle: dom.getComputedStyle.bind(dom),
    IS_REACT_ACT_ENVIRONMENT: true,
}))
    Object.defineProperty(globalThis, key, { configurable: true, writable: true, value });
Object.defineProperty(dom.window, "matchMedia", {
    configurable: true,
    value: () => ({ matches: false, media: "", onchange: null, addListener: () => undefined, removeListener: () => undefined, addEventListener: () => undefined, removeEventListener: () => undefined, dispatchEvent: () => false }),
});
const storage = { getItem: async () => null, setItem: async () => {}, removeItem: async () => {} };
mock.module("@/lib/localforage-storage", () => ({ localForageStorage: storage, localForageStorageForScope: () => storage }));

const { act } = await import("react");
const { createRoot } = await import("react-dom/client");
const { MemoryRouter } = await import("react-router");
const antd = await import("antd");
const notices: string[] = [];
const app = {
    message: {
        error: (value: string) => notices.push(`error:${value}`),
        warning: (value: string) => notices.push(`warning:${value}`),
        success: (value: string) => notices.push(`success:${value}`),
    },
    modal: { confirm: () => undefined },
};
mock.module("antd", () => ({ ...antd, App: { useApp: () => app } }));

const stores = await import("../../src/stores/use-config-store");
let config: AiConfig;
mock.module("@/stores/use-config-store", () => ({ ...stores, useEffectiveConfig: () => config }));

let tasks: any[] = [];
const deleteCalls: Array<{ kind: string; ids: string[]; assetAction: string }> = [];
const api = await import("../../src/services/api/workbench");
mock.module("@/services/api/workbench", () => ({
    ...api,
    listWorkbenchTools: async () => ({ tools: [] }),
    listWorkbenchTasks: async () => tasks,
    deleteWorkbenchTasks: async (kind: string, ids: string[], assetAction: string) => {
        deleteCalls.push({ kind, ids, assetAction });
        tasks = tasks.filter((task) => !ids.includes(task.id));
        return {
            deletedTaskIds: ids,
            deletedAssetIds: assetAction === "delete" ? ["generation_fixture"] : [],
            retainedAssetIds: assetAction === "keep" ? ["generation_fixture"] : [],
        };
    },
}));
const taskCenter = await import("../../src/services/api/task-center");
mock.module("@/services/api/task-center", () => ({ ...taskCenter, queryGenerationTask: async (id: string) => tasks.find((task) => task.id === id) }));
const quoteApi = await import("../../src/services/api/logical-models");
mock.module("@/services/api/logical-models", () => ({ ...quoteApi, quoteModel: async () => ({ quote: { amountMicrocredits: 0 } }) }));
mock.module("@/components/canvas/canvas-resource-mention-textarea", () => ({ CanvasResourceMentionTextarea: () => <textarea aria-label="画面描述，可输入 @ 引用素材" /> }));

const { useCreationPreferencesStore } = await import("../../src/stores/use-creation-preferences-store");
const { useUserStore } = await import("../../src/stores/use-user-store");
const { defaultModelCapabilityConfig } = await import("../../src/lib/model-capabilities");
const { WorkbenchPage } = await import("../../src/pages/workbench/image-workbench-page");

function fixtureTask(): any {
    const now = new Date().toISOString();
    return {
        id: "task-delete",
        userId: "user-1",
        type: "canvas_image",
        workbenchKind: "image",
        status: "succeeded",
        stage: "任务完成",
        progress: 100,
        prompt: "五月天海报作品",
        model: "test::model",
        createdAt: now,
        updatedAt: now,
        attempts: 1,
        previewUrl: "/api/resources/resource-delete/file",
        resultJson: JSON.stringify({ images: [{ resourceId: "resource-delete", storageKey: "resource:resource-delete", url: "/api/resources/resource-delete/file" }] }),
        clientContext: { batchId: "batch-delete", batchIndex: 0, batchCount: 1 },
    };
}

async function settle() {
    await act(async () => {
        await new Promise((resolve) => setTimeout(resolve, 0));
    });
    await act(async () => {
        await new Promise((resolve) => setTimeout(resolve, 0));
    });
}

async function renderAndDelete(assetAction: "keep" | "delete") {
    tasks = [fixtureTask()];
    const host = document.createElement("div");
    document.body.append(host);
    const root = createRoot(host);
    try {
        await act(async () =>
            root.render(
                <MemoryRouter>
                    <WorkbenchPage kind="image" />
                </MemoryRouter>,
            ),
        );
        await settle();
        const remove = host.querySelector<HTMLButtonElement>('button[aria-label="删除这组作品"]');
        assert.ok(remove, "delete action is missing");
        assert.equal(remove.disabled, false);
        await act(async () => remove.click());
        assert.ok(document.body.textContent?.includes("删除这组作品？"));
        assert.ok(document.body.textContent?.includes("仅删除任务，素材保留在资产库"));
        assert.ok(document.body.textContent?.includes("同时删除任务和生成素材"));
        const option = document.querySelector<HTMLInputElement>(`input[type="radio"][value="${assetAction}"]`);
        assert.ok(option);
        await act(async () => option.click());
        const confirm = Array.from(document.querySelectorAll<HTMLButtonElement>(".ant-modal button")).find((button) => button.textContent?.replace(/\s+/g, "") === "确认删除");
        assert.ok(confirm);
        await act(async () => confirm.click());
        await settle();
        assert.deepEqual(deleteCalls.at(-1), { kind: "image", ids: ["task-delete"], assetAction });
        assert.equal(host.querySelectorAll("article.wb-batch").length, 0);
        if (assetAction === "delete") assert.ok(notices.some((notice) => notice.startsWith("success:已删除 1 条任务记录和 1 个素材")));
        else assert.ok(notices.some((notice) => notice.startsWith("success:已删除 1 条任务记录，1 个素材已保留在资产库")));
    } finally {
        await act(async () => root.unmount());
        host.remove();
        document.body.innerHTML = "";
    }
}

const capability = defaultModelCapabilityConfig("newapi-channel-2");
capability.image!.maxOutputs = 4;
config = {
    ...stores.defaultConfig,
    model: "test::model",
    imageModel: "test::model",
    channels: [
        stores.createModelChannel({
            id: "test",
            scope: "system",
            baseUrl: "/api",
            apiKey: "fixture-only",
            models: ["model"],
            modelCosts: [{ model: "model", capability: "image", protocol: "newapi-channel-2", capabilityConfig: capability, billingMode: "fixed_request", unitPriceMicrocredits: 0 }],
        }),
    ],
};
useUserStore.setState({ features: { ...useUserStore.getState().features, creditsEnabled: false, imageWorkbenchEnabled: true, videoWorkbenchEnabled: true } });
useCreationPreferencesStore.setState({ hydrated: true });

try {
    await renderAndDelete("keep");
    await renderAndDelete("delete");
    console.log("workbench task delete: passed");
} finally {
    dom.happyDOM.abort();
}
