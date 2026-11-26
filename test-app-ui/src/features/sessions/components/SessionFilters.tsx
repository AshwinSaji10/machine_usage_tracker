import type { useSessionFilters } from "../useSessionFilters";

type Filters = Omit<ReturnType<typeof useSessionFilters>, "visible" | "selectSite"> & {
    selectSite: (site: string) => void;
};

export function SessionFilters({ client, site, clients, sites, selectClient, selectSite }: Filters) {
    return (
        <>
            <label>
                Client
                <select value={client} onChange={(event) => selectClient(event.target.value)}>
                    <option value="">All assigned clients</option>
                    {[...clients].map(([id, name]) => (
                        <option key={id} value={id}>
                            {name}
                        </option>
                    ))}
                </select>
            </label>
            <label>
                Site
                <select value={site} onChange={(event) => selectSite(event.target.value)}>
                    <option value="">All assigned sites</option>
                    {[...sites].map(([id, name]) => (
                        <option key={id} value={id}>
                            {name}
                        </option>
                    ))}
                </select>
            </label>
        </>
    );
}
