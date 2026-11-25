import { useCallback, useEffect, useRef, useState } from "react";
import { operatePermission } from "../auth/session";
import type { User } from "../auth/session";
import { HttpError, request } from "../lib/http";
import { availableWorkspaces } from "./workspaces";
import type { WorkspaceId } from "./workspaces";

export function useAppSession() {
    const [user, setUser] = useState<User | null | undefined>(undefined);
    const [view, setView] = useState<WorkspaceId>("operate");
    const [error, setError] = useState("");
    const revision = useRef(0);
    const accept = useCallback((identity: User | null) => {
        try {
            if (identity?.permissions.includes(operatePermission))
                sessionStorage.setItem("operator-offline", JSON.stringify(identity));
            else sessionStorage.removeItem("operator-offline");
        } catch {
            /* Online login also works with browser storage disabled. */
        }
        revision.current++;
        setError("");
        setUser(identity);
        const allowed = availableWorkspaces(identity);
        const route = allowed.find(({ id }) => location.pathname === "/" + id) ?? allowed[0];
        if (route) setView(route.id);
        const path = !identity ? "/login" : route ? "/" + route.id : "/workspace";
        if (location.pathname !== path) history.replaceState(null, "", path);
    }, []);
    const refresh = useCallback(async () => {
        const version = ++revision.current;
        try {
            const identity = await request<User>("/api/auth/me");
            if (version === revision.current) accept(identity);
        } catch (e) {
            if (version !== revision.current) return;
            if (e instanceof HttpError && e.status === 401) accept(null);
            else {
                // An offline tab may capture its own queued events until its original login expires.
                let cached: User | null = null;
                try {
                    cached = JSON.parse(sessionStorage.getItem("operator-offline") ?? "null");
                } catch {
                    /* No cached identity. */
                }
                if (!(e instanceof HttpError) && cached && Date.parse(cached.expiresAt) > Date.now()) {
                    accept({ ...cached, permissions: [operatePermission] });
                } else {
                    accept(null);
                    setError("Could not reach the server.");
                }
            }
        }
    }, [accept]);
    useEffect(() => {
        const initial = window.setTimeout(refresh, 0);
        window.addEventListener("focus", refresh);
        window.addEventListener("online", refresh);
        window.addEventListener("popstate", refresh);
        return () => {
            window.clearTimeout(initial);
            window.removeEventListener("focus", refresh);
            window.removeEventListener("online", refresh);
            window.removeEventListener("popstate", refresh);
        };
    }, [refresh]);
    useEffect(() => {
        if (!user) return;
        const timer = window.setTimeout(refresh, Math.max(0, Date.parse(user.expiresAt) - Date.now()));
        return () => clearTimeout(timer);
    }, [user, refresh]);
    async function logout() {
        try {
            await request("/api/auth/logout", { method: "POST" });
            accept(null);
        } catch {
            setError("Could not sign out. Try again.");
        }
    }

    function selectWorkspace(id: WorkspaceId) {
        setView(id);
        history.pushState(null, "", "/" + id);
    }

    return { user, view, error, accept, refresh, logout, selectWorkspace };
}
