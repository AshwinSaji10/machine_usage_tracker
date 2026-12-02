import { useState } from "react";
import { useLiveWorkspace } from "../../../hooks/useLiveWorkspace";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { stamp } from "../../../lib/time";
import { fetchBillingEscalations } from "../../../services/billing.service";
import { EscalationDetailsModal } from "./EscalationDetailsModal";
import { sessionLocation } from "../../sessions/sessionLocation";

export function BillingEscalations({
    refreshAuth,
    active,
}: {
    refreshAuth: () => void;
    active: boolean;
}) {
    const { data, busy, error, submit } = useLiveWorkspace(fetchBillingEscalations, refreshAuth, active);
    const [open, setOpen] = useState("");
    const rows = data ?? [];
    if (open && !rows.some((row) => row.id === open)) setOpen("");
    const detail = open ? rows.find((row) => row.id === open) : undefined;

    const resolveSubmit: SubmitAction = (action) =>
        submit(async () => {
            await action();
            setOpen("");
        });

    if (!active) return null;

    return (
        <>
            <div className="workspace-chrome">
                <h2>Escalations from supervisors</h2>
                <p className="local-note">Sessions supervisors could not resolve and sent for billing review.</p>
                {error && <p role="alert">{error}</p>}
                {!error && !data && <p role="status">Loading escalations…</p>}
                {data && rows.length === 0 && <p role="status">No escalated sessions.</p>}
            </div>
            {rows.length > 0 && (
                <div className="tile-scroll">
                    <ul className="queue-list billing-escalation-list">
                        {rows.map((row) => {
                            const escalateNote = [...(row.audit ?? [])].reverse().find((entry) => entry.action === "escalate");
                            return (
                                <li key={row.id}>
                                    <div className="queue-row">
                                        <div className="queue-description">
                                            <strong>{row.machineName}</strong> <span>{row.assetCode}</span>
                                            <p>
                                                {sessionLocation(row)} · {stamp(row.startedAt)}
                                            </p>
                                            {escalateNote?.reason && (
                                                <p className="queue-warning">Escalation: {escalateNote.reason}</p>
                                            )}
                                        </div>
                                        <div className="queue-actions">
                                            <button type="button" aria-haspopup="dialog" onClick={() => setOpen(row.id)}>
                                                Resolve
                                            </button>
                                        </div>
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                </div>
            )}
            {detail && (
                <EscalationDetailsModal
                    id={detail.id}
                    title={`${detail.machineName} · ${detail.assetCode}`}
                    busy={busy}
                    submit={resolveSubmit}
                    refreshAuth={refreshAuth}
                    onClose={() => setOpen("")}
                />
            )}
        </>
    );
}
