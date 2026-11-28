import { useEffect, useState } from "react";
import { WorkspaceContent } from "./app/WorkspaceContent";
import { WorkspaceNav } from "./app/WorkspaceNav";
import { availableWorkspaces } from "./app/workspaces";
import { useAppSession } from "./app/useAppSession";
import LoginScreen from "./auth/LoginScreen";
import type { Language } from "./auth/session";
import { AppHeader } from "./components/AppHeader";

export default function App() {
    const [lang, setLang] = useState<Language>("en");
    const { user, view, error, accept, refresh, logout, selectWorkspace } = useAppSession();
    const ml = lang === "ml";

    useEffect(() => {
        document.documentElement.lang = lang;
    }, [lang]);

    useEffect(() => {
        document.querySelectorAll(".tile-scroll").forEach((node) => {
            if (node instanceof HTMLElement) node.scrollTop = 0;
        });
    }, [view]);

    return (
        <div className="operator-app">
            <AppHeader
                lang={lang}
                signedIn={!!user}
                onLanguageChange={() => setLang(ml ? "en" : "ml")}
                onLogout={logout}
            />
            <main className="work-area">
                <WorkspaceNav items={availableWorkspaces(user)} current={view} onSelect={selectWorkspace} />
                {error && (
                    <div role="alert">
                        {error} <button onClick={refresh}>{ml ? "വീണ്ടും ശ്രമിക്കുക" : "Retry"}</button>
                    </div>
                )}
                <div className="workspace-host">
                    {user === undefined ? (
                        <p role="status">{ml ? "ലോഡ് ചെയ്യുന്നു…" : "Loading…"}</p>
                    ) : !user ? (
                        <LoginScreen lang={lang} onLogin={accept} />
                    ) : (
                        <WorkspaceContent key={user.id} user={user} view={view} lang={lang} refreshAuth={refresh} />
                    )}
                </div>
            </main>
        </div>
    );
}
