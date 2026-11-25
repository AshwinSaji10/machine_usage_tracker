export type OperatorRow = {
    id: string;
    machineId: string;
    machineName: string;
    assetCode: string;
    siteId: string;
    siteName: string;
    startedAt: string;
    stoppedAt?: string;
    status: string;
    revision: number;
    startReceived: string;
    stopReceived?: string;
};
export type SessionRow = OperatorRow & {
    clientId: string;
    clientName: string;
    priced: boolean;
    amount: string;
    currency: string;
    flags: string[];
    deviceStop?: string;
    audit: { action: string; at: string; reason: string; actor: string; previousStop?: string }[];
};
export type Snapshot<T = SessionRow> = { asOf: string; sessions: T[] };
