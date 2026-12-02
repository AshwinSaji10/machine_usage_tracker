import { useEffect, useRef, useState } from "react";
import { Icon } from "../../../components/Icon";
import { stamp } from "../../../lib/time";
import { fetchServiceHistory, type ServiceRecord } from "../../../services/maintenance.service";

const pageSize = 10;

export function ServiceHistoryModal({
    machineId,
    machineName,
    onClose,
}: {
    machineId: string;
    machineName: string;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [rows, setRows] = useState<ServiceRecord[]>();
    const [error, setError] = useState("");
    const [page, setPage] = useState(0);

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        node.showModal();
        return () => node.close();
    }, []);

    useEffect(() => {
        const controller = new AbortController();
        setRows(undefined);
        setError("");
        setPage(0);
        void fetchServiceHistory(machineId, controller.signal)
            .then(setRows)
            .catch((err) => {
                if (!controller.signal.aborted) {
                    setError(err instanceof Error ? err.message : "Could not load service history.");
                }
            });
        return () => controller.abort();
    }, [machineId]);

    const pages = Math.max(1, Math.ceil((rows?.length ?? 0) / pageSize));
    const current = Math.min(page, pages - 1);
    const pageRows = rows?.slice(current * pageSize, current * pageSize + pageSize) ?? [];

    return (
        <dialog
            ref={dialog}
            className="scan-qr-modal"
            aria-labelledby="service-history-title"
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
        >
            <header className="dialog-head">
                <h2 id="service-history-title">Service history</h2>
                <button type="button" className="icon-button" aria-label="Close" onClick={onClose}>
                    <Icon name="close" />
                </button>
            </header>
            <div className="dialog-body">
                <p className="local-note">{machineName}</p>
                {error && <p role="alert">{error}</p>}
                {!error && !rows && <p role="status">Loading history…</p>}
                {!error && rows && rows.length === 0 && <p>No service history yet.</p>}
                {!error && rows && rows.length > 0 && (
                    <>
                        <ul className="service-history service-history-scroll">
                            {pageRows.map((row) => (
                                <li key={row.id}>
                                    <strong>{stamp(row.servicedAt)}</strong>
                                    <span>{row.servicedByName || row.servicedBy}</span>
                                    <p>{row.notes}</p>
                                    {row.imageUrls && row.imageUrls.length > 0 && (
                                        <ul className="service-evidence-thumbs">
                                            {row.imageUrls.map((url) => (
                                                <li key={url}>
                                                    <a href={url} target="_blank" rel="noreferrer">
                                                        <img src={url} alt="Service evidence" />
                                                    </a>
                                                </li>
                                            ))}
                                        </ul>
                                    )}
                                </li>
                            ))}
                        </ul>
                        {pages > 1 && (
                            <div className="queue-pages" aria-label="Service history pages">
                                <button type="button" disabled={current === 0} onClick={() => setPage(current - 1)}>
                                    Newer
                                </button>
                                <span>
                                    Page {current + 1} of {pages}
                                </span>
                                <button
                                    type="button"
                                    disabled={current + 1 === pages}
                                    onClick={() => setPage(current + 1)}
                                >
                                    Older
                                </button>
                            </div>
                        )}
                    </>
                )}
            </div>
            <footer className="dialog-foot">
                <button type="button" onClick={onClose}>
                    Close
                </button>
            </footer>
        </dialog>
    );
}
