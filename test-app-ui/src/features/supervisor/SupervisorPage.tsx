import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { SessionCard } from "../sessions/components/SessionCard";
import { SessionFilters } from "../sessions/components/SessionFilters";
import { SessionTotals } from "../sessions/components/SessionTotals";
import { fetchSupervisorSessions } from "../../services/supervisor.service";
import { useSessionFilters } from "../sessions/useSessionFilters";
import { ReviewForm } from "./components/ReviewForm";
import { SessionHistory } from "./components/SessionHistory";

export default function SupervisorPage({ refreshAuth }: { refreshAuth: () => void }) {
    const { data, error, busy, submit } = useLiveWorkspace(fetchSupervisorSessions, refreshAuth);
    const filters = useSessionFilters(data?.sessions ?? []);
    const asOf = data?.asOf ?? "";
    return (
        <>
            <DashboardHeading title="Live usage & approvals" asOf={asOf} error={error} />
            <SessionFilters {...filters} />
            <SessionTotals rows={filters.visible} />
            {filters.visible.map((row) => (
                <SessionCard key={row.id} row={row} asOf={asOf} history={<SessionHistory row={row} />}>
                    {row.stoppedAt && row.status !== "rejected" && (
                        <ReviewForm row={row} busy={busy} submit={submit} />
                    )}
                </SessionCard>
            ))}
        </>
    );
}
