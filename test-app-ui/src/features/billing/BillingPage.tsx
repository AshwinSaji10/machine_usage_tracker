import { useState } from "react";
import { fetchBillingSessions } from "../../services/billing.service";
import type { Statement } from "../../services/billing.service";
import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { SessionCard } from "../sessions/components/SessionCard";
import { SessionFilters } from "../sessions/components/SessionFilters";
import { SessionTotals } from "../sessions/components/SessionTotals";
import { useSessionFilters } from "../sessions/useSessionFilters";
import { StatementForm } from "./components/StatementForm";

export default function BillingPage({ refreshAuth }: { refreshAuth: () => void }) {
    const { data, error, busy, submit } = useLiveWorkspace(fetchBillingSessions, refreshAuth);
    const [statement, setStatement] = useState<Statement | null>(null);
    const filters = useSessionFilters(data?.sessions ?? []);
    const asOf = data?.asOf ?? "";
    return (
        <>
            <DashboardHeading title="Client billing" asOf={asOf} error={error} />
            <SessionFilters
                {...filters}
                selectClient={(value) => {
                    filters.selectClient(value);
                    setStatement(null);
                }}
            />
            <SessionTotals rows={filters.visible} />
            <StatementForm
                client={filters.client}
                site={filters.site}
                busy={busy}
                submit={submit}
                statement={statement}
                setStatement={setStatement}
            />
            {filters.visible.map((row) => (
                <SessionCard key={row.id} row={row} asOf={asOf} />
            ))}
        </>
    );
}
