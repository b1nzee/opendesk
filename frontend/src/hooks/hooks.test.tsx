import {
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";

import {
  act,
  cleanup,
  renderHook,
  waitFor,
} from "@testing-library/react";

import type { ReactNode } from "react";

import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import { getInstanceStatus } from "@/lib/api/instance";
import { install, type SetupRequest } from "@/lib/api/setup";
import {
  register,
  type RegistrationRequest,
} from "@/lib/api/registration";

import {
  instanceStatusQueryKey,
  useInstanceStatus,
} from "./useInstanceStatus";

import { useSetup } from "./useSetup";
import { useRegistration } from "./useRegistration";

vi.mock("@/lib/api/instance", () => ({
  getInstanceStatus: vi.fn(),
}));

vi.mock("@/lib/api/setup", () => ({
  install: vi.fn(),
}));

vi.mock("@/lib/api/registration", () => ({
  register: vi.fn(),
}));

const getInstanceStatusMock = vi.mocked(getInstanceStatus);
const installMock = vi.mocked(install);
const registerMock = vi.mocked(register);

const setupRequest: SetupRequest = {
  setup_token: "example-setup-token",
  username: "testowner",
  email: "owner@example.com",
  display_name: "Test Owner",
  password: "SecurePassword123",
};

const registrationRequest: RegistrationRequest = {
  username: "testcustomer",
  email: "customer@example.com",
  display_name: "Test Customer",
  password: "SecurePassword123",
};

let queryClient: QueryClient;

function Wrapper({ children }: { children: ReactNode }) {
  return (
    <QueryClientProvider client={queryClient}>
      {children}
    </QueryClientProvider>
  );
}

beforeEach(() => {
  vi.resetAllMocks();

  queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        retryDelay: 0,
      },
      mutations: {
        retry: 2,
        retryDelay: 0,
      },
    },
  });
});

afterEach(() => {
  cleanup();
  queryClient.clear();
});

describe("useInstanceStatus", () => {
  it("initially reports a pending state", async () => {
    getInstanceStatusMock.mockResolvedValueOnce({
      installed: false,
      registration_enabled: false,
    });

    const { result } = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    expect(result.current.isPending).toBe(true);

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });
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
  ])("returns instance status: %j", async (status) => {
    getInstanceStatusMock.mockResolvedValueOnce(status);

    const { result } = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(result.current.data).toEqual(status);
    expect(getInstanceStatusMock).toHaveBeenCalledTimes(1);

    expect(
      queryClient.getQueryData(instanceStatusQueryKey),
    ).toEqual(status);
  });

  it("forwards an abort signal", async () => {
    getInstanceStatusMock.mockResolvedValueOnce({
      installed: true,
      registration_enabled: false,
    });

    const { result } = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(getInstanceStatusMock).toHaveBeenCalledWith(
      expect.any(AbortSignal),
    );
  });

  it("shares cached data between consumers", async () => {
    const status = {
      installed: true,
      registration_enabled: true,
    };

    getInstanceStatusMock.mockResolvedValueOnce(status);

    const first = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    await waitFor(() => {
      expect(first.result.current.isSuccess).toBe(true);
    });

    const second = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    expect(second.result.current.data).toEqual(status);
    expect(getInstanceStatusMock).toHaveBeenCalledTimes(1);
  });

  it("retries a failed query once", async () => {
    getInstanceStatusMock
      .mockRejectedValueOnce(new Error("Temporary failure"))
      .mockResolvedValueOnce({
        installed: true,
        registration_enabled: false,
      });

    const { result } = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(getInstanceStatusMock).toHaveBeenCalledTimes(2);
  });

  it("reports an error after exhausting retries", async () => {
    const error = new Error(
      "Unable to retrieve instance status.",
    );

    getInstanceStatusMock.mockRejectedValue(error);

    const { result } = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });

    expect(result.current.error).toBe(error);
    expect(getInstanceStatusMock).toHaveBeenCalledTimes(2);
  });

  it("allows the query to be manually refetched", async () => {
    getInstanceStatusMock
      .mockResolvedValueOnce({
        installed: false,
        registration_enabled: false,
      })
      .mockResolvedValueOnce({
        installed: true,
        registration_enabled: false,
      });

    const { result } = renderHook(
      () => useInstanceStatus(),
      { wrapper: Wrapper },
    );

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(result.current.data?.installed).toBe(false);

    await act(async () => {
      await result.current.refetch();
    });

    await waitFor(() => {
      expect(result.current.data?.installed).toBe(true);
    });

    expect(getInstanceStatusMock).toHaveBeenCalledTimes(2);
  });
});

describe("useSetup", () => {
  it("does not automatically submit an installation request", () => {
    const { result } = renderHook(
      () => useSetup(),
      { wrapper: Wrapper },
    );

    expect(result.current.isIdle).toBe(true);
    expect(installMock).not.toHaveBeenCalled();
  });

  it("submits the supplied installation request", async () => {
    installMock.mockResolvedValueOnce({
      installed: true,
    });

    const { result } = renderHook(
      () => useSetup(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await result.current.mutateAsync(setupRequest);
    });

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(installMock).toHaveBeenCalledTimes(1);
    expect(installMock.mock.calls[0][0]).toEqual(setupRequest);

    expect(result.current.data).toEqual({
      installed: true,
    });
  });

  it("invalidates instance status after successful installation", async () => {
    queryClient.setQueryData(instanceStatusQueryKey, {
      installed: false,
      registration_enabled: false,
    });

    installMock.mockResolvedValueOnce({
      installed: true,
    });

    const { result } = renderHook(
      () => useSetup(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await result.current.mutateAsync(setupRequest);
    });

    expect(
      queryClient.getQueryState(instanceStatusQueryKey)
        ?.isInvalidated,
    ).toBe(true);
  });

  it("does not invalidate instance status after failure", async () => {
    queryClient.setQueryData(instanceStatusQueryKey, {
      installed: false,
      registration_enabled: false,
    });

    const error = new Error("Installation failed.");

    installMock.mockRejectedValue(error);

    const { result } = renderHook(
      () => useSetup(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await expect(
        result.current.mutateAsync(setupRequest),
      ).rejects.toBe(error);
    });

    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });

    expect(
      queryClient.getQueryState(instanceStatusQueryKey)
        ?.isInvalidated,
    ).toBe(false);
  });

  it("does not automatically retry failed installations", async () => {
    const error = new Error("Installation failed.");

    installMock.mockRejectedValue(error);

    const { result } = renderHook(
      () => useSetup(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await expect(
        result.current.mutateAsync(setupRequest),
      ).rejects.toBe(error);
    });

    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });

    expect(result.current.error).toBe(error);
    expect(installMock).toHaveBeenCalledTimes(1);
  });

  it("can reset the mutation state after installation", async () => {
    installMock.mockResolvedValueOnce({
      installed: true,
    });

    const { result } = renderHook(
      () => useSetup(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await result.current.mutateAsync(setupRequest);
    });

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    act(() => {
      result.current.reset();
    });

    await waitFor(() => {
      expect(result.current.isIdle).toBe(true);
    });

    expect(result.current.data).toBeUndefined();
    expect(result.current.variables).toBeUndefined();
    expect(result.current.error).toBeNull();
  });
});

describe("useRegistration", () => {
  it("does not automatically submit a registration request", () => {
    const { result } = renderHook(
      () => useRegistration(),
      { wrapper: Wrapper },
    );

    expect(result.current.isIdle).toBe(true);
    expect(registerMock).not.toHaveBeenCalled();
  });

  it("submits the supplied registration request", async () => {
    registerMock.mockResolvedValueOnce({
      registered: true,
    });

    const { result } = renderHook(
      () => useRegistration(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await result.current.mutateAsync(registrationRequest);
    });

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(registerMock).toHaveBeenCalledTimes(1);

    expect(registerMock.mock.calls[0][0]).toEqual(
      registrationRequest,
    );

    expect(result.current.data).toEqual({
      registered: true,
    });
  });

  it("does not invalidate instance status after registration", async () => {
    queryClient.setQueryData(instanceStatusQueryKey, {
      installed: true,
      registration_enabled: true,
    });

    registerMock.mockResolvedValueOnce({
      registered: true,
    });

    const { result } = renderHook(
      () => useRegistration(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await result.current.mutateAsync(registrationRequest);
    });

    expect(
      queryClient.getQueryState(instanceStatusQueryKey)
        ?.isInvalidated,
    ).toBe(false);
  });

  it("does not automatically retry failed registrations", async () => {
    const error = new Error("Registration failed.");

    registerMock.mockRejectedValue(error);

    const { result } = renderHook(
      () => useRegistration(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await expect(
        result.current.mutateAsync(registrationRequest),
      ).rejects.toBe(error);
    });

    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });

    expect(result.current.error).toBe(error);
    expect(registerMock).toHaveBeenCalledTimes(1);
  });

  it("can reset the mutation state after registration", async () => {
    registerMock.mockResolvedValueOnce({
      registered: true,
    });

    const { result } = renderHook(
      () => useRegistration(),
      { wrapper: Wrapper },
    );

    await act(async () => {
      await result.current.mutateAsync(registrationRequest);
    });

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    act(() => {
      result.current.reset();
    });

    await waitFor(() => {
      expect(result.current.isIdle).toBe(true);
    });

    expect(result.current.data).toBeUndefined();
    expect(result.current.variables).toBeUndefined();
    expect(result.current.error).toBeNull();
  });
});
