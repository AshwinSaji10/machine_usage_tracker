import { useMemo, useState } from "react";
import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { fetchMaintenanceMeters } from "../../services/maintenance.service";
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
    const [filter, setFilter] = useState<"due" | "all">("due");
    const dueCount = data?.filter((meter) => meter.due).length ?? 0;
    const visible = useMemo(() => {
        const rows = data ?? [];
        return filter === "due" ? rows.filter((meter) => meter.due) : rows;
    }, [data, filter]);
    const canManage = permissions.includes(managePermission);

    return (
        <>
            <DashboardHeading title="Service due" asOf={receivedAt} error={error} />
            <p className="local-note">
                Machines that have reached their running-hour service interval, listed by machine and site.
            </p>
            <div className="queue-tabs maintenance-filters" role="group" aria-label="Service filters">
                <button type="button" aria-pressed={filter === "due"} onClick={() => setFilter("due")}>
                    Due <span>{dueCount}</span>
                </button>
                <button type="button" aria-pressed={filter === "all"} onClick={() => setFilter("all")}>
                    All machines <span>{data?.length ?? 0}</span>
                </button>
            </div>
            {canManage && <ServiceIntervals onSaved={() => void submit(async () => {})} />}
            {filter === "due" && data && dueCount === 0 && (
                <p role="status">No machines are due for service. Switch to All machines to record service early.</p>
            )}
            {visible.map((meter) => (
                <ServiceCard key={meter.machineId} meter={meter} busy={busy} submit={submit} />
            ))}
        </>
    );
}
