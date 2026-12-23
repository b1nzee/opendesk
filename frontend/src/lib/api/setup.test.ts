import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiRequest } from "./client";
import { install, type SetupRequest } from "./setup";

vi.mock("./client", () => ({
  apiRequest: vi.fn(),
}));

const apiRequestMock = vi.mocked(apiRequest);

const validRequest: SetupRequest = {
  setup_token: "example-setup-token",
  username: "testowner",
  email: "owner@example.com",
  display_name: "Test Owner",
  password: "SecurePassword123",
};

describe("install", () => {
  beforeEach(() => {
    apiRequestMock.mockReset();
  });

  it("sends a POST request to the setup endpoint", async () => {
    apiRequestMock.mockResolvedValueOnce({
      installed: true,
    });

    await install(validRequest);

    expect(apiRequestMock).toHaveBeenCalledTimes(1);

    expect(apiRequestMock).toHaveBeenCalledWith(
      "/setup",
      {
        method: "POST",
        body: JSON.stringify(validRequest),
      },
    );
  });

  it("returns the installation response", async () => {
    apiRequestMock.mockResolvedValueOnce({
      installed: true,
    });

    const response = await install(validRequest);

    expect(response).toEqual({
      installed: true,
    });
  });

  it("does not modify the supplied request", async () => {
    const request = { ...validRequest };

    apiRequestMock.mockResolvedValueOnce({
      installed: true,
    });

    await install(request);

    expect(request).toEqual(validRequest);
  });

  it("propagates API errors", async () => {
    const error = new Error("Installation failed.");

    apiRequestMock.mockRejectedValueOnce(error);

    await expect(install(validRequest)).rejects.toBe(error);
  });
});
