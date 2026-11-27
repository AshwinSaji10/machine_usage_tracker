import { useEffect, useState } from "react";
import { HttpError } from "../../lib/http";
import { machineCatalog } from "./sync";
import type { Machine } from "../../services/operator.service";

export function useMachineCatalog(userId: string, attempt: number, refreshAuth: () => void, active = true) {
    const [catalog, setCatalog] = useState<Machine[]>([]);
    const [catalogState, setCatalogState] = useState<"loading" | "ready" | "error">("loading");
    useEffect(() => {
        if (!active) return;
        const controller = new AbortController();
        const reload = () =>
            machineCatalog(userId, controller.signal)
                .then((items) => {
                    if (controller.signal.aborted) return;
                    setCatalog(items);
                    setCatalogState("ready");
                })
                .catch((err) => {
                    if (controller.signal.aborted) return;
                    setCatalogState("error");
                    if (err instanceof HttpError && [401, 403].includes(err.status)) refreshAuth();
                });
        void reload();
        window.addEventListener("online", reload);
        window.addEventListener("focus", reload);
        return () => {
            controller.abort();
            window.removeEventListener("online", reload);
            window.removeEventListener("focus", reload);
        };
    }, [attempt, refreshAuth, userId, active]);
    return { catalog, catalogState };
}
