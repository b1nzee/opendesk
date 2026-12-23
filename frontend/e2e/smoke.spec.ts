import { test, expect, type Page } from "@playwright/test";

async function mockInstalledInstance(page: Page) {
  await page.route(
    "**/api/v1/instance/status",
    async (route) => {
      await route.fulfill({
        status: 200,
        json: {
          installed: true,
          registration_enabled: true,
        },
      });
    },
  );
}

test("homepage redirects to login on an installed instance", async ({
  page,
}) => {
  await mockInstalledInstance(page);

  await page.goto("/");

  await expect(page).toHaveURL(/\/login$/);

  await expect(
    page.getByRole("heading", {
      name: "Sign in",
      exact: true,
    }),
  ).toBeVisible();
});

test("navigating between login and registration works", async ({
  page,
}) => {
  await mockInstalledInstance(page);

  await page.goto("/login");

  await page.getByRole("link", {
    name: "Create an account",
  }).click();

  await expect(page).toHaveURL(/\/register$/);

  await expect(
    page.getByRole("heading", {
      name: "Create an account",
    }),
  ).toBeVisible();

  await page.getByRole("link", {
    name: "Sign in",
    exact: true,
  }).click();

  await expect(page).toHaveURL(/\/login$/);

  await expect(
    page.getByRole("heading", {
      name: "Sign in",
      exact: true,
    }),
  ).toBeVisible();
});
