import { http } from "@/services/api/request";

export type AudioVoiceChange = {
    id: string;
    model?: string;
    name: string;
    oldName?: string;
};

export type AudioVoiceChangeSet = {
    added: AudioVoiceChange[];
    removed: AudioVoiceChange[];
    renamed: AudioVoiceChange[];
    updated?: AudioVoiceChange[];
};

export type AudioVoiceCatalogSummary = {
    provider: "doubao" | "aliyun" | "tencent";
    version: number;
    sourceVersion: string;
    syncedAt: string;
    checksum: string;
    voiceCount: number;
    hasUpdate: boolean;
    pendingChanges: AudioVoiceChangeSet;
};

export type AudioVoiceCloneProviderPolicy = {
    enabled: boolean;
    maxVoicesPerUser: number;
};

export type AudioVoiceClonePolicy = {
    providers: Record<"doubao" | "aliyun" | "tencent", AudioVoiceCloneProviderPolicy>;
    updatedAt?: string;
};

export function listAdminAudioVoiceCatalogs() {
    return http.get<{ providers: AudioVoiceCatalogSummary[] }>("/admin/audio-voice-catalogs");
}

export function syncAdminAudioVoiceCatalog(provider: AudioVoiceCatalogSummary["provider"]) {
    return http.post<AudioVoiceCatalogSummary>(`/admin/audio-voice-catalogs/${provider}/sync`, {});
}

export function getAdminAudioVoiceClonePolicy() {
    return http.get<AudioVoiceClonePolicy>("/admin/audio-voice-clone-settings");
}

export function updateAdminAudioVoiceClonePolicy(policy: AudioVoiceClonePolicy) {
    return http.put<AudioVoiceClonePolicy>("/admin/audio-voice-clone-settings", policy);
}
