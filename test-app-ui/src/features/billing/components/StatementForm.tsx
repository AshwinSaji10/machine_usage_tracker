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
    return (
        <form
            className="work-card"
            onSubmit={(e) => {
                e.preventDefault();
                const values = new FormData(e.currentTarget);
                const from = new Date(String(values.get("from")) + "T00:00:00+05:30"),
                    to = new Date(Date.parse(String(values.get("to")) + "T00:00:00+05:30") + 86400000);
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
            <h2>Issue client statement</h2>
            <label>
                From (India time)
                <input type="date" name="from" required />
            </label>
            <label>
                Through (India time)
                <input type="date" name="to" required />
            </label>
            <button disabled={busy || !client || !!site}>Issue or retrieve statement</button>
            {statement && (
                <button type="button" onClick={() => exportCSV(statement)}>
                    Download CSV · {statement.currency}{" "}
                    {statement.amendments.at(-1)?.revisedTotal ?? statement.total}
                </button>
            )}
        </form>
    );
}
