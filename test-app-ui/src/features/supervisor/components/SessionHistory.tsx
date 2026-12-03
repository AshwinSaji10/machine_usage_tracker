import { stamp } from "../../../lib/time";
import type { SessionRow } from "../../../services/session.types";

const historyLabels: Record<string, string> = {
    start: "Session started",
    stop: "Session stopped",
    approve: "Approved",
    reject: "Rejected",
    correct: "Stop time corrected",
    escalate: "Sent to billing",
    late_device_stop: "Device reported a late stop",
};
const systemActor = "000000000000000000000000";

function historyLabel(action: string) {
    return historyLabels[action] ?? action.replaceAll("_", " ");
}

function historyNote(reason: string) {
    if (/^\d{4}-\d{2}-\d{2}T/.test(reason) && !Number.isNaN(Date.parse(reason))) return stamp(reason);
    return reason;
}

export function SessionHistory({ row: r }: { row: SessionRow }) {
    const events = [...r.audit].sort((a, b) => Date.parse(a.at) - Date.parse(b.at));
    return (
        <section className="session-logs" aria-labelledby="session-logs-title">
            <h3 id="session-logs-title">Session logs</h3>
            <div className="session-log-box" tabIndex={0}>
                {events.length === 0 ? <p>No history recorded.</p> : (
                    <ol className="session-log">
                        {events.map((event, i) => (
                            <li key={i} className="session-log-entry">
                                <p className="session-log-line">
                                    <strong>
                                        {i + 1}. {historyLabel(event.action)}
                                        {event.actor === systemActor ? " · System" : ""}
                                    </strong>
                                    <time dateTime={event.at}>{stamp(event.at)}</time>
                                </p>
                                {event.reason ? <p>{historyNote(event.reason)}</p> : null}
                                {event.previousStop ? <p>Previous stop {stamp(event.previousStop)}</p> : null}
                            </li>
                        ))}
                    </ol>
                )}
                {r.deviceStop && <p>Device recorded stop at {stamp(r.deviceStop)}</p>}
            </div>
        </section>
    );
}
