import { useEffect, useEffectEvent, useRef, useState } from "react";
import type { IScannerControls } from "@zxing/browser";
import { parseAssetCode } from "../parseAssetCode";

const confirmationMs = 450;

function captureConfirmation(
    video: HTMLVideoElement,
    canvas: HTMLCanvasElement | null,
    points: readonly { getX(): number; getY(): number }[],
) {
    const { videoWidth, videoHeight } = video;
    const context = canvas?.getContext("2d");
    if (!canvas || !context || !videoWidth || !videoHeight || video.readyState < HTMLMediaElement.HAVE_CURRENT_DATA) {
        return { hasFrame: false, hasMarkers: false };
    }

    canvas.width = videoWidth;
    canvas.height = videoHeight;
    try {
        context.drawImage(video, 0, 0);
    } catch {
        return { hasFrame: false, hasMarkers: false };
    }

    const corners = points.slice(0, 3).map((point) => ({ x: point.getX(), y: point.getY() }));
    const hasMarkers = corners.length === 3 && corners.every(({ x, y }) =>
        x >= 0 && x < videoWidth && y >= 0 && y < videoHeight,
    );
    if (hasMarkers) {
        const radius = Math.max(5, Math.min(videoWidth, videoHeight) * 0.018);
        context.strokeStyle = "#142b23";
        context.fillStyle = "#8bffbe";
        context.lineWidth = radius / 3;
        for (const { x, y } of corners) {
            context.beginPath();
            context.arc(x, y, radius, 0, Math.PI * 2);
            context.fill();
            context.stroke();
        }
    }
    return { hasFrame: true, hasMarkers };
}

export function CameraScanner({
    onCode,
    onFailure,
    ml,
}: {
    onCode: (code: string) => void;
    onFailure: () => void;
    ml: boolean;
}) {
    const preview = useRef<HTMLVideoElement>(null);
    const still = useRef<HTMLCanvasElement>(null);
    const [confirmation, setConfirmation] = useState<ReturnType<typeof captureConfirmation>>();
    const deliver = useEffectEvent((code: string) => onCode(code));
    const reportFailure = useEffectEvent(() => onFailure());

    useEffect(() => {
        let cancelled = false;
        let captured = false;
        let timer: number | undefined;
        let stream: MediaStream | undefined;
        let controls: IScannerControls | undefined;
        function stopCamera() {
            if (controls) {
                controls.stop();
                controls = undefined;
            } else {
                stream?.getTracks().forEach((track) => track.stop());
            }
            stream = undefined;
        }
        async function scan() {
            try {
                const { BrowserQRCodeReader } = await import("@zxing/browser");
                if (cancelled) return;
                stream = await navigator.mediaDevices.getUserMedia({
                    audio: false,
                    video: { facingMode: { ideal: "environment" } },
                });
                const video = preview.current;
                if (cancelled || !video) {
                    stopCamera();
                    return;
                }
                const startedControls = await new BrowserQRCodeReader().decodeFromStream(
                    stream,
                    video,
                    (result, _error, scanControls) => {
                        if (cancelled || captured || !result) return;
                        const code = result.getText();
                        if (!parseAssetCode(code)) return;

                        const frame = captureConfirmation(video, still.current, result.getResultPoints() ?? []);
                        captured = true;
                        setConfirmation(frame);
                        controls = scanControls;
                        stopCamera();
                        timer = window.setTimeout(() => {
                            if (!cancelled) deliver(code);
                        }, confirmationMs);
                    },
                );
                if (!captured) controls = startedControls;
                if (cancelled) stopCamera();
            } catch {
                stopCamera();
                if (!cancelled) reportFailure();
            }
        }
        void scan();
        return () => {
            cancelled = true;
            window.clearTimeout(timer);
            stopCamera();
        };
    }, []);

    return (
        <div className="scanner">
            <div className="scanner-view">
                <video
                    ref={preview}
                    muted
                    autoPlay
                    playsInline
                    hidden={confirmation?.hasFrame}
                    aria-label={ml ? "ക്യാമറ" : "Camera preview"}
                />
                <canvas ref={still} hidden={!confirmation?.hasFrame} aria-hidden="true" />
                {!confirmation?.hasMarkers && (
                    <div className="scanner-guide" data-detected={!!confirmation} aria-hidden="true">
                        <span />
                        <span />
                        <span />
                        <span />
                    </div>
                )}
            </div>
            <p className="scanner-status" role="status">
                {confirmation
                    ? (ml ? "QR കോഡ് കണ്ടെത്തി" : "QR code detected")
                    : (ml ? "QR കോഡ് ഫ്രെയിമിനുള്ളിൽ ഒതുക്കുക" : "Fit the QR code inside the frame")}
            </p>
        </div>
    );
}
