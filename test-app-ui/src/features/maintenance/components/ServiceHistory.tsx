import { useEffect, useState } from "react";
import { stamp } from "../../../lib/time";
import { fetchServiceHistory, type ServiceRecord } from "../../../services/maintenance.service";

export function ServiceHistory({ machineId }: { machineId: string }) {
    const [rows, setRows] = useState<ServiceRecord[]>();
    const [error, setError] = useState("");

    useEffect(() => {
        const controller = new AbortController();
        setRows(undefined);
        setError("");
        void fetchServiceHistory(machineId, controller.signal)
            .then(setRows)
            .catch((err) => {
                if (!controller.signal.aborted) {
                    setError(err instanceof Error ? err.message : "Could not load service history.");
                }
            });
        return () => controller.abort();
    }, [machineId]);

    if (error) return <p role="alert">{error}</p>;
    if (!rows) return <p role="status">Loading history…</p>;
    if (!rows.length) return <p>No service history yet.</p>;

    return (
        <ul className="service-history">
            {rows.map((row) => (
                <li key={row.id}>
                    <strong>{stamp(row.servicedAt)}</strong>
                    <span>{row.servicedByName || row.servicedBy}</span>
                    <p>{row.notes}</p>
                </li>
            ))}
        </ul>
    );
}
