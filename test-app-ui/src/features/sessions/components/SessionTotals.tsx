import type { SessionRow } from "../../../services/session.types";

export function SessionTotals({ rows }: { rows: SessionRow[] }) {
    const totals = new Map<string, bigint>();
    for (const row of rows) {
        if (row.priced && row.status !== "rejected") {
            const key = row.status + " " + row.currency;
            totals.set(key, (totals.get(key) ?? 0n) + BigInt(row.amount.replace(".", "")));
        }
    }
    return (
        <div className="session-totals-inline" role="status">
            {[...totals].map(([key, amount]) => (
                <span key={key}>
                    {key}: {(amount / 100n).toString()}.{(amount % 100n).toString().padStart(2, "0")}
                </span>
            ))}
            {!rows.length && <span>No sessions in scope.</span>}
            {rows.length > 0 && totals.size === 0 && <span>{rows.length} sessions · no priced totals</span>}
        </div>
    );
}
