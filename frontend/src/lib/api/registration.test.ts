import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiRequest } from "./client";
import {
  register,
  type RegistrationRequest,
} from "./registration";

vi.mock("./client", () => ({
  apiRequest: vi.fn(),
}));

const apiRequestMock = vi.mocked(apiRequest);

const validRequest: RegistrationRequest = {
  username: "testcustomer",
  email: "customer@example.com",
  display_name: "Test Customer",
  password: "SecurePassword123",
};

describe("register", () => {
  beforeEach(() => {
    apiRequestMock.mockReset();
  });

  it("sends a POST request to the registration endpoint", async () => {
    apiRequestMock.mockResolvedValueOnce({
      registered: true,
    });

    await register(validRequest);

    expect(apiRequestMock).toHaveBeenCalledTimes(1);

    expect(apiRequestMock).toHaveBeenCalledWith(
      "/auth/register",
      {
        method: "POST",
        body: JSON.stringify(validRequest),
      },
    );
  });

  it("returns the registration response", async () => {
    apiRequestMock.mockResolvedValueOnce({
      registered: true,
    });

    const response = await register(validRequest);

    expect(response).toEqual({
      registered: true,
    });
  });

  it("does not modify the supplied request", async () => {
    const request = { ...validRequest };

    apiRequestMock.mockResolvedValueOnce({
      registered: true,
    });

    await register(request);

    expect(request).toEqual(validRequest);
  });

  it("propagates API errors", async () => {
    const error = new Error("Registration failed.");

    apiRequestMock.mockRejectedValueOnce(error);

    await expect(register(validRequest)).rejects.toBe(error);
  });
});
