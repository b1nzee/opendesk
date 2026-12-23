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
  MemoryRouter,
  Routes,
  Route,
} from "react-router";

import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import { RegistrationPage } from "./RegistrationPage";

import {
  register,
  type RegistrationRequest,
} from "@/lib/api/registration";

import { APIError } from "@/lib/api/client";
import { instanceStatusQueryKey } from "@/hooks/useInstanceStatus";

vi.mock("@/lib/api/registration", () => ({
  register: vi.fn(),
}));

const registerMock = vi.mocked(register);

const validRequest: RegistrationRequest = {
  username: "testcustomer",
  display_name: "Test Customer",
  email: "customer@example.com",
  password: "SecurePassword123",
};

let queryClient: QueryClient;

function renderRegistrationPage() {
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={["/register"]}>
        <Routes>
          <Route
            path="/register"
            element={<RegistrationPage />}
          />

          <Route
            path="/login"
            element={<h1>Login page</h1>}
          />
        </Routes>
      </MemoryRouter>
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
  fillField("Username", validRequest.username);
  fillField("Display name", validRequest.display_name);
  fillField("Email address", validRequest.email);
  fillField("Password", validRequest.password);
  fillField("Confirm password", validRequest.password);
}

function submitForm() {
  fireEvent.click(
    screen.getByRole("button", {
      name: "Create account",
    }),
  );
}

function assertSensitiveFieldsCleared() {
  expect(
    screen.getByLabelText("Password", { exact: true }),
  ).toHaveValue("");

  expect(
    screen.getByLabelText("Confirm password", {
      exact: true,
    }),
  ).toHaveValue("");
}

beforeEach(() => {
  registerMock.mockReset();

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

describe("RegistrationPage", () => {
  it("renders the registration form", () => {
    renderRegistrationPage();

    expect(
      screen.getByRole("heading", {
        name: "Create an account",
      }),
    ).toBeInTheDocument();

    for (const label of [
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
      screen.queryByLabelText("Setup token"),
    ).not.toBeInTheDocument();

    expect(
      screen.getByRole("button", {
        name: "Create account",
      }),
    ).toBeEnabled();

    expect(registerMock).not.toHaveBeenCalled();
  });

  it("masks password fields", () => {
    renderRegistrationPage();

    for (const label of [
      "Password",
      "Confirm password",
    ]) {
      expect(
        screen.getByLabelText(label, { exact: true }),
      ).toHaveAttribute("type", "password");
    }
  });

  it("provides a link to the login page", async () => {
    renderRegistrationPage();

    const link = screen.getByRole("link", {
      name: "Sign in",
    });

    expect(link).toHaveAttribute("href", "/login");

    fireEvent.click(link);

    expect(
      await screen.findByRole("heading", {
        name: "Login page",
      }),
    ).toBeInTheDocument();
  });

  it("rejects an empty form without calling the API", async () => {
    renderRegistrationPage();
    submitForm();

    expect(
      screen.getByText("Enter a valid email address."),
    ).toBeInTheDocument();

    expect(
      screen.getByText("Confirm your password."),
    ).toBeInTheDocument();

    expect(
      screen.getByLabelText("Username", { exact: true }),
    ).toHaveAttribute("aria-invalid", "true");

    expect(registerMock).not.toHaveBeenCalled();

    await waitFor(() => {
      expect(
        screen.getByLabelText("Username", {
          exact: true,
        }),
      ).toHaveFocus();
    });
  });

  it("rejects mismatched passwords", async () => {
    renderRegistrationPage();
    fillValidForm();

    fillField("Confirm password", "DifferentPassword123");

    submitForm();

    expect(
      screen.getByText("Passwords do not match."),
    ).toBeInTheDocument();

    expect(registerMock).not.toHaveBeenCalled();

    await waitFor(() => {
      expect(
        screen.getByLabelText("Confirm password", {
          exact: true,
        }),
      ).toHaveFocus();
    });
  });

  it("clears a field validation error when the field is edited", () => {
    renderRegistrationPage();

    submitForm();

    expect(
      screen.getByText("Enter a valid email address."),
    ).toBeInTheDocument();

    fillField("Email address", validRequest.email);

    expect(
      screen.queryByText("Enter a valid email address."),
    ).not.toBeInTheDocument();

    expect(
      screen.getByLabelText("Email address", {
        exact: true,
      }),
    ).toHaveAttribute("aria-invalid", "false");

    expect(
      screen.getByLabelText("Username", { exact: true }),
    ).toHaveAttribute("aria-invalid", "true");
  });

  it("submits only the fields accepted by the registration API", async () => {
    registerMock.mockResolvedValueOnce({
      registered: true,
    });

    renderRegistrationPage();
    fillValidForm();
    submitForm();

    await screen.findByRole("heading", {
      name: "Account created",
    });

    expect(registerMock).toHaveBeenCalledTimes(1);

    const submittedRequest = registerMock.mock.calls[0][0];

    expect(submittedRequest).toEqual(validRequest);

    expect(submittedRequest).not.toHaveProperty(
      "confirm_password",
    );

    expect(submittedRequest).not.toHaveProperty(
      "setup_token",
    );

    expect(submittedRequest).not.toHaveProperty(
      "role_id",
    );
  });

  it("displays a success confirmation after registration", async () => {
    registerMock.mockResolvedValueOnce({
      registered: true,
    });

    renderRegistrationPage();
    fillValidForm();
    submitForm();

    expect(
      await screen.findByRole("heading", {
        name: "Account created",
      }),
    ).toBeInTheDocument();

    expect(
      screen.getByRole("status"),
    ).toHaveTextContent("Your registration is complete.");

    expect(
      screen.queryByLabelText("Password", { exact: true }),
    ).not.toBeInTheDocument();

    expect(
      screen.queryByRole("button", {
        name: "Create account",
      }),
    ).not.toBeInTheDocument();

    const link = screen.getByRole("link", {
      name: "Continue to sign in",
    });

    expect(link).toHaveAttribute("href", "/login");

    fireEvent.click(link);

    expect(
      await screen.findByRole("heading", {
        name: "Login page",
      }),
    ).toBeInTheDocument();
  });

  it("disables form inputs and prevents duplicate submissions", async () => {
    let completeRegistration!: (
      value: { registered: boolean },
    ) => void;

    registerMock.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          completeRegistration = resolve;
        }),
    );

    renderRegistrationPage();
    fillValidForm();
    submitForm();

    const pendingButton = await screen.findByRole("button", {
      name: "Creating account...",
    });

    expect(pendingButton).toBeDisabled();

    for (const label of [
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

    expect(registerMock).toHaveBeenCalledTimes(1);

    await act(async () => {
      completeRegistration({
        registered: true,
      });
    });

    expect(
      await screen.findByRole("heading", {
        name: "Account created",
      }),
    ).toBeInTheDocument();

    expect(registerMock).toHaveBeenCalledTimes(1);
  });

  it.each([
    {
      status: 422,
      code: "validation_failed",
      expected:
        "Some of the submitted account information is invalid.",
    },
    {
      status: 403,
      code: "registration_disabled",
      expected: "Public registration is currently disabled.",
    },
    {
      status: 409,
      code: "installation_incomplete",
      expected: "OpenDesk has not been installed.",
    },
    {
      status: 409,
      code: "account_conflict",
      expected:
        "An account with the submitted information already exists.",
    },
    {
      status: 429,
      code: "rate_limit_exceeded",
      expected: "Too many registration attempts.",
    },
    {
      status: 403,
      code: "invalid_origin",
      expected: "Registration is unavailable from this address.",
    },
    {
      status: 413,
      code: "request_too_large",
      expected:
        "The submitted information exceeds the permitted size.",
    },
    {
      status: 500,
      code: "internal_error",
      expected:
        "An unexpected error occurred while creating your account.",
    },
  ])(
    "handles API error $code",
    async ({ status, code, expected }) => {
      registerMock.mockRejectedValueOnce(
        new APIError(
          status,
          code,
          "Sensitive internal error details",
        ),
      );

      renderRegistrationPage();
      fillValidForm();
      submitForm();

      const alert = await screen.findByRole("alert");

      expect(alert).toHaveTextContent(expected);

      expect(alert).not.toHaveTextContent(
        "Sensitive internal error details",
      );

      await waitFor(assertSensitiveFieldsCleared);

      expect(registerMock).toHaveBeenCalledTimes(1);
    },
  );

  it.each([
    {
      status: 403,
      code: "registration_disabled",
    },
    {
      status: 409,
      code: "installation_incomplete",
    },
  ])(
    "refreshes instance status for $code",
    async ({ status, code }) => {
      queryClient.setQueryData(instanceStatusQueryKey, {
        installed: true,
        registration_enabled: true,
      });

      registerMock.mockRejectedValueOnce(
        new APIError(status, code, "Registration unavailable."),
      );

      renderRegistrationPage();
      fillValidForm();
      submitForm();

      await screen.findByRole("alert");

      await waitFor(() => {
        expect(
          queryClient.getQueryState(instanceStatusQueryKey)
            ?.isInvalidated,
        ).toBe(true);
      });
    },
  );

  it("handles network failures without exposing technical details", async () => {
    registerMock.mockRejectedValueOnce(
      new TypeError("Failed to fetch"),
    );

    renderRegistrationPage();
    fillValidForm();
    submitForm();

    const alert = await screen.findByRole("alert");

    expect(alert).toHaveTextContent(
      "Unable to create your account.",
    );

    expect(alert).not.toHaveTextContent("Failed to fetch");

    await waitFor(assertSensitiveFieldsCleared);

    expect(registerMock).toHaveBeenCalledTimes(1);
  });

  it("retains non-sensitive fields after a failed registration", async () => {
    registerMock.mockRejectedValueOnce(
      new APIError(
        409,
        "account_conflict",
        "Account already exists.",
      ),
    );

    renderRegistrationPage();
    fillValidForm();
    submitForm();

    await screen.findByRole("alert");

    await waitFor(assertSensitiveFieldsCleared);

    expect(
      screen.getByLabelText("Username", { exact: true }),
    ).toHaveValue(validRequest.username);

    expect(
      screen.getByLabelText("Display name", {
        exact: true,
      }),
    ).toHaveValue(validRequest.display_name);

    expect(
      screen.getByLabelText("Email address", {
        exact: true,
      }),
    ).toHaveValue(validRequest.email);
  });

  it("reports an error when registration cannot be confirmed", async () => {
    registerMock.mockResolvedValueOnce({
      registered: false,
    });

    renderRegistrationPage();
    fillValidForm();
    submitForm();

    expect(
      await screen.findByRole("alert"),
    ).toHaveTextContent(
      "Account registration could not be confirmed.",
    );

    await waitFor(assertSensitiveFieldsCleared);
  });

  it("allows another submission following failed registration", async () => {
    registerMock
      .mockRejectedValueOnce(
        new APIError(
          409,
          "account_conflict",
          "Account already exists.",
        ),
      )
      .mockResolvedValueOnce({
        registered: true,
      });

    renderRegistrationPage();
    fillValidForm();
    submitForm();

    await screen.findByRole("alert");
    await waitFor(assertSensitiveFieldsCleared);

    fillField("Username", "anothercustomer");
    fillField("Email address", "another@example.com");
    fillField("Password", validRequest.password);
    fillField("Confirm password", validRequest.password);

    expect(
      screen.queryByRole("alert"),
    ).not.toBeInTheDocument();

    submitForm();

    expect(
      await screen.findByRole("heading", {
        name: "Account created",
      }),
    ).toBeInTheDocument();

    expect(registerMock).toHaveBeenCalledTimes(2);

    expect(registerMock.mock.calls[1][0]).toEqual({
      ...validRequest,
      username: "anothercustomer",
      email: "another@example.com",
    });
  });
});
