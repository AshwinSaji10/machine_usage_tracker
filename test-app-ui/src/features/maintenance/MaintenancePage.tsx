import { useMemo, useState } from "react";
import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { usePagedItems } from "../../hooks/usePagedItems";
import { fetchMaintenanceMeters } from "../../services/maintenance.service";
import { MyServiceHistory, useMyServiceHistoryCount } from "./components/MyServiceHistory";
import { ServiceCard } from "./components/ServiceCard";
import { ServiceIntervals } from "./components/ServiceIntervals";

const managePermission = "machine.catalog.manage";

export default function MaintenancePage({
    refreshAuth,
    active = true,
    permissions = [],
}: {
    refreshAuth: () => void;
    active?: boolean;
    permissions?: string[];
}) {
    const { data, receivedAt, error, busy, submit } = useLiveWorkspace(fetchMaintenanceMeters, refreshAuth, active);
    const [filter, setFilter] = useState<"due" | "all" | "history">("due");
    const historyCount = useMyServiceHistoryCount(active, filter);
    const dueCount = data?.filter((meter) => meter.due).length ?? 0;
    const visible = useMemo(() => {
        const rows = data ?? [];
        return filter === "due" ? rows.filter((meter) => meter.due) : rows;
    }, [data, filter]);
    const { page, setPage, pages, pageItems } = usePagedItems(visible, 10, filter);
    const canManage = permissions.includes(managePermission);
    const onHistory = filter === "history";
    const onFleet = filter === "all";

    return (
        <section className="workspace-panel">
            <div className="workspace-chrome">
                <DashboardHeading
                    title={onHistory ? "Service history" : onFleet ? "All machines" : "Service due"}
                    asOf={receivedAt}
                    error={error}
                />
                <p className="local-note">
                    {onHistory
                        ? "Services you have recorded, newest first."
                        : onFleet
                          ? "Fleet health by running hours toward the next service interval."
                          : "Machines that have reached their running-hour service interval, listed by machine and site."}
                </p>
                <div className="queue-tabs maintenance-filters" role="group" aria-label="Service filters">
                    <button type="button" aria-pressed={filter === "due"} onClick={() => setFilter("due")}>
                        Due services <span>{dueCount}</span>
                    </button>
                    <button type="button" aria-pressed={filter === "all"} onClick={() => setFilter("all")}>
                        All machines <span>{data?.length ?? 0}</span>
                    </button>
                    <button type="button" aria-pressed={filter === "history"} onClick={() => setFilter("history")}>
                        Service history <span>{historyCount ?? "…"}</span>
                    </button>
                </div>
                {!onHistory && canManage && <ServiceIntervals onSaved={() => void submit(async () => {})} />}
                {!onHistory && filter === "due" && data && dueCount === 0 && (
                    <p role="status">No machines are due for service. Switch to All machines to record service early.</p>
                )}
            </div>
            {!onHistory && (
                <>
                    <div className="tile-scroll">
                        {pageItems.map((meter) => (
                            <ServiceCard
                                key={meter.machineId}
                                meter={meter}
                                busy={busy}
                                submit={submit}
                                variant={onFleet ? "fleet" : "due"}
                            />
                        ))}
                    </div>
                    {pages > 1 && (
                        <div className="queue-pages" aria-label="Machine pages">
                            <button type="button" disabled={page === 1} onClick={() => setPage(page - 1)}>Previous</button>
                            <span>Page {page} of {pages}</span>
                            <button type="button" disabled={page === pages} onClick={() => setPage(page + 1)}>Next</button>
                        </div>
                    )}
                </>
            )}
            <MyServiceHistory active={onHistory} />
        </section>
    );
}
