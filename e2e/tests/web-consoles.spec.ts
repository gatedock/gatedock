import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal } from "../helpers";

test.describe("admin-configured Web Consoles", () => {
  test("second console at /ops serves a scoped nav", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.request.delete("/apps/inventory/api/consoles/ops");

    const created = await page.request.post("/apps/inventory/api/consoles", {
      data: {
        id: "ops",
        display_name: "Ops Console",
        prefix: "/ops",
        entrypoint: "/apps/fixture-mounted/ui/ops-console.js",
        nav_app_ids: ["fixture-mounted"],
      },
    });
    expect(created.status(), await created.text()).toBe(200);

    try {
      await page.goto("/ops");
      await expect(page.getByRole("heading", { name: "Ops Console" })).toBeVisible();
      const nav = page.getByRole("navigation", { name: "Console navigation" });
      await expect(nav.getByText("Mounted Fixture")).toBeVisible();
      await expect(nav.getByText("Users & Permissions")).toHaveCount(0);
      await expect(nav.getByText("Docked Apps")).toHaveCount(0);

      await page.goto("/");
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toBeVisible();
    } finally {
      await page.request.delete("/apps/inventory/api/consoles/ops");
    }
  });

  test("admin can open the Web Consoles page", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.goto("/apps/inventory/consoles");
    await expect(page.getByRole("heading", { name: "Web Consoles" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "default", exact: true })).toBeVisible();
  });
});
