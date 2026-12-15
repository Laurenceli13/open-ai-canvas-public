import type { CanvasDisplayConnection } from "@/types/canvas";

export const CANVAS_HIDE_NODE_CONNECTIONS_STORAGE_KEY = "canvas-hide-node-connections";

export function readCanvasHideNodeConnections() {
    if (typeof window === "undefined") return false;
    try {
        return window.localStorage.getItem(CANVAS_HIDE_NODE_CONNECTIONS_STORAGE_KEY) === "true";
    } catch {
        return false;
    }
}

export function persistCanvasHideNodeConnections(value: boolean) {
    try {
        window.localStorage.setItem(CANVAS_HIDE_NODE_CONNECTIONS_STORAGE_KEY, String(value));
    } catch {
        // 浏览器禁用本地存储时保留当前会话内的选择。
    }
}

export type CanvasFocusedGraph = {
    nodeIds: Set<string>;
    connectionIds: Set<string>;
};

export function collectCanvasFocusedGraph(connections: CanvasDisplayConnection[], focusedNodeIds: Iterable<string>, selectedConnectionId?: string | null): CanvasFocusedGraph {
    const nodeIds = new Set<string>();
    const connectionIds = new Set<string>();

    if (selectedConnectionId) {
        const selected = connections.find(({ connection }) => connection.id === selectedConnectionId);
        if (selected) {
            connectionIds.add(selected.connection.id);
            nodeIds.add(selected.connection.fromNodeId);
            nodeIds.add(selected.connection.toNodeId);
        }
    }

    const roots = [...focusedNodeIds].filter(Boolean);
    if (!roots.length) return { nodeIds, connectionIds };

    const upstream = new Map<string, CanvasDisplayConnection[]>();
    const downstream = new Map<string, CanvasDisplayConnection[]>();
    for (const entry of connections) {
        const { fromNodeId, toNodeId } = entry.connection;
        const incoming = upstream.get(toNodeId);
        if (incoming) incoming.push(entry);
        else upstream.set(toNodeId, [entry]);
        const outgoing = downstream.get(fromNodeId);
        if (outgoing) outgoing.push(entry);
        else downstream.set(fromNodeId, [entry]);
    }

    const visit = (rootNodeId: string, adjacency: Map<string, CanvasDisplayConnection[]>, nextNodeId: (entry: CanvasDisplayConnection) => string) => {
        const queue = [rootNodeId];
        const visitedNodes = new Set(queue);
        let cursor = 0;
        while (cursor < queue.length) {
            const nodeId = queue[cursor++];
            nodeIds.add(nodeId);
            for (const entry of adjacency.get(nodeId) || []) {
                connectionIds.add(entry.connection.id);
                const next = nextNodeId(entry);
                nodeIds.add(next);
                if (!visitedNodes.has(next)) {
                    visitedNodes.add(next);
                    queue.push(next);
                }
            }
        }
    };

    for (const root of roots) {
        visit(root, upstream, ({ connection }) => connection.fromNodeId);
        visit(root, downstream, ({ connection }) => connection.toNodeId);
    }

    return { nodeIds, connectionIds };
}

/**
 * 隐藏模式只保留当前交互焦点的完整上下游链路。选择 C 时，A -> C -> D
 * 会保留，但兄弟分支 A -> B 不会进入结果。
 * 该函数返回同一份结果给 Leafer 视觉层和 SVG 命中层，避免“看不见但仍能点到”的幽灵连线。
 */
export function filterCanvasDisplayConnections(
    connections: CanvasDisplayConnection[],
    options: {
        enabled: boolean;
        hoveredNodeId?: string | null;
        selectedNodeIds?: ReadonlySet<string>;
        activeNodeId?: string | null;
        selectedConnectionId?: string | null;
    },
) {
    if (!options.enabled) return connections;

    const focusedNodeIds = new Set<string>();
    const selectedNodeIds = options.selectedNodeIds || new Set<string>();
    const hasExplicitFocus = Boolean(options.selectedConnectionId || options.activeNodeId || selectedNodeIds.size);
    if (options.activeNodeId) focusedNodeIds.add(options.activeNodeId);
    selectedNodeIds.forEach((nodeId) => focusedNodeIds.add(nodeId));
    // 点击或框选后以显式选择为准，鼠标划过其他节点不能把无关链路重新带出来。
    if (!hasExplicitFocus && options.hoveredNodeId) focusedNodeIds.add(options.hoveredNodeId);

    const { connectionIds } = collectCanvasFocusedGraph(connections, focusedNodeIds, options.selectedConnectionId);
    return connections.filter(({ connection }) => connectionIds.has(connection.id));
}
