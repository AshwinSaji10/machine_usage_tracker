import { useEffect, useMemo, useState } from "react";

export function usePagedItems<T>(items: T[], pageSize = 10, resetKey?: string | number) {
    const [page, setPage] = useState(1);
    const pages = Math.max(1, Math.ceil(items.length / pageSize) || 1);
    const current = Math.min(page, pages);
    const pageItems = useMemo(() => {
        const start = (current - 1) * pageSize;
        return items.slice(start, start + pageSize);
    }, [items, current, pageSize]);

    useEffect(() => {
        setPage(1);
    }, [resetKey]);

    useEffect(() => {
        if (page > pages) setPage(pages);
    }, [page, pages]);

    return { page: current, setPage, pages, pageItems };
}
