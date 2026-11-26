import { useRef, useState } from "react";

export function SlideToConfirm({ label, action, disabled, onConfirm }: {
    label: string;
    action: "start" | "stop";
    disabled: boolean;
    onConfirm: () => void;
}) {
    const [value, setValue] = useState(0);
    const drag = useRef<{ id: number; startX: number; travel: number } | null>(null);

    function reset() {
        drag.current = null;
        setValue(0);
    }

    function dragPercent(clientX: number) {
        if (!drag.current) return 0;
        const distance = clientX - drag.current.startX;
        return Math.max(0, Math.min(100, 100 * distance / drag.current.travel));
    }

    return (
        <div className={`run-slide ${action === "start" ? "primary" : "stop"}`}>
            <span aria-hidden="true">{label}</span>
            <input
                className="sr-only"
                type="range"
                min={0}
                max={100}
                step={10}
                value={disabled ? 0 : value}
                disabled={disabled}
                aria-label={label}
                onChange={(event) => {
                    const next = event.currentTarget.valueAsNumber;
                    if (next === 100) {
                        reset();
                        onConfirm();
                    } else {
                        setValue(next);
                    }
                }}
                onBlur={() => setValue(0)}
            />
            <div className="run-slide-path" aria-hidden="true">
                <span
                    className="run-slide-handle"
                    style={{ left: `${disabled ? 0 : value}%` }}
                    onPointerDown={(event) => {
                        if (disabled || !event.isPrimary || event.button !== 0 || drag.current) return;
                        const travel = event.currentTarget.parentElement!.clientWidth;
                        if (travel <= 0) return;
                        drag.current = { id: event.pointerId, startX: event.clientX, travel };
                        event.currentTarget.setPointerCapture(event.pointerId);
                    }}
                    onPointerMove={(event) => {
                        if (drag.current?.id === event.pointerId) setValue(dragPercent(event.clientX));
                    }}
                    onPointerUp={(event) => {
                        if (drag.current?.id !== event.pointerId) return;
                        const complete = dragPercent(event.clientX) >= 95;
                        reset();
                        if (complete && !disabled) onConfirm();
                    }}
                    onLostPointerCapture={reset}
                    onPointerCancel={reset}
                >→</span>
            </div>
        </div>
    );
}
