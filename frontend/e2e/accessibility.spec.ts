import { test, expect } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

test("login page has no detectable WCAG violations", async ({
  page,
}) => {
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

  await page.goto("/");

  await expect(page).toHaveURL(/\/login$/);

  await expect(
    page.getByRole("heading", {
      name: "Sign in",
      exact: true,
    }),
  ).toBeVisible();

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
});
