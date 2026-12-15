import { http } from "./request";

export type CanvasAgentToken = {
    token: string;
    tokenId: string;
    createdAt: string;
};

export type CanvasAgentTokenSummary = Omit<CanvasAgentToken, "token">;

export function listCanvasAgentTokens() {
    return http.get<{ tokens: CanvasAgentTokenSummary[]; limit: number }>("/agent/canvas/tokens", { timeout: 15_000 });
}

export function issueCanvasAgentToken() {
    return http.post<CanvasAgentToken>("/agent/canvas/token", {}, { timeout: 15_000 });
}

export function revokeCanvasAgentToken(tokenId: string) {
    return http.delete<{ deleted: true }>(`/agent/canvas/token/${encodeURIComponent(tokenId)}`, { timeout: 15_000 });
}
