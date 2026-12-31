import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openIamPrincipals, openNav, uniqueRunId } from "../helpers";

test.describe("Grants follow providing apps", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("disabled provider marks grants inactive and delete lists sole grants", async ({ page }) => {
    const runId = uniqueRunId();
    const appId = `e2e-books-${runId}`;
    const userName = `e2e-grant-${runId}`;
    const grantPath = `/Routes/${appId}`;

    const createdUser = await page.request.post("/apps/iam/api/users", {
      data: {
        username: userName,
        email: `${userName}@example.test`,
        display_name: userName,
        password: "grant-pw",
      },
    });
    expect(createdUser.status()).toBe(200);
    const user = await createdUser.json();

    try {
      const createdApp = await page.request.post("/apps/inventory/api/apps", {
        data: { id: appId, base_url: "http://127.0.0.1:8091" },
      });
      expect(createdApp.status()).toBe(200);

      const granted = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "user", principal_id: user.id, path: grantPath },
      });
      expect(granted.status()).toBe(200);

      const disabled = await page.request.patch(`/apps/inventory/api/apps/${appId}`, {
        data: { enabled: false },
      });
      expect(disabled.status()).toBe(200);

      await openIamPrincipals(page);
      await page.getByLabel("Filter principals").fill(userName);
      await page.getByRole("row", { name: new RegExp(userName) }).first().click();
      const principal = page.getByRole("dialog");
      await expect(principal.getByText("provider app disabled")).toBeVisible();
      await principal.getByRole("button", { name: "Close" }).last().click();

      await openNav(page, "Docked Apps");
      const row = page.getByRole("row").filter({ hasText: appId });
      await row.getByRole("button", { name: "Remove Docked App" }).click();
      const dialog = page.getByRole("dialog", { name: `Remove ${appId}` });
      await expect(dialog).toBeVisible();
      await expect(dialog.getByText(grantPath)).toBeVisible();
      const checkbox = dialog.getByLabel(/Also delete these \d+ grants/);
      await expect(checkbox).toBeChecked();
      await dialog.getByRole("button", { name: "Cancel" }).click();
    } finally {
      await page.request.delete(`/apps/inventory/api/apps/${appId}?delete_grants=true`);
      await page.request.patch(`/apps/iam/api/users/${user.id}`, { data: { disabled: true } });
    }
  });

  test("disabled app marks managed roles inactive and delete lists those roles", async ({ page }) => {
    const runId = uniqueRunId();
    const appId = `e2e-roles-${runId}`;
    const userName = `e2e-role-${runId}`;
    const roleSlug = `${appId}:viewer`;

    const createdUser = await page.request.post("/apps/iam/api/users", {
      data: {
        username: userName,
        email: `${userName}@example.test`,
        display_name: userName,
        password: "grant-pw",
      },
    });
    expect(createdUser.status()).toBe(200);
    const user = await createdUser.json();

    try {
      const createdApp = await page.request.post("/apps/inventory/api/apps", {
        data: { id: appId, base_url: "http://127.0.0.1:8091" },
      });
      expect(createdApp.status()).toBe(200);

      const rolesRes = await page.request.get("/apps/iam/api/roles");
      expect(rolesRes.status()).toBe(200);
      const roles = (await rolesRes.json()) as { id: string; slug?: string }[];
      const managed = roles.find((role) => role.slug === roleSlug);
      expect(managed, `${roleSlug} should be live-synced`).toBeTruthy();

      const assigned = await page.request.post(`/apps/iam/api/users/${user.id}/roles`, {
        data: { role_id: managed!.id },
      });
      expect(assigned.status()).toBe(200);

      const disabled = await page.request.patch(`/apps/inventory/api/apps/${appId}`, {
        data: { enabled: false },
      });
      expect(disabled.status()).toBe(200);

      await openIamPrincipals(page);
      await page.getByLabel("Filter principals").fill(roleSlug);
      await expect(page.getByText("provider app disabled")).toBeVisible();
      await page.getByRole("row", { name: new RegExp(roleSlug) }).first().click();
      const principal = page.getByRole("dialog");
      await expect(principal.getByText("provider app disabled").first()).toBeVisible();
      await principal.getByRole("button", { name: "Close" }).last().click();

      await openNav(page, "Docked Apps");
      const row = page.getByRole("row").filter({ hasText: appId });
      await row.getByRole("button", { name: "Remove Docked App" }).click();
      const dialog = page.getByRole("dialog", { name: `Remove ${appId}` });
      await expect(dialog).toBeVisible();
      await expect(dialog.getByText(roleSlug)).toBeVisible();
      await expect(dialog.getByText(/1 principal assigned or inheriting/)).toBeVisible();
      await dialog.getByRole("button", { name: "Cancel" }).click();
    } finally {
      await page.request.delete(`/apps/inventory/api/apps/${appId}?delete_grants=true`);
      await page.request.patch(`/apps/iam/api/users/${user.id}`, { data: { disabled: true } });
    }
  });
});
