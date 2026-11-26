import { useCallback, useState } from "react";
import type { Language } from "../../../auth/session";
import type { Machine } from "../../../services/operator.service";
import Scanner from "./Scanner";
import { SlideToConfirm } from "./SlideToConfirm";

export function MachineSelection({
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
    const [scanning, setScanning] = useState(false);
    const [notice, setNotice] = useState<"unknown" | "camera" | null>(null);
    const machine = catalog.find((item) => item.id === selected);
    const scanned = useCallback(
        (text: string) => {
            const found = catalog.find((m) => m.assetCode === text.trim());
            onSelect(found?.id ?? "");
            setNotice(found ? null : "unknown");
            setScanning(false);
        },
        [catalog, onSelect]
    );
    const cameraFailure = useCallback(() => {
        setScanning(false);
        setNotice("camera");
    }, []);
    return (
        <>
            <h2>{ml ? "മെഷീൻ തിരഞ്ഞെടുക്കുക" : "Choose a machine"}</h2>
            {scanning ? (
                <Scanner ml={ml} onCode={scanned} onFailure={cameraFailure} onCancel={() => setScanning(false)} />
            ) : (
                <button
                    className="scan"
                    disabled={!catalog.length}
                    onClick={() => {
                        setScanning(true);
                        setNotice(null);
                    }}
                >
                    {ml ? "QR കോഡ് സ്കാൻ ചെയ്യുക" : "Scan QR code"}
                </button>
            )}
            {notice && (
                <p role="alert">
                    {notice === "unknown"
                        ? ml
                            ? "ഈ QR കോഡ് രജിസ്റ്റർ ചെയ്തിട്ടില്ല. പട്ടികയിൽ നിന്ന് തിരഞ്ഞെടുക്കുക."
                            : "Unknown QR code. Select a registered machine below."
                        : ml
                        ? "ക്യാമറ ലഭ്യമല്ല. പട്ടികയിൽ നിന്ന് തിരഞ്ഞെടുക്കുക."
                        : "Camera unavailable. Allow camera access on HTTPS or localhost, or use the dropdown."}
                </p>
            )}
            <label>
                {ml ? "മെഷീൻ പട്ടിക" : "Machine list"}
                <select
                    value={selected}
                    disabled={!catalog.length}
                    onChange={(e) => {
                        onSelect(e.target.value);
                        setScanning(false);
                        setNotice(null);
                    }}
                >
                    <option value="">{ml ? "മെഷീൻ തിരഞ്ഞെടുക്കുക" : "Select a machine"}</option>
                    {catalog.map((m) => (
                        <option key={m.id} value={m.id}>
                            {m.name} · {m.assetCode}
                        </option>
                    ))}
                </select>
            </label>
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
                    <button onClick={onRetry}>{ml ? "വീണ്ടും ശ്രമിക്കുക" : "Retry"}</button>
                </p>
            )}
            <SlideToConfirm
                key={selected}
                action="start"
                label={ml ? "ആരംഭിക്കാൻ സ്ലൈഡ് ചെയ്യുക" : "Slide to start"}
                disabled={!machine || busy || !ready || scanning || storageError}
                onConfirm={() => machine && onStart(machine)}
            />
        </>
    );
}
