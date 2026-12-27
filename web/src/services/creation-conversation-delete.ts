import { localForageStorageForScope } from "@/lib/localforage-storage";
import type { CreationConversation } from "@/pages/create/creation-types";
import { useAssetStore, type Asset } from "@/stores/use-asset-store";
import { creationHistoryAPI } from "./api/creation-history";
import { ApiError } from "./api/request";
import { creationHistoryMedia } from "./creation-history-media";
import { activeCreationHistorySession, CREATION_HISTORY_SYNC_KEY, CreationHistorySync } from "./creation-history-sync";
import { readCreationConversationSnapshot, writeCreationConversationSnapshot } from "./creation-conversation-snapshot";
import { loadCreationConversations, removeCreationConversationSnapshot } from "./creation-conversation-store";
import { deleteAssetsWithRemoteSync, deleteCanvasProjectsWithRemoteSync } from "./user-data-sync";

export type CreationConversationDeleteMode = "records" | "full";

export type DeleteCreationConversationResult = {
    nextId?: string;
    warnings: string[];
};

type PendingPurge = {
    conversationId: string;
    canvasId?: string;
    assetIds: string[];
    conversationDeleted: boolean;
    createdAt: string;
};

const PENDING_PURGE_KEY = "creation-conversation-purge-v1";
const purgeLocks = new Map<string, Promise<unknown>>();

function isNotFoundError(error: unknown) {
    return error instanceof ApiError && (error.status === 404 || error.code === 404);
}

function withPurgeLock<T>(scope: string, operation: () => Promise<T>): Promise<T> {
    const previous = purgeLocks.get(scope) || Promise.resolve();
    const next = previous.catch(() => {}).then(operation);
    purgeLocks.set(scope, next);
    return next.finally(() => {
        if (purgeLocks.get(scope) === next) purgeLocks.delete(scope);
    });
}

async function readPendingPurges(scope: string): Promise<PendingPurge[]> {
    try {
        const raw = await localForageStorageForScope(scope).getItem(PENDING_PURGE_KEY);
        if (!raw) return [];
        const parsed = JSON.parse(raw);
        if (!Array.isArray(parsed)) return [];
        return parsed.filter(
            (entry): entry is PendingPurge => Boolean(entry) && typeof entry.conversationId === "string" && Array.isArray(entry.assetIds) && entry.assetIds.every((id: unknown) => typeof id === "string") && typeof entry.conversationDeleted === "boolean",
        );
    } catch {
        return [];
    }
}

async function writePendingPurges(scope: string, entries: PendingPurge[]) {
    const storage = localForageStorageForScope(scope);
    if (!entries.length) {
        await storage.removeItem(PENDING_PURGE_KEY);
        return;
    }
    await storage.setItem(PENDING_PURGE_KEY, JSON.stringify(entries));
}

async function upsertPendingPurge(scope: string, entry: PendingPurge) {
    const entries = await readPendingPurges(scope);
    await writePendingPurges(scope, [...entries.filter((item) => item.conversationId !== entry.conversationId), entry]);
}

async function removePendingPurge(scope: string, conversationId: string) {
    const entries = await readPendingPurges(scope);
    const remaining = entries.filter((item) => item.conversationId !== conversationId);
    if (remaining.length !== entries.length) await writePendingPurges(scope, remaining);
}

function conversationUploadStorageKeys(conversation: CreationConversation) {
    const uploadStorageKeys = new Set<string>();
    for (const message of conversation.messages) {
        for (const attachment of message.attachments || []) {
            if (attachment.id.startsWith("upload:") && attachment.storageKey) uploadStorageKeys.add(attachment.storageKey);
        }
    }
    return uploadStorageKeys;
}

function conversationAssetIds(conversation: CreationConversation | undefined, assets: Asset[]) {
    const ids = new Set<string>();
    if (!conversation) return ids;
    const taskIds = new Set<string>();
    const messageIds = new Set<string>();
    const uploadStorageKeys = conversationUploadStorageKeys(conversation);
    for (const message of conversation.messages) {
        messageIds.add(message.id);
        for (const taskId of message.taskIds || []) taskIds.add(taskId);
    }
    for (const asset of assets) {
        const metadata = asset.metadata || {};
        const storageKey = "storageKey" in asset.data ? asset.data.storageKey : "";
        const ownedByConversation =
            metadata.conversationId === conversation.id ||
            Boolean(conversation.canvasId && metadata.canvasId === conversation.canvasId) ||
            (typeof metadata.taskId === "string" && taskIds.has(metadata.taskId)) ||
            (typeof metadata.messageId === "string" && messageIds.has(metadata.messageId)) ||
            (metadata.source === "create-upload" && typeof storageKey === "string" && uploadStorageKeys.has(storageKey));
        if (ownedByConversation) ids.add(asset.id);
    }
    return ids;
}

function collectAssetIds(value: unknown, ids = new Set<string>()) {
    if (!value || typeof value !== "object") return ids;
    for (const [key, child] of Object.entries(value)) {
        if ((key === "assetId" || key === "materializedAssetId") && typeof child === "string" && child) ids.add(child);
        else if (child && typeof child === "object") collectAssetIds(child, ids);
    }
    return ids;
}

async function remoteConversationAssetIds(conversation: CreationConversation) {
    const ids = new Set<string>();
    const warnings: string[] = [];
    if (conversation.canvasId) {
        try {
            const { getRemoteCanvasProject } = await import("@/services/api/user-data");
            const { project } = await getRemoteCanvasProject(conversation.canvasId);
            collectAssetIds(project, ids);
        } catch (error) {
            if (!isNotFoundError(error)) warnings.push(error instanceof Error ? error.message : "关联画布素材读取失败");
        }
    }
    const uploadStorageKeys = conversationUploadStorageKeys(conversation);
    if (uploadStorageKeys.size) {
        try {
            const { listRemoteAssetsPage } = await import("@/services/api/user-data");
            for (let page = 1; page <= 100; page++) {
                const result = await listRemoteAssetsPage({ page, pageSize: 120 });
                for (const asset of result.assets) {
                    const storageKey = "storageKey" in asset.data ? asset.data.storageKey : "";
                    if (typeof storageKey === "string" && uploadStorageKeys.has(storageKey)) ids.add(asset.id);
                }
                if (!result.hasMore) break;
            }
        } catch (error) {
            warnings.push(error instanceof Error ? error.message : "会话上传素材读取失败");
        }
    }
    const taskIds = Array.from(new Set(conversation.messages.flatMap((message) => message.taskIds || [])));
    if (taskIds.length) {
        try {
            const { queryGenerationTask } = await import("@/services/api/task-center");
            const settled = await Promise.allSettled(taskIds.map((taskId) => queryGenerationTask(taskId)));
            for (const entry of settled) {
                if (entry.status !== "fulfilled") continue;
                for (const output of entry.value.outputs || []) {
                    if (output.materializedAssetId) ids.add(output.materializedAssetId);
                }
                if (entry.value.resultJson) {
                    try {
                        collectAssetIds(JSON.parse(entry.value.resultJson), ids);
                    } catch {
                        // 结果正文不是 JSON 时跳过，任务输出字段仍可用于回收素材。
                    }
                }
            }
        } catch (error) {
            warnings.push(error instanceof Error ? error.message : "生成任务素材读取失败");
        }
    }
    return { ids, warnings };
}

async function deleteCollectedAssets(cloud: boolean, ids: string[], warnings: string[]) {
    const unique = [...new Set(ids.map((id) => id.trim()).filter(Boolean))];
    if (!unique.length) return [];
    let candidates = unique;
    if (cloud) {
        const existing = new Set<string>();
        for (let index = 0; index < unique.length; index += 100) {
            const chunk = unique.slice(index, index + 100);
            try {
                const { getRemoteAssetsByIds } = await import("@/services/api/user-data");
                const result = await getRemoteAssetsByIds(chunk);
                for (const asset of result.assets) existing.add(asset.id);
            } catch (error) {
                warnings.push(error instanceof Error ? error.message : "关联素材读取失败");
                for (const id of chunk) existing.add(id);
            }
        }
        candidates = [...existing];
    }
    const remaining: string[] = [];
    for (let index = 0; index < candidates.length; index += 100) {
        const chunk = candidates.slice(index, index + 100);
        try {
            await deleteAssetsWithRemoteSync(chunk);
        } catch {
            for (const id of chunk) {
                try {
                    await deleteAssetsWithRemoteSync([id]);
                } catch (error) {
                    if (isNotFoundError(error)) continue;
                    remaining.push(id);
                    warnings.push(error instanceof Error ? error.message : "关联素材删除失败");
                }
            }
        }
    }
    return remaining;
}

async function runPendingPurge(scope: string, entry: PendingPurge, cloud = scope !== "guest") {
    const warnings: string[] = [];
    let canvasDeleted = !entry.canvasId;
    if (entry.canvasId) {
        try {
            await deleteCanvasProjectsWithRemoteSync([entry.canvasId]);
            canvasDeleted = true;
        } catch (error) {
            if (isNotFoundError(error)) canvasDeleted = true;
            else warnings.push(error instanceof Error ? error.message : "关联画布删除失败");
        }
    }
    const ids = new Set(entry.assetIds);
    if (canvasDeleted && entry.canvasId) {
        for (const asset of useAssetStore.getState().assets) {
            if (asset.metadata?.canvasId === entry.canvasId) ids.add(asset.id);
        }
    }
    const remainingAssets = canvasDeleted ? await deleteCollectedAssets(cloud, [...ids], warnings) : [...ids];
    return {
        complete: canvasDeleted && remainingAssets.length === 0,
        remainingAssets,
        warnings: [...new Set(warnings)],
    };
}

export function retryPendingCreationConversationPurges(scope: string) {
    return withPurgeLock(scope, async () => {
        const entries = await readPendingPurges(scope);
        if (!entries.length) return;
        const next: PendingPurge[] = [];
        for (const entry of entries) {
            let conversationDeleted = entry.conversationDeleted;
            if (!conversationDeleted) {
                try {
                    const controller = new AbortController();
                    const detail = await creationHistoryAPI(scope, controller.signal).get(entry.conversationId);
                    conversationDeleted = Boolean(detail.deleted);
                } catch {
                    next.push(entry);
                    continue;
                }
            }
            if (!conversationDeleted) continue;
            const cleanup = await runPendingPurge(scope, { ...entry, conversationDeleted: true });
            if (!cleanup.complete) next.push({ ...entry, conversationDeleted: true, assetIds: cleanup.remainingAssets });
        }
        await writePendingPurges(scope, next);
    });
}

function temporarySession(scope: string) {
    const controller = new AbortController();
    const active = () => !controller.signal.aborted;
    const storage = localForageStorageForScope(scope);
    const session = new CreationHistorySync({
        read: async () => await storage.getItem(CREATION_HISTORY_SYNC_KEY),
        readLegacy: () => loadCreationConversations<CreationConversation>(scope),
        write: async (value) => {
            await storage.setItem(CREATION_HISTORY_SYNC_KEY, value);
        },
        api: creationHistoryAPI(scope, controller.signal),
        prepare: creationHistoryMedia(scope, controller.signal, active),
        cloud: scope !== "guest",
        active,
        onChange: (items) => {
            if (active()) writeCreationConversationSnapshot(scope, items);
        },
        onStatus: () => {},
    });
    return { session, controller };
}

export async function deleteCreationConversationSession(input: { scope: string; conversationId: string; mode: CreationConversationDeleteMode; cloud?: boolean }): Promise<DeleteCreationConversationResult> {
    const { scope, conversationId, mode } = input;
    return withPurgeLock(scope, async () => {
        const cloud = input.cloud ?? scope !== "guest";
        const active = activeCreationHistorySession(scope);
        let temporary: ReturnType<typeof temporarySession> | null = null;
        let temporaryLoaded = false;
        let snapshot = readCreationConversationSnapshot<CreationConversation>(scope);
        let pendingPurge: PendingPurge | null = null;
        try {
            if (!active && (!snapshot || !snapshot.some((item) => item.id === conversationId))) {
                temporary = temporarySession(scope);
                snapshot = (await temporary.session.load()) || [];
                temporaryLoaded = true;
            }
            const conversation = snapshot?.find((item) => item.id === conversationId);
            if (!conversation) throw new Error("要删除的对话不存在或已删除");

            const remoteAssets = mode === "full" && cloud ? await remoteConversationAssetIds(conversation) : { ids: new Set<string>(), warnings: [] };
            const assetIds = mode === "full" ? conversationAssetIds(conversation, useAssetStore.getState().assets) : new Set<string>();
            for (const id of remoteAssets.ids) assetIds.add(id);
            if (mode === "full" && cloud && (conversation.canvasId || assetIds.size)) {
                pendingPurge = {
                    conversationId,
                    canvasId: conversation.canvasId,
                    assetIds: [...assetIds],
                    conversationDeleted: false,
                    createdAt: new Date().toISOString(),
                };
                await upsertPendingPurge(scope, pendingPurge);
            }

            // 先由服务端校验并落删除墓碑，避免任务仍在运行时只删掉本地记录。
            if (cloud) {
                try {
                    const controller = new AbortController();
                    const result = await creationHistoryAPI(scope, controller.signal).sync(conversationId, { delete: true });
                    if (!result.deleted) throw new Error("云端未确认删除当前对话");
                } catch (error) {
                    if (pendingPurge) await removePendingPurge(scope, conversationId).catch(() => {});
                    throw error;
                }
            }
            if (pendingPurge) {
                pendingPurge = { ...pendingPurge, conversationDeleted: true };
                await upsertPendingPurge(scope, pendingPurge);
            }

            let remaining: CreationConversation[];
            if (active) {
                remaining = removeCreationConversationSnapshot(snapshot || [], conversationId);
                await active.remove(conversationId, remaining);
                await active.sync();
            } else {
                if (!temporary) temporary = temporarySession(scope);
                if (!temporaryLoaded) {
                    snapshot = (await temporary.session.load()) || [];
                    temporaryLoaded = true;
                }
                remaining = removeCreationConversationSnapshot(snapshot || [], conversationId);
                await temporary.session.remove(conversationId, remaining);
                await temporary.session.sync();
            }

            const warnings = [...remoteAssets.warnings];
            if (mode === "full") {
                const cleanup = await runPendingPurge(
                    scope,
                    pendingPurge || {
                        conversationId,
                        canvasId: conversation.canvasId,
                        assetIds: [...assetIds],
                        conversationDeleted: true,
                        createdAt: new Date().toISOString(),
                    },
                    cloud,
                );
                warnings.push(...cleanup.warnings);
                if (pendingPurge) {
                    if (cleanup.complete) await removePendingPurge(scope, conversationId);
                    else await upsertPendingPurge(scope, { ...pendingPurge, assetIds: cleanup.remainingAssets });
                }
            }

            const after = readCreationConversationSnapshot<CreationConversation>(scope);
            return {
                nextId: after?.find((item) => item.messages.length > 0)?.id || after?.[0]?.id || remaining.find((item) => item.messages.length > 0)?.id,
                warnings: [...new Set(warnings)],
            };
        } finally {
            if (temporary) {
                temporary.controller.abort();
                temporary.session.dispose();
            }
        }
    });
}
