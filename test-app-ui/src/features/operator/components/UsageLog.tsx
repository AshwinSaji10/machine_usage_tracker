import type { Language } from "../../../auth/session";
import { WorkCard } from "../../../components/WorkCard";
import { duration } from "../../../lib/time";
import { operatorTime } from "../operatorTime";
import type { OperatorUsage } from "../useOperatorUsage";

export function UsageLog({
    device,
    connected,
    now,
    lang,
}: Pick<OperatorUsage, "device" | "connected" | "now"> & { lang: Language }) {
    const ml = lang === "ml";
    const midnight = new Date(now).setHours(0, 0, 0, 0);
    const today =
        device?.rows
            .filter((run) => run.stoppedAt && Date.parse(run.stoppedAt) >= midnight)
            .sort((a, b) => b.startedAt.localeCompare(a.startedAt)) ?? [];
    return (
        <WorkCard>
            <h2>{ml ? "ഇന്നത്തെ രേഖകൾ" : "Today’s log"}</h2>
            <p className="local-note">
                {ml ? "അവസാന സമന്വയം" : "Last synced"}:{" "}
                {device?.lastSync ? operatorTime(Date.parse(device.lastSync), lang) : "—"} ·{" "}
                {connected
                    ? ml
                        ? "ബന്ധിപ്പിച്ചു"
                        : "Connected"
                    : ml
                    ? "സമന്വയം കാത്തിരിക്കുന്നു"
                    : "Waiting for sync"}
                {!!device?.pending && ` · ${device.pending} ${ml ? "കാത്തിരിക്കുന്നു" : "queued"}`}
            </p>
            {device?.errors.map((error, i) => (
                <p key={i} role="alert">
                    {error}
                </p>
            ))}
            {today.length ? (
                <ul className="logs">
                    {today.map((run) => (
                        <li key={run.id}>
                            <div>
                                <strong>{run.machineName}</strong>
                                <p>
                                    {run.assetCode} · {operatorTime(Date.parse(run.startedAt), lang)} –{" "}
                                    {operatorTime(Date.parse(run.stoppedAt!), lang)}
                                </p>
                            </div>
                            <span>{duration(Date.parse(run.stoppedAt!) - Date.parse(run.startedAt))}</span>
                        </li>
                    ))}
                </ul>
            ) : (
                device && <p>{ml ? "ഇന്ന് പൂർത്തിയായ സെഷനുകൾ ഇല്ല." : "No completed sessions today."}</p>
            )}
        </WorkCard>
    );
}
