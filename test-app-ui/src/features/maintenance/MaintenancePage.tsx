import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { ServiceCard } from "./components/ServiceCard";
import { fetchMaintenanceMeters } from "../../services/maintenance.service";

export default function MaintenancePage({ refreshAuth }: { refreshAuth: () => void }) {
    const { data, receivedAt, error, busy, submit } = useLiveWorkspace(fetchMaintenanceMeters, refreshAuth);
    return (
        <>
            <DashboardHeading title="Machine maintenance" asOf={receivedAt} error={error} />
            {data?.map((meter) => (
                <ServiceCard key={meter.machineId} meter={meter} busy={busy} submit={submit} />
            ))}
        </>
    );
}
