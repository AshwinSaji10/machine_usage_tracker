import { useEffect, useRef, useState, type Dispatch, type SetStateAction } from "react";
import { createPortal } from "react-dom";
import { Icon } from "../../../components/Icon";
import { maxServiceImages, recordService } from "../../../services/maintenance.service";
import { compressImage } from "../compressImage";
import {
    revokeAttachment,
    revokeAttachments,
    type ServiceAttachment,
} from "../serviceAttachments";

export function RecordServiceModal({
    machineId,
    machineName,
    busy,
    attachments,
    onAttachmentsChange,
    onClose,
    onSaved,
}: {
    machineId: string;
    machineName: string;
    busy: boolean;
    attachments: ServiceAttachment[];
    onAttachmentsChange: Dispatch<SetStateAction<ServiceAttachment[]>>;
    onClose: () => void;
    onSaved: () => Promise<void> | void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const fileInput = useRef<HTMLInputElement>(null);
    const [notes, setNotes] = useState("");
    const [error, setError] = useState("");
    const [saving, setSaving] = useState(false);

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        if (!node.open) node.showModal();
        return () => {
            if (node.open) node.close();
        };
    }, []);

    function addFiles(files: File[]) {
        if (!files.length) return;
        setError("");

        const picked = files.filter((file) => !file.type || file.type.startsWith("image/"));
        if (!picked.length) {
            setError("Evidence files must be images.");
            return;
        }

        const room = maxServiceImages - attachments.length;
        if (room <= 0) {
            setError(`At most ${maxServiceImages} images are allowed.`);
            return;
        }
        if (picked.length > room) {
            setError(`Only ${maxServiceImages} images can be attached. Extra files were skipped.`);
        }

        const staged: ServiceAttachment[] = picked.slice(0, room).map((file, index) => ({
            id: `${Date.now()}-${index}-${Math.random().toString(36).slice(2, 8)}`,
            previewUrl: URL.createObjectURL(file),
            blob: file,
            name: file.name || `Photo ${attachments.length + index + 1}`,
        }));
        onAttachmentsChange((current) => [...current, ...staged].slice(0, maxServiceImages));
    }

    function removeAttachment(id: string) {
        onAttachmentsChange((current) => {
            const target = current.find((item) => item.id === id);
            if (target) revokeAttachment(target);
            return current.filter((item) => item.id !== id);
        });
    }

    const canAdd = attachments.length < maxServiceImages && !saving && !busy;

    return createPortal(
        <dialog
            ref={dialog}
            className="scan-qr-modal record-service-modal"
            aria-labelledby="record-service-title"
            onCancel={(event) => {
                // File picker dismissal also emits cancel on <dialog>. Never auto-close here.
                event.preventDefault();
            }}
        >
            <header className="dialog-head">
                <h2 id="record-service-title">Record service</h2>
                <button type="button" className="icon-button" aria-label="Close" onClick={onClose}>
                    <Icon name="close" />
                </button>
            </header>
            <form
                className="service-record-form"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (saving || busy) return;
                    setSaving(true);
                    setError("");
                    void (async () => {
                        try {
                            const uploads: Blob[] = [];
                            for (const item of attachments) {
                                try {
                                    uploads.push(await compressImage(item.blob as File));
                                } catch {
                                    uploads.push(item.blob);
                                }
                            }
                            await recordService(machineId, notes, uploads);
                            onAttachmentsChange((current) => {
                                revokeAttachments(current);
                                return [];
                            });
                            await onSaved();
                            onClose();
                        } catch (err) {
                            setError(err instanceof Error ? err.message : "Could not record service.");
                        } finally {
                            setSaving(false);
                        }
                    })();
                }}
            >
                <div className="dialog-body">
                    <p className="local-note">{machineName}</p>
                    <label className="service-notes-field">
                        Service completion log
                        <span className="local-note">
                            Recording service resets the hours-since-service counter for this machine.
                        </span>
                        <textarea
                            name="notes"
                            required
                            rows={3}
                            value={notes}
                            placeholder="What was performed?"
                            onChange={(event) => setNotes(event.target.value)}
                        />
                    </label>
                    <div className="service-evidence">
                        <div className="service-evidence-head">
                            <span>
                                Photo evidence{" "}
                                <span className="local-note">
                                    (optional, {attachments.length}/{maxServiceImages})
                                </span>
                            </span>
                            <button
                                type="button"
                                className="attach-files-button"
                                disabled={!canAdd}
                                onClick={() => fileInput.current?.click()}
                            >
                                <Icon name="image" size={16} />
                                Attach photos
                            </button>
                            <input
                                ref={fileInput}
                                type="file"
                                accept="image/*"
                                multiple
                                disabled={!canAdd}
                                className="visually-hidden-file"
                                onChange={(event) => {
                                    // Copy first: input.files is a live FileList cleared by value = "".
                                    const files = Array.from(event.target.files ?? []);
                                    event.target.value = "";
                                    addFiles(files);
                                }}
                            />
                        </div>
                        {attachments.length > 0 ? (
                            <ul className="service-attachment-grid" aria-label="Attached photos">
                                {attachments.map((item, index) => (
                                    <li key={item.id} className="service-attachment">
                                        <img src={item.previewUrl} alt={item.name} />
                                        <span className="service-attachment-name">
                                            {item.name || `Photo ${index + 1}`}
                                        </span>
                                        <button
                                            type="button"
                                            className="service-attachment-remove"
                                            aria-label={`Remove ${item.name || `photo ${index + 1}`}`}
                                            onClick={() => removeAttachment(item.id)}
                                        >
                                            <Icon name="close" size={14} />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <p className="local-note service-evidence-empty">No photos attached yet.</p>
                        )}
                    </div>
                    {error && <p role="alert">{error}</p>}
                </div>
                <footer className="dialog-foot">
                    <button type="button" onClick={onClose} disabled={saving}>
                        Cancel
                    </button>
                    <button type="submit" className="primary" disabled={saving || busy || !notes.trim()}>
                        {saving ? "Saving…" : "Record service"}
                    </button>
                </footer>
            </form>
        </dialog>,
        document.body,
    );
}
