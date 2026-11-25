import { post, request } from "../lib/http";
import type { SessionRow, Snapshot } from "./session.types";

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

export function fetchBillingSessions(signal: AbortSignal) {
    return request<Snapshot>("/api/billing/sessions", { signal });
}

export function issueStatement(period: StatementRequest) {
    return post<Statement>("/api/billing/statements", period);
}
