import { expect, test, type Page } from "@playwright/test";
import { ADMIN, RESTRICTED, loginLocal, openNav } from "../helpers";

function windows(page: Page) {
  return page.getByTestId("gd-window");
}

test.describe("Console Page windows", () => {
  test("mounted app opens a modal overlay", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await openNav(page, "Mounted Fixture");
    await page.getByRole("button", { name: "Open modal record" }).click();

    const dialog = page.getByRole("dialog", { name: "Mounted record A" });
    await expect(dialog).toBeVisible();
    await expect(page.getByTestId("gd-window-backdrop")).toBeVisible();
    await expect(dialog.getByRole("heading", { name: "Mounted record A", level: 1 })).toBeVisible();
    await expect(dialog).toHaveAttribute("aria-modal", "true");

    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await expect(page.getByTestId("gd-window-backdrop")).toHaveCount(0);
  });

  test("mounted app opens two floating windows and can drag one", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await openNav(page, "Mounted Fixture");
    await page.getByRole("button", { name: "Open record A" }).click();
    // The floating window covers the opener. Invoke the button directly.
    await page.getByRole("button", { name: "Open record B" }).evaluate((el: HTMLButtonElement) => el.click());

    await expect(windows(page)).toHaveCount(2);
    const first = page.getByRole("dialog", { name: "Mounted record A" });
    const second = page.getByRole("dialog", { name: "Mounted record B" });
    await expect(first).toBeVisible();
    await expect(second).toBeVisible();
    await expect(first).toHaveAttribute("aria-modal", "false");

    const before = await first.boundingBox();
    expect(before).toBeTruthy();
    const bar = first.getByTestId("gd-window-titlebar");
    const barBox = await bar.boundingBox();
    expect(barBox).toBeTruthy();
    await page.mouse.move(barBox!.x + 24, barBox!.y + 12);
    await page.mouse.down();
    await page.mouse.move(barBox!.x + 140, barBox!.y + 90, { steps: 8 });
    await expect(page.getByTestId("gd-window-drag-shield")).toBeVisible();
    await page.mouse.up();
    await expect(page.getByTestId("gd-window-drag-shield")).toHaveCount(0);

    const after = await first.boundingBox();
    expect(after).toBeTruthy();
    expect(Math.abs(after!.x - before!.x) + Math.abs(after!.y - before!.y)).toBeGreaterThan(20);
  });

  test("closing a window notifies the opener with changed", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await openNav(page, "Mounted Fixture");
    await page.getByRole("button", { name: "Open record A" }).click();
    const dialog = page.getByRole("dialog", { name: "Mounted record A" });
    await expect(dialog).toBeVisible();
    await dialog.getByRole("button", { name: "Save and close" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(page.locator("[data-last-close]")).toHaveText("closed:changed");
  });

  test("denied route shows 403 inside the window", async ({ page }) => {
    await loginLocal(page, RESTRICTED.username, RESTRICTED.password);
    await openNav(page, "Mounted Fixture");
    await page.getByRole("button", { name: "Open forbidden Page" }).click();
    const dialog = page.getByTestId("gd-window");
    await expect(dialog).toBeVisible();
    await expect(dialog.frameLocator("iframe.gd-window-iframe").locator("body")).toContainText("forbidden");
  });

  test("server-rendered app opens windows through gatedock.js", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await openNav(page, "SSR Fixture");
    const home = page.frameLocator("iframe.viewport-iframe");
    await expect(home.getByRole("heading", { name: "SSR Fixture" })).toBeVisible();

    await home.getByRole("button", { name: "Open modal record" }).click();
    const modal = page.getByRole("dialog", { name: "SSR record A" });
    await expect(modal).toBeVisible();
    await expect(page.getByTestId("gd-window-backdrop")).toBeVisible();
    await expect(modal.frameLocator("iframe.gd-window-iframe").getByRole("heading", { name: "SSR record A" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(modal).toHaveCount(0);

    await home.getByRole("button", { name: "Open record A" }).evaluate((el: HTMLButtonElement) => el.click());
    await home.getByRole("button", { name: "Open record B" }).evaluate((el: HTMLButtonElement) => el.click());
    await expect(windows(page)).toHaveCount(2);
    const recordA = page.getByRole("dialog", { name: "SSR record A" });
    const recordB = page.getByRole("dialog", { name: "SSR record B" });
    await expect(recordA).toBeVisible();
    await expect(recordB).toBeVisible();
    // Record B is stacked in front; invoke Save on A directly.
    await recordA
      .frameLocator("iframe.gd-window-iframe")
      .getByRole("button", { name: "Save and close" })
      .evaluate((el: HTMLButtonElement) => el.click());
    await expect(recordA).toHaveCount(0);
    await expect(home.locator("#ssr-last-close")).toHaveText("closed:changed");
  });
});
