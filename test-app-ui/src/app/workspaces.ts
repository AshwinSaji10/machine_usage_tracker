import { operatePermission } from "../auth/session";
import type { User } from "../auth/session";

export const workspaces = [
    { id: "operate", permission: operatePermission, label: "Operator" },
    { id: "supervisor", permission: "machine.sessions.approve", label: "Supervisor" },
    { id: "billing", permission: "machine.billing.issue", label: "Billing" },
    { id: "maintenance", permission: "machine.maintenance.record", label: "Maintenance" },
] as const;

export type WorkspaceId = (typeof workspaces)[number]["id"];

export function availableWorkspaces(user: User | null | undefined) {
    return workspaces.filter(({ permission }) => user?.permissions.includes(permission));
}
