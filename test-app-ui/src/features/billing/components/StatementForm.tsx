import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { issueStatement } from "../../../services/billing.service";
import type { Statement } from "../../../services/billing.service";
import { exportCSV } from "../exportStatement";

export function StatementForm({
    client,
    site,
    busy,
    submit,
    statement,
    setStatement,
}: {
    client: string;
    site: string;
    busy: boolean;
    submit: SubmitAction;
    statement: Statement | null;
    setStatement: (statement: Statement) => void;
}) {
    const [open, setOpen] = useState(false);

    return (
        <>
            <button type="button" className="billing-statement-open" onClick={() => setOpen(true)}>
                Issue client statement
            </button>
            {open && (
                <IssueStatementModal
                    client={client}
                    site={site}
                    busy={busy}
                    submit={submit}
                    statement={statement}
                    setStatement={setStatement}
                    onClose={() => setOpen(false)}
                />
            )}
        </>
    );
}

function IssueStatementModal({
    client,
    site,
    busy,
    submit,
    statement,
    setStatement,
    onClose,
}: {
    client: string;
    site: string;
    busy: boolean;
    submit: SubmitAction;
    statement: Statement | null;
    setStatement: (statement: Statement) => void;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const canIssue = !!client && !site;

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
                    if (!canIssue) return;
                    const values = new FormData(e.currentTarget);
                    const from = new Date(String(values.get("from")) + "T00:00:00+05:30");
                    const to = new Date(Date.parse(String(values.get("to")) + "T00:00:00+05:30") + 86400000);
                    void submit(async () =>
                        setStatement(
                            await issueStatement({
                                clientId: client,
                                from,
                                to,
                            })
                        )
                    );
                }}
            >
                <div className="dialog-body">
                    <div className="billing-statement-fields">
                        <label>
                            From (India time)
                            <input type="date" name="from" required />
                        </label>
                        <label>
                            Through (India time)
                            <input type="date" name="to" required />
                        </label>
                    </div>
                    {!client && <p className="local-note">Select a client before issuing a statement.</p>}
                    {!!site && <p className="local-note">Clear the site filter to issue a client-wide statement.</p>}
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
