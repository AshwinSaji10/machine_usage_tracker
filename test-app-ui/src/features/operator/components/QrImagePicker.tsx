import { useId, useState } from "react";

async function decodeQrFromFile(file: File): Promise<string> {
    const url = URL.createObjectURL(file);
    try {
        const image = await new Promise<HTMLImageElement>((resolve, reject) => {
            const node = new Image();
            node.onload = () => resolve(node);
            node.onerror = () => reject(new Error("image"));
            node.src = url;
        });
        const { BrowserQRCodeReader } = await import("@zxing/browser");
        const result = await new BrowserQRCodeReader().decodeFromImageElement(image);
        return result.getText();
    } finally {
        URL.revokeObjectURL(url);
    }
}

export function QrImagePicker({
    onCode,
    ml,
}: {
    onCode: (code: string) => void;
    ml: boolean;
}) {
    const inputId = useId();
    const [error, setError] = useState("");
    const [busy, setBusy] = useState(false);

    async function onFile(file: File | undefined) {
        if (!file) return;
        setBusy(true);
        setError("");
        try {
            onCode(await decodeQrFromFile(file));
        } catch {
            setError(ml ? "ഈ ചിത്രത്തിൽ QR കോഡ് കണ്ടെത്താനായില്ല." : "Could not read a QR code from that image.");
        } finally {
            setBusy(false);
        }
    }

    return (
        <div className="qr-image-picker">
            <label htmlFor={inputId} className="scan">
                {busy
                    ? ml
                        ? "വായിക്കുന്നു…"
                        : "Reading…"
                    : ml
                      ? "QR ചിത്രം തിരഞ്ഞെടുക്കുക"
                      : "Choose QR image"}
                <input
                    id={inputId}
                    type="file"
                    accept="image/*"
                    disabled={busy}
                    onChange={(event) => {
                        const file = event.target.files?.[0];
                        event.target.value = "";
                        void onFile(file);
                    }}
                />
            </label>
            {error && <p role="alert">{error}</p>}
        </div>
    );
}
