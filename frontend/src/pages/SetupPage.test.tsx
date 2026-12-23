import {
  act,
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

import { SetupPage } from "./SetupPage";
import { install, type SetupRequest } from "@/lib/api/setup";
import { APIError } from "@/lib/api/client";
import { instanceStatusQueryKey } from "@/hooks/useInstanceStatus";

vi.mock("@/lib/api/setup", () => ({
  install: vi.fn(),
}));

const installMock = vi.mocked(install);

const validRequest: SetupRequest = {
  setup_token: "example-setup-token",
  username: "testowner",
  display_name: "Test Owner",
  email: "owner@example.com",
  password: "SecurePassword123",
};

let queryClient: QueryClient;

function renderSetupPage() {
  return render(
    <QueryClientProvider client={queryClient}>
      <SetupPage />
    </QueryClientProvider>,
  );
}

function fillField(label: string, value: string) {
  fireEvent.change(
    screen.getByLabelText(label, { exact: true }),
    {
      target: { value },
    },
  );
}

function fillValidForm() {
  fillField("Setup token", validRequest.setup_token);
  fillField("Username", validRequest.username);
  fillField("Display name", validRequest.display_name);
  fillField("Email address", validRequest.email);
  fillField("Password", validRequest.password);
  fillField("Confirm password", validRequest.password);
}

function submitForm() {
  fireEvent.click(
    screen.getByRole("button", {
      name: "Complete installation",
    }),
  );
}

function assertSensitiveFieldsCleared() {
  expect(
    screen.getByLabelText("Setup token", { exact: true }),
  ).toHaveValue("");

  expect(
    screen.getByLabelText("Password", { exact: true }),
  ).toHaveValue("");

  expect(
    screen.getByLabelText("Confirm password", { exact: true }),
  ).toHaveValue("");
}

beforeEach(() => {
  installMock.mockReset();

  queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        retry: false,
      },
      mutations: {
        retry: false,
      },
    },
  });
});

afterEach(() => {
  cleanup();
  queryClient.clear();
});

describe("SetupPage", () => {
  it("renders the installation form", () => {
    renderSetupPage();

    expect(
      screen.getByRole("heading", {
        name: "Set up OpenDesk",
      }),
    ).toBeInTheDocument();

    for (const label of [
      "Setup token",
      "Username",
      "Display name",
      "Email address",
      "Password",
      "Confirm password",
    ]) {
      expect(
        screen.getByLabelText(label, { exact: true }),
      ).toBeInTheDocument();
    }

    expect(
      screen.getByRole("button", {
        name: "Complete installation",
      }),
    ).toBeEnabled();

    expect(installMock).not.toHaveBeenCalled();
  });

  it("masks sensitive input fields", () => {
    renderSetupPage();

    for (const label of [
      "Setup token",
      "Password",
      "Confirm password",
    ]) {
      expect(
        screen.getByLabelText(label, { exact: true }),
      ).toHaveAttribute("type", "password");
    }
  });

  it("rejects an empty form without calling the API", async () => {
    renderSetupPage();

    submitForm();

    expect(
      screen.getByText("Enter your setup token."),
    ).toBeInTheDocument();

    expect(
      screen.getByText("Enter a valid email address."),
    ).toBeInTheDocument();

    expect(
      screen.getByText("Confirm your password."),
    ).toBeInTheDocument();

    expect(
      screen.getByLabelText("Username", { exact: true }),
    ).toHaveAttribute("aria-invalid", "true");

    expect(installMock).not.toHaveBeenCalled();

    await waitFor(() => {
      expect(
        screen.getByLabelText("Setup token", {
          exact: true,
        }),
      ).toHaveFocus();
    });
  });

  it("rejects a whitespace-only setup token", () => {
    renderSetupPage();

    fillValidForm();
    fillField("Setup token", "   ");

    submitForm();

    expect(
      screen.getByText("Enter your setup token."),
    ).toBeInTheDocument();

    expect(installMock).not.toHaveBeenCalled();
  });

  it("rejects mismatched passwords", async () => {
    renderSetupPage();

    fillValidForm();
    fillField("Confirm password", "DifferentPassword123");

    submitForm();

    expect(
      screen.getByText("Passwords do not match."),
    ).toBeInTheDocument();

    expect(installMock).not.toHaveBeenCalled();

    await waitFor(() => {
      expect(
        screen.getByLabelText("Confirm password", {
          exact: true,
        }),
      ).toHaveFocus();
    });
  });

  it("clears a field validation error when the field is edited", () => {
    renderSetupPage();

    submitForm();

    expect(
      screen.getByText("Enter your setup token."),
    ).toBeInTheDocument();

    fillField("Setup token", validRequest.setup_token);

    expect(
      screen.queryByText("Enter your setup token."),
    ).not.toBeInTheDocument();

    expect(
      screen.getByLabelText("Setup token", {
        exact: true,
      }),
    ).toHaveAttribute("aria-invalid", "false");

    expect(
      screen.getByText("Enter a valid email address."),
    ).toBeInTheDocument();
  });

  it("submits only the fields accepted by the installation API", async () => {
    installMock.mockResolvedValueOnce({
      installed: true,
    });

    renderSetupPage();
    fillValidForm();
    submitForm();

    await waitFor(() => {
      expect(installMock).toHaveBeenCalledTimes(1);
    });

    const submittedRequest = installMock.mock.calls[0][0];

    expect(submittedRequest).toEqual(validRequest);

    expect(submittedRequest).not.toHaveProperty(
      "confirm_password",
    );

    await waitFor(assertSensitiveFieldsCleared);
  });

  it("clears all form fields after successful installation", async () => {
    installMock.mockResolvedValueOnce({
      installed: true,
    });

    renderSetupPage();
    fillValidForm();
    submitForm();

    await waitFor(() => {
      assertSensitiveFieldsCleared();

      for (const label of [
        "Username",
        "Display name",
        "Email address",
      ]) {
        expect(
          screen.getByLabelText(label, { exact: true }),
        ).toHaveValue("");
      }
    });

    expect(installMock).toHaveBeenCalledTimes(1);
  });

  it("disables form inputs and prevents duplicate submissions", async () => {
    let completeInstallation!: (
      value: { installed: boolean },
    ) => void;

    installMock.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          completeInstallation = resolve;
        }),
    );

    renderSetupPage();
    fillValidForm();
    submitForm();

    const pendingButton = await screen.findByRole("button", {
      name: "Completing installation...",
    });

    expect(pendingButton).toBeDisabled();

    for (const label of [
      "Setup token",
      "Username",
      "Display name",
      "Email address",
      "Password",
      "Confirm password",
    ]) {
      expect(
        screen.getByLabelText(label, { exact: true }),
      ).toBeDisabled();
    }

    const form = pendingButton.closest("form");

    expect(form).not.toBeNull();

    if (form) {
      fireEvent.submit(form);
    }

    expect(installMock).toHaveBeenCalledTimes(1);

    await act(async () => {
      completeInstallation({
        installed: true,
      });
    });

    await waitFor(() => {
      expect(
        screen.getByRole("button", {
          name: "Complete installation",
        }),
      ).toBeEnabled();
    });

    expect(installMock).toHaveBeenCalledTimes(1);
  });

  it.each([
    {
      status: 403,
      code: "invalid_setup_token",
      expected: "The setup token is invalid or expired.",
    },
    {
      status: 422,
      code: "validation_failed",
      expected: "Some of the submitted account information is invalid.",
    },
    {
      status: 429,
      code: "rate_limit_exceeded",
      expected: "Too many installation attempts.",
    },
    {
      status: 403,
      code: "invalid_origin",
      expected: "Installation is unavailable from this address.",
    },
    {
      status: 413,
      code: "request_too_large",
      expected: "The submitted information exceeds the permitted size.",
    },
    {
      status: 500,
      code: "internal_error",
      expected: "An unexpected error occurred while completing installation.",
    },
  ])(
    "handles API error $code",
    async ({ status, code, expected }) => {
      installMock.mockRejectedValueOnce(
        new APIError(
          status,
          code,
          "Sensitive internal error details",
        ),
      );

      renderSetupPage();
      fillValidForm();
      submitForm();

      const alert = await screen.findByRole("alert");

      expect(alert).toHaveTextContent(expected);

      expect(alert).not.toHaveTextContent(
        "Sensitive internal error details",
      );

      await waitFor(assertSensitiveFieldsCleared);

      expect(installMock).toHaveBeenCalledTimes(1);
    },
  );

  it("refreshes instance status when installation is already completed", async () => {
    queryClient.setQueryData(instanceStatusQueryKey, {
      installed: false,
      registration_enabled: false,
    });

    installMock.mockRejectedValueOnce(
      new APIError(
        409,
        "already_installed",
        "OpenDesk is already installed.",
      ),
    );

    renderSetupPage();
    fillValidForm();
    submitForm();

    expect(
      await screen.findByRole("alert"),
    ).toHaveTextContent(
      "OpenDesk has already been installed.",
    );

    await waitFor(() => {
      expect(
        queryClient.getQueryState(instanceStatusQueryKey)
          ?.isInvalidated,
      ).toBe(true);
    });

    await waitFor(assertSensitiveFieldsCleared);
  });

  it("handles network failures without exposing technical details", async () => {
    installMock.mockRejectedValueOnce(
      new TypeError("Failed to fetch"),
    );

    renderSetupPage();
    fillValidForm();
    submitForm();

    const alert = await screen.findByRole("alert");

    expect(alert).toHaveTextContent(
      "Unable to complete installation.",
    );

    expect(alert).not.toHaveTextContent("Failed to fetch");

    await waitFor(assertSensitiveFieldsCleared);

    expect(installMock).toHaveBeenCalledTimes(1);
  });

  it("retains non-sensitive account fields after a failed submission", async () => {
    installMock.mockRejectedValueOnce(
      new APIError(
        403,
        "invalid_setup_token",
        "Invalid setup token.",
      ),
    );

    renderSetupPage();
    fillValidForm();
    submitForm();

    await screen.findByRole("alert");

    await waitFor(assertSensitiveFieldsCleared);

    expect(
      screen.getByLabelText("Username", { exact: true }),
    ).toHaveValue(validRequest.username);

    expect(
      screen.getByLabelText("Display name", { exact: true }),
    ).toHaveValue(validRequest.display_name);

    expect(
      screen.getByLabelText("Email address", { exact: true }),
    ).toHaveValue(validRequest.email);
  });

  it("reports an error when the API cannot confirm installation", async () => {
    installMock.mockResolvedValueOnce({
      installed: false,
    });

    renderSetupPage();
    fillValidForm();
    submitForm();

    expect(
      await screen.findByRole("alert"),
    ).toHaveTextContent(
      "Installation could not be confirmed.",
    );

    await waitFor(assertSensitiveFieldsCleared);
  });

  it("allows another submission following a failed installation", async () => {
    installMock
      .mockRejectedValueOnce(
        new APIError(
          403,
          "invalid_setup_token",
          "Invalid setup token.",
        ),
      )
      .mockResolvedValueOnce({
        installed: true,
      });

    renderSetupPage();
    fillValidForm();
    submitForm();

    await screen.findByRole("alert");

    await waitFor(assertSensitiveFieldsCleared);

    fillField("Setup token", "replacement-token");
    fillField("Password", validRequest.password);
    fillField("Confirm password", validRequest.password);

    expect(
      screen.queryByRole("alert"),
    ).not.toBeInTheDocument();

    submitForm();

    await waitFor(() => {
      expect(installMock).toHaveBeenCalledTimes(2);
    });

    expect(installMock.mock.calls[1][0]).toEqual({
      ...validRequest,
      setup_token: "replacement-token",
    });

    await waitFor(assertSensitiveFieldsCleared);
  });
});
