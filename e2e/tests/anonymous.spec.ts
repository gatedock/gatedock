import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal, uniqueRunId } from "../helpers";

const ANON_BASE = process.env.E2E_ANON_BASE_URL || "http://localhost:8081";

async function grantAnonymous(request: { post: Function; get: Function }, path: string) {
  const rolesRes = await request.get("/apps/iam/api/roles");
  expect(rolesRes.status()).toBe(200);
  const roles = (await rolesRes.json()) as Array<{ id: string; slug?: string; built_in?: boolean }>;
  const anon = roles.find((r) => r.slug === "system:anonymous");
  expect(anon, "built-in Anonymous role").toBeTruthy();
  const grant = await request.post("/apps/iam/api/grants", {
    data: { principal_type: "role", principal_id: anon!.id, path },
  });
  expect(grant.status(), await grant.text()).toBe(200);
  return (await grant.json()) as { id: string };
}

test.describe("default Console allow_anonymous false", () => {
  test("unsigned Console redirects to login", async ({ page }) => {
    await page.goto("/");
    await expect(page).toHaveURL(/\/login/);
  });

  test("built-in roles are labelled and cannot be deleted", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.goto("/apps/iam/");
    await expect(page.getByRole("heading", { name: "Users & Permissions" })).toBeVisible();
    await page.getByLabel("Filter by type").selectOption("role");
    await expect(page.getByRole("cell", { name: "system:anonymous" }).first()).toBeVisible();
    await expect(page.getByRole("cell", { name: "system:authenticated" }).first()).toBeVisible();
    await expect(page.getByRole("cell", { name: "system:global-admin" }).first()).toBeVisible();
    await expect(page.getByRole("cell", { name: "system:app-admin" }).first()).toBeVisible();
    await page.getByRole("row", { name: /system:anonymous/ }).click();
    await expect(page.getByText("cannot be renamed, deleted, assigned, or inherited by another role")).toBeVisible();
    await expect(page.getByText("grants or inherited roles on Anonymous are public")).toBeVisible();
    await expect(page.locator(".gd-grid-dialog-action-buttons").getByRole("button", { name: "Delete" })).toHaveCount(0);
  });

  test("Anonymous Docked App routes work without a session", async ({ page, request }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const grant = await grantAnonymous(page.request, "/Routes/fixture-ssr/*");
    try {
      const res = await request.get("/apps/fixture-ssr/");
      expect(res.status()).toBe(200);
      expect(await res.text()).toContain("SSR Fixture");
      expect(await res.text()).toContain("anonymous");
    } finally {
      await page.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(grant.id)}`);
    }
  });
});

test.describe("default Console allow_anonymous true", () => {
  test.use({ baseURL: ANON_BASE });

  test("unsigned Console loads with Sign in and empty landing", async ({ page }) => {
    await page.goto("/");
    await expect(consoleNav(page)).toBeVisible();
    await expect(page.getByRole("link", { name: "Sign in" }).first()).toBeVisible();
    await expect(page.getByText("No pages are available without signing in.")).toBeVisible();
    await expect(page.getByRole("button", { name: /Administrator|admin/i })).toHaveCount(0);
  });

  test("nav shows only Anonymous Pages and Sign in returns to the current page", async ({
    page,
  }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const grant = await grantAnonymous(page.request, "/Routes/fixture-mounted/*");
    try {
      await page.context().clearCookies();
      await page.goto("/");
      await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toHaveCount(0);
      await page.getByRole("link", { name: "Sign in" }).first().click();
      await expect(page).toHaveURL(/\/login/);
      await page.getByLabel("Username").fill(ADMIN.username);
      await page.getByLabel("Password").fill(ADMIN.password);
      await page.getByRole("button", { name: "Sign in" }).click();
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toBeVisible();
    } finally {
      await page.request.post("/api/auth/login", { data: ADMIN });
      await page.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(grant.id)}`);
    }
  });

  test("Anonymous inherits a role and the fixture is reachable logged out", async ({ page, request }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const runId = uniqueRunId();
    const roleName = `e2e-anon-inherit-${runId}`;
    let roleId = "";
    try {
      const created = await page.request.post("/apps/iam/api/roles", {
        data: { name: roleName, label: roleName },
      });
      expect(created.status()).toBe(200);
      roleId = ((await created.json()) as { id: string }).id;
      const grant = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "role", principal_id: roleId, path: "/Routes/fixture-ssr/*" },
      });
      expect(grant.status(), await grant.text()).toBe(200);

      const roles = (await (await page.request.get("/apps/iam/api/roles")).json()) as Array<{
        id: string;
        slug?: string;
      }>;
      const anon = roles.find((r) => r.slug === "system:anonymous");
      expect(anon).toBeTruthy();
      const inherit = await page.request.post(`/apps/iam/api/roles/${anon!.id}/inherits`, {
        data: { role_id: roleId },
      });
      expect(inherit.status(), await inherit.text()).toBe(200);

      await page.context().clearCookies();
      await page.goto("/");
      await expect(consoleNav(page).getByRole("link", { name: "SSR Fixture" })).toBeVisible();
      const res = await request.get("/apps/fixture-ssr/");
      expect(res.status()).toBe(200);
      expect(await res.text()).toContain("SSR Fixture");
    } finally {
      await page.request.post("/api/auth/login", { data: ADMIN });
      const rolesRes = await page.request.get("/apps/iam/api/roles");
      if (rolesRes.ok()) {
        const roles = (await rolesRes.json()) as Array<{ id: string; slug?: string }>;
        const anon = roles.find((r) => r.slug === "system:anonymous");
        if (anon && roleId) {
          await page.request.delete(
            `/apps/iam/api/roles/${anon.id}/inherits?role_id=${encodeURIComponent(roleId)}`,
          );
        }
      }
      if (roleId) {
        await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(roleId)}`);
      }
    }
  });

  test("deep link to a Page Anonymous cannot see goes to login and back", async ({ page }) => {
    await page.goto("/apps/iam/");
    await expect(page).toHaveURL(/\/login\?return=/);
    expect(page.url()).toContain(encodeURIComponent("/apps/iam/"));
    await page.getByLabel("Username").fill(ADMIN.username);
    await page.getByLabel("Password").fill(ADMIN.password);
    await page.getByRole("button", { name: "Sign in" }).click();
    await expect(page).toHaveURL(/\/apps\/iam\/?/);
    await expect(page.getByRole("heading", { name: "Users & Permissions" })).toBeVisible();
  });
});
