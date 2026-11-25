import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { reviewSession } from "../../../services/supervisor.service";
import type { SessionRow } from "../../../services/session.types";

export function ReviewForm({ row: r, busy, submit }: { row: SessionRow; busy: boolean; submit: SubmitAction }) {
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                const action = (e.nativeEvent as SubmitEvent).submitter?.getAttribute("value");
                const end = String(f.get("end") || "");
                void submit(() =>
                    reviewSession(r.id, {
                        action,
                        revision: r.revision,
                        reason: f.get("reason") as string | null,
                        stoppedAt: end ? new Date(end).toISOString() : null,
                    })
                );
            }}
        >
            <label>
                Review reason
                <input name="reason" />
            </label>
            <label>
                Corrected stop (for corrections)
                <input type="datetime-local" name="end" step="1" />
            </label>
            {r.status !== "approved" && (
                <button value="approve" disabled={busy}>
                    Approve
                </button>
            )}
            <button value="correct" disabled={busy}>
                Correct stop
            </button>
            {r.status !== "approved" && (
                <button value="reject" disabled={busy}>
                    Reject
                </button>
            )}
        </form>
    );
}
