import type { Statement } from "../../services/billing.service";
import type { SessionRow } from "../../services/session.types";

export function exportCSV(s: Statement) {
    const rows: (string | number)[][] = [
        [
            "Issue",
            "Client",
            "Site",
            "Machine",
            "Asset",
            "Started",
            "Stopped",
            "Run seconds",
            "Currency",
            "Line charge",
        ],
    ];
    const add = (
        at: string,
        r: SessionRow,
        charge: string,
        seconds = (Date.parse(r.stoppedAt!) - Date.parse(r.startedAt)) / 1000
    ) =>
        rows.push([
            at,
            r.clientName,
            r.siteName,
            r.machineName,
            r.assetCode,
            r.startedAt,
            r.stoppedAt!,
            seconds,
            r.currency,
            charge,
        ]);
    for (const r of s.lines) add(s.issuedAt, r, r.amount);
    for (const amendment of s.amendments)
        for (const { run, delta, seconds } of amendment.lines) add(amendment.issuedAt, run, delta, seconds);
    const quote = (n: string | number) =>
        '"' +
        (/^-?\d+(?:\.\d+)?$/.test(String(n)) ? String(n) : String(n).replace(/^([\s]*[=+@-])/, "'$1")).replaceAll(
            '"',
            '""'
        ) +
        '"';
    const url = URL.createObjectURL(
        new Blob([rows.map((row) => row.map(quote).join(",")).join("\r\n")], { type: "text/csv;charset=utf-8" })
    );
    const a = document.createElement("a");
    a.href = url;
    a.download = "machine-hours.csv";
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 500);
}
