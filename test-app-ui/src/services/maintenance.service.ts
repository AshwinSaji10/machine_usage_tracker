import { post, request } from "../lib/http";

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

export function recordService(machineId: string, notes: string) {
    return post<ServiceRecord>("/api/maintenance/services", { machineId, notes });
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
