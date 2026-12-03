import { useCallback, useState } from "react";
import { DashboardHeading } from "../../components/DashboardHeading";
import { useLiveWorkspace } from "../../hooks/useLiveWorkspace";
import { fetchQueue, fetchSupervisorScope, queueLabels } from "../../services/supervisor.service";
import type { QueueGroup, QueueQuery, SupervisorScope } from "../../services/supervisor.service";
import { QueueDateFilters } from "./components/QueueDateFilters";
import { FinancialSummary } from "./components/QueueDetails";
import { ReviewQueue } from "./components/ReviewQueue";
import type { ApprovalNotice } from "./components/ReviewQueue";
import { queueDateRange } from "./queueDates";
import type { QueueDateFilter } from "./queueDates";
import "./supervisor.css";

const groups = Object.keys(queueLabels) as QueueGroup[];
const allDates: QueueDateFilter = { preset: "all" };
type QueueSelection = Omit<QueueQuery, "from" | "to">;
const emptyMessage = {
    exceptions: "No exceptions",
    ready: "No sessions ready to approve",
    running: "No running sessions",
    reviewed: "No reviewed sessions",
};

export default function SupervisorPage({ refreshAuth, active = true }: { refreshAuth: () => void; active?: boolean }) {
    const [selection, setSelection] = useState<QueueSelection>({ group: "running", page: 1, client: "", site: "" });
    const [dateFilters, setDateFilters] = useState({ ready: allDates, reviewed: allDates, exceptions: allDates });
    const [notice, setNotice] = useState<ApprovalNotice | null>(null);
    const [showTotals, setShowTotals] = useState(false);
    const { data: scope, error: scopeError } = useLiveWorkspace(fetchSupervisorScope, refreshAuth, active, "focus-and-reconnect");
    const { clients, client, sites, site } = reviewScope(scope, selection);
    const { group, page: pageNumber } = selection;
    const dateFilter = group === "running" ? allDates : dateFilters[group];
    const load = useCallback(async (signal: AbortSignal) => {
        const { client, site } = reviewScope(scope, selection);
        const page = await fetchQueue({ ...selection, client, site, ...queueDateRange(dateFilter) }, signal);
        return { page, selection, dateFilter, client, site };
    }, [scope, selection, dateFilter]);
    const { data, busy, error, submit } = useLiveWorkspace(load, refreshAuth, active && Boolean(scope));
    const sameScope = data?.client === client && data.site === site;
    const page = sameScope && data.selection === selection && data.dateFilter === dateFilter ? data.page : undefined;
    const counts = sameScope ? data.page.counts : undefined;
    const count = page?.filteredCount ?? 0;
    const pages = page ? Math.max(1, Math.ceil(count / page.pageSize)) : 1;
    if (page && pageNumber > pages) setSelection({ ...selection, page: pages });

    function change(updates: Partial<QueueSelection>) {
        setNotice(null);
        setSelection(previous => ({ ...previous, page: 1, ...updates }));
    }

    function changeDate(filter: QueueDateFilter) {
        const group = selection.group;
        if (group === "running") return;
        setDateFilters(previous => ({ ...previous, [group]: filter }));
        change({});
    }

    const filtered = dateFilter.preset !== "all";
    const showRows = !!page && count > 0 && pageNumber <= pages;

    return (
        <section className="workspace-panel supervisor">
            <div className="workspace-chrome supervisor-chrome">
                <DashboardHeading title="Session review" asOf={page?.asOf ?? ""} error={scopeError || error} />
                {scope && <fieldset className="session-filters supervisor-scope" disabled={busy} aria-label="Review scope">
                    {clients.length > 1 ? <label>Client
                        <select value={client} onChange={event => change({ client: event.target.value, site: "" })}>
                            <option value="">All assigned clients</option>
                            {clients.map(item => <option value={item.id} key={item.id}>{item.name}</option>)}
                        </select>
                    </label> : <div className="scope-value"><span>Client</span><strong>{clients[0]?.name ?? "No assigned client"}</strong></div>}
                    {sites.length > 1 ? <label>Site
                        <select value={site} onChange={event => change({ site: event.target.value })}>
                            <option value="">All assigned sites</option>
                            {sites.map(item => {
                                const clientName = clients.length > 1 && !client
                                    ? clients.find(entry => entry.id === item.clientId)?.name : undefined;
                                return <option value={item.id} key={item.id}>
                                    {clientName ? `${item.name} · ${clientName}` : item.name}
                                </option>;
                            })}
                        </select>
                    </label> : <div className="scope-value"><span>Site</span><strong>{sites[0]?.name ?? "No assigned site"}</strong></div>}
                </fieldset>}
                <nav className="queue-tabs" aria-label="Review queues">
                    {groups.map(tab => <button key={tab} type="button" aria-pressed={group === tab}
                        disabled={busy} onClick={() => { if (tab !== group) change({ group: tab }); }}>
                        {queueLabels[tab]} <span>{counts?.[tab] ?? "…"}</span>
                    </button>)}
                </nav>
                {group !== "running" && <QueueDateFilters key={group}
                    value={dateFilter} onChange={changeDate} busy={busy} />}
                {notice && <div role="status" className="queue-notice"><strong>{notice.message}</strong>
                    {!!notice.skipped?.length && <ul>{notice.skipped.map(text => <li key={text}>{text}</li>)}</ul>}
                </div>}
            </div>
            <section className="queue-panel queue-panel-body" aria-label={queueLabels[group]} aria-busy={!page && !error && !scopeError}>
                <div className="queue-panel-head">
                    {!page && !error && !scopeError && <p role="status">Loading sessions…</p>}
                    {page && filtered && count > 0 && <p className="queue-result-count">{count} matching {count === 1 ? "session" : "sessions"}</p>}
                    {page && count === 0 && <div className="queue-empty">
                        <p>{emptyMessage[group]}{filtered ? " in this date range" : ""}.</p>
                        {group === "exceptions" && <button onClick={() => change({ group: "ready" })}>View ready to approve</button>}
                    </div>}
                </div>
                {showRows && (
                    <div className="tile-scroll">
                        <ReviewQueue key={JSON.stringify([group, pageNumber, client, site, dateFilter])} rows={page!.rows} group={group} asOf={page!.asOf}
                            busy={busy} submit={submit} notify={setNotice} refreshAuth={refreshAuth} />
                    </div>
                )}
                {showRows && pages > 1 && (
                    <div className="queue-pages" aria-label="Session pages">
                        <button disabled={busy || pageNumber === 1} onClick={() => change({ page: pageNumber - 1 })}>Previous</button>
                        <span>Page {pageNumber} of {pages}</span>
                        <button disabled={busy || pageNumber === pages} onClick={() => change({ page: pageNumber + 1 })}>Next</button>
                    </div>
                )}
            </section>
            <details className="queue-finances" onToggle={e => setShowTotals(e.currentTarget.open)}>
                <summary>Financial summary <span>All dates</span></summary>
                {showTotals && active && scope && <FinancialSummary key={`${client}:${site}`} client={client} site={site} refreshAuth={refreshAuth} />}
            </details>
        </section>
    );
}

function reviewScope(scope: SupervisorScope | undefined, selection: QueueSelection) {
    const clients = scope?.clients ?? [];
    const client = selectedScope(clients, selection.client);
    const sites = scope?.sites.filter(item => !client || item.clientId === client) ?? [];
    const site = selectedScope(sites, selection.site);
    return { clients, client, sites, site };
}

function selectedScope(items: { id: string }[], current: string) {
    if (items.length === 1) return items[0].id;
    return items.some(item => item.id === current) ? current : "";
}
