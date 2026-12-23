import { test, expect, type Page } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

interface InstanceStatus {
  installed: boolean;
  registration_enabled: boolean;
}

interface MockAPIError {
  status: number;
  code: string;
  message: string;
}

interface MockAPIOptions {
  instance: InstanceStatus;
  setupError?: MockAPIError;
  registrationError?: MockAPIError;
  unavailable?: boolean;
}

const account = {
  username: "testcustomer",
  display_name: "Test Customer",
  email: "customer@example.com",
  password: "SecurePassword123",
};

const setupToken = "example-setup-token";

async function mockAPI(
  page: Page,
  options: MockAPIOptions,
) {
  const instance = { ...options.instance };

  let unavailable = options.unavailable ?? false;

  const setupRequests: unknown[] = [];
  const registrationRequests: unknown[] = [];

  await page.route("**/api/v1/**", async (route) => {
    const url = new URL(route.request().url());
    const method = route.request().method();

    if (
      url.pathname === "/api/v1/instance/status" &&
      method === "GET"
    ) {
      if (unavailable) {
        await route.fulfill({
          status: 503,
          json: {
            code: "internal_error",
            message: "Service unavailable.",
          },
        });

        return;
      }

      await route.fulfill({
        status: 200,
        json: instance,
        headers: {
          "Cache-Control": "no-store",
        },
      });

      return;
    }

    if (
      url.pathname === "/api/v1/setup" &&
      method === "POST"
    ) {
      setupRequests.push(
        route.request().postDataJSON(),
      );

      if (options.setupError) {
        await route.fulfill({
          status: options.setupError.status,
          json: {
            code: options.setupError.code,
            message: options.setupError.message,
          },
        });

        return;
      }

      instance.installed = true;
      instance.registration_enabled = false;

      await route.fulfill({
        status: 201,
        json: {
          installed: true,
        },
      });

      return;
    }

    if (
      url.pathname === "/api/v1/auth/register" &&
      method === "POST"
    ) {
      registrationRequests.push(
        route.request().postDataJSON(),
      );

      if (options.registrationError) {
        await route.fulfill({
          status: options.registrationError.status,
          json: {
            code: options.registrationError.code,
            message: options.registrationError.message,
          },
        });

        return;
      }

      await route.fulfill({
        status: 201,
        json: {
          registered: true,
        },
      });

      return;
    }

    // Prevent unexpected API requests from reaching
    // the real backend.
    await route.fulfill({
      status: 404,
      json: {
        code: "unexpected_request",
        message: "Unexpected browser test API request.",
      },
    });
  });

  return {
    setupRequests,
    registrationRequests,

    setUnavailable(value: boolean) {
      unavailable = value;
    },
  };
}

async function fillAccountFields(page: Page) {
  await page.getByLabel("Username", {
    exact: true,
  }).fill(account.username);

  await page.getByLabel("Display name", {
    exact: true,
  }).fill(account.display_name);

  await page.getByLabel("Email address", {
    exact: true,
  }).fill(account.email);

  await page.getByLabel("Password", {
    exact: true,
  }).fill(account.password);

  await page.getByLabel("Confirm password", {
    exact: true,
  }).fill(account.password);
}

async function assertAccessible(page: Page) {
  const results = await new AxeBuilder({ page })
    .withTags([
      "wcag2a",
      "wcag2aa",
      "wcag21a",
      "wcag21aa",
      "wcag22aa",
    ])
    .analyze();

  expect(results.violations).toEqual([]);
}

async function assertNoHorizontalOverflow(page: Page) {
  const hasOverflow = await page.evaluate(() => {
    return (
      document.documentElement.scrollWidth >
      window.innerWidth
    );
  });

  expect(hasOverflow).toBe(false);
}

test.describe("Initial installation", () => {
  test("redirects an uninstalled instance to setup", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },
    });

    await page.goto("/");

    await expect(page).toHaveURL(/\/setup$/);

    await expect(
      page.getByRole("heading", {
        name: "Set up OpenDesk",
      }),
    ).toBeVisible();
  });

  test("completes installation successfully", async ({
    page,
  }) => {
    const api = await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },
    });

    await page.goto("/setup");

    await page.getByLabel("Setup token").fill(setupToken);

    await fillAccountFields(page);

    await page.getByRole("button", {
      name: "Complete installation",
    }).click();

    await expect(page).toHaveURL(/\/login$/);

    await expect(
      page.getByRole("heading", {
        name: "Installation complete",
      }),
    ).toBeVisible();

    expect(api.setupRequests).toEqual([
      {
        setup_token: setupToken,
        ...account,
      },
    ]);

    await expect(
      page.getByLabel("Setup token"),
    ).toHaveCount(0);
  });

  test("rejects invalid installation fields", async ({
    page,
  }) => {
    const api = await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },
    });

    await page.goto("/setup");

    await page.getByRole("button", {
      name: "Complete installation",
    }).click();

    await expect(
      page.getByText("Enter your setup token."),
    ).toBeVisible();

    await expect(
      page.getByLabel("Setup token"),
    ).toBeFocused();

    expect(api.setupRequests).toHaveLength(0);
  });

  test("handles an invalid setup token", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },

      setupError: {
        status: 403,
        code: "invalid_setup_token",
        message: "Invalid setup token.",
      },
    });

    await page.goto("/setup");

    await page.getByLabel("Setup token").fill(setupToken);

    await fillAccountFields(page);

    await page.getByRole("button", {
      name: "Complete installation",
    }).click();

    await expect(
      page.getByRole("alert"),
    ).toContainText("The setup token is invalid or expired.");

    await expect(
      page.getByLabel("Setup token"),
    ).toHaveValue("");

    await expect(
      page.getByLabel("Password", { exact: true }),
    ).toHaveValue("");

    await expect(
      page.getByLabel("Confirm password"),
    ).toHaveValue("");

    await expect(page).toHaveURL(/\/setup$/);
  });

  test("supports keyboard-only form navigation", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },
    });

    await page.goto("/setup");

    await expect(
      page.getByRole("heading", {
        name: "Set up OpenDesk",
      }),
    ).toBeFocused();

    for (const label of [
      "Setup token",
      "Username",
      "Display name",
      "Email address",
      "Password",
      "Confirm password",
    ]) {
      await page.keyboard.press("Tab");

      await expect(
        page.getByLabel(label, { exact: true }),
      ).toBeFocused();
    }

    await page.keyboard.press("Tab");

    await expect(
      page.getByRole("button", {
        name: "Complete installation",
      }),
    ).toBeFocused();
  });
});

test.describe("Customer registration", () => {
  test("creates a customer account", async ({ page }) => {
    const api = await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: true,
      },
    });

    await page.goto("/register");

    await fillAccountFields(page);

    await page.getByRole("button", {
      name: "Create account",
    }).click();

    await expect(
      page.getByRole("heading", {
        name: "Account created",
      }),
    ).toBeVisible();

    expect(api.registrationRequests).toEqual([account]);

    await expect(
      page.getByLabel("Password", { exact: true }),
    ).toHaveCount(0);

    await page.getByRole("link", {
      name: "Continue to sign in",
    }).click();

    await expect(page).toHaveURL(/\/login$/);
  });

  test("rejects mismatched passwords", async ({
    page,
  }) => {
    const api = await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: true,
      },
    });

    await page.goto("/register");

    await fillAccountFields(page);

    await page.getByLabel("Confirm password").fill(
      "DifferentPassword123",
    );

    await page.getByRole("button", {
      name: "Create account",
    }).click();

    await expect(
      page.getByText("Passwords do not match."),
    ).toBeVisible();

    await expect(
      page.getByLabel("Confirm password"),
    ).toBeFocused();

    expect(api.registrationRequests).toHaveLength(0);
  });

  test("handles duplicate accounts without exposing database errors", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: true,
      },

      registrationError: {
        status: 409,
        code: "account_conflict",
        message: "Sensitive database error.",
      },
    });

    await page.goto("/register");

    await fillAccountFields(page);

    await page.getByRole("button", {
      name: "Create account",
    }).click();

    await expect(
      page.getByRole("alert"),
    ).toContainText(
      "An account with the submitted information already exists.",
    );

    await expect(
      page.getByText("Sensitive database error."),
    ).toHaveCount(0);

    await expect(
      page.getByLabel("Password", { exact: true }),
    ).toHaveValue("");
  });

  test("prevents registration when registration is disabled", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: false,
      },
    });

    await page.goto("/register");

    await expect(
      page.getByRole("heading", {
        name: "Registration unavailable",
      }),
    ).toBeVisible();

    await expect(
      page.getByRole("button", {
        name: "Create account",
      }),
    ).toHaveCount(0);
  });

  test("supports keyboard navigation through registration", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: true,
      },
    });

    await page.goto("/register");

    await expect(
      page.getByRole("heading", {
        name: "Create an account",
      }),
    ).toBeFocused();

    for (const label of [
      "Username",
      "Display name",
      "Email address",
      "Password",
      "Confirm password",
    ]) {
      await page.keyboard.press("Tab");

      await expect(
        page.getByLabel(label, { exact: true }),
      ).toBeFocused();
    }

    await page.keyboard.press("Tab");

    await expect(
      page.getByRole("button", {
        name: "Create account",
      }),
    ).toBeFocused();

    await page.keyboard.press("Tab");

    await expect(
      page.getByRole("link", {
        name: "Sign in",
        exact: true,
      }),
    ).toBeFocused();
  });
});

test.describe("Connection recovery", () => {
  test("allows retrying after the backend becomes available", async ({
    page,
  }) => {
    const api = await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },

      unavailable: true,
    });

    await page.goto("/");

    await expect(
      page.getByRole("heading", {
        name: "Unable to connect",
      }),
    ).toBeVisible();

    api.setUnavailable(false);

    await page.getByRole("button", {
      name: "Try again",
    }).click();

    await expect(page).toHaveURL(/\/setup$/);
  });
});

test.describe("Responsive layout", () => {
  for (const scenario of [
    {
      name: "setup",
      path: "/setup",
      title: "Set up OpenDesk",
      button: "Complete installation",
      instance: {
        installed: false,
        registration_enabled: false,
      },
    },
    {
      name: "registration",
      path: "/register",
      title: "Create an account",
      button: "Create account",
      instance: {
        installed: true,
        registration_enabled: true,
      },
    },
  ]) {
    test(`${scenario.name} reflows at 320px`, async ({
      page,
    }) => {
      await page.setViewportSize({
        width: 320,
        height: 640,
      });

      await mockAPI(page, {
        instance: scenario.instance,
      });

      await page.goto(scenario.path);

      await expect(
        page.getByRole("heading", {
          name: scenario.title,
        }),
      ).toBeVisible();

      await assertNoHorizontalOverflow(page);

      const button = page.getByRole("button", {
        name: scenario.button,
      });

      await button.scrollIntoViewIfNeeded();
      await expect(button).toBeInViewport();

      expect(
        (await button.boundingBox())?.height,
      ).toBeGreaterThanOrEqual(44);

      await assertAccessible(page);
    });
  }
});

test.describe("Accessibility", () => {
  test("setup form has no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },
    });

    await page.goto("/setup");

    await expect(
      page.getByRole("heading", {
        name: "Set up OpenDesk",
      }),
    ).toBeVisible();

    await assertAccessible(page);
  });

  test("setup validation errors have no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },
    });

    await page.goto("/setup");

    await page.getByRole("button", {
      name: "Complete installation",
    }).click();

    await expect(
      page.getByText("Enter your setup token."),
    ).toBeVisible();

    await assertAccessible(page);
  });

  test("registration form has no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: true,
      },
    });

    await page.goto("/register");

    await expect(
      page.getByRole("heading", {
        name: "Create an account",
      }),
    ).toBeVisible();

    await assertAccessible(page);
  });

  test("registration validation errors have no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: true,
      },
    });

    await page.goto("/register");

    await page.getByRole("button", {
      name: "Create account",
    }).click();

    await expect(
      page.getByText("Enter a valid email address."),
    ).toBeVisible();

    await assertAccessible(page);
  });

  test("registration success has no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: true,
      },
    });

    await page.goto("/register");

    await fillAccountFields(page);

    await page.getByRole("button", {
      name: "Create account",
    }).click();

    await expect(
      page.getByRole("heading", {
        name: "Account created",
      }),
    ).toBeVisible();

    await assertAccessible(page);
  });

  test("installation success has no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },
    });

    await page.goto("/setup");

    await page.getByLabel("Setup token").fill(setupToken);

    await fillAccountFields(page);

    await page.getByRole("button", {
      name: "Complete installation",
    }).click();

    await expect(
      page.getByRole("heading", {
        name: "Installation complete",
      }),
    ).toBeVisible();

    await assertAccessible(page);
  });

  test("registration unavailable has no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: true,
        registration_enabled: false,
      },
    });

    await page.goto("/register");

    await expect(
      page.getByRole("heading", {
        name: "Registration unavailable",
      }),
    ).toBeVisible();

    await assertAccessible(page);
  });

  test("connection error has no detected WCAG violations", async ({
    page,
  }) => {
    await mockAPI(page, {
      instance: {
        installed: false,
        registration_enabled: false,
      },

      unavailable: true,
    });

    await page.goto("/");

    await expect(
      page.getByRole("heading", {
        name: "Unable to connect",
      }),
    ).toBeVisible();

    await assertAccessible(page);
  });
});
