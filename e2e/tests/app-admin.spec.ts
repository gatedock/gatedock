import { expect, test } from "@playwright/test";
import {
  ADMIN,
  consoleNav,
  createLocalUser,
  loginLocal,
  openIamPrincipals,
  openNav,
  uniqueRunId,
} from "../helpers";

test.describe("built-in App Administrator", () => {
  test("alice docks an app, grants herself access through a group, and cannot escalate IAM", async ({
    page,
    browser,
  }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const runId = uniqueRunId();
    const username = `alice-${runId}`;
    const password = `pw-${runId}`;
    const appId = `e2e-app-admin-${runId}`.toLowerCase().slice(0, 63);
    const appLabel = `Alice Calc ${runId}`;
    const groupName = `calc-users-${runId}`;
    let groupId = "";

    const alice = await createLocalUser(page.request, username, password, "Alice");
    const assign = await page.request.post(`/apps/iam/api/users/${encodeURIComponent(alice.id)}/roles`, {
      data: { role_id: "rol_system_app_admin" },
    });
    expect(assign.status(), await assign.text()).toBe(200);

    const aliceCtx = await browser.newContext();
    const alicePage = await aliceCtx.newPage();
    try {
      await loginLocal(alicePage, username, password);
      await expect(consoleNav(alicePage).getByRole("link", { name: "Docked Apps" })).toBeVisible();
      await expect(consoleNav(alicePage).getByRole("link", { name: "Users & Permissions" })).toBeVisible();
      await expect(consoleNav(alicePage).getByRole("link", { name: "Audit Log" })).toHaveCount(0);

      await openIamPrincipals(alicePage);
      await expect(alicePage.getByRole("button", { name: "Directory", exact: true })).toBeVisible();
      await expect(alicePage.getByRole("button", { name: "Add", exact: true })).toBeVisible();
      await expect(alicePage.getByRole("button", { name: "Manage Grants" })).toBeVisible();
      await expect(alicePage.getByRole("button", { name: "JWT Signing Keys", exact: true })).toHaveCount(0);
      await alicePage.getByRole("button", { name: "Add", exact: true }).click();
      const add = alicePage.getByRole("dialog", { name: "Add principal" });
      await expect(add.getByLabel("Principal type").locator("option", { hasText: "Group" })).toHaveCount(1);
      await expect(add.getByLabel("Principal type").locator("option", { hasText: "User" })).toHaveCount(0);
      await expect(add.getByLabel("Principal type").locator("option", { hasText: "Role" })).toHaveCount(0);
      await add.getByRole("button", { name: "Cancel" }).click();

      await alicePage.getByLabel("Filter Directory").fill(username);
      await alicePage.getByRole("row", { name: new RegExp(username) }).first().getByRole("checkbox").check();
      await alicePage.getByRole("button", { name: "Manage Grants" }).click();
      const grants = alicePage.getByRole("dialog", { name: "Manage Grants" });
      await grants.getByRole("combobox", { name: "Add New" }).click();
      await expect(alicePage.getByRole("option", { name: "/Routes/inventory", exact: true })).toBeVisible();
      await expect(alicePage.getByRole("option", { name: "/IAM/Users/Create", exact: true })).toHaveCount(0);
      await grants.getByRole("button", { name: "Close" }).last().click();

      const dock = await alicePage.request.post("/apps/inventory/api/apps", {
        data: { id: appId, base_url: "http://127.0.0.1:8092", nav_label_override: appLabel },
      });
      expect(dock.status(), await dock.text()).toBe(200);

      const denied = await alicePage.request.get(`/apps/${appId}/`);
      expect(denied.status()).toBe(403);
      await alicePage.goto("/");
      await expect(consoleNav(alicePage).getByRole("link", { name: "Docked Apps" })).toBeVisible();
      await expect(consoleNav(alicePage).getByRole("link", { name: appLabel })).toHaveCount(0);

      const groupRes = await alicePage.request.post("/apps/iam/api/groups", {
        data: { name: groupName },
      });
      expect(groupRes.status(), await groupRes.text()).toBe(200);
      const group = (await groupRes.json()) as { id: string };
      groupId = group.id;

      const rolesRes = await alicePage.request.get("/apps/iam/api/roles");
      expect(rolesRes.status()).toBe(200);
      const roles = (await rolesRes.json()) as Array<{ id: string; slug?: string }>;
      const appRole = roles.find((role) => role.slug === `${appId}:user`);
      expect(appRole, `${appId}:user`).toBeTruthy();

      const attach = await alicePage.request.post(`/apps/iam/api/groups/${encodeURIComponent(group.id)}/roles`, {
        data: { role_id: appRole!.id },
      });
      expect(attach.status(), await attach.text()).toBe(200);
      const member = await alicePage.request.post(`/apps/iam/api/groups/${encodeURIComponent(group.id)}/members`, {
        data: { user_id: alice.id },
      });
      expect(member.status(), await member.text()).toBe(200);

      const allowed = await alicePage.request.get(`/apps/${appId}/`);
      expect(allowed.status(), await allowed.text()).toBe(200);
      await alicePage.goto("/");
      await expect(consoleNav(alicePage).getByRole("link", { name: appLabel })).toBeVisible();

      const iamStar = await alicePage.request.post("/apps/iam/api/grants", {
        data: { principal_type: "user", principal_id: alice.id, path: "/IAM/*" },
      });
      expect(iamStar.status()).toBe(403);
      const globalAdmin = await alicePage.request.post(`/apps/iam/api/users/${encodeURIComponent(alice.id)}/roles`, {
        data: { role_id: "rol_system_global_admin" },
      });
      expect(globalAdmin.status()).toBe(403);
      const createRole = await alicePage.request.post("/apps/iam/api/roles", {
        data: { name: `denied-role-${runId}`, label: `Denied Role ${runId}` },
      });
      expect(createRole.status()).toBe(403);
      const createUser = await alicePage.request.post("/apps/iam/api/users", {
        data: { username: `denied-user-${runId}`, password: `pw-${runId}` },
      });
      expect(createUser.status()).toBe(403);

      await openNav(alicePage, "Docked Apps");
      await expect(alicePage.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
    } finally {
      await aliceCtx.close();
      await page.request.delete(`/apps/inventory/api/apps/${encodeURIComponent(appId)}`);
      if (groupId) {
        await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(groupId)}`);
      }
      await page.request.delete(`/apps/iam/api/users/${encodeURIComponent(alice.id)}`);
    }
  });
});
