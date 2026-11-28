import { useState } from "react";
import { Icon } from "../../../components/Icon";
import { WorkCard } from "../../../components/WorkCard";
import type { SubmitAction } from "../../../hooks/useLiveWorkspace";
import { duration, stamp } from "../../../lib/time";
import type { Meter } from "../../../services/maintenance.service";
import type { ServiceAttachment } from "../serviceAttachments";
import { RecordServiceModal } from "./RecordServiceModal";
import { ServiceHistoryModal } from "./ServiceHistoryModal";

export function ServiceCard({ meter: m, busy, submit }: { meter: Meter; busy: boolean; submit: SubmitAction }) {
    const [historyOpen, setHistoryOpen] = useState(false);
    const [recordOpen, setRecordOpen] = useState(false);
    const [attachments, setAttachments] = useState<ServiceAttachment[]>([]);
    const location = m.siteName || m.warehouseName || "Unassigned location";

    return (
        <WorkCard className={m.due ? "service-due" : undefined}>
            <div className="service-card-head">
                <h2>
                    {m.name} · {m.assetCode}
                </h2>
                {m.due && <span className="due-badge">Service due</span>}
            </div>
            <p>
                {m.typeName ? `${m.typeName} · ` : ""}
                {location}
            </p>
            <p>
                {duration(m.sinceServiceSeconds * 1000)} since last service
                {m.intervalHours > 0 ? ` · interval ${m.intervalHours} h` : " · no interval set"}
            </p>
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
