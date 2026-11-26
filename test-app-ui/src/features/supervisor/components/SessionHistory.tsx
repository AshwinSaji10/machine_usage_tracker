import { useState } from "react";
import { stamp } from "../../../lib/time";
import type { SessionRow } from "../../../services/session.types";

export function SessionHistory({ row: r }: { row: SessionRow }) {
    const [page, setPage] = useState(0);
    const pages = Math.max(1, Math.ceil(r.audit.length / 10));
    const current = Math.min(page, pages - 1);
    const end = r.audit.length - current * 10;
    const events = r.audit.slice(Math.max(0, end - 10), end).reverse();
    return (
        <details>
            <summary>Session history</summary>
            <ul>
                {events.map((event, i) => (
                    <li key={i}>
                        {stamp(event.at)} · {event.action} ·{" "}
                        {event.actor === "000000000000000000000000" ? "System" : event.actor}
                        {event.reason && " · " + event.reason}
                        {event.previousStop && " · Previous stop " + stamp(event.previousStop)}
                    </li>
                ))}
            </ul>
            {pages > 1 && <div className="queue-pages" aria-label="Session history pages">
                <button type="button" disabled={current === 0} onClick={() => setPage(current - 1)}>Newer</button>
                <span>Page {current + 1} of {pages}</span>
                <button type="button" disabled={current + 1 === pages} onClick={() => setPage(current + 1)}>Older</button>
            </div>}
            {r.deviceStop && <p>Device stop: {stamp(r.deviceStop)}</p>}
        </details>
    );
}
