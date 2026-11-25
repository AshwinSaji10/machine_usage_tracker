import { post, request } from "../lib/http";
import type { SessionRow, Snapshot } from "./session.types";

type SessionReview = {
    action?: string | null;
    revision: number;
    reason: string | null;
    stoppedAt: string | null;
};

export function fetchSupervisorSessions(signal: AbortSignal) {
    return request<Snapshot>("/api/supervisor/sessions", { signal });
}

export function reviewSession(sessionId: string, review: SessionReview) {
    return post<SessionRow>(`/api/supervisor/sessions/${encodeURIComponent(sessionId)}/review`, review);
}
