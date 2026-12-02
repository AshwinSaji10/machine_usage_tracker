import { post, request } from "../lib/http";
import type { SessionRow, Snapshot } from "./session.types";

export type BillingClient = { id: string; name: string };
export type BillingCatalog = {
    clients: BillingClient[];
    machines: {
        id: string;
        assetCode: string;
        name: string;
        clientName: string;
        siteName: string;
        warehouseName?: string;
    }[];
};

export type Statement = {
    id: string;
    issuedAt: string;
    total: string;
    currency: string;
    lines: SessionRow[];
    amendments: {
        issuedAt: string;
        revisedTotal: string;
        lines: { run: SessionRow; delta: string; seconds: number }[];
    }[];
};

type StatementRequest = { clientId: string; from: Date; to: Date };

type SessionResolve = {
    action?: string | null;
    revision: number;
    reason: string | null;
    stoppedAt: string | null;
};

export function fetchBillingSessions(signal: AbortSignal) {
    return request<Snapshot>("/api/billing/sessions", { signal });
}

export function fetchBillingCatalog(signal: AbortSignal) {
    return request<BillingCatalog>("/api/billing/catalog", { signal });
}

export function fetchBillingEscalations(signal: AbortSignal) {
    return request<SessionRow[]>("/api/billing/escalations", { signal });
}

export function fetchBillingSession(id: string, signal: AbortSignal) {
    return request<SessionRow>(`/api/billing/sessions/${encodeURIComponent(id)}`, { signal });
}

export function resolveEscalation(sessionId: string, review: SessionResolve) {
    return post<SessionRow>(`/api/billing/sessions/${encodeURIComponent(sessionId)}/resolve`, review);
}

export function issueStatement(period: StatementRequest) {
    return post<Statement>("/api/billing/statements", period);
}
