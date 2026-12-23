import { apiRequest } from "./client";

export interface RegistrationRequest {
  username: string;
  email: string;
  display_name: string;
  password: string;
}

export interface RegistrationResponse {
  registered: boolean;
}

export async function register(request: RegistrationRequest): Promise<RegistrationResponse> {
  return await apiRequest<RegistrationResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify(request)
  });
}
