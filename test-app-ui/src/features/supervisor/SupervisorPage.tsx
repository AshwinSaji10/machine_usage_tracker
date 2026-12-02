import { useCallback, useState } from "react";
import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { fetchQueue, queueLabels } from "../../services/supervisor.service";
import type { QueueGroup, QueueQuery } from "../../services/supervisor.service";
import { SessionFilters } from "../sessions/components/SessionFilters";
import { FinancialSummary } from "./components/QueueDetails";
import { ReviewQueue } from "./components/ReviewQueue";
import type { ApprovalNotice } from "./components/ReviewQueue";
import "./supervisor.css";

const groups = Object.keys(queueLabels) as QueueGroup[];
const emptyMessage = {
    exceptions: "No exceptions",
    ready: "No sessions ready to approve",
    running: "No running sessions without warnings",
    reviewed: "No reviewed sessions",
};

export default function SupervisorPage({ refreshAuth, active = true }: { refreshAuth: () => void; active?: boolean }) {
    const [query, setQuery] = useState<QueueQuery>({ group: "exceptions", page: 1, client: "", site: "" });
    const [notice, setNotice] = useState<ApprovalNotice | null>(null);
    const [showTotals, setShowTotals] = useState(false);
    const load = useCallback(async (signal: AbortSignal) => ({
        page: await fetchQueue(query, signal), query,
    }), [query]);
    const { data, busy, error, submit } = useLiveWorkspace(load, refreshAuth, active);
    const page = data?.query === query ? data.page : undefined;
    const count = page?.counts[query.group] ?? 0;
    const pages = page ? Math.max(1, Math.ceil(count / page.pageSize)) : 1;
    if (page && query.page > pages) setQuery({ ...query, page: pages });

    function change(updates: Partial<QueueQuery>) {
        setNotice(null);
        setQuery(previous => ({ ...previous, page: 1, ...updates }));
    }

    const currentFilters = data?.page;
    const showRows = !!page && count > 0 && query.page <= pages;

    return (
        <section className="workspace-panel supervisor">
            <div className="workspace-chrome supervisor-chrome">
                <DashboardHeading title="Session review" asOf={page?.asOf ?? currentFilters?.asOf ?? ""} error={error} />
                <fieldset className="session-filters" disabled={busy} aria-label="Filter sessions">
                    <SessionFilters client={query.client} site={query.site}
                        clients={new Map(currentFilters?.clients.map(item => [item.id, item.name]))}
                        sites={new Map(currentFilters?.sites.map(item => [item.id, item.name]))}
                        selectClient={client => change({ client, site: "" })} selectSite={site => change({ site })} />
                </fieldset>
                <nav className="queue-tabs" aria-label="Review queues">
                    {groups.map(group => <button key={group} aria-pressed={query.group === group}
                        disabled={busy} onClick={() => { if (group !== query.group) change({ group }); }}>
                        {queueLabels[group]} <span>{page?.counts[group] ?? "…"}</span>
                    </button>)}
                </nav>
                {notice && <div role="status" className="queue-notice"><strong>{notice.message}</strong>
                    {!!notice.skipped?.length && <ul>{notice.skipped.map(text => <li key={text}>{text}</li>)}</ul>}
                </div>}
            </div>
            <section className="queue-panel queue-panel-body" aria-label={queueLabels[query.group]} aria-busy={!page && !error}>
                <div className="queue-panel-head">
                    <h2>{queueLabels[query.group]}</h2>
                    {!page && !error && <p role="status">Loading sessions…</p>}
                    {page && count === 0 && <div className="queue-empty">
                        <p>{emptyMessage[query.group]}.</p>
                        {query.group === "exceptions" && <button onClick={() => change({ group: "ready" })}>View ready to approve</button>}
                    </div>}
                </div>
                {showRows && (
                    <div className="tile-scroll">
                        <ReviewQueue key={JSON.stringify(query)} rows={page!.rows} group={query.group} asOf={page!.asOf}
                            busy={busy} submit={submit} notify={setNotice} refreshAuth={refreshAuth} />
                    </div>
                )}
                {showRows && pages > 1 && (
                    <div className="queue-pages" aria-label="Session pages">
                        <button disabled={busy || query.page === 1} onClick={() => change({ page: query.page - 1 })}>Previous</button>
                        <span>Page {query.page} of {pages}</span>
                        <button disabled={busy || query.page === pages} onClick={() => change({ page: query.page + 1 })}>Next</button>
                    </div>
                )}
            </section>
            <details className="queue-finances" onToggle={e => setShowTotals(e.currentTarget.open)}>
                <summary>Financial summary</summary>
                {showTotals && <FinancialSummary key={query.client + query.site} client={query.client} site={query.site} refreshAuth={refreshAuth} />}
            </details>
        </section>
    );
}
