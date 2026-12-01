import type { ReactNode } from "react";
import { WorkCard } from "../../../components/WorkCard";
import { duration, stamp } from "../../../lib/time";
import type { SessionRow } from "../../../services/session.types";
import { sessionLocation } from "../sessionLocation";

export function SessionCard({
    row,
    asOf,
    history,
    children,
}: {
    row: SessionRow;
    asOf: string;
    history?: ReactNode;
    children?: ReactNode;
}) {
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
            <p>
                {duration(Date.parse(row.stoppedAt || asOf) - Date.parse(row.startedAt))} · {row.status}
                {" · "}
                {row.priced ? row.currency + " " + row.amount : "Unpriced"}
            </p>
            {history}
            <p>Last device event received: {stamp(row.stopReceived || row.startReceived)}</p>
            {row.flags.length > 0 && <p>{row.flags.join(", ").replaceAll("_", " ")}</p>}
            {children}
        </WorkCard>
    );
}
