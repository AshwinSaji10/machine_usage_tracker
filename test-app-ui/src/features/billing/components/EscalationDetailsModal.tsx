import { useCallback, useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import { useLiveWorkspace } from "../../../hooks/useLiveWorkspace";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { fetchBillingSession } from "../../../services/billing.service";
import { SessionCard } from "../../sessions/components/SessionCard";
import { SessionHistory } from "../../supervisor/components/SessionHistory";
import { ResolveForm } from "./ResolveForm";

export function EscalationDetailsModal({
    id,
    title,
    busy,
    submit,
    refreshAuth,
    onClose,
}: {
    id: string;
    title: string;
    busy: boolean;
    submit: SubmitAction;
    refreshAuth: () => void;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const load = useCallback((signal: AbortSignal) => fetchBillingSession(id, signal), [id]);
    const { data, error, receivedAt } = useLiveWorkspace(load, refreshAuth);

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        if (!node.open) node.showModal();
    }, []);

    return createPortal(
        <dialog
            ref={dialog}
            className="scan-qr-modal session-details-modal"
            aria-labelledby="escalation-details-title"
            onClose={onClose}
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
        >
            <header className="dialog-head">
                <h2 id="escalation-details-title">Escalated session</h2>
                <button type="button" className="icon-button" aria-label="Close" onClick={onClose}>
                    Close
                </button>
            </header>
            <div className="dialog-body session-details-body">
                <p className="local-note">{title}</p>
                {error && <p role="alert">{error}</p>}
                {!error && !data && <p role="status">Loading session…</p>}
                {data && (
                    <SessionCard row={data} asOf={receivedAt} history={<SessionHistory row={data} />}>
                        {data.stoppedAt && data.status !== "rejected" && (
                            <ResolveForm key={data.revision} row={data} submit={submit} busy={busy} />
                        )}
                    </SessionCard>
                )}
            </div>
        </dialog>,
        document.body,
    );
}
