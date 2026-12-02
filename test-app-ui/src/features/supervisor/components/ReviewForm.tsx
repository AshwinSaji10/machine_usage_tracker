import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { reviewSession } from "../../../services/supervisor.service";
import type { SessionRow } from "../../../services/session.types";

export function ReviewForm({ row: r, busy, submit }: { row: SessionRow; busy: boolean; submit: SubmitAction }) {
    const escalated = r.flags.includes("escalated");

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
                <input name="reason" placeholder="Required for reject, correct, or escalate" />
            </label>
            <label>
                Corrected stop (for corrections)
                <input type="datetime-local" name="end" step="1" />
            </label>
            {escalated && <p className="local-note">Escalated to billing. Waiting for billing admin resolution.</p>}
            {r.status !== "approved" && !escalated && (
                <button type="submit" value="approve" disabled={busy}>
                    Approve
                </button>
            )}
            {!escalated && (
                <button type="submit" value="correct" disabled={busy}>
                    Correct stop
                </button>
            )}
            {r.status !== "approved" && !escalated && (
                <button type="submit" value="reject" disabled={busy}>
                    Reject
                </button>
            )}
            {r.status !== "approved" && r.status !== "rejected" && !escalated && (
                <button type="submit" value="escalate" disabled={busy}>
                    Escalate to billing
                </button>
            )}
        </form>
    );
}
