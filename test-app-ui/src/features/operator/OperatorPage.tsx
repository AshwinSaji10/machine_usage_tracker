import { useState } from "react";
import type { Language, User } from "../../auth/session";
import { WorkCard } from "../../components/WorkCard";
import { ActiveRun } from "./components/ActiveRun";
import { MachineSelection } from "./components/MachineSelection";
import { UsageLog } from "./components/UsageLog";
import { useMachineCatalog } from "./useMachineCatalog";
import { useOperatorUsage } from "./useOperatorUsage";

export default function OperatorPage({
    user,
    lang,
    refreshAuth,
    active: workspaceActive = true,
}: {
    user: User;
    lang: Language;
    refreshAuth: () => void;
    active?: boolean;
}) {
    const ml = lang === "ml";
    const [attempt, setAttempt] = useState(0);
    const [selected, setSelected] = useState("");
    const { catalog, catalogState } = useMachineCatalog(
        user.id,
        attempt,
        refreshAuth,
        workspaceActive,
    );
    const { active, busy, connected, device, now, storageError, changeRun } =
        useOperatorUsage(user.id, attempt, refreshAuth, workspaceActive);
    return (
        <section className="workspace-panel">
            <div className="workspace-chrome">
                <div className="work-heading">
                    <div>
                        <h1>
                            {ml ? "മെഷീൻ പ്രവർത്തിപ്പിക്കുക" : "Operate machine"}
                        </h1>
                        <p>{user.name}</p>
                    </div>
                </div>
            </div>
            <div className="tile-scroll">
                <WorkCard aria-label={ml ? "മെഷീൻ" : "Machine controls"}>
                    {active ? (
                        <ActiveRun
                            active={active}
                            busy={busy}
                            now={now}
                            lang={lang}
                            onStop={() => void changeRun()}
                        />
                    ) : (
                        <MachineSelection
                            userId={user.id}
                            selected={selected}
                            onSelect={setSelected}
                            catalog={catalog}
                            catalogState={catalogState}
                            ready={!!device}
                            busy={busy}
                            storageError={storageError}
                            lang={lang}
                            onStart={(machine) => void changeRun(machine)}
                            onRetry={() => setAttempt((n) => n + 1)}
                        />
                    )}
                    {storageError && (
                        <p role="alert">
                            {ml
                                ? "ഈ ഉപകരണത്തിൽ രേഖപ്പെടുത്താനായില്ല."
                                : "Device storage is unavailable."}{" "}
                            <button onClick={() => setAttempt((n) => n + 1)}>
                                {ml ? "വീണ്ടും ശ്രമിക്കുക" : "Retry"}
                            </button>
                        </p>
                    )}
                </WorkCard>
                <UsageLog
                    device={device}
                    now={now}
                    connected={connected}
                    lang={lang}
                />
            </div>
        </section>
    );
}
