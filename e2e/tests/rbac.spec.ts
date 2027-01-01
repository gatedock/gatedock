import { expect, test } from "@playwright/test";
import { ADMIN, RESTRICTED, consoleNav, createLocalUser, grantPath, newLoggedInPage, uniqueRunId } from "../helpers";

test.describe("multi-context RBAC", () => {
  test("sidebar is filtered by grants for admin vs restricted", async ({ browser }) => {
    const admin = await newLoggedInPage(browser, ADMIN.username, ADMIN.password);
    const restricted = await newLoggedInPage(browser, RESTRICTED.username, RESTRICTED.password);

    const adminNav = consoleNav(admin.page);
    await expect(adminNav.getByRole("link", { name: "Users & Permissions" })).toBeVisible();
    await expect(adminNav.getByRole("link", { name: "Docked Apps" })).toBeVisible();
    await expect(adminNav.getByRole("link", { name: "Audit Log" })).toBeVisible();
    await expect(adminNav.getByRole("link", { name: "Mounted Fixture" })).toBeVisible();

    const restrictedNav = consoleNav(restricted.page);
    await expect(restrictedNav.getByRole("link", { name: "Mounted Fixture" })).toBeVisible();
    await expect(restrictedNav.getByRole("link", { name: "SSR Fixture" })).toBeVisible();
    await expect(restrictedNav.getByRole("link", { name: "Users & Permissions" })).toHaveCount(0);
    await expect(restrictedNav.getByRole("link", { name: "Docked Apps" })).toHaveCount(0);
    await expect(restrictedNav.getByRole("link", { name: "Audit Log" })).toHaveCount(0);

    await admin.context.close();
    await restricted.context.close();
  });

  test("non-admin gets 403 on Core Docked App admin APIs while admin succeeds", async ({ browser }) => {
    const admin = await newLoggedInPage(browser, ADMIN.username, ADMIN.password);
    const restricted = await newLoggedInPage(browser, RESTRICTED.username, RESTRICTED.password);

    const adminPaths = [
      "/apps/iam/api/users",
      "/apps/inventory/api/apps",
      "/apps/inventory/api/apps/fixture-mounted/metadata",
      "/apps/audit/api/events",
    ];
    for (const path of adminPaths) {
      const ok = await admin.page.request.get(path);
      expect(ok.status(), `admin ${path}`).toBe(200);
      const denied = await restricted.page.request.get(path);
      expect(denied.status(), `restricted ${path}`).toBe(403);
    }

    await admin.context.close();
    await restricted.context.close();
  });

  test("users manage only their own PATs", async ({ browser }) => {
    const admin = await newLoggedInPage(browser, ADMIN.username, ADMIN.password);
    const restricted = await newLoggedInPage(browser, RESTRICTED.username, RESTRICTED.password);

    const runId = uniqueRunId();
    let adminTok: { id: string } | undefined;
    let mine: { id: string; token: string } | undefined;
    let owner: Awaited<ReturnType<typeof newLoggedInPage>> | undefined;
    let ownerId = "";
    try {
      const denied = await restricted.page.request.post("/api/me/tokens", {
        data: { name: `restricted-denied-pat-${runId}` },
      });
      expect(denied.status()).toBe(403);

      const username = `pat-owner-${runId}`;
      const password = `pw-${runId}`;
      const createdUser = await createLocalUser(admin.page.request, username, password);
      ownerId = createdUser.id;
      await grantPath(admin.page.request, ownerId, "/IAM/Tokens/CreateSelf");
      await grantPath(admin.page.request, ownerId, "/Routes/fixture-api/*");
      owner = await newLoggedInPage(browser, username, password);

      const adminMint = await admin.page.request.post("/api/me/tokens", {
        data: { name: `admin-e2e-pat-${runId}`, scopes: [{ path: "/Routes/fixture-api/*" }], expires_in_days: 1 },
      });
      expect(adminMint.status()).toBe(200);
      adminTok = await adminMint.json();

      const created = await owner.page.request.post("/api/me/tokens", {
        data: { name: `owner-e2e-pat-${runId}`, scopes: [{ path: "/Routes/fixture-api/*" }], expires_in_days: 1 },
      });
      expect(created.status()).toBe(200);
      mine = await created.json();
      expect(mine.token).toMatch(/^gd_/);

      const listed = await owner.page.request.get("/api/me/tokens");
      expect(listed.status()).toBe(200);
      const tokens = (await listed.json()) as Array<{ id: string; name: string }>;
      expect(tokens.some((t) => t.id === mine!.id)).toBeTruthy();
      expect(tokens.some((t) => t.id === adminTok!.id)).toBeFalsy();

      const steal = await owner.page.request.post(`/api/me/tokens/${adminTok.id}/revoke`);
      expect(steal.status()).toBe(403);

      const revoke = await owner.page.request.post(`/api/me/tokens/${mine.id}/revoke`);
      expect(revoke.status()).toBe(200);

      const afterRevoke = await owner.page.request.get("/api/me/tokens");
      const revokedList = (await afterRevoke.json()) as Array<{ id: string; revoked_at?: string | null }>;
      expect(revokedList.some((t) => t.id === mine!.id && t.revoked_at)).toBeTruthy();

      const del = await owner.page.request.delete(`/api/me/tokens/${mine.id}`);
      expect(del.status()).toBe(200);

      const after = await owner.page.request.get("/api/me/tokens");
      const remaining = (await after.json()) as Array<{ id: string }>;
      expect(remaining.some((t) => t.id === mine!.id)).toBeFalsy();
    } finally {
      if (adminTok?.id) {
        await admin.page.request.delete(`/api/me/tokens/${adminTok.id}`);
      }
      if (mine?.id && owner) {
        await owner.page.request.delete(`/api/me/tokens/${mine.id}`);
      }
      if (owner) await owner.context.close();
      if (ownerId) {
        await admin.page.request.delete(`/apps/iam/api/users/${encodeURIComponent(ownerId)}`);
      }
      await admin.context.close();
      await restricted.context.close();
    }
  });
});
