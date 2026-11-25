import { stamp } from "../../../lib/time";
import type { SessionRow } from "../../../services/session.types";

export function SessionHistory({ row: r }: { row: SessionRow }) {
    return (
        <details>
            <summary>Session history</summary>
            <ul>
                {r.audit.map((event, i) => (
                    <li key={i}>
                        {stamp(event.at)} · {event.action} ·{" "}
                        {event.actor === "000000000000000000000000" ? "System" : event.actor}
                        {event.reason && " · " + event.reason}
                        {event.previousStop && " · Previous stop " + stamp(event.previousStop)}
                    </li>
                ))}
            </ul>
            {r.deviceStop && <p>Device stop: {stamp(r.deviceStop)}</p>}
        </details>
    );
}
