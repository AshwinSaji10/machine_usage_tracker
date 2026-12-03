import { post, request } from "../lib/http";
import type { SessionRow, Snapshot } from "./session.types";

export const queueLabels = {
    running: "Running",
    ready: "Ready to approve",
    reviewed: "Reviewed",
    exceptions: "Exceptions",
} as const;
export type QueueGroup = keyof typeof queueLabels;
export type QueueQuery = { group: QueueGroup; page: number; client: string; site: string; from?: string; to?: string };
export type QueueRow = Pick<SessionRow, "id" | "machineName" | "assetCode" | "clientName" | "siteName" |
    "startedAt" | "stoppedAt" | "status" | "priced" | "currency" | "flags" | "revision"> & {
    amount?: string;
    lastAction?: string;
    reviewedAt?: string;
};
type FilterOption = { id: string; name: string };
export type SupervisorScope = { clients: FilterOption[]; sites: (FilterOption & { clientId: string })[] };
type QueuePage = {
    asOf: string;
    page: number;
    pageSize: number;
    counts: Record<QueueGroup, number>;
    filteredCount: number;
    rows: QueueRow[];
};
export type ApprovalItem = Pick<QueueRow, "id" | "revision">;
export type ApprovalResult = { id: string; approved: boolean; reason?: string };

export function fetchQueue(query: QueueQuery, signal: AbortSignal) {
    const { from, to, ...filters } = query;
    const params = new URLSearchParams({ ...filters, page: String(query.page) });
    if (from && to) {
        params.set("from", from);
        params.set("to", to);
    }
    return request<QueuePage>(`/api/supervisor/queue?${params}`, { signal });
}
export function fetchSupervisorScope(signal: AbortSignal) {
    return request<SupervisorScope>("/api/supervisor/scope", { signal });
}
export function fetchSession(id: string, signal: AbortSignal) {
    return request<SessionRow>(`/api/supervisor/sessions/${encodeURIComponent(id)}`, { signal });
}
export function fetchTotals(client: string, site: string, signal: AbortSignal) {
    const params = new URLSearchParams({ client, site });
    return request<{ status: string; currency: string; amount: string }[]>(`/api/supervisor/totals?${params}`, { signal });
}
export function approveSelected(items: ApprovalItem[]) {
    return post<ApprovalResult[]>("/api/supervisor/approvals", { items });
}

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
