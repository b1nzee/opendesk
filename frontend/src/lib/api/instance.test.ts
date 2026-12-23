import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiRequest } from "./client";
import { getInstanceStatus } from "./instance";

vi.mock("./client", () => ({
  apiRequest: vi.fn(),
}));

const apiRequestMock = vi.mocked(apiRequest);

describe("getInstanceStatus", () => {
  beforeEach(() => {
    apiRequestMock.mockReset();
  });

  it.each([
    {
      installed: false,
      registration_enabled: false,
    },
    {
      installed: true,
      registration_enabled: false,
    },
    {
      installed: true,
      registration_enabled: true,
    },
  ])("returns the instance status: %j", async (status) => {
    apiRequestMock.mockResolvedValueOnce(status);

    const response = await getInstanceStatus();

    expect(response).toEqual(status);

    expect(apiRequestMock).toHaveBeenCalledTimes(1);

    expect(apiRequestMock).toHaveBeenCalledWith(
      "/instance/status",
      {
        signal: undefined,
      },
    );
  });

  it("forwards the abort signal", async () => {
    const controller = new AbortController();

    apiRequestMock.mockResolvedValueOnce({
      installed: true,
      registration_enabled: false,
    });

    await getInstanceStatus(controller.signal);

    expect(apiRequestMock).toHaveBeenCalledWith(
      "/instance/status",
      {
        signal: controller.signal,
      },
    );
  });

  it("propagates API errors", async () => {
    const error = new Error("Unable to retrieve instance status.");

    apiRequestMock.mockRejectedValueOnce(error);

    await expect(getInstanceStatus()).rejects.toBe(error);
  });
});
