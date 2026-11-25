import { post, request } from "../lib/http";

export type Meter = {
    machineId: string;
    name: string;
    lifetimeSeconds: number;
    sinceServiceSeconds: number;
    intervalHours: number;
    due: boolean;
};

type ServiceRecord = { id: string; machineId: string; servicedAt: string; servicedBy: string; notes: string };

export function fetchMaintenanceMeters(signal: AbortSignal) {
    return request<Meter[]>("/api/maintenance/meters", { signal });
}

export function recordService(machineId: string, notes: string) {
    return post<ServiceRecord>("/api/maintenance/services", { machineId, notes });
}
