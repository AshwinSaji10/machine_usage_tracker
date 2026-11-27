import { useEffect, useRef, useState } from "react";
import { HttpError } from "../../lib/http";
import type { Machine } from "../../services/operator.service";
import { cachedUsage, enqueue } from "./deviceUsage";
import { synchronize } from "./sync";

export function useOperatorUsage(userId: string, attempt: number, refreshAuth: () => void, enabled = true) {
    const [device, setDevice] = useState<Awaited<ReturnType<typeof cachedUsage>> | null>(null);
    const [connected, setConnected] = useState(false);
    const [storageError, setStorageError] = useState(false);
    const [busy, setBusy] = useState(false);
    const [now, setNow] = useState(Date.now);
    const flush = useRef<() => void>(() => {});
    const active = device?.rows.find((run) => !run.stoppedAt);
    useEffect(() => {
        if (!enabled) return;
        const controller = new AbortController();
        let syncing = false;
        const sync = async () => {
            if (syncing || controller.signal.aborted) return;
            syncing = true;
            try {
                const result = await synchronize(userId, controller.signal);
                if (!controller.signal.aborted) {
                    setDevice(result);
                    setConnected(true);
                    setStorageError(false);
                }
            } catch (err) {
                if (!controller.signal.aborted) {
                    setConnected(false);
                    if (err instanceof HttpError && [401, 403].includes(err.status)) refreshAuth();
                }
            } finally {
                syncing = false;
            }
        };
        flush.current = sync;
        cachedUsage(userId)
            .then((local) => {
                if (!controller.signal.aborted) {
                    setDevice(local);
                    void sync();
                }
            })
            .catch(() => {
                if (!controller.signal.aborted) setStorageError(true);
            });
        const interval = window.setInterval(sync, 3000);
        window.addEventListener("online", sync);
        return () => {
            controller.abort();
            clearInterval(interval);
            window.removeEventListener("online", sync);
        };
    }, [userId, attempt, refreshAuth, enabled]);
    useEffect(() => {
        if (!enabled) return;
        const tick = window.setInterval(() => setNow(Date.now()), active ? 1000 : 60000);
        return () => window.clearInterval(tick);
    }, [active, enabled]);
    async function changeRun(machine?: Machine) {
        if (busy || (!active && !machine)) return;
        setBusy(true);
        try {
            const selectedMachine = active
                ? {
                      id: active.machineId,
                      name: active.machineName,
                      assetCode: active.assetCode,
                  }
                : machine!;
            setDevice(await enqueue(userId, selectedMachine, active?.id));
            setStorageError(false);
            flush.current();
        } catch {
            setStorageError(true);
        } finally {
            setBusy(false);
        }
    }
    return { active, busy, connected, device, now, storageError, changeRun };
}

export type OperatorUsage = ReturnType<typeof useOperatorUsage>;
