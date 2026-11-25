import type { Machine } from "../../services/operator.service";
import type { DeviceState } from "./types";
import { deviceState } from "./deviceStore";

export function localView(s: DeviceState) {
    const rows = new Map(s.snapshot.sessions.map((row) => [row.id, { ...row }]));
    for (const item of s.queue) {
        if (item.error) continue;
        const { event, machine } = item;
        if (event.action === "start" && !rows.has(event.sessionId)) {
            rows.set(event.sessionId, {
                id: event.sessionId,
                machineId: machine.id,
                machineName: machine.name,
                assetCode: machine.assetCode,
                startedAt: event.occurredAt,
                status: "queued",
                siteId: "",
                siteName: "",
                revision: 0,
                startReceived: "",
            });
        } else if (event.action === "stop") {
            const row = rows.get(event.sessionId);
            if (row) {
                row.stoppedAt = event.occurredAt;
                row.status = "queued";
            }
        }
    }
    return {
        rows: [...rows.values()],
        lastSync: s.snapshot.asOf,
        pending: s.queue.filter((i) => !i.error).length,
        errors: s.queue.filter((i) => i.error).map((i) => i.machine.assetCode + ": " + i.error),
    };
}
export async function cachedUsage(user: string) {
    return localView(await deviceState(user));
}
export async function enqueue(user: string, machine: Machine, stopId?: string) {
    const saved = await deviceState(user, (s) => {
        const active = localView(s).rows.filter((r) => !r.stoppedAt);
        if (stopId ? !active.some((r) => r.id === stopId) : active.length > 0) return;
        const bytes = crypto.getRandomValues(new Uint8Array(16));
        bytes[6] = (bytes[6] & 15) | 64;
        bytes[8] = (bytes[8] & 63) | 128;
        const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
        const id = [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join(
            "-"
        );
        s.queue.push({
            machine,
            event: {
                eventId: id,
                sessionId: stopId ?? id,
                machineId: machine.id,
                userId: user,
                occurredAt: new Date().toISOString(),
                action: stopId ? "stop" : "start",
                offline: !navigator.onLine,
            },
        });
    });
    return localView(saved);
}
