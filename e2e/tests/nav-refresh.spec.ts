import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal, uniqueRunId } from "../helpers";

test.describe("Console nav refresh", () => {
  test("removing a Docked App drops its nav entry after reload", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await expect(consoleNav(page).getByRole("link", { name: "SSR Fixture", exact: true })).toBeVisible();

    try {
      const del = await page.request.delete("/apps/inventory/api/apps/fixture-ssr");
      expect(del.status()).toBe(200);

      await page.reload();
      await expect(consoleNav(page)).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "SSR Fixture", exact: true })).toHaveCount(0);
      await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture", exact: true })).toBeVisible();

      const proxy = await page.request.get("/apps/fixture-ssr/");
      expect(proxy.status()).toBe(404);

      const audit = await page.request.get("/apps/audit/api/events?audit_note=" + encodeURIComponent("fixture-ssr"));
      expect(audit.status()).toBe(200);
      const notes = ((await audit.json()) as Array<{ path: string; audit_note?: string }>).map(
        (e) => `${e.path} ${e.audit_note ?? ""}`,
      );
      expect(notes.some((n) => n.includes("app.delete") && n.includes("fixture-ssr"))).toBeTruthy();
    } finally {
      await page.request.post("/apps/inventory/api/apps", {
        data: {
          id: "fixture-ssr",
          base_url: "http://127.0.0.1:8092",
          discovery_key: "dev-secret",
        },
      });
      await page.request.post("/apps/inventory/api/apps/fixture-ssr/refresh");
    }
  });

  test("grant add and revoke update nav after reload", async ({ browser }) => {
    const admin = await browser.newContext();
    const adminPage = await admin.newPage();
    await loginLocal(adminPage, ADMIN.username, ADMIN.password);

    const runId = uniqueRunId();
    const username = `nav-e2e-${runId}`;
    const password = `pw-${runId}`;
    let userId = "";
    let grantId = "";

    const userRes = await adminPage.request.post("/apps/iam/api/users", {
      data: {
        username,
        email: `${username}@example.com`,
        display_name: "Nav E2E",
        password,
      },
    });
    expect(userRes.status()).toBe(200);
    userId = ((await userRes.json()) as { id: string }).id;

    const userCtx = await browser.newContext();
    const userPage = await userCtx.newPage();
    try {
      await loginLocal(userPage, username, password);
      await expect(consoleNav(userPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toHaveCount(0);

      const grantRes = await adminPage.request.post("/apps/iam/api/grants", {
        data: {
          principal_type: "user",
          principal_id: userId,
          path: "/Routes/fixture-mounted/Use",
        },
      });
      expect(grantRes.status()).toBe(200);
      grantId = ((await grantRes.json()) as { id: string }).id;

      await userPage.reload();
      await expect(consoleNav(userPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toBeVisible();

      const revoke = await adminPage.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(grantId)}`);
      expect(revoke.status()).toBe(200);
      grantId = "";

      await userPage.reload();
      await expect(consoleNav(userPage)).toBeVisible();
      await expect(consoleNav(userPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toHaveCount(0);
    } finally {
      if (grantId) {
        await adminPage.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(grantId)}`);
      }
      await userCtx.close();
      await admin.close();
    }
  });
});
