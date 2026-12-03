import type { ReactNode } from "react";
import { WorkCard } from "../../../components/WorkCard";
import { duration, stamp } from "../../../lib/time";
import type { SessionRow } from "../../../services/session.types";
import { sessionLocation } from "../sessionLocation";

export function SessionCard({
    row,
    asOf,
    history,
    deviceEvent = true,
    statusBadge = false,
    children,
}: {
    row: SessionRow;
    asOf: string;
    history?: ReactNode;
    deviceEvent?: boolean;
    statusBadge?: boolean;
    children?: ReactNode;
}) {
    const runtime = duration(Date.parse(row.stoppedAt || asOf) - Date.parse(row.startedAt));
    const cost = row.priced ? row.currency + " " + row.amount : "Unpriced";
    return (
        <WorkCard>
            <h2 className={statusBadge ? "session-heading" : undefined}>
                <span>{row.machineName} · {row.assetCode}</span>
                {statusBadge && <span className={`session-status status-${row.status}`}>{row.status}</span>}
            </h2>
            <p>
                {sessionLocation(row)}
            </p>
            <p>
                {stamp(row.startedAt)} – {row.stoppedAt ? stamp(row.stoppedAt) : "Running"}
            </p>
            {statusBadge ? (
                <p className="session-metrics">
                    <span className="session-runtime"><span className="session-metric-label">Runtime — </span>{runtime}</span>
                    <span className="session-cost"><span className="session-metric-label">Cost — </span>{cost}</span>
                </p>
            ) : (
                <p>{runtime} · {row.status} · {cost}</p>
            )}
            {history}
            {deviceEvent && <p>Last device event received: {stamp(row.stopReceived || row.startReceived)}</p>}
            {row.flags.length > 0 && <p>{row.flags.join(", ").replaceAll("_", " ")}</p>}
            {children}
        </WorkCard>
    );
}
