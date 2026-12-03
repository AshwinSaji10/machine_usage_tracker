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
    children,
}: {
    row: SessionRow;
    asOf: string;
    history?: ReactNode;
    deviceEvent?: boolean;
    children?: ReactNode;
}) {
    const cost = row.priced ? row.currency + " " + row.amount : "Unpriced";
    return (
        <WorkCard>
            <h2>
                {row.machineName} · {row.assetCode}
            </h2>
            <p>
                {sessionLocation(row)}
            </p>
            <p>
                {stamp(row.startedAt)} – {row.stoppedAt ? stamp(row.stoppedAt) : "Running"}
            </p>
            <p className="session-metrics">
                <span className="session-runtime">{duration(Date.parse(row.stoppedAt || asOf) - Date.parse(row.startedAt))}</span>
                <span className="session-metric-sep"> · </span>
                <span className="session-status">{row.status}</span>
                <span className="session-metric-sep"> · </span>
                <span className="session-cost">{cost}</span>
            </p>
            {history}
            {deviceEvent && <p>Last device event received: {stamp(row.stopReceived || row.startReceived)}</p>}
            {row.flags.length > 0 && <p>{row.flags.join(", ").replaceAll("_", " ")}</p>}
            {children}
        </WorkCard>
    );
}
