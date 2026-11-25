import { useState } from "react";
import type { SessionRow } from "../../services/session.types";

export function useSessionFilters(rows: SessionRow[]) {
    const [client, setClient] = useState("");
    const [site, setSite] = useState("");
    const clients = new Map(rows.map((row) => [row.clientId, row.clientName]));
    const clientRows = rows.filter((row) => !client || row.clientId === client);
    const sites = new Map(clientRows.map((row) => [row.siteId, row.siteName]));
    const visible = clientRows.filter((row) => !site || row.siteId === site);
    function selectClient(value: string) {
        setClient(value);
        setSite("");
    }
    return { client, site, clients, sites, visible, selectClient, selectSite: setSite };
}
