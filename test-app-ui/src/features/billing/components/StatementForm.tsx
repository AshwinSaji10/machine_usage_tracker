import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { issueStatement } from "../../../services/billing.service";
import type { BillingClient, Statement } from "../../../services/billing.service";
import { exportCSV } from "../exportStatement";

export function StatementForm({
    clients,
    busy,
    submit,
}: {
    clients: BillingClient[];
    busy: boolean;
    submit: SubmitAction;
}) {
    const [open, setOpen] = useState(false);

    return (
        <>
            <button type="button" className="billing-statement-open" disabled={!clients.length} onClick={() => setOpen(true)}>
                Issue client statement
            </button>
            {open && (
                <IssueStatementModal
                    clients={clients}
                    busy={busy}
                    submit={submit}
                    onClose={() => setOpen(false)}
                />
            )}
        </>
    );
}

function IssueStatementModal({
    clients,
    busy,
    submit,
    onClose,
}: {
    clients: BillingClient[];
    busy: boolean;
    submit: SubmitAction;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [client, setClient] = useState("");
    const [fromDate, setFromDate] = useState("");
    const [throughDate, setThroughDate] = useState("");
    const [statement, setStatement] = useState<Statement | null>(null);
    const [error, setError] = useState("");
    const fromTime = indiaMidnight(fromDate);
    const throughTime = indiaMidnight(throughDate);
    const hasFrom = Number.isFinite(fromTime);
    const reversed = throughTime < fromTime;
    const canIssue = clients.some((option) => option.id === client)
        && hasFrom && Number.isFinite(throughTime) && !reversed;

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        if (!node.open) node.showModal();
    }, []);

    return createPortal(
        <dialog
            ref={dialog}
            className="scan-qr-modal billing-statement-modal"
            onClose={onClose}
            onCancel={(e) => {
                e.preventDefault();
                onClose();
            }}
        >
            <header className="dialog-head">
                <h2>Issue client statement</h2>
                <button type="button" className="icon-button" aria-label="Close" onClick={onClose}>
                    Close
                </button>
            </header>
            <form
                className="billing-statement-form"
                onSubmit={(e) => {
                    e.preventDefault();
                    if (!canIssue || busy) return;
                    setStatement(null);
                    setError("");
                    const from = new Date(fromTime);
                    const to = new Date(throughTime + 86400000);
                    void submit(async () => {
                        try {
                            setStatement(await issueStatement({ clientId: client, from, to }));
                        } catch (err) {
                            setError(err instanceof Error ? err.message : "Could not issue the statement.");
                        }
                    });
                }}
            >
                <div className="dialog-body">
                    <fieldset className="billing-statement-fields" disabled={busy} onChange={() => {
                        setStatement(null);
                        setError("");
                    }}>
                        <label>
                            Client
                            <select required value={client} onChange={(event) => setClient(event.target.value)}>
                                <option value="">Select a client</option>
                                {clients.map((option) => <option key={option.id} value={option.id}>{option.name}</option>)}
                            </select>
                        </label>
                        <label>
                            From (India time)
                            <input type="date" name="from" required value={fromDate} onChange={(event) => {
                                const value = event.target.value;
                                setFromDate(value);
                                const nextFrom = indiaMidnight(value);
                                if (!Number.isFinite(nextFrom) || throughTime < nextFrom) setThroughDate("");
                            }} />
                        </label>
                        <label>
                            Through (India time)
                            <input
                                type="date"
                                name="to"
                                required
                                disabled={!hasFrom}
                                min={hasFrom ? fromDate : undefined}
                                value={throughDate}
                                aria-invalid={reversed || undefined}
                                aria-describedby={!hasFrom || reversed ? "statement-through-hint" : undefined}
                                onChange={(event) => setThroughDate(event.target.value)}
                            />
                            {!hasFrom && <small id="statement-through-hint">Select a From date first.</small>}
                            {reversed && <small id="statement-through-hint" role="alert">Through must be on or after From.</small>}
                        </label>
                    </fieldset>
                    {error && <p role="alert">{error}</p>}
                    {statement && (
                        <p className="local-note">
                            Statement ready · {statement.currency}{" "}
                            {statement.amendments.at(-1)?.revisedTotal ?? statement.total}
                        </p>
                    )}
                </div>
                <footer className="dialog-foot">
                    {statement && (
                        <button type="button" onClick={() => exportCSV(statement)}>
                            Download CSV
                        </button>
                    )}
                    <button type="submit" className="primary" disabled={busy || !canIssue}>
                        Issue or retrieve statement
                    </button>
                </footer>
            </form>
        </dialog>,
        document.body,
    );
}

function indiaMidnight(date: string) {
    return Date.parse(date + "T00:00:00+05:30");
}
