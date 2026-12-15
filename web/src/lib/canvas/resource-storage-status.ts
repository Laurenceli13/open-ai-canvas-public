export type ResourceStorageLocation = "oss" | "remote" | "local" | "none";

export function resourceStorageLocation(storageKey?: string, content?: string): ResourceStorageLocation {
    if (storageKey) return storageKey.startsWith("resource:") ? "oss" : "local";
    if (/^https?:\/\//i.test(content || "")) return "remote";
    return "none";
}

export function resourceStorageLabel(storageKey?: string, content?: string) {
    const location = resourceStorageLocation(storageKey, content);
    if (location === "oss") return "已上传";
    if (location === "remote") return "远程引用";
    if (location === "local") return "本地";
    return "未同步";
}

export function resourceStorageTitle(storageKey?: string, content?: string) {
    const location = resourceStorageLocation(storageKey, content);
    if (location === "oss") return "已上传到对象存储，并以账号资源同步";
    if (location === "remote") return "直接引用公开的官方或外部图片地址，不复制进对象存储";
    if (location === "local") return "保存在当前浏览器本地，通常是对象存储未启用或上传失败后的降级";
    return "还没有可同步的资源标识";
}
