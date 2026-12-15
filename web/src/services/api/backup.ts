import { http } from "./request";

export type BackupScope = {
    data: boolean;
    imageMedia: boolean;
    videoMedia: boolean;
    audioMedia: boolean;
};

export type BackupDestination = {
    enabled: boolean;
    provider: "s3" | "volcengine" | string;
    region: string;
    endpoint: string;
    bucket: string;
    accessKeyId: string;
    accessKeySecret?: string;
    hasAccessKeySecret: boolean;
    sessionToken?: string;
    hasSessionToken: boolean;
    pathPrefix: string;
    pathStyle: boolean;
};

export type BackupSettings = {
    enabled: boolean;
    cron: string;
    retentionDays: number;
    prefix: string;
    scope: BackupScope;
    destination: BackupDestination;
    updatedAt?: string;
};

export type BackupRun = {
    id: string;
    trigger: string;
    status: "running" | "success" | "partial" | "failed" | string;
    startedAt: string;
    finishedAt?: string;
    dataBytes: number;
    mediaBytes: number;
    totalBytes: number;
    imageCount: number;
    videoCount: number;
    audioCount: number;
    objectKey?: string;
    error?: string;
    message?: string;
};

export type BackupStatus = {
    running: boolean;
    latest?: BackupRun;
};

export function getAdminBackupSettings() {
    return http.get<{ setting: BackupSettings }>("/admin/backup/settings");
}

export function updateAdminBackupSettings(input: Omit<BackupSettings, "updatedAt" | "destination"> & { destination: BackupDestination & { accessKeySecret?: string; sessionToken?: string } }) {
    return http.patch<{ setting: BackupSettings }>("/admin/backup/settings", input);
}

export function testAdminBackupDestination() {
    return http.post<{ message: string }>("/admin/backup/test");
}

export function runAdminBackup() {
    return http.post<{ run: BackupRun }>("/admin/backup/run");
}

export function listAdminBackupRuns() {
    return http.get<{ runs: BackupRun[] }>("/admin/backup/runs");
}

export function getAdminBackupStatus() {
    return http.get<BackupStatus>("/admin/backup/status");
}

export async function downloadAdminBackup(runId: string) {
    const response = await fetch(`/api/admin/backup/runs/${encodeURIComponent(runId)}/download`, { credentials: "include" });
    if (!response.ok) throw new Error(`下载备份失败（${response.status}）`);
    return response.blob();
}
