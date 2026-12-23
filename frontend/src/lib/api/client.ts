export interface APIErrorResponse {
  code: string;
  message: string;
}

export class APIError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);

    this.name = "APIError";
    this.status = status;
    this.code = code;
  }
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set("Accept", "application/json");

  if (options.body != null && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(`/api/v1${path}`, {
    ...options,
    headers,
  });

  if (!response.ok) {
    let code = "unexpected_error";
    let message = "An unexpected error occurred.";

    try {
      const error = (await response.json()) as APIErrorResponse | null;

      if (
        error &&
        typeof error.code === "string" &&
        typeof error.message === "string"
      ) {
        code = error.code;
        message = error.message;
      }
    } catch {
      // Fall back to a generic error when the response is not valid JSON.
    }

    throw new APIError(response.status, code, message);
  }

  return await (response.json()) as T;
}
