export function duration(ms: number) {
    const sec = Math.max(0, Math.floor(ms / 1000));
    return [Math.floor(sec / 3600), Math.floor(sec / 60) % 60, sec % 60]
        .map((n) => String(n).padStart(2, "0"))
        .join(":");
}

export const stamp = (value: string) => new Date(value).toLocaleString();
