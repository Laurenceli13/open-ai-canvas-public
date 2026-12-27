import { beforeEach, expect, mock, test } from "bun:test";

const memory = new Map<string, string>();
const apiDeletes: Array<{ id: string; mutation: unknown }> = [];
const deletedCanvases: string[][] = [];
const deletedAssets: string[][] = [];
let apiDeleteError: Error | null = null;
let assets: Array<Record<string, any>> = [];
let remoteCanvasAssets: string[] = [];
let remoteTaskAssets: string[] = [];
let remoteUploadAssetIds: string[] = [];
let existingRemoteAssetIds: Set<string> | null = null;
const failCanvasDeleteIds = new Set<string>();

mock.module("@/lib/localforage-storage", () => ({
    localForageStorageForScope: () => ({
        getItem: async (key: string) => memory.get(key) ?? null,
        setItem: async (key: string, value: string) => {
            memory.set(key, value);
        },
        removeItem: async (key: string) => {
            memory.delete(key);
        },
    }),
}));
mock.module("@/services/creation-history-media", () => ({
    creationHistoryMedia: () => async () => ({}),
}));
mock.module("@/services/api/creation-history", () => ({
    creationHistoryAPI: () => ({
        sync: async (id: string, mutation: unknown) => {
            apiDeletes.push({ id, mutation });
            if (apiDeleteError) throw apiDeleteError;
            return { id, title: "", revision: 2, metadataRevision: 1, deleted: true, updatedAt: new Date().toISOString(), messages: [], conflicts: [] };
        },
        list: async () => ({ items: [], next: "" }),
        get: async (id: string) => ({ id, title: "", revision: 2, metadataRevision: 1, deleted: true, updatedAt: new Date().toISOString(), messages: [], conflicts: [] }),
    }),
}));
mock.module("@/services/user-data-sync", () => ({
    deleteCanvasProjectsWithRemoteSync: async (ids: string[]) => {
        deletedCanvases.push(ids);
        if (ids.some((id) => failCanvasDeleteIds.has(id))) throw new Error("canvas busy");
        for (const id of ids) {
            if (id === "canvas-full-user") assets.push({ id: "archived-by-canvas", metadata: { canvasId: id }, data: {} });
        }
    },
    deleteAssetsWithRemoteSync: async (ids: string[]) => {
        deletedAssets.push(ids);
    },
}));
mock.module("@/stores/use-asset-store", () => ({
    useAssetStore: {
        getState: () => ({ assets }),
    },
}));
mock.module("@/services/api/user-data", () => ({
    getRemoteCanvasProject: async (id: string) => ({
        project: { id, nodes: remoteCanvasAssets.map((assetId) => ({ metadata: { assetId } })) },
        notModified: false,
    }),
    listRemoteAssetsPage: async ({ page }: { page: number }) => ({
        assets: page === 1 ? remoteUploadAssetIds.map((id) => ({ id, data: { storageKey: "resource:upload-1" } })) : [],
        page,
        pageSize: 120,
        total: remoteUploadAssetIds.length,
        hasMore: false,
    }),
    getRemoteAssetsByIds: async (ids: string[]) => ({
        assets: ids.filter((id) => !existingRemoteAssetIds || existingRemoteAssetIds.has(id)).map((id) => ({ id })),
    }),
}));
mock.module("@/services/api/task-center", () => ({
    queryGenerationTask: async (id: string) => ({
        id,
        outputs: remoteTaskAssets.map((assetId, outputIndex) => ({ outputIndex, mediaType: "image", materializedAssetId: assetId })),
        resultJson: "",
    }),
}));

const { readCreationConversationSnapshot, writeCreationConversationSnapshot } = await import("@/services/creation-conversation-snapshot");
const { registerCreationHistorySession, CREATION_HISTORY_SYNC_KEY } = await import("@/services/creation-history-sync");
const { deleteCreationConversationSession, retryPendingCreationConversationPurges } = await import("@/services/creation-conversation-delete");

function conversation(scope: string) {
    return {
        id: `conversation-${scope}`,
        title: "待删除会话",
        canvasId: `canvas-${scope}`,
        updatedAt: "2026-12-28T00:00:00.000Z",
        messages: [
            {
                id: "m1",
                role: "assistant",
                content: "结果",
                createdAt: "2026-12-28T00:00:00.000Z",
                taskIds: ["task-1"],
                resultStorageKeys: ["resource:result-1"],
                attachments: [{ id: "upload:ref", storageKey: "resource:upload-1" }],
            },
        ],
    };
}

beforeEach(() => {
    memory.clear();
    apiDeletes.length = 0;
    deletedCanvases.length = 0;
    deletedAssets.length = 0;
    apiDeleteError = null;
    assets = [];
    remoteCanvasAssets = [];
    remoteTaskAssets = [];
    remoteUploadAssetIds = [];
    existingRemoteAssetIds = null;
    failCanvasDeleteIds.clear();
});

test("仅删除记录和任务会先确认云端删除，并保留画布与素材", async () => {
    const scope = "records-user";
    const target = conversation(scope);
    const fallback = { id: "fresh-conversation", title: "新创作", updatedAt: target.updatedAt, messages: [] };
    writeCreationConversationSnapshot(scope, [target]);
    const removed: Array<{ id: string; remaining: unknown[] }> = [];
    const session = {
        remove: async (id: string, remaining: any[]) => {
            removed.push({ id, remaining });
            writeCreationConversationSnapshot(scope, remaining.length ? remaining : [fallback]);
        },
        sync: async () => {},
    };
    registerCreationHistorySession(scope, session as any);

    const result = await deleteCreationConversationSession({ scope, conversationId: target.id, mode: "records", cloud: true });

    expect(apiDeletes).toEqual([{ id: target.id, mutation: { delete: true } }]);
    expect(removed[0].id).toBe(target.id);
    expect(removed[0].remaining).toEqual([]);
    expect(deletedCanvases).toEqual([]);
    expect(deletedAssets).toEqual([]);
    expect(result.nextId).toBe(fallback.id);
});

test("完全删除会清理会话、关联画布和会话专属素材，不删除无关素材", async () => {
    const scope = "full-user";
    const target = conversation(scope);
    writeCreationConversationSnapshot(scope, [target]);
    remoteCanvasAssets = ["remote-canvas-asset"];
    remoteTaskAssets = ["remote-task-asset"];
    remoteUploadAssetIds = ["remote-upload-asset"];
    existingRemoteAssetIds = new Set(["by-conversation", "by-canvas", "by-task", "by-upload", "remote-canvas-asset", "remote-upload-asset", "remote-task-asset", "archived-by-canvas"]);
    assets = [
        { id: "by-conversation", metadata: { conversationId: target.id }, data: {} },
        { id: "by-canvas", metadata: { canvasId: target.canvasId }, data: {} },
        { id: "by-task", metadata: { taskId: "task-1" }, data: {} },
        { id: "by-upload", metadata: { source: "create-upload" }, data: { storageKey: "resource:upload-1" } },
        { id: "stale-local", metadata: { conversationId: target.id }, data: {} },
        { id: "unrelated", metadata: { conversationId: "other" }, data: { storageKey: "resource:other" } },
    ];
    const session = {
        remove: async (_id: string, remaining: any[]) => writeCreationConversationSnapshot(scope, remaining),
        sync: async () => {},
    };
    registerCreationHistorySession(scope, session as any);

    await deleteCreationConversationSession({ scope, conversationId: target.id, mode: "full", cloud: true });

    expect(deletedCanvases).toEqual([[target.canvasId]]);
    expect(deletedAssets).toEqual([["by-conversation", "by-canvas", "by-task", "by-upload", "remote-canvas-asset", "remote-upload-asset", "remote-task-asset", "archived-by-canvas"]]);
    expect(memory.has("creation-conversation-purge-v1")).toBe(false);
});

test("完全删除清理失败时保留待清理上下文，后续重试会继续完成", async () => {
    const scope = "retry-user";
    const target = { ...conversation(scope), canvasId: "canvas-retry-user" };
    writeCreationConversationSnapshot(scope, [target]);
    failCanvasDeleteIds.add(target.canvasId);
    registerCreationHistorySession(scope, {
        remove: async (_id: string, remaining: any[]) => writeCreationConversationSnapshot(scope, remaining),
        sync: async () => {},
    } as any);

    const result = await deleteCreationConversationSession({ scope, conversationId: target.id, mode: "full", cloud: true });
    expect(result.warnings).toContain("canvas busy");
    const pending = JSON.parse(memory.get("creation-conversation-purge-v1") || "[]");
    expect(pending).toHaveLength(1);
    expect(pending[0]).toMatchObject({ conversationId: target.id, canvasId: target.canvasId, conversationDeleted: true });

    failCanvasDeleteIds.clear();
    await retryPendingCreationConversationPurges(scope);
    expect(deletedCanvases).toContainEqual([target.canvasId]);
    expect(memory.has("creation-conversation-purge-v1")).toBe(false);
});

test("云端拒绝删除时不会先移除本地会话", async () => {
    const scope = "reject-user";
    const target = conversation(scope);
    writeCreationConversationSnapshot(scope, [target]);
    apiDeleteError = new Error("对话包含仍在生成的任务，请等待任务完成后再删除");
    let removed = false;
    registerCreationHistorySession(scope, {
        remove: async () => {
            removed = true;
        },
        sync: async () => {},
    } as any);

    await expect(deleteCreationConversationSession({ scope, conversationId: target.id, mode: "records", cloud: true })).rejects.toThrow("仍在生成的任务");
    expect(removed).toBe(false);
    expect(readCreationConversationSnapshot(scope)?.map((item) => item.id)).toEqual([target.id]);
});

test("没有打开创作页时仍会通过持久缓存完成删除与云端同步", async () => {
    const scope = "background-user";
    const target = conversation(scope);
    memory.set(
        CREATION_HISTORY_SYNC_KEY,
        JSON.stringify({
            version: 1,
            conversations: [target],
            bases: {},
            deleted: [],
            removedMessages: {},
            conflicts: [],
        }),
    );

    await deleteCreationConversationSession({ scope, conversationId: target.id, mode: "records", cloud: true });

    expect(apiDeletes).toEqual([
        { id: target.id, mutation: { delete: true } },
        { id: target.id, mutation: { delete: true } },
    ]);
    const stored = JSON.parse(memory.get(CREATION_HISTORY_SYNC_KEY) || "{}");
    expect(stored.deleted).toEqual([]);
    expect(stored.conversations).toEqual([]);
});
