import { expect, test } from "@playwright/test";

const shells = [
  {
    name: "owner dashboard",
    heading: "Everything in its place.",
    checksPlatform: true,
    url: process.env.OPEN_TAG_SMOKE_DASHBOARD_URL ?? "http://127.0.0.1:3000",
  },
  {
    name: "admin console",
    heading: "Platform overview",
    checksPlatform: true,
    url: process.env.OPEN_TAG_SMOKE_ADMIN_URL ?? "http://127.0.0.1:3001",
  },
  {
    name: "developer documentation",
    heading: "Build with Open Tag.",
    checksPlatform: false,
    url: process.env.OPEN_TAG_SMOKE_DOCS_URL ?? "http://127.0.0.1:3002",
  },
];

for (const shell of shells) {
  test(`${shell.name} renders on a clean session`, async ({ page }) => {
    const pageErrors: string[] = [];
    page.on("pageerror", (error) => pageErrors.push(error.message));

    const response = await page.goto(shell.url);
    expect(response?.ok()).toBe(true);
    await expect(page).toHaveTitle(/open tag/i);
    await expect(
      page.getByRole("heading", { level: 1, name: shell.heading, exact: true }),
    ).toBeVisible();
    if (shell.checksPlatform) {
      await expect(
        page.getByRole("status").getByText("Operational"),
      ).toBeVisible();
      await page.getByRole("link", { name: "System status" }).click();
      await expect(page).toHaveURL(/#status$/);

      await page.getByRole("button", { name: "Switch to dark theme" }).click();
      await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
      await page.reload();
      await expect(
        page.getByRole("button", { name: "Switch to light theme" }),
      ).toBeVisible();
    } else {
      await page
        .getByRole("link", { name: "Quick start", exact: true })
        .click();
      await expect(page).toHaveURL(/#quickstart$/);
    }
    expect(pageErrors).toEqual([]);
  });
}

test("dashboard retains the selected theme after reload", async ({ page }) => {
  await page.goto(shells[0].url);
  await page.getByRole("button", { name: "Switch to dark theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Switch to light theme" }),
  ).toBeVisible();
});
