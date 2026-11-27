import { useEffect, useState } from "react";
import { WorkCard } from "../../../components/WorkCard";
import {
    fetchMachineTypes,
    setMachineTypeServiceHours,
    type MachineTypeInterval,
} from "../../../services/maintenance.service";

export function ServiceIntervals({ onSaved }: { onSaved: () => void }) {
    const [types, setTypes] = useState<MachineTypeInterval[]>([]);
    const [error, setError] = useState("");
    const [busy, setBusy] = useState(false);
    const [drafts, setDrafts] = useState<Record<string, string>>({});

    useEffect(() => {
        const controller = new AbortController();
        void fetchMachineTypes(controller.signal)
            .then((rows) => {
                setTypes(rows);
                setDrafts(Object.fromEntries(rows.map((row) => [row.id, String(row.serviceIntervalHours ?? 0)])));
            })
            .catch((err) => {
                if (!controller.signal.aborted) {
                    setError(err instanceof Error ? err.message : "Could not load machine types.");
                }
            });
        return () => controller.abort();
    }, []);

    async function save(typeId: string) {
        const hours = Number(drafts[typeId]);
        if (!Number.isFinite(hours) || hours < 0) {
            setError("Interval must be zero or a positive number of hours.");
            return;
        }
        setBusy(true);
        setError("");
        try {
            const updated = await setMachineTypeServiceHours(typeId, Math.floor(hours));
            setTypes((rows) => rows.map((row) => (row.id === typeId ? updated : row)));
            onSaved();
        } catch (err) {
            setError(err instanceof Error ? err.message : "Could not save interval.");
        } finally {
            setBusy(false);
        }
    }

    return (
        <WorkCard>
            <h2>Service intervals by machine type</h2>
            <p className="local-note">Configurable running-hour thresholds used for the service-due list.</p>
            {error && <p role="alert">{error}</p>}
            {!types.length && !error && <p role="status">Loading types…</p>}
            {types.map((type) => (
                <form
                    key={type.id}
                    className="interval-row"
                    onSubmit={(event) => {
                        event.preventDefault();
                        void save(type.id);
                    }}
                >
                    <label>
                        {type.name}
                        <input
                            type="number"
                            min={0}
                            step={1}
                            value={drafts[type.id] ?? "0"}
                            disabled={busy}
                            onChange={(event) => setDrafts((current) => ({ ...current, [type.id]: event.target.value }))}
                        />
                    </label>
                    <button className="primary" disabled={busy}>
                        Save hours
                    </button>
                </form>
            ))}
        </WorkCard>
    );
}
