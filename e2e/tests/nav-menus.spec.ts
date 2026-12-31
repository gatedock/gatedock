import { expect, test, type Page } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal } from "../helpers";

async function resetConsoleNavPrefs(page: Page) {
  const prefs: Array<[string, unknown]> = [
    ["sidebar_collapsed", false],
    ["sidebar_width", 260],
    ["sidebar_menus", []],
  ];
  for (const [key, value] of prefs) {
    const res = await page.request.put(`/api/me/preferences/console/${key}`, { data: value });
    expect(res.ok(), `reset nav pref ${key}: ${res.status()}`).toBeTruthy();
  }
}

test.describe("Console nested navigation and resize", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await resetConsoleNavPrefs(page);
    await page.reload();
    await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture", exact: true })).toBeVisible();
    await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture", exact: true })).toHaveAttribute(
      "title",
      "Mounted Fixture",
    );
    await expect(consoleNav(page).locator(".nav-category-label").first()).toHaveAttribute("title", /.+/);
  });

  test.afterEach(async ({ page }) => {
    await resetConsoleNavPrefs(page);
  });

  test("shows a two-level sub-menu, hides empty folders, and falls unmatched paths back to the category", async ({
    page,
  }) => {
    const nav = consoleNav(page);
    await expect(nav.getByRole("button", { name: "Accounting", exact: true })).toBeVisible();
    await expect(nav.getByRole("button", { name: "Empty Folder", exact: true })).toHaveCount(0);
    await expect(nav.getByRole("link", { name: "Orphan Nested", exact: true })).toBeVisible();
    await expect(nav.getByRole("link", { name: "Monthly Report", exact: true })).toHaveCount(0);

    const accounting = nav.getByRole("button", { name: "Accounting", exact: true });
    await expect(accounting).toHaveAttribute("title", "Accounting");
    await expect(accounting).toHaveAttribute("aria-expanded", "false");
    await accounting.click();
    await expect(accounting).toHaveAttribute("aria-expanded", "true");
    await expect(nav.getByRole("link", { name: "Ledger", exact: true })).toBeVisible();

    const reports = nav.getByRole("button", { name: "Reports", exact: true });
    await reports.click();
    await expect(reports).toHaveAttribute("aria-expanded", "true");
    await nav.getByRole("link", { name: "Monthly Report", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Monthly Report" })).toBeVisible();
  });

  test("keyboard expands and collapses sub-menus and persists expand state", async ({ page }) => {
    const nav = consoleNav(page);
    const accounting = nav.getByRole("button", { name: "Accounting", exact: true });
    await accounting.focus();
    await expect(accounting).toHaveAttribute("aria-expanded", "false");
    await page.keyboard.press("Enter");
    await expect(accounting).toHaveAttribute("aria-expanded", "true");
    await page.keyboard.press("ArrowRight");
    await expect(accounting).toHaveAttribute("aria-expanded", "true");
    await page.keyboard.press("ArrowLeft");
    await expect(accounting).toHaveAttribute("aria-expanded", "false");
    await page.keyboard.press("ArrowRight");
    await expect(accounting).toHaveAttribute("aria-expanded", "true");

    await page.reload();
    await expect(consoleNav(page).getByRole("button", { name: "Accounting", exact: true })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
  });

  test("opening a nested Page auto-expands its sub-menus", async ({ page }) => {
    const nav = consoleNav(page);
    await nav.getByRole("button", { name: "Accounting", exact: true }).click();
    await nav.getByRole("button", { name: "Reports", exact: true }).click();
    const monthly = nav.locator(".nav-page").filter({ hasText: "Monthly Report" });
    await monthly.getByRole("button", { name: "Pin shortcut" }).click();
    await expect(page.getByRole("navigation", { name: "Pinned shortcuts" }).getByRole("button", { name: "Monthly Report" })).toBeVisible();

    await nav.getByRole("button", { name: "Accounting", exact: true }).click();
    await expect(nav.getByRole("button", { name: "Accounting", exact: true })).toHaveAttribute("aria-expanded", "false");
    await expect(nav.getByRole("link", { name: "Monthly Report", exact: true })).toHaveCount(0);

    await page.getByRole("navigation", { name: "Pinned shortcuts" }).getByRole("button", { name: "Monthly Report" }).click();
    await expect(page.getByRole("heading", { name: "Monthly Report" })).toBeVisible();
    await expect(nav.getByRole("button", { name: "Accounting", exact: true })).toHaveAttribute("aria-expanded", "true");
    await expect(nav.getByRole("button", { name: "Reports", exact: true })).toHaveAttribute("aria-expanded", "true");
    await expect(nav.getByRole("link", { name: "Monthly Report", exact: true })).toBeVisible();

    await monthly.getByRole("button", { name: "Unpin shortcut" }).click();
  });

  test("resizes the nav, persists width, resets on double-click, and supports keyboard resizing", async ({ page }) => {
    const handle = page.getByRole("separator", { name: "Resize navigation" });
    await expect(handle).toHaveAttribute("aria-orientation", "vertical");
    const slot = page.locator(".sidebar-slot");
    const start = await slot.evaluate((el) => el.getBoundingClientRect().width);

    await handle.focus();
    await page.keyboard.press("ArrowRight");
    await page.keyboard.press("ArrowRight");
    const wider = await slot.evaluate((el) => el.getBoundingClientRect().width);
    expect(wider).toBeGreaterThan(start);

    await page.reload();
    await expect(consoleNav(page)).toBeVisible();
    const persisted = await page.locator(".sidebar-slot").evaluate((el) => el.getBoundingClientRect().width);
    expect(Math.round(persisted)).toBe(Math.round(wider));

    await page.getByRole("separator", { name: "Resize navigation" }).dblclick();
    const reset = await page.locator(".sidebar-slot").evaluate((el) => el.getBoundingClientRect().width);
    expect(Math.round(reset)).toBe(260);

    const box = await page.getByRole("separator", { name: "Resize navigation" }).boundingBox();
    expect(box).toBeTruthy();
    await page.mouse.move(box!.x + box!.width / 2, box!.y + 40);
    await page.mouse.down();
    await expect(page.getByTestId("sidebar-resize-shield")).toBeVisible();
    await page.mouse.move(box!.x + 80, box!.y + 40);
    await page.mouse.up();
    await expect(page.getByTestId("sidebar-resize-shield")).toHaveCount(0);
    const dragged = await page.locator(".sidebar-slot").evaluate((el) => el.getBoundingClientRect().width);
    expect(dragged).toBeGreaterThan(260);
    expect(dragged).toBeLessThanOrEqual(480);
  });

  test("collapsed sidebar state persists across reload", async ({ page }) => {
    await page.getByRole("button", { name: "Collapse navigation" }).click();
    await expect(page.locator(".sidebar-slot.collapsed")).toBeVisible();
    await page.reload();
    await expect(consoleNav(page)).toBeVisible();
    await expect(page.locator(".sidebar-slot.collapsed")).toBeVisible();
    await expect(page.getByRole("button", { name: "Expand navigation" })).toBeVisible();
  });

  test("collapsed rail stays compact and the flyout opens at the chosen width", async ({ page }) => {
    const handle = page.getByRole("separator", { name: "Resize navigation" });
    await handle.focus();
    for (let i = 0; i < 6; i++) {
      await page.keyboard.press("ArrowRight");
    }
    const chosen = await page.locator(".sidebar-slot").evaluate((el) => el.getBoundingClientRect().width);
    expect(chosen).toBeGreaterThan(260);

    await page.getByRole("button", { name: "Collapse navigation" }).click();
    const rail = await page.locator(".sidebar-slot").evaluate((el) => el.getBoundingClientRect().width);
    expect(rail).toBeLessThan(80);
    await expect(page.getByRole("separator", { name: "Resize navigation" })).toHaveCount(0);

    await page.locator(".sidebar").hover();
    await expect(page.locator(".sidebar.flyout")).toBeVisible();
    await expect
      .poll(async () => Math.round(await page.locator(".sidebar.flyout").evaluate((el) => el.getBoundingClientRect().width)))
      .toBe(Math.round(chosen));
  });
});
