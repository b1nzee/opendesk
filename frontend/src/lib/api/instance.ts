import { apiRequest } from "./client";

export interface InstanceStatus {
  installed: boolean;
  registration_enabled: boolean;
}

export async function getInstanceStatus(
  signal?: AbortSignal,
): Promise<InstanceStatus> {
  return await apiRequest<InstanceStatus>("/instance/status", {
    signal,
  });
}
