import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";

import {
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";

import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { InstanceStatus } from "@/lib/api/instance";
import App from "./App";

const fetchMock = vi.fn<typeof fetch>();

let queryClient: QueryClient;

function renderApp(path = "/") {
  window.history.replaceState(null, "", path);

  return render(
    <QueryClientProvider client={queryClient}>
      <App />
    </QueryClientProvider>,
  );
}

function mockInstanceStatus(status: InstanceStatus) {
  fetchMock.mockImplementation(async () => {
    return new Response(JSON.stringify(status), {
      status: 200,
      headers: {
        "Content-Type": "application/json",
      },
    });
  });
}

beforeEach(() => {
  fetchMock.mockReset();
  vi.stubGlobal("fetch", fetchMock);

  queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        retryDelay: 0,
      },
    },
  });
});

afterEach(() => {
  cleanup();
  queryClient.clear();
  vi.unstubAllGlobals();

  window.history.replaceState(null, "", "/");
});

describe("App", () => {
  it("completes installation and displays confirmation", async () => {
    let installed = false;

    fetchMock.mockImplementation(async (input) => {
      if (input === "/api/v1/instance/status") {
        return new Response(
          JSON.stringify({
            installed,
            registration_enabled: false,
          }),
          { status: 200 },
        );
      }

      if (input === "/api/v1/setup") {
        installed = true;

        return new Response(
          JSON.stringify({
            installed: true,
          }),
          { status: 201 },
        );
      }

      throw new Error("Unexpected API request");
    });

    renderApp();

    await screen.findByRole("heading", {
      name: "Set up OpenDesk",
    });

    const fields = [
      ["Setup token", "example-setup-token"],
      ["Username", "testowner"],
      ["Display name", "Test Owner"],
      ["Email address", "owner@example.com"],
      ["Password", "SecurePassword123"],
      ["Confirm password", "SecurePassword123"],
    ];

    for (const [label, value] of fields) {
      fireEvent.change(
        screen.getByLabelText(label, { exact: true }),
        {
          target: { value },
        },
      );
    }

    fireEvent.click(
      screen.getByRole("button", {
        name: "Complete installation",
      }),
    );

    expect(
      await screen.findByRole("heading", {
        name: "Installation complete",
      }),
    ).toBeInTheDocument();

    expect(window.location.pathname).toBe("/login");

    expect(
      screen.getByRole("status"),
    ).toHaveTextContent(
      "OpenDesk is installed. Initial setup is complete.",
    );

    expect(
      screen.queryByLabelText("Setup token"),
    ).not.toBeInTheDocument();

    const setupCalls = fetchMock.mock.calls.filter(
      ([url]) => url === "/api/v1/setup",
    );

    expect(setupCalls).toHaveLength(1);

    expect(
      JSON.parse(String(setupCalls[0][1]?.body)),
    ).toEqual({
      setup_token: "example-setup-token",
      username: "testowner",
      display_name: "Test Owner",
      email: "owner@example.com",
      password: "SecurePassword123",
    });
  });

  it("requests the instance status on startup", async () => {
    mockInstanceStatus({
      installed: false,
      registration_enabled: false,
    });

    renderApp();

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "/api/v1/instance/status",
        expect.objectContaining({
          headers: expect.any(Headers),
          signal: expect.any(AbortSignal),
        }),
      );
    });

    await waitFor(() => {
      expect(window.location.pathname).toBe("/setup");
    });
  });

  it("redirects to setup when OpenDesk is not installed", async () => {
    mockInstanceStatus({
      installed: false,
      registration_enabled: false,
    });

    renderApp();

    await waitFor(() => {
      expect(window.location.pathname).toBe("/setup");
    });
  });

  it.each([true, false])(
    "redirects to login after installation with registration enabled: %s",
    async (registrationEnabled) => {
      mockInstanceStatus({
        installed: true,
        registration_enabled: registrationEnabled,
      });

      renderApp();

      await waitFor(() => {
        expect(window.location.pathname).toBe("/login");
      });
    },
  );

  it("allows registration when enabled", async () => {
    mockInstanceStatus({
      installed: true,
      registration_enabled: true,
    });

    renderApp("/register");

    expect(
      await screen.findByRole("heading", {
        name: "Create an account",
      }),
    ).toBeInTheDocument();

    expect(window.location.pathname).toBe("/register");
  });

  it("displays a message when registration is disabled", async () => {
    mockInstanceStatus({
      installed: true,
      registration_enabled: false,
    });

    renderApp("/register");

    expect(
      await screen.findByRole("heading", {
        name: "Registration unavailable",
      }),
    ).toBeInTheDocument();
  });

  it("displays an error when the backend returns an unsuccessful response", async () => {
    fetchMock.mockImplementation(async () => {
      return new Response(
        JSON.stringify({
          code: "internal_error",
          message: "Service unavailable",
        }),
        {
          status: 503,
        },
      );
    });

    renderApp();

    expect(
      await screen.findByRole("heading", {
        name: "Unable to connect",
      }),
    ).toBeInTheDocument();

    expect(
      screen.getByRole("button", {
        name: "Try again",
      }),
    ).toBeInTheDocument();

    expect(window.location.pathname).toBe("/");
  });

  it("displays an error when the backend cannot be reached", async () => {
    fetchMock.mockRejectedValue(
      new TypeError("Failed to fetch"),
    );

    renderApp();

    expect(
      await screen.findByRole("heading", {
        name: "Unable to connect",
      }),
    ).toBeInTheDocument();

    expect(
      screen.queryByText("Failed to fetch"),
    ).not.toBeInTheDocument();
  });

  it("displays a loading message while instance status is pending", () => {
    fetchMock.mockImplementation(
      () => new Promise(() => {}),
    );

    renderApp();

    expect(screen.getByRole("status")).toHaveTextContent(
      "Checking OpenDesk instance status...",
    );

    expect(window.location.pathname).toBe("/");
  });
});
