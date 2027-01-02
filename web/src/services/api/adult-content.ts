import { http } from "@/services/api/request";

export type AdultContentStatus = {
    enabled: boolean;
    confirmedAt?: string | null;
    consentVersion: string;
};

export function getAdultContentStatus(signal?: AbortSignal) {
    return http.get<AdultContentStatus>("/adult-content", { signal });
}

export function confirmAdultContent() {
    return http.post<AdultContentStatus>("/adult-content/confirm", {});
}

export function disableAdultContent() {
    return http.delete<AdultContentStatus>("/adult-content");
}
