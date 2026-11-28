import type { Language, User } from "../auth/session";
import { WorkCard } from "../components/WorkCard";
import BillingPage from "../features/billing/BillingPage";
import MaintenancePage from "../features/maintenance/MaintenancePage";
import OperatorPage from "../features/operator/OperatorPage";
import SupervisorPage from "../features/supervisor/SupervisorPage";
import { availableWorkspaces } from "./workspaces";
import type { WorkspaceId } from "./workspaces";

export function WorkspaceContent({
    user,
    view,
    lang,
    refreshAuth,
}: {
    user: User;
    view: WorkspaceId;
    lang: Language;
    refreshAuth: () => void;
}) {
    const available = availableWorkspaces(user);
    const active = available.find(({ id }) => id === view) ?? available[0];
    const allowed = new Set(available.map(({ id }) => id));

    if (!active) {
        return (
            <WorkCard>
                <h1>{lang === "ml" ? "പ്രവർത്തനാനുമതി ലഭിച്ചിട്ടില്ല" : "No workspace assigned"}</h1>
                <p>{user.name}</p>
            </WorkCard>
        );
    }

    return (
        <>
            {allowed.has("operate") && (
                <div className="workspace-slot" hidden={active.id !== "operate"}>
                    <OperatorPage
                        user={user}
                        lang={lang}
                        refreshAuth={refreshAuth}
                        active={active.id === "operate"}
                    />
                </div>
            )}
            {allowed.has("supervisor") && (
                <div className="workspace-slot" hidden={active.id !== "supervisor"}>
                    <SupervisorPage refreshAuth={refreshAuth} active={active.id === "supervisor"} />
                </div>
            )}
            {allowed.has("billing") && (
                <div className="workspace-slot" hidden={active.id !== "billing"}>
                    <BillingPage refreshAuth={refreshAuth} active={active.id === "billing"} />
                </div>
            )}
            {allowed.has("maintenance") && (
                <div className="workspace-slot" hidden={active.id !== "maintenance"}>
                    <MaintenancePage
                        refreshAuth={refreshAuth}
                        active={active.id === "maintenance"}
                        permissions={user.permissions}
                    />
                </div>
            )}
        </>
    );
}
