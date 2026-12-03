import { useState } from "react";
import type { QueueDateFilter } from "../queueDates";

const presets = { all: "All dates", today: "Today", week: "This week", custom: "Custom range" } as const;

export function QueueDateFilters({ value, busy, onChange }: {
    value: QueueDateFilter;
    busy: boolean;
    onChange: (filter: QueueDateFilter) => void;
}) {
    const [customOpen, setCustomOpen] = useState(value.preset === "custom");
    const [from, setFrom] = useState(value.preset === "custom" ? value.from : "");
    const [through, setThrough] = useState(value.preset === "custom" ? value.through : "");
    const reversed = Boolean(from && through && from > through);

    function select(preset: QueueDateFilter["preset"]) {
        setCustomOpen(preset === "custom");
        if (preset !== "custom" && value.preset !== preset) onChange({ preset });
    }

    return <div className="queue-date-filters">
        <div className="queue-date-presets" role="group" aria-label="Session date filter, India time">
            {(Object.keys(presets) as QueueDateFilter["preset"][]).map((preset) => (
                <button key={preset} type="button" disabled={busy}
                    aria-pressed={customOpen ? preset === "custom" : preset === value.preset}
                    onClick={() => select(preset)}>
                    {presets[preset]}
                </button>
            ))}
        </div>
        {customOpen && <form className="queue-custom-dates" onSubmit={event => {
            event.preventDefault();
            if (!busy && from && through && !reversed) onChange({ preset: "custom", from, through });
        }}>
            <label>From <input type="date" required value={from} disabled={busy}
                onChange={event => setFrom(event.target.value)} /></label>
            <label>To <input type="date" required min={from || undefined} value={through} disabled={busy}
                onChange={event => setThrough(event.target.value)} /></label>
            <button type="submit" disabled={busy || !from || !through || reversed}>Apply</button>
            {reversed && <p role="alert">End date must be on or after the start date.</p>}
        </form>}
    </div>;
}
