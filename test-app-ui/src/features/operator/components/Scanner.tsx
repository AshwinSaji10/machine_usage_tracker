import { useEffect, useRef } from "react";
import type { IScannerControls } from "@zxing/browser";

export default function Scanner({
    onCode,
    onFailure,
    onCancel,
    ml,
}: {
    onCode: (code: string) => void;
    onFailure: () => void;
    onCancel: () => void;
    ml: boolean;
}) {
    const preview = useRef<HTMLVideoElement>(null);
    useEffect(() => {
        let cancelled = false;
        let stream: MediaStream | undefined;
        let controls: IScannerControls | undefined;
        function stop() {
            controls?.stop();
            stream?.getTracks().forEach((track) => track.stop());
        }
        async function scan() {
            try {
                const { BrowserQRCodeReader } = await import("@zxing/browser");
                if (cancelled) return;
                stream = await navigator.mediaDevices.getUserMedia({
                    audio: false,
                    video: { facingMode: { ideal: "environment" } },
                });
                if (cancelled || !preview.current) {
                    stop();
                    return;
                }
                controls = await new BrowserQRCodeReader().decodeFromStream(stream, preview.current, (result) => {
                    if (!cancelled && result) {
                        cancelled = true;
                        onCode(result.getText());
                    }
                });
                if (cancelled) stop();
            } catch {
                stop();
                if (!cancelled) onFailure();
            }
        }
        void scan();
        return () => {
            cancelled = true;
            stop();
        };
    }, [onCode, onFailure]);
    return (
        <div className="scanner">
            <video ref={preview} muted autoPlay playsInline aria-label={ml ? "ക്യാമറ" : "Camera preview"} />
            <button type="button" onClick={onCancel}>
                {ml ? "സ്കാൻ റദ്ദാക്കുക" : "Cancel scan"}
            </button>
        </div>
    );
}
