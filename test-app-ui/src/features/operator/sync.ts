import { HttpError } from "../../lib/http";
import { fetchMachines, fetchOperatorSessions, submitUsageEvent } from "../../services/operator.service";
import type { Machine } from "../../services/operator.service";
import { deviceState } from "./deviceStore";
import { localView } from "./deviceUsage";

export async function machineCatalog(user: string, signal: AbortSignal) {
    let machines: Machine[];
    try {
        machines = await fetchMachines(user, signal);
    } catch (err) {
        if (signal.aborted || err instanceof HttpError) throw err;
        const cached = (await deviceState(user)).catalog;
        if (!cached) throw err;
        return cached;
    }
    await deviceState(user, (s) => {
        s.catalog = machines;
    });
    return machines;
}
export async function synchronize(user: string, signal: AbortSignal) {
    const flush = async () => {
        const local = await deviceState(user);
        for (const item of local.queue.filter((i) => !i.error)) {
            try {
                const row = await submitUsageEvent(user, item.event, signal);
                await deviceState(user, (s) => {
                    s.queue = s.queue.filter((i) => i.event.eventId !== item.event.eventId);
                    s.snapshot.sessions = [...s.snapshot.sessions.filter((r) => r.id !== row.id), row];
                });
            } catch (e) {
                if (signal.aborted || (e instanceof HttpError && e.status === 401)) throw e;
                if (!(e instanceof HttpError) || e.status >= 500) {
                    await deviceState(user, (s) => {
                        const pending = s.queue.find((i) => i.event.eventId === item.event.eventId);
                        if (pending) pending.event.offline = true;
                    });
                    throw e;
                }
                await deviceState(user, (s) => {
                    const pending = s.queue.find((i) => i.event.eventId === item.event.eventId);
                    if (pending) pending.error = e.message;
                });
            }
        }
        const snapshot = await fetchOperatorSessions(user, signal);
        return localView(
            await deviceState(user, (s) => {
                if (!s.snapshot.asOf || Date.parse(snapshot.asOf) >= Date.parse(s.snapshot.asOf))
                    s.snapshot = snapshot;
            })
        );
    };
    return navigator.locks ? navigator.locks.request("sync-machine-usage-" + user, { signal }, flush) : flush();
}
