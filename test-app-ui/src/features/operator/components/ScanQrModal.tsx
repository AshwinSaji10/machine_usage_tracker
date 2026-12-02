import { useCallback, useEffect, useRef, useState } from "react";
import { Icon } from "../../../components/Icon";
import { parseAssetCode } from "../parseAssetCode";
import { CameraScanner } from "./CameraScanner";
import { QrImagePicker } from "./QrImagePicker";

export function ScanQrModal({
    ml,
    onCode,
    onClose,
}: {
    ml: boolean;
    onCode: (code: string) => void;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const accepted = useRef(false);
    const [cameraFailed, setCameraFailed] = useState(false);

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        node.showModal();
        return () => node.close();
    }, []);

    const handleCode = useCallback(
        (code: string) => {
            if (!dialog.current?.open || accepted.current) return;
            accepted.current = Boolean(parseAssetCode(code));
            onCode(code);
        },
        [onCode],
    );

    function closeScanner() {
        dialog.current?.close();
        onClose();
    }

    return (
        <dialog
            ref={dialog}
            className="scan-qr-modal"
            aria-labelledby="scan-qr-title"
            onCancel={(event) => {
                event.preventDefault();
                closeScanner();
            }}
        >
            <header className="dialog-head">
                <h2 id="scan-qr-title">{ml ? "QR കോഡ് സ്കാൻ ചെയ്യുക" : "Scan QR code"}</h2>
                <button type="button" className="icon-button" aria-label={ml ? "അടയ്ക്കുക" : "Close"} onClick={closeScanner}>
                    <Icon name="close" />
                </button>
            </header>
            <div className="dialog-body">
                {!cameraFailed ? (
                    <CameraScanner ml={ml} onCode={handleCode} onFailure={() => setCameraFailed(true)} />
                ) : (
                    <p role="status">
                        {ml
                            ? "ക്യാമറ ലഭ്യമല്ല. QR ചിത്രം തിരഞ്ഞെടുക്കുക, അല്ലെങ്കിൽ അടച്ച് പട്ടിക ഉപയോഗിക്കുക."
                            : "Camera unavailable. Choose a QR image, or close and use the machine list."}
                    </p>
                )}
                <QrImagePicker ml={ml} onCode={handleCode} />
            </div>
            <footer className="dialog-foot">
                <button type="button" onClick={closeScanner}>
                    {ml ? "റദ്ദാക്കുക" : "Cancel"}
                </button>
            </footer>
        </dialog>
    );
}
