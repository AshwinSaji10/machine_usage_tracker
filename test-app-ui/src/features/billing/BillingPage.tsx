import { useState } from "react";
import { fetchBillingCatalog, fetchBillingSessions } from "../../services/billing.service";
import { DashboardHeading } from "../../components/DashboardHeading";
import { WorkCard } from "../../components/WorkCard";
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
    const catalog = useLiveWorkspace(fetchBillingCatalog, refreshAuth, active);
    const [tab, setTab] = useState<"sessions" | "escalations" | "machines">("sessions");
    const filters = useSessionFilters(data?.sessions ?? []);
    const asOf = data?.asOf ?? "";
    const { page, setPage, pages, pageItems } = usePagedItems(
        filters.visible,
        10,
        `${filters.client}|${filters.site}`,
    );
    const onEscalations = tab === "escalations";
    const onMachines = tab === "machines";
    const fleet = usePagedItems(catalog.data?.machines ?? [], 10, tab);

    return (
        <section className="workspace-panel billing-page">
            <div className="workspace-chrome billing-chrome">
                <DashboardHeading title="Client billing" asOf={onMachines ? catalog.receivedAt : asOf} error={error || catalog.error} />
                <div className="queue-tabs maintenance-filters" role="group" aria-label="Billing views">
                    <button type="button" aria-pressed={tab === "escalations"} onClick={() => setTab("escalations")}>
                        Escalations
                    </button>
                    <button type="button" aria-pressed={tab === "sessions"} onClick={() => setTab("sessions")}>
                        Sessions
                    </button>
                    <button type="button" aria-pressed={onMachines} onClick={() => setTab("machines")}>
                        Machines
                    </button>
                </div>
                {tab === "sessions" && (
                    <>
                        <fieldset className="session-filters" disabled={busy} aria-label="Filter sessions">
                            <SessionFilters {...filters} />
                        </fieldset>
                        <SessionTotals rows={filters.visible} />
                    </>
                )}
                {!onEscalations && <StatementForm clients={catalog.data?.clients ?? []} busy={busy} submit={submit} />}
            </div>
            {onEscalations ? (
                <BillingEscalations refreshAuth={refreshAuth} active={active} />
            ) : onMachines ? (
                <>
                    <div className="tile-scroll">
                        {catalog.data && fleet.pageItems.length === 0 && <p role="status">No machines in your billing scope.</p>}
                        {fleet.pageItems.map((machine) => (
                            <WorkCard key={machine.id}>
                                <h2>{machine.assetCode} · {machine.name}</h2>
                                <p>{machine.siteName || machine.warehouseName || "Unassigned"}</p>
                                {machine.clientName && machine.clientName !== machine.siteName && <p>{machine.clientName}</p>}
                            </WorkCard>
                        ))}
                    </div>
                    {fleet.pages > 1 && (
                        <div className="queue-pages" aria-label="Billing machine pages">
                            <button type="button" disabled={fleet.page === 1} onClick={() => fleet.setPage(fleet.page - 1)}>Previous</button>
                            <span>Page {fleet.page} of {fleet.pages}</span>
                            <button type="button" disabled={fleet.page === fleet.pages} onClick={() => fleet.setPage(fleet.page + 1)}>Next</button>
                        </div>
                    )}
                </>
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
