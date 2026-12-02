import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { resolveEscalation } from "../../../services/billing.service";
import type { SessionRow } from "../../../services/session.types";

export function ResolveForm({ row: r, busy, submit }: { row: SessionRow; busy: boolean; submit: SubmitAction }) {
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                const action = (e.nativeEvent as SubmitEvent).submitter?.getAttribute("value");
                const end = String(f.get("end") || "");
                void submit(() =>
                    resolveEscalation(r.id, {
                        action,
                        revision: r.revision,
                        reason: f.get("reason") as string | null,
                        stoppedAt: end ? new Date(end).toISOString() : null,
                    })
                );
            }}
        >
            <label>
                Resolution reason
                <input name="reason" placeholder="Required for reject or correct" />
            </label>
            <label>
                Corrected stop (for corrections)
                <input type="datetime-local" name="end" step="1" />
            </label>
            <button type="submit" value="approve" className="primary" disabled={busy}>
                Approve
            </button>
            <button type="submit" value="correct" disabled={busy}>
                Correct stop
            </button>
            <button type="submit" value="reject" disabled={busy}>
                Reject
            </button>
        </form>
    );
}
