import { useState } from "react";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { duration } from "../../../lib/time";
import { approveSelected, reviewSession } from "../../../services/supervisor.service";
import type { ApprovalItem, QueueGroup, QueueRow } from "../../../services/supervisor.service";
import { SessionDetailsModal } from "./SessionDetailsModal";
import { queueTimestamp } from "../queueDates";

export type ApprovalNotice = { message: string; skipped?: string[] };

function exceptionReason(row: QueueRow) {
    const reasons = (row.flags ?? []).map(flag =>
        flag === "escalated" ? "escalated to billing" : flag.replaceAll("_", " "),
    );
    if (row.stoppedAt && !row.priced) reasons.push("missing pricing");
    if (row.lastAction === "correct") reasons.push("corrected stop time");
    if (row.lastAction === "late_device_stop") reasons.push("late device stop");
    if (row.lastAction === "escalate") reasons.push("awaiting billing");
    return reasons.length ? reasons.join(" · ") : "Individual review required";
}

function queueRowDate(row: QueueRow) {
    if (row.stoppedAt) return `Completed — ${queueTimestamp(row.stoppedAt)}`;
    return `Started — ${queueTimestamp(row.startedAt)}`;
}

function queueRuntime(row: QueueRow, asOf: string) {
    return duration(Date.parse(row.stoppedAt || asOf) - Date.parse(row.startedAt));
}

function queueCost(row: QueueRow) {
    return row.priced && row.amount ? `${row.currency} ${row.amount}` : "Unpriced";
}

export function ReviewQueue({ rows, group, asOf, busy, submit, notify, refreshAuth }: {
    rows: QueueRow[];
    group: QueueGroup;
    asOf: string;
    busy: boolean;
    submit: SubmitAction;
    notify: (notice: ApprovalNotice) => void;
    refreshAuth: () => void;
}) {
    const [selected, setSelected] = useState<ApprovalItem[]>([]);
    const [open, setOpen] = useState("");
    const chosen = rows.filter(row => selected.some(item => item.id === row.id && item.revision === row.revision));
    if (chosen.length !== selected.length) setSelected(chosen.map(({ id, revision }) => ({ id, revision })));
    if (open && !rows.some(row => row.id === open)) setOpen("");

    function toggle(row: QueueRow, checked: boolean) {
        setSelected(previous => checked
            ? [...previous, { id: row.id, revision: row.revision }]
            : previous.filter(item => item.id !== row.id));
    }

    function bulkApprove() {
        if (!chosen.length || !window.confirm(`Approve ${chosen.length} selected session${chosen.length === 1 ? "" : "s"}?`)) return;
        void submit(async () => {
            const results = await approveSelected(chosen.map(({ id, revision }) => ({ id, revision })));
            const skipped = results.filter(result => !result.approved).map(result => {
                const row = chosen.find(item => item.id === result.id)!;
                return `${row.machineName} · ${row.assetCode} · ${queueTimestamp(row.startedAt)} — ${result.reason}`;
            });
            const approved = results.length - skipped.length;
            notify({ message: `${approved} of ${results.length} approved.`, skipped });
            setSelected([]);
        });
    }

    const submitDetail: SubmitAction = action => submit(async () => {
        await action();
        setOpen("");
        notify({ message: "Session review saved." });
    });

    const detailRow = open ? rows.find(row => row.id === open) : undefined;

    return <>
        {group === "ready" && rows.length > 0 && <div className="queue-bulk">
            <label><input type="checkbox" checked={chosen.length === rows.length}
                ref={element => { if (element) element.indeterminate = chosen.length > 0 && chosen.length < rows.length; }}
                disabled={busy} onChange={e => setSelected(e.target.checked ? rows.map(({ id, revision }) => ({ id, revision })) : [])} />
                Select this page</label>
            <button className="primary" disabled={busy || !chosen.length} onClick={bulkApprove}>Approve selected ({chosen.length})</button>
        </div>}
        <ul className="queue-list">{rows.map(row => (
            <li key={row.id}>
                <div className="queue-row">
                    {group === "ready" && <input type="checkbox" aria-label={`Select ${row.machineName}, ${queueRowDate(row)}`}
                        checked={chosen.some(item => item.id === row.id)} disabled={busy}
                        onChange={e => toggle(row, e.target.checked)} />}
                    <div className="queue-description">
                        <p className="queue-title">
                            <strong>{row.machineName}</strong> <span className="queue-asset">{row.assetCode}</span>
                            <span className={`queue-outcome status-${row.status}`}>{row.status}</span>
                        </p>
                        <p>{sessionLocation(row)}</p>
                        <p>{queueRowDate(row)}</p>
                        <p className="queue-metrics">
                            <span>Runtime — {queueRuntime(row, asOf)}</span>
                            <span>Cost — {queueCost(row)}</span>
                        </p>
                        {(group === "exceptions" || (group === "running" && !!row.flags?.length)) &&
                            <p className="queue-warning">{exceptionReason(row)}</p>}
                    </div>
                    <div className="queue-actions">
                        <button type="button" aria-haspopup="dialog" onClick={() => setOpen(row.id)}>
                            Details
                        </button>
                        {group === "ready" && <button type="button" disabled={busy} onClick={() => void submit(async () => {
                            await reviewSession(row.id, { action: "approve", revision: row.revision, reason: null, stoppedAt: null });
                            notify({ message: `Approved ${row.machineName} · ${row.assetCode}.` });
                        })}>Approve</button>}
                    </div>
                </div>
            </li>
        ))}</ul>
        {detailRow && (
            <SessionDetailsModal
                id={detailRow.id}
                busy={busy}
                submit={submitDetail}
                refreshAuth={refreshAuth}
                onClose={() => setOpen("")}
            />
        )}
    </>;
}
import { sessionLocation } from "../../sessions/sessionLocation";
