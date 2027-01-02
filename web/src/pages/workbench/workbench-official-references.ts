import type { OfficialAssetRemoteReferencePolicy } from "@/services/api/official-assets";

/** 与后端 providerPrefersMediaURLs 的图片协议保持一致。 */
const REMOTE_REFERENCE_URL_PROTOCOLS = new Set(["chat-completion", "openai-response", "claude-api", "grok-image", "volcengine-ark-image", "volcengine-ark-agent-plan-image"]);

export type WorkbenchReferenceSource = { resourceId: string; officialAssetId?: never } | { officialAssetId: string; resourceId?: never };

export type WorkbenchReferenceSnapshot = WorkbenchReferenceSource & {
    kind: "image" | "video" | "audio";
    role?: "reference" | "first_frame" | "last_frame";
    slotKey?: string;
};

export type WorkbenchOfficialReference = {
    officialAssetId?: string;
    name?: string;
    officialRemote?: boolean;
    remoteReferencePolicy?: OfficialAssetRemoteReferencePolicy;
    resourceId?: string;
};

export function modelProtocolAcceptsRemoteReferenceURL(interfaceType?: string) {
    return REMOTE_REFERENCE_URL_PROTOCOLS.has(
        String(interfaceType || "")
            .trim()
            .toLowerCase(),
    );
}

export function officialReferenceCompatibilityError(references: ReadonlyArray<WorkbenchOfficialReference>, interfaceType?: string) {
    const restricted = references.filter((reference) => reference.officialAssetId && reference.officialRemote && (reference.remoteReferencePolicy || "url_only") === "url_only");
    if (!restricted.length || modelProtocolAcceptsRemoteReferenceURL(interfaceType)) return undefined;
    const names = restricted.map((reference) => reference.name?.trim()).filter((name): name is string => Boolean(name));
    const subject = names.length
        ? `${names
              .slice(0, 3)
              .map((name) => `“${name}”`)
              .join("")}${names.length > 3 ? `等 ${names.length} 个素材` : ""}`
        : "所选官方素材";
    return `${subject}仅支持远程 URL，当前模型需要读取图片文件。请移除不兼容素材或更换支持图片 URL 的模型`;
}

export function officialAssetRemoteReferenceDisabledReason(asset: { remote: boolean; remoteReferencePolicy?: OfficialAssetRemoteReferencePolicy }, supportsRemoteURL: boolean) {
    if (!asset.remote || (asset.remoteReferencePolicy || "url_only") !== "url_only" || supportsRemoteURL) return undefined;
    return "当前模型需要读取图片文件，请先选择支持图片 URL 的模型";
}

export function workbenchReferenceHasSource(reference: { resourceId?: string; officialAssetId?: string }) {
    return Boolean(reference.resourceId || reference.officialAssetId);
}

export function workbenchReferenceSnapshot(reference: WorkbenchReferenceSnapshot): WorkbenchReferenceSnapshot {
    return {
        ...(reference.resourceId ? { resourceId: reference.resourceId } : { officialAssetId: reference.officialAssetId }),
        kind: reference.kind,
        ...(reference.role ? { role: reference.role } : {}),
        ...(reference.slotKey ? { slotKey: reference.slotKey } : {}),
    } as WorkbenchReferenceSnapshot;
}
