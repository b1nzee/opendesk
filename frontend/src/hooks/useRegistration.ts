import { useMutation } from "@tanstack/react-query";
import { register } from "@/lib/api/registration";

export function useRegistration() {
  return useMutation({
    mutationFn: register,
    retry: false,
    gcTime: 0,
    networkMode: "always",
  });
}
