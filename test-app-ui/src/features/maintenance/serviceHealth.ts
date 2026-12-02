import type { Meter } from "../../services/maintenance.service";

export type ServiceBand = "ok" | "watch" | "warn" | "critical" | "overdue" | "unset";

export type ServiceProgress = {
    ratio: number;
    pct: number;
    hoursUsed: number;
    intervalHours: number;
    band: ServiceBand;
    color: string;
    label: string;
    bandLabel: string;
};

function formatHours(hours: number) {
    if (hours < 10) return hours.toFixed(1);
    return Math.round(hours).toString();
}

/** Hue lerp green (120) → yellow (60) → orange (30) → red (0) over ratio 0→1. */
function healthColor(ratio: number): string {
    const t = Math.min(1, Math.max(0, ratio));
    let hue: number;
    if (t <= 0.5) {
        hue = 120 - (t / 0.5) * 60;
    } else if (t <= 0.75) {
        hue = 60 - ((t - 0.5) / 0.25) * 30;
    } else {
        hue = 30 - ((t - 0.75) / 0.25) * 30;
    }
    return `hsl(${Math.round(hue)} 70% 42%)`;
}

function bandFor(ratio: number): ServiceBand {
    if (ratio > 1) return "overdue";
    if (ratio >= 0.9) return "critical";
    if (ratio >= 0.75) return "warn";
    if (ratio >= 0.5) return "watch";
    return "ok";
}

const bandLabels: Record<ServiceBand, string> = {
    ok: "green",
    watch: "yellow",
    warn: "orange",
    critical: "red",
    overdue: "overdue",
    unset: "unset",
};

export function serviceProgress(meter: Meter): ServiceProgress {
    const hoursUsed = meter.sinceServiceSeconds / 3600;
    const intervalHours = meter.intervalHours;

    if (intervalHours <= 0) {
        return {
            ratio: 0,
            pct: 0,
            hoursUsed,
            intervalHours: 0,
            band: "unset",
            color: "#729287",
            label: "No interval set",
            bandLabel: bandLabels.unset,
        };
    }

    const ratio = hoursUsed / intervalHours;
    const band = bandFor(ratio);
    const pct = Math.min(100, Math.round(ratio * 1000) / 10);
    const color = band === "overdue" ? "hsl(0 72% 42%)" : healthColor(Math.min(1, ratio));
    const label = `${formatHours(hoursUsed)} / ${formatHours(intervalHours)} h`;

    return { ratio, pct, hoursUsed, intervalHours, band, color, label, bandLabel: bandLabels[band] };
}
