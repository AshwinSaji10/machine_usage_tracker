import type { Meter } from "../../../services/maintenance.service";
import { serviceProgress } from "../serviceHealth";

export function ServiceHealthBar({ meter }: { meter: Meter }) {
    const progress = serviceProgress(meter);

    if (progress.band === "unset") {
        return <p className="local-note service-health-unset">{progress.label}</p>;
    }

    const valueText = `${Math.min(100, Math.round(progress.pct))}% toward service · ${progress.bandLabel}`;

    return (
        <div
            className={`service-health${progress.band === "overdue" ? " service-health-overdue" : ""}`}
            role="meter"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={Math.min(100, Math.round(progress.pct))}
            aria-valuetext={valueText}
            aria-label="Service interval progress"
        >
            <div className="service-health-track">
                <div
                    className="service-health-fill"
                    style={{ width: `${Math.min(100, progress.pct)}%`, background: progress.color }}
                />
            </div>
            <p className="service-health-meta">
                <span>{progress.label}</span>
                {progress.band === "overdue" && <span className="service-health-overdue-mark">Overdue</span>}
            </p>
        </div>
    );
}
