import { useState } from "react";
import { Icon } from "../../../components/Icon";
import { WorkCard } from "../../../components/WorkCard";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { duration, stamp } from "../../../lib/time";
import type { Meter } from "../../../services/maintenance.service";
import type { ServiceAttachment } from "../serviceAttachments";
import { RecordServiceModal } from "./RecordServiceModal";
import { ServiceHealthBar } from "./ServiceHealthBar";
import { ServiceHistoryModal } from "./ServiceHistoryModal";

export function ServiceCard({
    meter: m,
    busy,
    submit,
    variant = "due",
}: {
    meter: Meter;
    busy: boolean;
    submit: SubmitAction;
    variant?: "due" | "fleet";
}) {
    const [historyOpen, setHistoryOpen] = useState(false);
    const [recordOpen, setRecordOpen] = useState(false);
    const [attachments, setAttachments] = useState<ServiceAttachment[]>([]);
    const location = m.siteName || m.warehouseName || "Unassigned location";
    const fleet = variant === "fleet";
    const overdue = m.due;

    return (
        <WorkCard className={overdue ? "service-due" : undefined}>
            <div className="service-card-head">
                <h2>
                    {m.name} · {m.assetCode}
                </h2>
                {overdue && (
                    <span className="due-badge">
                        {fleet && <span className="due-badge-mark" aria-hidden="true">💀</span>}
                        Service due
                    </span>
                )}
            </div>
            <p>
                {m.typeName ? `${m.typeName} · ` : ""}
                {location}
            </p>
            {fleet ? (
                <ServiceHealthBar meter={m} />
            ) : (
                <p>
                    {duration(m.sinceServiceSeconds * 1000)} since last service
                    {m.intervalHours > 0 ? ` · interval ${m.intervalHours} h` : " · no interval set"}
                </p>
            )}
            <p>Lifetime run {duration(m.lifetimeSeconds * 1000)}</p>
            {m.lastService && <p className="local-note">Last service {stamp(m.lastService)}</p>}
            <button type="button" className="primary" disabled={busy} onClick={() => setRecordOpen(true)}>
                Record service
            </button>
            <button type="button" className="text-action service-history-action" onClick={() => setHistoryOpen(true)}>
                <Icon name="history" size={16} />
                Service history
            </button>
            {recordOpen && (
                <RecordServiceModal
                    machineId={m.machineId}
                    machineName={m.name}
                    busy={busy}
                    attachments={attachments}
                    onAttachmentsChange={setAttachments}
                    onClose={() => setRecordOpen(false)}
                    onSaved={() =>
                        submit(async () => {
                            setHistoryOpen(false);
                        })
                    }
                />
            )}
            {historyOpen && (
                <ServiceHistoryModal
                    machineId={m.machineId}
                    machineName={m.name}
                    onClose={() => setHistoryOpen(false)}
                />
            )}
        </WorkCard>
    );
}
