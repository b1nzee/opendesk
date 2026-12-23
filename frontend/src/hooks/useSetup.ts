import { useMutation, useQueryClient } from "@tanstack/react-query";
import { install } from "@/lib/api/setup";
import { instanceStatusQueryKey } from "./useInstanceStatus";

export function useSetup() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: install,
    retry: false,
    gcTime: 0,
    networkMode: "always",
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: instanceStatusQueryKey,
      });
    }
  });
}
