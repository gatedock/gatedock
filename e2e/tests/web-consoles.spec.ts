import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal, logout, openNav } from "../helpers";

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
        nav_tags: ["ops"],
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

  test("ops console keeps /ops on page URLs, reload, and login return", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.request.delete("/apps/inventory/api/consoles/ops");

    const created = await page.request.post("/apps/inventory/api/consoles", {
      data: {
        id: "ops",
        display_name: "Ops Console",
        prefix: "/ops",
        nav_tags: ["ops"],
      },
    });
    expect(created.status(), await created.text()).toBe(200);

    try {
      await page.goto("/ops");
      await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toBeVisible();
      await openNav(page, "Mounted Fixture");
      await expect(page).toHaveURL(/\/ops\/apps\/fixture-mounted\/?/);
      await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();

      await page.reload();
      await expect(page).toHaveURL(/\/ops\/apps\/fixture-mounted\/?/);
      await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toHaveCount(0);

      await logout(page);
      await page.goto("/ops/apps/fixture-mounted/");
      await expect(page).toHaveURL(/\/login\?return=/);
      expect(page.url()).toContain(encodeURIComponent("/ops/apps/fixture-mounted/"));
      await page.getByLabel("Username").fill(ADMIN.username);
      await page.getByLabel("Password").fill(ADMIN.password);
      await page.getByRole("button", { name: "Sign in" }).click();
      await expect(page).toHaveURL(/\/ops\/apps\/fixture-mounted\/?/);
      await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toHaveCount(0);
    } finally {
      await page.request.delete("/apps/inventory/api/consoles/ops");
    }
  });

  test("fallback app keeps legacy URLs inside console chrome", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.request.delete("/apps/inventory/api/consoles/desk");

    const created = await page.request.post("/apps/inventory/api/consoles", {
      data: {
        id: "desk",
        display_name: "Desk Console",
        prefix: "/desk",
        fallback_app: "fixture-ssr",
      },
    });
    expect(created.status(), await created.text()).toBe(200);

    try {
      await page.goto("/desk/other.php");
      await expect(page).toHaveURL(/\/desk\/other\.php$/);
      await expect(consoleNav(page)).toBeVisible();
      const frame = page.frameLocator("iframe.viewport-iframe");
      await expect(frame.getByRole("heading", { name: "Legacy other" })).toBeVisible();
      await expect(frame.locator("#legacy-logo")).toHaveJSProperty("naturalWidth", 1);

      await frame.getByRole("link", { name: "Next page" }).click();
      await expect(frame.getByRole("heading", { name: "Legacy next" })).toBeVisible();
      await expect(page).toHaveURL(/\/desk\/other\.php$/);

      await page.reload();
      await expect(page).toHaveURL(/\/desk\/other\.php$/);
      await expect(consoleNav(page)).toBeVisible();
      await expect(page.frameLocator("iframe.viewport-iframe").getByRole("heading", { name: "Legacy other" })).toBeVisible();
    } finally {
      await page.request.delete("/apps/inventory/api/consoles/desk");
    }
  });

  test("admin can open the Web Consoles page", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.goto("/apps/inventory/consoles");
    await expect(page.getByRole("heading", { name: "Web Consoles" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "default", exact: true })).toBeVisible();
  });
});
