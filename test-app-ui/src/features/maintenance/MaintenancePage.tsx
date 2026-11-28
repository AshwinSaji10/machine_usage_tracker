import { useMemo, useState } from "react";
import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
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
    const canManage = permissions.includes(managePermission);
    const onHistory = filter === "history";

    return (
        <>
            <DashboardHeading title={onHistory ? "Service history" : "Service due"} asOf={receivedAt} error={error} />
            <p className="local-note">
                {onHistory
                    ? "Services you have recorded, newest first."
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
            {!onHistory &&
                visible.map((meter) => <ServiceCard key={meter.machineId} meter={meter} busy={busy} submit={submit} />)}
            <MyServiceHistory active={onHistory} />
        </>
    );
}
