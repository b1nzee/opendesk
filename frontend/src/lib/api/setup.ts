import { apiRequest } from "./client";

export interface SetupRequest {
  setup_token: string;
  username: string;
  email: string;
  display_name: string;
  password: string;
}

export interface SetupResponse {
  installed: boolean;
}

export async function install(request: SetupRequest): Promise<SetupResponse> {
  return await apiRequest<SetupResponse>("/setup", {
    method: "POST",
    body: JSON.stringify(request)
  });
}
