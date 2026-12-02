import { stamp } from "../lib/time";

export function DashboardHeading({ title, asOf, error }: { title: string; asOf: string; error: string }) {
    return (
        <div className="work-heading">
            <h1>{title}</h1>
            <p>Last synced: {asOf ? stamp(asOf) : "—"}</p>
            {error && <p role="alert">{error}</p>}
        </div>
    );
}
