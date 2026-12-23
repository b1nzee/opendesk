import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { APIError, apiRequest } from "./client";

const fetchMock = vi.fn<typeof fetch>();

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json",
    },
  });
}

describe("APIError", () => {
  it("stores the HTTP status, error code and message", () => {
    const error = new APIError(
      403,
      "registration_disabled",
      "Public registration is disabled.",
    );

    expect(error).toBeInstanceOf(Error);
    expect(error).toBeInstanceOf(APIError);
    expect(error.name).toBe("APIError");
    expect(error.status).toBe(403);
    expect(error.code).toBe("registration_disabled");
    expect(error.message).toBe("Public registration is disabled.");
  });
});

describe("apiRequest", () => {
  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("prefixes requests with /api/v1", async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ status: "ok" }),
    );

    await apiRequest("/health");

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/v1/health",
      expect.any(Object),
    );
  });

  it("returns the decoded JSON response", async () => {
    const expected = {
      installed: true,
      registration_enabled: false,
    };

    fetchMock.mockResolvedValueOnce(
      jsonResponse(expected),
    );

    const response = await apiRequest<typeof expected>(
      "/instance/status",
    );

    expect(response).toEqual(expected);
  });

  it("sets the Accept header", async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ status: "ok" }),
    );

    await apiRequest("/health");

    const headers = new Headers(
      fetchMock.mock.calls[0][1]?.headers,
    );

    expect(headers.get("Accept")).toBe("application/json");
  });

  it("does not set Content-Type for requests without a body", async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ status: "ok" }),
    );

    await apiRequest("/health");

    const headers = new Headers(
      fetchMock.mock.calls[0][1]?.headers,
    );

    expect(headers.has("Content-Type")).toBe(false);
  });

  it("sets Content-Type for JSON request bodies", async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ registered: true }, 201),
    );

    await apiRequest("/auth/register", {
      method: "POST",
      body: JSON.stringify({
        username: "testcustomer",
      }),
    });

    const headers = new Headers(
      fetchMock.mock.calls[0][1]?.headers,
    );

    expect(headers.get("Content-Type")).toBe(
      "application/json",
    );
  });

  it("preserves custom request headers", async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ status: "ok" }),
    );

    await apiRequest("/health", {
      headers: {
        "X-Custom-Header": "example-value",
      },
    });

    const headers = new Headers(
      fetchMock.mock.calls[0][1]?.headers,
    );

    expect(headers.get("X-Custom-Header")).toBe(
      "example-value",
    );

    expect(headers.get("Accept")).toBe("application/json");
  });

  it("preserves an explicitly supplied Content-Type", async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ status: "ok" }),
    );

    await apiRequest("/example", {
      method: "POST",
      headers: {
        "Content-Type": "text/plain",
      },
      body: "Example content",
    });

    const headers = new Headers(
      fetchMock.mock.calls[0][1]?.headers,
    );

    expect(headers.get("Content-Type")).toBe("text/plain");
  });

  it("does not mutate the supplied headers", async () => {
    const headers = new Headers({
      "X-Custom-Header": "example-value",
    });

    fetchMock.mockResolvedValueOnce(
      jsonResponse({ status: "ok" }),
    );

    await apiRequest("/example", {
      method: "POST",
      headers,
      body: JSON.stringify({ example: true }),
    });

    expect(headers.has("Accept")).toBe(false);
    expect(headers.has("Content-Type")).toBe(false);
    expect(headers.get("X-Custom-Header")).toBe(
      "example-value",
    );
  });

  it("forwards request options", async () => {
    const controller = new AbortController();

    const body = JSON.stringify({
      username: "testcustomer",
      email: "customer@example.com",
      display_name: "Test Customer",
      password: "SecurePassword123",
    });

    fetchMock.mockResolvedValueOnce(
      jsonResponse({ registered: true }, 201),
    );

    await apiRequest("/auth/register", {
      method: "POST",
      body,
      signal: controller.signal,
      credentials: "same-origin",
      cache: "no-store",
    });

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/v1/auth/register",
      expect.objectContaining({
        method: "POST",
        body,
        signal: controller.signal,
        credentials: "same-origin",
        cache: "no-store",
      }),
    );
  });

  it.each([
    {
      status: 400,
      code: "invalid_request",
    },
    {
      status: 403,
      code: "invalid_origin",
    },
    {
      status: 409,
      code: "account_conflict",
    },
    {
      status: 413,
      code: "request_too_large",
    },
    {
      status: 415,
      code: "unsupported_media_type",
    },
    {
      status: 422,
      code: "validation_failed",
    },
    {
      status: 429,
      code: "rate_limit_exceeded",
    },
    {
      status: 500,
      code: "internal_error",
    },
  ])(
    "throws an APIError for HTTP $status ($code)",
    async ({ status, code }) => {
      const message = "Example server error.";

      fetchMock.mockResolvedValueOnce(
        jsonResponse({ code, message }, status),
      );

      const request = apiRequest("/example");

      await expect(request).rejects.toBeInstanceOf(APIError);

      await expect(request).rejects.toMatchObject({
        name: "APIError",
        status,
        code,
        message,
      });
    },
  );

  it.each([
    {
      name: "missing code",
      body: { message: "Example error" },
    },
    {
      name: "missing message",
      body: { code: "example_error" },
    },
    {
      name: "invalid code type",
      body: { code: 123, message: "Example error" },
    },
    {
      name: "invalid message type",
      body: { code: "example_error", message: 123 },
    },
    {
      name: "empty object",
      body: {},
    },
    {
      name: "null response",
      body: null,
    },
    {
      name: "array response",
      body: [],
    },
    {
      name: "string response",
      body: "Example error",
    },
  ])(
    "uses a fallback error for $name",
    async ({ body }) => {
      fetchMock.mockResolvedValueOnce(
        jsonResponse(body, 500),
      );

      await expect(
        apiRequest("/example"),
      ).rejects.toMatchObject({
        name: "APIError",
        status: 500,
        code: "unexpected_error",
        message: "An unexpected error occurred.",
      });
    },
  );

  it.each([
    {
      name: "HTML response",
      body: "<html>502 Bad Gateway</html>",
    },
    {
      name: "plaintext response",
      body: "Service unavailable",
    },
    {
      name: "malformed JSON",
      body: '{"code":',
    },
    {
      name: "empty response",
      body: "",
    },
  ])(
    "uses a fallback error for an unsuccessful $name",
    async ({ body }) => {
      fetchMock.mockResolvedValueOnce(
        new Response(body, {
          status: 502,
        }),
      );

      await expect(
        apiRequest("/example"),
      ).rejects.toMatchObject({
        name: "APIError",
        status: 502,
        code: "unexpected_error",
        message: "An unexpected error occurred.",
      });
    },
  );

  it("propagates network errors", async () => {
    const error = new TypeError("Failed to fetch");

    fetchMock.mockRejectedValueOnce(error);

    await expect(
      apiRequest("/health"),
    ).rejects.toBe(error);
  });

  it("propagates request cancellation", async () => {
    const error = new DOMException(
      "The operation was aborted.",
      "AbortError",
    );

    fetchMock.mockRejectedValueOnce(error);

    await expect(
      apiRequest("/health"),
    ).rejects.toBe(error);
  });

  it("rejects malformed JSON in a successful response", async () => {
    fetchMock.mockResolvedValueOnce(
      new Response("Invalid JSON", {
        status: 200,
      }),
    );

    await expect(
      apiRequest("/health"),
    ).rejects.toBeInstanceOf(SyntaxError);
  });
});
