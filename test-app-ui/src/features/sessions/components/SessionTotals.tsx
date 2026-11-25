import { WorkCard } from "../../../components/WorkCard";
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
        <WorkCard>
            {[...totals].map(([key, amount]) => (
                <p key={key}>
                    {key}: {(amount / 100n).toString()}.{(amount % 100n).toString().padStart(2, "0")}
                </p>
            ))}
            {!rows.length && <p>No sessions in scope.</p>}
        </WorkCard>
    );
}
