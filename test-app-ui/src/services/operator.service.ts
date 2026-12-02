import { request } from "../lib/http";
import type { OperatorRow, Snapshot } from "./session.types";

export type Machine = { id: string; name: string; assetCode: string; siteName?: string; clientName?: string };

export type UsageEvent = {
    eventId: string;
    sessionId: string;
    machineId: string;
    userId: string;
    occurredAt: string;
    action: "start" | "stop";
    offline: boolean;
};

export function fetchMachines(userId: string, signal: AbortSignal) {
    return request<Machine[]>("/api/operator/machines", {
        signal,
        headers: { "X-Operator-ID": userId },
    });
}

export function fetchMachineByCode(userId: string, code: string, signal?: AbortSignal) {
    const params = new URLSearchParams({ code });
    return request<Machine>(`/api/operator/machines/by-code?${params}`, {
        signal,
        headers: { "X-Operator-ID": userId },
    });
}

export function fetchOperatorSessions(userId: string, signal: AbortSignal) {
    return request<Snapshot<OperatorRow>>("/api/operator/sessions", {
        signal,
        headers: { "X-Operator-ID": userId },
    });
}

export function submitUsageEvent(userId: string, event: UsageEvent, signal: AbortSignal) {
    return request<OperatorRow>("/api/operator/events", {
        method: "POST",
        signal,
        headers: { "Content-Type": "application/json", "X-Operator-ID": userId },
        body: JSON.stringify(event),
    });
}
