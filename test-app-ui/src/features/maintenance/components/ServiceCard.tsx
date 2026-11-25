import { WorkCard } from "../../../components/WorkCard";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { duration } from "../../../lib/time";
import { recordService } from "../../../services/maintenance.service";
import type { Meter } from "../../../services/maintenance.service";

export function ServiceCard({ meter: m, busy, submit }: { meter: Meter; busy: boolean; submit: SubmitAction }) {
    return (
        <WorkCard>
            <h2>{m.name}</h2>
            <p>
                {m.due ? "Service due" : "Service meter"} · {duration(m.sinceServiceSeconds * 1000)} since service
                · interval {m.intervalHours} h
            </p>
            <p>Lifetime {duration(m.lifetimeSeconds * 1000)}</p>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    const form = e.currentTarget;
                    const notes = String(new FormData(form).get("notes") ?? "");
                    void submit(async () => {
                        await recordService(m.machineId, notes);
                        form.reset();
                    });
                }}
            >
                <label>
                    Service performed
                    <input name="notes" required />
                </label>
                <button disabled={busy}>Record service</button>
            </form>
        </WorkCard>
    );
}
