import { useState } from "react";
import { WorkCard } from "../../../components/WorkCard";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { duration, stamp } from "../../../lib/time";
import { recordService } from "../../../services/maintenance.service";
import type { Meter } from "../../../services/maintenance.service";
import { ServiceHistory } from "./ServiceHistory";

export function ServiceCard({ meter: m, busy, submit }: { meter: Meter; busy: boolean; submit: SubmitAction }) {
    const [showHistory, setShowHistory] = useState(false);
    const location = m.siteName || m.warehouseName || "Unassigned location";

    return (
        <WorkCard className={m.due ? "service-due" : undefined}>
            <div className="service-card-head">
                <h2>{m.name}</h2>
                {m.due && <span className="due-badge">Service due</span>}
            </div>
            <p>
                {m.assetCode}
                {m.typeName ? ` · ${m.typeName}` : ""} · {location}
            </p>
            <p>
                {duration(m.sinceServiceSeconds * 1000)} since last service
                {m.intervalHours > 0 ? ` · interval ${m.intervalHours} h` : " · no interval set"}
            </p>
            <p>Lifetime run {duration(m.lifetimeSeconds * 1000)}</p>
            {m.lastService && <p className="local-note">Last service {stamp(m.lastService)}</p>}
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    const form = event.currentTarget;
                    const notes = String(new FormData(form).get("notes") ?? "");
                    void submit(async () => {
                        await recordService(m.machineId, notes);
                        form.reset();
                        setShowHistory(false);
                    });
                }}
            >
                <label>
                    Service completion log
                    <input name="notes" required placeholder="What was performed?" />
                </label>
                <p className="local-note">Recording service resets the hours-since-service counter for this machine.</p>
                <button disabled={busy} className="primary">
                    Record service
                </button>
            </form>
            <button type="button" onClick={() => setShowHistory((open) => !open)}>
                {showHistory ? "Hide service history" : "Service history"}
            </button>
            {showHistory && <ServiceHistory machineId={m.machineId} />}
        </WorkCard>
    );
}
