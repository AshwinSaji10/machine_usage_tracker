import type { Machine, UsageEvent } from "../../services/operator.service";
import type { OperatorRow, Snapshot } from "../../services/session.types";

type Queued = { event: UsageEvent; machine: Machine; error?: string };
export type DeviceState = { snapshot: Snapshot<OperatorRow>; queue: Queued[]; catalog?: Machine[] };
