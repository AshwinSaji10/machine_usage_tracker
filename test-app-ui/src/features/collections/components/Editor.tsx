import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import { Icon } from "../../../components/Icon";
import { createRecord, deleteRecord, updateRecord } from "../../../services/collections.service";
import type { Collection, Document } from "../../../services/collections.service";

import { RecordInput } from "./RecordInput";
import { recordValues } from "../recordValues";
import type { ReferenceOptions } from "../types";

export type Action =
    | { kind: "record"; collection: Collection; record?: Document; options: ReferenceOptions }
    | { kind: "delete"; collection: Collection; record: Document };

export function Editor({ action, close, saved }: { action: Action; close: () => void; saved: () => void }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState("");
    useEffect(() => {
        const node = dialog.current!;
        node.showModal();
        return () => node.close();
    }, []);
    const title = action.kind === "delete" ? "Delete record" : action.record ? "Edit record" : "Add record";
    async function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (busy) return;
        const data = new FormData(event.currentTarget);
        setBusy(true);
        setError("");
        try {
            const name = action.collection.name;
            if (action.kind === "delete") {
                await deleteRecord(name, action.record._id);
            } else {
                const values = recordValues(action.collection, data);
                if (action.record) {
                    await updateRecord(name, action.record._id, values);
                } else {
                    await createRecord(name, values);
                }
            }
            saved();
        } catch (e) {
            setError(e instanceof Error ? e.message : "The request failed.");
            setBusy(false);
        }
    }
    return (
        <dialog
            ref={dialog}
            aria-labelledby="editor-title"
            onCancel={(e) => {
                e.preventDefault();
                if (!busy) close();
            }}
        >
            <form onSubmit={submit}>
                <header className="dialog-head">
                    <h2 id="editor-title">{title}</h2>
                    <button
                        type="button"
                        className="icon-button"
                        aria-label="Close"
                        disabled={busy}
                        onClick={close}
                    >
                        <Icon name="close" />
                    </button>
                </header>
                <div className="dialog-body">
                    {action.kind === "record" &&
                        action.collection.fields.map((field) => (
                            <RecordInput
                                key={field.name}
                                field={field}
                                record={action.record}
                                options={action.options}
                            />
                        ))}
                    {action.kind === "delete" && (
                        <p>
                            Permanently delete record <code>{action.record._id}</code> from{" "}
                            <strong>{action.collection.name}</strong>?
                        </p>
                    )}
                    {error && (
                        <p role="alert" className="error">
                            {error}
                        </p>
                    )}
                </div>
                <footer className="dialog-foot">
                    <button type="button" disabled={busy} onClick={close}>
                        Cancel
                    </button>
                    <button className={action.kind === "delete" ? "danger" : "primary"} disabled={busy}>
                        {busy ? "Saving…" : action.kind === "record" && action.record ? "Save changes" : title}
                    </button>
                </footer>
            </form>
        </dialog>
    );
}
