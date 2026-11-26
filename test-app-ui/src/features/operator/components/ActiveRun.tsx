import type { Language } from "../../../auth/session";
import { duration } from "../../../lib/time";
import type { OperatorRow } from "../../../services/session.types";
import { operatorTime } from "../operatorTime";
import { SlideToConfirm } from "./SlideToConfirm";

export function ActiveRun({
    active,
    busy,
    now,
    lang,
    onStop,
}: {
    active: OperatorRow;
    busy: boolean;
    now: number;
    lang: Language;
    onStop: () => void;
}) {
    const ml = lang === "ml";
    return (
        <>
            <h2>{active.machineName}</h2>
            <span className="asset">{active.assetCode}</span>
            <p>
                {ml ? "ആരംഭിച്ച സമയം" : "Started at"} {operatorTime(Date.parse(active.startedAt), lang)}
            </p>
            <output className="timer" aria-label={ml ? "പ്രവർത്തന സമയം" : "Elapsed time"}>
                {duration(now - Date.parse(active.startedAt))}
            </output>
            <SlideToConfirm
                key={active.id}
                action="stop"
                label={ml ? "നിർത്താൻ സ്ലൈഡ് ചെയ്യുക" : "Slide to stop"}
                disabled={busy}
                onConfirm={onStop}
            />
        </>
    );
}
