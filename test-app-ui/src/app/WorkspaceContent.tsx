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
    switch (active?.id) {
        case "operate":
            return <OperatorPage key={user.id} user={user} lang={lang} refreshAuth={refreshAuth} />;
        case "supervisor":
            return <SupervisorPage key={user.id} refreshAuth={refreshAuth} />;
        case "billing":
            return <BillingPage key={user.id} refreshAuth={refreshAuth} />;
        case "maintenance":
            return <MaintenancePage key={user.id} refreshAuth={refreshAuth} />;
        default:
            return (
                <WorkCard>
                    <h1>{lang === "ml" ? "പ്രവർത്തനാനുമതി ലഭിച്ചിട്ടില്ല" : "No workspace assigned"}</h1>
                    <p>{user.name}</p>
                </WorkCard>
            );
    }
}
