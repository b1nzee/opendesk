import { useQuery } from "@tanstack/react-query";
import { getInstanceStatus } from "@/lib/api/instance";

export const instanceStatusQueryKey = ["instance", "status"] as const;

export function useInstanceStatus() {
  return useQuery({
    queryKey: instanceStatusQueryKey,
    queryFn: ({ signal }) => getInstanceStatus(signal),
    staleTime: 30_000,
    retry: 1,
  });
}
