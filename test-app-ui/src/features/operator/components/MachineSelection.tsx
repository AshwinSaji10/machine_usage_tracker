import { useCallback, useState } from "react";
import type { Language } from "../../../auth/session";
import { fetchMachineByCode, type Machine } from "../../../services/operator.service";
import { findByAssetCode, parseAssetCode } from "../parseAssetCode";
import { MachineListModal } from "./MachineListModal";
import { ScanQrModal } from "./ScanQrModal";
import { SlideToConfirm } from "./SlideToConfirm";

export function MachineSelection({
    userId,
    catalog,
    catalogState,
    selected,
    onSelect,
    ready,
    busy,
    storageError,
    lang,
    onStart,
    onRetry,
}: {
    userId: string;
    catalog: Machine[];
    catalogState: "loading" | "ready" | "error";
    ready: boolean;
    busy: boolean;
    selected: string;
    onSelect: (id: string) => void;
    storageError: boolean;
    lang: Language;
    onStart: (machine: Machine) => void;
    onRetry: () => void;
}) {
    const ml = lang === "ml";
    const [scanOpen, setScanOpen] = useState(false);
    const [listOpen, setListOpen] = useState(false);
    const [notice, setNotice] = useState("");
    const [extra, setExtra] = useState<Machine | null>(null);
    const [resolving, setResolving] = useState(false);

    const machines =
        extra && !catalog.some((item) => item.id === extra.id) ? [...catalog, extra] : catalog;
    const machine = machines.find((item) => item.id === selected);
    const catalogReady = catalogState === "ready" && catalog.length > 0;

    const acceptMachine = useCallback(
        (found: Machine) => {
            setExtra(found);
            onSelect(found.id);
            setNotice("");
            setScanOpen(false);
            setListOpen(false);
            setResolving(false);
        },
        [onSelect],
    );

    const unknownNotice = useCallback(
        (code: string) => {
            const assigned = catalog.map((item) => item.assetCode).filter(Boolean);
            if (ml) {
                return assigned.length
                    ? `QR (${code}) നിങ്ങളുടെ മെഷീനുകളിലില്ല. ലഭ്യം: ${assigned.join(", ")}.`
                    : `അജ്ഞാത QR (${code}). പട്ടികയിൽ നിന്ന് തിരഞ്ഞെടുക്കുക.`;
            }
            return assigned.length
                ? `QR (${code}) is not one of your assigned machines (${assigned.join(", ")}).`
                : `Unknown QR code (${code}). Choose a machine from the list.`;
        },
        [catalog, ml],
    );

    const scanned = useCallback(
        async (text: string) => {
            const code = parseAssetCode(text);
            if (!code) {
                setNotice(ml ? "QR കോഡ് ശൂന്യമാണ്." : "QR code was empty.");
                return;
            }
            const local = findByAssetCode(catalog, code);
            if (local) {
                acceptMachine(local);
                return;
            }
            setResolving(true);
            setScanOpen(false);
            try {
                const remote = await fetchMachineByCode(userId, code);
                acceptMachine(remote);
            } catch {
                setResolving(false);
                setNotice(unknownNotice(code));
            }
        },
        [acceptMachine, catalog, ml, unknownNotice, userId],
    );

    return (
        <>
            <h2>{ml ? "മെഷീൻ തിരഞ്ഞെടുക്കുക" : "Choose a machine"}</h2>
            {machine && (
                <p>
                    {ml ? "തിരഞ്ഞെടുത്തത്:" : "Selected:"} {machine.name} · {machine.assetCode}
                    {machine.siteName ? ` · ${machine.siteName}` : ""}
                </p>
            )}
            {catalogReady && !resolving && (
                <div className="machine-actions">
                    <button
                        className="scan"
                        type="button"
                        onClick={() => {
                            setScanOpen(true);
                            setNotice("");
                        }}
                    >
                        {ml ? "QR കോഡ് സ്കാൻ ചെയ്യുക" : "Scan QR code"}
                    </button>
                    <button
                        type="button"
                        className="text-action"
                        onClick={() => {
                            setListOpen(true);
                            setNotice("");
                        }}
                    >
                        {ml ? "പട്ടികയിൽ നിന്ന് തിരഞ്ഞെടുക്കുക" : "Choose from list"}
                    </button>
                </div>
            )}
            {scanOpen && (
                <ScanQrModal
                    ml={ml}
                    onCode={(code) => void scanned(code)}
                    onClose={() => setScanOpen(false)}
                />
            )}
            {listOpen && (
                <MachineListModal
                    ml={ml}
                    catalog={catalog}
                    onSelect={acceptMachine}
                    onClose={() => setListOpen(false)}
                />
            )}
            {resolving && <p role="status">{ml ? "മെഷീൻ കണ്ടെത്തുന്നു…" : "Looking up machine…"}</p>}
            {notice && <p role="alert">{notice}</p>}
            {catalogState === "loading" && <p role="status">{ml ? "ലോഡ് ചെയ്യുന്നു…" : "Loading machines…"}</p>}
            {catalogState === "ready" && !catalog.length && (
                <p>
                    {ml
                        ? "നിങ്ങളുടെ നിയുക്ത സൈറ്റുകളിൽ മെഷീനുകൾ ലഭ്യമല്ല."
                        : "No machines available at your assigned sites."}
                </p>
            )}
            {catalogState === "error" && (
                <p role="alert">
                    {ml ? "പട്ടിക ലഭ്യമല്ല." : "Could not load machines."}{" "}
                    <button type="button" onClick={onRetry}>
                        {ml ? "വീണ്ടും ശ്രമിക്കുക" : "Retry"}
                    </button>
                </p>
            )}
            <SlideToConfirm
                key={selected}
                action="start"
                label={ml ? "ആരംഭിക്കാൻ സ്ലൈഡ് ചെയ്യുക" : "Slide to start"}
                disabled={!machine || busy || !ready || scanOpen || listOpen || resolving || storageError}
                onConfirm={() => machine && onStart(machine)}
            />
        </>
    );
}
