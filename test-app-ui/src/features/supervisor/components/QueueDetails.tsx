import { useCallback } from "react";
import { useLiveWorkspace } from "../../../hooks/useLiveWorkspace";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { fetchSession, fetchTotals } from "../../../services/supervisor.service";
import { SessionCard } from "../../sessions/components/SessionCard";
import { ReviewForm } from "./ReviewForm";
import { SessionHistory } from "./SessionHistory";

export function QueueDetails({ id, busy, submit, refreshAuth }: {
    id: string;
    busy: boolean;
    submit: SubmitAction;
    refreshAuth: () => void;
}) {
    const load = useCallback((signal: AbortSignal) => fetchSession(id, signal), [id]);
    const { data, error, receivedAt } = useLiveWorkspace(load, refreshAuth);
    if (error) return <p role="alert">{error}</p>;
    if (!data) return <p role="status">Loading session…</p>;
    return (
        <SessionCard row={data} asOf={receivedAt} deviceEvent={false} statusBadge history={<SessionHistory row={data} />}>
            {data.stoppedAt && data.status !== "rejected" &&
                <ReviewForm key={data.revision} row={data} submit={submit} busy={busy} />}
        </SessionCard>
    );
}

export function FinancialSummary({ client, site, refreshAuth }: {
    client: string;
    site: string;
    refreshAuth: () => void;
}) {
    const load = useCallback((signal: AbortSignal) => fetchTotals(client, site, signal), [client, site]);
    const { data, error } = useLiveWorkspace(load, refreshAuth);
    if (error) return <p role="alert">{error}</p>;
    if (!data) return <p role="status">Loading totals…</p>;
    if (!data.length) return <p>No priced sessions for these filters.</p>;
    return <dl>{data.map((total) => (
        <div key={total.status + total.currency}><dt>{total.status}</dt><dd>{total.currency} {total.amount}</dd></div>
    ))}</dl>;
}
