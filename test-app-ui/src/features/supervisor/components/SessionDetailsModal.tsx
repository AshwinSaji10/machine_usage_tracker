import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { QueueDetails } from "./QueueDetails";

export function SessionDetailsModal({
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

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        if (!node.open) node.showModal();
    }, []);

    return createPortal(
        <dialog
            ref={dialog}
            className="scan-qr-modal session-details-modal"
            aria-labelledby="session-details-title"
            onClose={onClose}
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
        >
            <header className="dialog-head">
                <h2 id="session-details-title">Session details</h2>
                <button type="button" className="icon-button" aria-label="Close" onClick={onClose}>
                    Close
                </button>
            </header>
            <div className="dialog-body session-details-body">
                <p className="local-note">{title}</p>
                <QueueDetails id={id} busy={busy} submit={submit} refreshAuth={refreshAuth} />
            </div>
        </dialog>,
        document.body,
    );
}
