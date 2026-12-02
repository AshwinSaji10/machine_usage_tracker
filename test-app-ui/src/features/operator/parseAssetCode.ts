/** Collapse codes for comparison so SC-001, sc001, and SC_001 match. */
export function normalizeAssetCode(raw: string): string {
    return raw.trim().toLowerCase().replace(/[^a-z0-9]+/g, "");
}

/** Normalize scanned QR text to a machine asset_code. */
export function parseAssetCode(raw: string): string {
    const text = raw.trim().replace(/^\uFEFF/, "");
    if (!text) return "";
    try {
        const url = new URL(text);
        const fromQuery = url.searchParams.get("code") ?? url.searchParams.get("asset");
        if (fromQuery?.trim()) return fromQuery.trim();
        const parts = url.pathname.split("/").filter(Boolean);
        if (parts.length) return decodeURIComponent(parts[parts.length - 1]).trim();
    } catch {
        /* plain asset code */
    }
    return text;
}

export function findByAssetCode<T extends { assetCode: string }>(catalog: T[], code: string): T | undefined {
    const needle = normalizeAssetCode(code);
    if (!needle) return undefined;
    return catalog.find((item) => normalizeAssetCode(item.assetCode) === needle);
}
