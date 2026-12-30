import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal } from "../helpers";

test.describe("Console nested navigation and resize", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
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
    await page.goto("/apps/fixture-mounted/reports/monthly");
    const nav = consoleNav(page);
    await expect(nav.getByRole("button", { name: "Accounting", exact: true })).toHaveAttribute("aria-expanded", "true");
    await expect(nav.getByRole("button", { name: "Reports", exact: true })).toHaveAttribute("aria-expanded", "true");
    await expect(nav.getByRole("link", { name: "Monthly Report", exact: true })).toBeVisible();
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
    const flyout = await page.locator(".sidebar.flyout").evaluate((el) => el.getBoundingClientRect().width);
    expect(Math.round(flyout)).toBe(Math.round(chosen));
  });
});
