import { test, expect } from "@playwright/test";

test("homepage loads successfully", async ({ page }) => {
  await page.route("**/api/v1/health", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ status: "ok" })
    });
  });

  await page.goto("/");

  await expect(
    page.getByRole("heading", { name: "Welcome to OpenDesk" })
  ).toBeVisible();

  await expect(
    page.getByText("Backend connected: ok")
  ).toBeVisible();
});

test("navigating to login page works", async ({ page }) => {
  await page.route("**/api/v1/health", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ status: "ok" })
    });
  });

  await page.goto("/");

  await expect(
    page.getByText("Backend connected: ok")
  ).toBeVisible();

  await page.getByRole("link", { name: "Go to login" }).click();

  await expect(page).toHaveURL(/\/login$/);

  await expect(
    page.getByRole("heading", { name: "Login" })
  ).toBeVisible();
});
