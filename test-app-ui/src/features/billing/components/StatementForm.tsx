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
    const [statement, setStatement] = useState<Statement | null>(null);
    const [error, setError] = useState("");
    const canIssue = clients.some((option) => option.id === client);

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
                    const values = new FormData(e.currentTarget);
                    const from = new Date(String(values.get("from")) + "T00:00:00+05:30");
                    const to = new Date(Date.parse(String(values.get("to")) + "T00:00:00+05:30") + 86400000);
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
                            <input type="date" name="from" required />
                        </label>
                        <label>
                            Through (India time)
                            <input type="date" name="to" required />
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
