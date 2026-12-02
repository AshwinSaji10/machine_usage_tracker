import { useEffect, useState } from "react";
import { WorkCard } from "../../../components/WorkCard";
import { stamp } from "../../../lib/time";
import { fetchMyServiceHistory, type MyServiceHistoryPage } from "../../../services/maintenance.service";

export function MyServiceHistory({ active }: { active: boolean }) {
    const [page, setPage] = useState(1);
    const [data, setData] = useState<MyServiceHistoryPage>();
    const [error, setError] = useState("");
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        if (!active) return;
        const controller = new AbortController();
        setLoading(true);
        setError("");
        void fetchMyServiceHistory(page, controller.signal)
            .then((result) => {
                setData(result);
                const pages = Math.max(1, Math.ceil(result.count / result.pageSize));
                if (page > pages) setPage(pages);
            })
            .catch((err) => {
                if (!controller.signal.aborted) {
                    setError(err instanceof Error ? err.message : "Could not load service history.");
                }
            })
            .finally(() => {
                if (!controller.signal.aborted) setLoading(false);
            });
        return () => controller.abort();
    }, [active, page]);

    if (!active) return null;

    const pages = data ? Math.max(1, Math.ceil(data.count / data.pageSize)) : 1;
    const current = Math.min(page, pages);

    return (
        <>
            <div className="workspace-chrome">
                {error && <p role="alert">{error}</p>}
                {loading && !data && <p role="status">Loading history…</p>}
                {data && data.count === 0 && <p role="status">You have not recorded any services yet.</p>}
            </div>
            {data && data.count > 0 && (
                <>
                    <div className="tile-scroll" aria-label="Service history" aria-busy={loading && !data}>
                        {data.rows.map((row) => {
                            const location = row.siteName || row.warehouseName || "Unassigned location";
                            return (
                                <WorkCard key={row.id}>
                                    <h2>
                                        {row.machineName || "Machine"} · {row.assetCode || "—"}
                                    </h2>
                                    <p>
                                        {row.typeName ? `${row.typeName} · ` : ""}
                                        {location}
                                    </p>
                                    <p className="local-note">{stamp(row.servicedAt)}</p>
                                    <p>{row.notes}</p>
                                    {row.imageUrls && row.imageUrls.length > 0 && (
                                        <ul className="service-evidence-thumbs">
                                            {row.imageUrls.map((url) => (
                                                <li key={url}>
                                                    <a href={url} target="_blank" rel="noreferrer">
                                                        <img src={url} alt="Service evidence" />
                                                    </a>
                                                </li>
                                            ))}
                                        </ul>
                                    )}
                                </WorkCard>
                            );
                        })}
                    </div>
                    {pages > 1 && (
                        <div className="queue-pages" aria-label="Service history pages">
                            <button type="button" disabled={loading || current === 1} onClick={() => setPage(current - 1)}>
                                Previous
                            </button>
                            <span>
                                Page {current} of {pages}
                            </span>
                            <button
                                type="button"
                                disabled={loading || current === pages}
                                onClick={() => setPage(current + 1)}
                            >
                                Next
                            </button>
                        </div>
                    )}
                </>
            )}
        </>
    );
}

export function useMyServiceHistoryCount(active: boolean, refreshKey: string | number = 0) {
    const [count, setCount] = useState<number>();
    useEffect(() => {
        if (!active) return;
        const controller = new AbortController();
        void fetchMyServiceHistory(1, controller.signal)
            .then((result) => setCount(result.count))
            .catch(() => {});
        return () => controller.abort();
    }, [active, refreshKey]);
    return count;
}
