import {
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";

import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";

import {
  MemoryRouter,
  Route,
  Routes,
  useLocation,
} from "react-router";

import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import { getInstanceStatus } from "@/lib/api/instance";
import { InstanceGuard } from "./InstanceGuard";

vi.mock("@/lib/api/instance", () => ({
  getInstanceStatus: vi.fn(),
}));

const getInstanceStatusMock = vi.mocked(getInstanceStatus);

let queryClient: QueryClient;

function CurrentLocation() {
  const location = useLocation();

  return (
    <span data-testid="current-location">
      {location.pathname}
    </span>
  );
}

function renderGuard(path: string) {
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <CurrentLocation />

        <Routes>
          <Route element={<InstanceGuard />}>
            <Route index element={null} />

            <Route
              path="/setup"
              element={<h1>Setup page</h1>}
            />

            <Route
              path="/login"
              element={<h1>Login page</h1>}
            />

            <Route
              path="/register"
              element={<h1>Registration page</h1>}
            />
          </Route>
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  vi.resetAllMocks();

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
});

describe("InstanceGuard", () => {
  it("displays a loading state while retrieving instance status", () => {
    getInstanceStatusMock.mockImplementation(
      () => new Promise(() => {}),
    );

    renderGuard("/");

    expect(screen.getByRole("status").textContent).toContain(
      "Checking OpenDesk instance status...",
    );

    expect(
      screen.queryByRole("heading", { name: "Setup page" }),
    ).toBeNull();

    expect(
      screen.queryByRole("heading", { name: "Login page" }),
    ).toBeNull();

    expect(
      screen.queryByRole("heading", {
        name: "Registration page",
      }),
    ).toBeNull();
  });

  it("displays an error when instance status cannot be retrieved", async () => {
    getInstanceStatusMock.mockRejectedValue(
      new Error("Database unavailable"),
    );

    renderGuard("/");

    await screen.findByRole("heading", {
      name: "Unable to connect",
    });

    expect(screen.getByRole("alert").textContent).toContain(
      "OpenDesk could not retrieve the instance status.",
    );

    expect(
      screen.getByRole("button", {
        name: "Try again",
      }),
    ).toBeDefined();

    expect(
      screen.queryByRole("heading", { name: "Setup page" }),
    ).toBeNull();

    expect(
      screen.queryByText("Database unavailable"),
    ).toBeNull();
  });

  it("allows the user to retry a failed request", async () => {
    getInstanceStatusMock
      .mockRejectedValueOnce(new Error("Connection failed"))
      .mockRejectedValueOnce(new Error("Connection failed"));

    renderGuard("/");

    const retryButton = await screen.findByRole("button", {
      name: "Try again",
    });

    expect(getInstanceStatusMock).toHaveBeenCalledTimes(2);

    getInstanceStatusMock.mockResolvedValueOnce({
      installed: false,
      registration_enabled: false,
    });

    fireEvent.click(retryButton);

    await screen.findByRole("heading", {
      name: "Setup page",
    });

    expect(getInstanceStatusMock).toHaveBeenCalledTimes(3);

    expect(
      screen.getByTestId("current-location").textContent,
    ).toBe("/setup");
  });

  describe("incomplete installation", () => {
    it.each([
      "/",
      "/setup",
      "/login",
      "/register",
    ])(
      "displays the setup page when requesting %s",
      async (path) => {
        getInstanceStatusMock.mockResolvedValue({
          installed: false,
          registration_enabled: false,
        });

        renderGuard(path);

        await screen.findByRole("heading", {
          name: "Setup page",
        });

        expect(
          screen.getByTestId("current-location").textContent,
        ).toBe("/setup");
      },
    );

    it("prioritises installation over registration availability", async () => {
      getInstanceStatusMock.mockResolvedValue({
        installed: false,
        registration_enabled: true,
      });

      renderGuard("/register");

      await screen.findByRole("heading", {
        name: "Setup page",
      });

      expect(
        screen.getByTestId("current-location").textContent,
      ).toBe("/setup");
    });
  });

  describe("completed installation with registration disabled", () => {
    it.each([
      "/",
      "/setup",
      "/login",
    ])(
      "displays the login page when requesting %s",
      async (path) => {
        getInstanceStatusMock.mockResolvedValue({
          installed: true,
          registration_enabled: false,
        });

        renderGuard(path);

        await screen.findByRole("heading", {
          name: "Login page",
        });

        expect(
          screen.getByTestId("current-location").textContent,
        ).toBe("/login");
      },
    );

    it("displays a registration unavailable message", async () => {
      getInstanceStatusMock.mockResolvedValue({
        installed: true,
        registration_enabled: false,
      });

      renderGuard("/register");

      await screen.findByRole("heading", {
        name: "Registration unavailable",
      });

      expect(
        screen.queryByRole("heading", {
          name: "Registration page",
        }),
      ).toBeNull();

      expect(
        screen.getByTestId("current-location").textContent,
      ).toBe("/register");
    });

    it("provides a link back to the login page", async () => {
      getInstanceStatusMock.mockResolvedValue({
        installed: true,
        registration_enabled: false,
      });

      renderGuard("/register");

      const link = await screen.findByRole("link", {
        name: "Return to sign in",
      });

      expect(link.getAttribute("href")).toBe("/login");

      fireEvent.click(link);

      await screen.findByRole("heading", {
        name: "Login page",
      });

      expect(
        screen.getByTestId("current-location").textContent,
      ).toBe("/login");
    });
  });

  describe("completed installation with registration enabled", () => {
    it.each([
      "/",
      "/setup",
      "/login",
    ])(
      "displays the login page when requesting %s",
      async (path) => {
        getInstanceStatusMock.mockResolvedValue({
          installed: true,
          registration_enabled: true,
        });

        renderGuard(path);

        await screen.findByRole("heading", {
          name: "Login page",
        });

        expect(
          screen.getByTestId("current-location").textContent,
        ).toBe("/login");
      },
    );

    it("permits access to registration", async () => {
      getInstanceStatusMock.mockResolvedValue({
        installed: true,
        registration_enabled: true,
      });

      renderGuard("/register");

      await screen.findByRole("heading", {
        name: "Registration page",
      });

      expect(
        screen.getByTestId("current-location").textContent,
      ).toBe("/register");
    });
  });

  describe("alternative URL formats", () => {
    it.each([
      "/setup/",
      "/Setup",
      "/Setup/",
    ])(
      "prevents access to %s after installation",
      async (path) => {
        getInstanceStatusMock.mockResolvedValue({
          installed: true,
          registration_enabled: true,
        });

        renderGuard(path);

        await screen.findByRole("heading", {
          name: "Login page",
        });

        expect(
          screen.getByTestId("current-location").textContent,
        ).toBe("/login");
      },
    );

    it.each([
      "/register/",
      "/Register",
      "/Register/",
    ])(
      "prevents access to %s when registration is disabled",
      async (path) => {
        getInstanceStatusMock.mockResolvedValue({
          installed: true,
          registration_enabled: false,
        });

        renderGuard(path);

        await screen.findByRole("heading", {
          name: "Registration unavailable",
        });

        expect(
          screen.queryByRole("heading", {
            name: "Registration page",
          }),
        ).toBeNull();
      },
    );
  });

  it("reacts to changes in cached installation status", async () => {
    getInstanceStatusMock.mockResolvedValue({
      installed: false,
      registration_enabled: false,
    });

    renderGuard("/setup");

    await screen.findByRole("heading", {
      name: "Setup page",
    });

    queryClient.setQueryData(["instance", "status"], {
      installed: true,
      registration_enabled: false,
    });

    await waitFor(() => {
      expect(
        screen.getByTestId("current-location").textContent,
      ).toBe("/login");
    });

    await screen.findByRole("heading", {
      name: "Login page",
    });
  });
});
