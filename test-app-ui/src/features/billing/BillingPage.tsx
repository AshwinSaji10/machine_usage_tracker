import { useState } from "react";
import { fetchBillingSessions } from "../../services/billing.service";
import type { Statement } from "../../services/billing.service";
import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { usePagedItems } from "../../hooks/usePagedItems";
import { SessionCard } from "../sessions/components/SessionCard";
import { SessionFilters } from "../sessions/components/SessionFilters";
import { SessionTotals } from "../sessions/components/SessionTotals";
import { useSessionFilters } from "../sessions/useSessionFilters";
import { BillingEscalations } from "./components/BillingEscalations";
import { StatementForm } from "./components/StatementForm";

export default function BillingPage({ refreshAuth, active = true }: { refreshAuth: () => void; active?: boolean }) {
    const { data, error, busy, submit } = useLiveWorkspace(fetchBillingSessions, refreshAuth, active);
    const [statement, setStatement] = useState<Statement | null>(null);
    const [tab, setTab] = useState<"sessions" | "escalations">("sessions");
    const filters = useSessionFilters(data?.sessions ?? []);
    const asOf = data?.asOf ?? "";
    const { page, setPage, pages, pageItems } = usePagedItems(
        filters.visible,
        10,
        `${filters.client}|${filters.site}`,
    );
    const onEscalations = tab === "escalations";

    return (
        <section className="workspace-panel billing-page">
            <div className="workspace-chrome billing-chrome">
                <DashboardHeading title="Client billing" asOf={asOf} error={error} />
                <div className="queue-tabs maintenance-filters" role="group" aria-label="Billing views">
                    <button type="button" aria-pressed={tab === "escalations"} onClick={() => setTab("escalations")}>
                        Escalations
                    </button>
                    <button type="button" aria-pressed={tab === "sessions"} onClick={() => setTab("sessions")}>
                        Sessions
                    </button>
                </div>
                {!onEscalations && (
                    <>
                        <fieldset className="session-filters" disabled={busy} aria-label="Filter sessions">
                            <SessionFilters
                                {...filters}
                                selectClient={(value) => {
                                    filters.selectClient(value);
                                    setStatement(null);
                                }}
                            />
                        </fieldset>
                        <SessionTotals rows={filters.visible} />
                        <StatementForm
                            client={filters.client}
                            site={filters.site}
                            busy={busy}
                            submit={submit}
                            statement={statement}
                            setStatement={setStatement}
                        />
                    </>
                )}
            </div>
            {onEscalations ? (
                <BillingEscalations refreshAuth={refreshAuth} active={active} />
            ) : (
                <>
                    <div className="tile-scroll">
                        {pageItems.map((row) => (
                            <SessionCard key={row.id} row={row} asOf={asOf} />
                        ))}
                    </div>
                    {pages > 1 && (
                        <div className="queue-pages" aria-label="Billing session pages">
                            <button type="button" disabled={page === 1} onClick={() => setPage(page - 1)}>Previous</button>
                            <span>Page {page} of {pages}</span>
                            <button type="button" disabled={page === pages} onClick={() => setPage(page + 1)}>Next</button>
                        </div>
                    )}
                </>
            )}
        </section>
    );
}
