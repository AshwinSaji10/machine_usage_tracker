import { request } from "../lib/http";

export const maxServiceImages = 6;

export type Meter = {
    machineId: string;
    name: string;
    assetCode: string;
    siteName?: string;
    warehouseName?: string;
    typeName?: string;
    lifetimeSeconds: number;
    sinceServiceSeconds: number;
    intervalHours: number;
    due: boolean;
    lastService?: string;
};

export type ServiceRecord = {
    id: string;
    machineId: string;
    servicedAt: string;
    servicedBy: string;
    servicedByName?: string;
    notes: string;
    imageUrls?: string[];
};

export type MyServiceHistoryRow = {
    id: string;
    machineId: string;
    machineName: string;
    assetCode: string;
    siteName?: string;
    warehouseName?: string;
    typeName?: string;
    servicedAt: string;
    notes: string;
    imageUrls?: string[];
};

export type MyServiceHistoryPage = {
    asOf: string;
    page: number;
    pageSize: number;
    count: number;
    rows: MyServiceHistoryRow[];
};

export type MachineTypeInterval = {
    id: string;
    name: string;
    serviceIntervalHours: number;
    maxRunMinutes?: number;
};

export function fetchMaintenanceMeters(signal: AbortSignal) {
    return request<Meter[]>("/api/maintenance/meters", { signal });
}

export function fetchServiceHistory(machineId: string, signal?: AbortSignal) {
    return request<ServiceRecord[]>(`/api/maintenance/machines/${encodeURIComponent(machineId)}/services`, {
        signal,
    });
}

export function fetchMyServiceHistory(page: number, signal?: AbortSignal) {
    const query = new URLSearchParams({ page: String(page) });
    return request<MyServiceHistoryPage>(`/api/maintenance/services?${query}`, { signal });
}

export function recordService(machineId: string, notes: string, images: Blob[] = []) {
    const body = new FormData();
    body.set("machineId", machineId);
    body.set("notes", notes);
    images.forEach((image, index) => {
        body.append("images", image, `evidence-${index + 1}.jpg`);
    });
    return request<ServiceRecord>("/api/maintenance/services", { method: "POST", body });
}

export function fetchMachineTypes(signal?: AbortSignal) {
    return request<MachineTypeInterval[]>("/api/catalog/machine-types", { signal });
}

export function setMachineTypeServiceHours(typeId: string, serviceIntervalHours: number) {
    return request<MachineTypeInterval>(`/api/catalog/machine-types/${encodeURIComponent(typeId)}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ serviceIntervalHours }),
    });
}
