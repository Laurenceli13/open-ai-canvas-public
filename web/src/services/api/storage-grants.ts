import { http } from "@/services/api/request";
import type { AccountFileStorageUsage } from "@/services/api/resources";

export type UserStorageGrant = {
    id: string;
    userId: string;
    source: "payment" | "admin" | string;
    paymentOrderId?: string;
    productId?: string;
    productName?: string;
    bytes: number;
    durationDays: number;
    startsAt: string;
    /** 为空表示永久有效。 */
    expiresAt?: string;
    revokedAt?: string;
    revokedBy?: string;
    revokeReason?: string;
    note?: string;
    createdBy?: string;
    createdAt: string;
};

export type UserStorageLimit = {
    bytes: number;
    note?: string;
    updatedBy?: string;
    updatedAt: string;
};

export type AdminUserStorage = {
    usage: AccountFileStorageUsage;
    grants: UserStorageGrant[];
    limit?: UserStorageLimit;
};

export function listMyStorageGrants() {
    return http.get<{ grants: UserStorageGrant[] }>("/resources/storage-grants");
}

export function getAdminUserStorage(userId: string) {
    return http.get<AdminUserStorage>(`/admin/users/${encodeURIComponent(userId)}/storage`);
}

export function grantAdminUserStorage(userId: string, input: { bytes: number; durationDays: number; note?: string }) {
    return http.post<{ grant: UserStorageGrant }>(`/admin/users/${encodeURIComponent(userId)}/storage-grants`, input);
}

export function revokeAdminStorageGrant(grantId: string, reason: string) {
    return http.post<{ grant: UserStorageGrant }>(`/admin/storage-grants/${encodeURIComponent(grantId)}/revoke`, { reason });
}

export function setAdminUserStorageLimit(userId: string, input: { bytes: number; note?: string }) {
    return http.put<{ limit: UserStorageLimit }>(`/admin/users/${encodeURIComponent(userId)}/storage-limit`, input);
}

export function clearAdminUserStorageLimit(userId: string) {
    return http.delete<{ cleared: boolean }>(`/admin/users/${encodeURIComponent(userId)}/storage-limit`);
}

export function storageGrantActive(grant: UserStorageGrant, now = Date.now()) {
    if (grant.revokedAt) return false;
    if (new Date(grant.startsAt).getTime() > now) return false;
    return !grant.expiresAt || new Date(grant.expiresAt).getTime() > now;
}
