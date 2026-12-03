import { useEffect, useState } from "react";
import { HttpError } from "../lib/http";

export function useLiveWorkspace<T>(
    fetchSnapshot: (signal: AbortSignal) => Promise<T>,
    refreshAuth: () => void,
    active = true,
    refreshMode: "poll" | "focus-and-reconnect" = "poll",
) {
    const [data, setData] = useState<T>();
    const [receivedAt, setReceivedAt] = useState("");
    const [error, setError] = useState("");
    const [loadError, setLoadError] = useState("");
    const [revision, setRevision] = useState(0);
    const [busy, setBusy] = useState(false);

    useEffect(() => {
        if (!active) return;
        const controller = new AbortController();
        let loading = false;
        async function load() {
            if (loading || controller.signal.aborted) return;
            loading = true;
            try {
                const result = await fetchSnapshot(controller.signal);
                if (controller.signal.aborted) return;
                setData(result);
                setReceivedAt(new Date().toISOString());
                setLoadError("");
            } catch (err) {
                if (controller.signal.aborted) return;
                setLoadError(err instanceof Error ? err.message : "Dashboard unavailable.");
                if (err instanceof HttpError && (err.status === 401 || err.status === 403)) refreshAuth();
            } finally {
                loading = false;
            }
        }
        void load();
        if (refreshMode === "focus-and-reconnect") {
            window.addEventListener("focus", load);
            window.addEventListener("online", load);
            return () => {
                controller.abort();
                window.removeEventListener("focus", load);
                window.removeEventListener("online", load);
            };
        }
        const timer = setInterval(load, 3000);
        return () => {
            controller.abort();
            clearInterval(timer);
        };
    }, [fetchSnapshot, revision, refreshAuth, active, refreshMode]);

    async function submit(action: () => Promise<unknown>) {
        if (busy) return;
        setBusy(true);
        setError("");
        try {
            await action();
            setRevision((n) => n + 1);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Request failed.");
        } finally {
            setBusy(false);
        }
    }

    return { data, receivedAt, busy, error: error || loadError, submit };
}

export type SubmitAction = (action: () => Promise<unknown>) => Promise<void>;
