import { useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "../../../components/Icon";
import type { Machine } from "../../../services/operator.service";
import { normalizeAssetCode } from "../parseAssetCode";

export function MachineListModal({
    ml,
    catalog,
    onSelect,
    onClose,
}: {
    ml: boolean;
    catalog: Machine[];
    onSelect: (machine: Machine) => void;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [query, setQuery] = useState("");
    const filtered = useMemo(() => {
        const needle = normalizeAssetCode(query);
        const words = query.trim().toLowerCase();
        if (!words) return catalog;
        return catalog.filter((machine) => {
            const hay = `${machine.name} ${machine.assetCode} ${machine.siteName ?? ""} ${machine.clientName ?? ""}`.toLowerCase();
            return hay.includes(words) || (needle !== "" && normalizeAssetCode(machine.assetCode).includes(needle));
        });
    }, [catalog, query]);

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        node.showModal();
        return () => node.close();
    }, []);

    return (
        <dialog
            ref={dialog}
            className="scan-qr-modal"
            aria-labelledby="machine-list-title"
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
        >
            <header className="dialog-head">
                <h2 id="machine-list-title">{ml ? "മെഷീൻ തിരഞ്ഞെടുക്കുക" : "Choose a machine"}</h2>
                <button type="button" className="icon-button" aria-label={ml ? "അടയ്ക്കുക" : "Close"} onClick={onClose}>
                    <Icon name="close" />
                </button>
            </header>
            <div className="dialog-body">
                <label>
                    {ml ? "തിരയുക" : "Search"}
                    <input
                        type="search"
                        value={query}
                        autoFocus
                        placeholder={ml ? "പേര് അല്ലെങ്കിൽ കോഡ്" : "Name or asset code"}
                        onChange={(event) => setQuery(event.target.value)}
                    />
                </label>
                {filtered.length === 0 ? (
                    <p role="status">{ml ? "മെഷീനുകളൊന്നുമില്ല." : "No machines match."}</p>
                ) : (
                    <ul className="machine-picker-list">
                        {filtered.map((machine) => (
                            <li key={machine.id}>
                                <button type="button" onClick={() => onSelect(machine)}>
                                    <strong>{machine.name}</strong>
                                    <span>
                                        {machine.assetCode}
                                        {machine.siteName ? ` · ${machine.siteName}` : ""}
                                    </span>
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
            <footer className="dialog-foot">
                <button type="button" onClick={onClose}>
                    {ml ? "റദ്ദാക്കുക" : "Cancel"}
                </button>
            </footer>
        </dialog>
    );
}
