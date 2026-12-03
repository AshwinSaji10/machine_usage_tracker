export type QueueDateFilter = { preset: "all" | "today" | "week" } | { preset: "custom"; from: string; through: string };

const dayMs = 86_400_000;
const indiaOffsetMs = 330 * 60_000;
const indiaTimestamp = new Intl.DateTimeFormat("en-IN", {
    dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Kolkata",
});

export function queueTimestamp(value: string) {
    return indiaTimestamp.format(new Date(value));
}

export function queueDateRange(filter: QueueDateFilter, now = new Date()) {
    if (filter.preset === "all") return undefined;

    let from: number;
    let to: number;
    if (filter.preset === "custom") {
        from = Date.parse(`${filter.from}T00:00:00+05:30`);
        to = Date.parse(`${filter.through}T00:00:00+05:30`) + dayMs;
    } else {
        const indiaCalendar = new Date(now.getTime() + indiaOffsetMs);
        indiaCalendar.setUTCHours(0, 0, 0, 0);
        const today = indiaCalendar.getTime() - indiaOffsetMs;
        from = today;
        to = today + dayMs;
        if (filter.preset === "week") {
            const daysSinceMonday = (indiaCalendar.getUTCDay() + 6) % 7;
            from = today - daysSinceMonday * dayMs;
            to = from + 7 * dayMs;
        }
    }
    return { from: new Date(from).toISOString(), to: new Date(to).toISOString() };
}
