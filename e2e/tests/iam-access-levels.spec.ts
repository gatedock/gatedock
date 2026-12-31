import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal, openIamPrincipals, uniqueRunId } from "../helpers";

test.describe("IAM fine-grained access levels", () => {
  test("limited IAM user sees only allowed actions", async ({ page, browser }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const runId = uniqueRunId();
    const username = `iam-limited-${runId}`;
    const password = `pw-${runId}`;

    const created = await page.request.post("/apps/iam/api/users", {
      data: {
        username,
        email: `${username}@example.test`,
        display_name: username,
        password,
      },
    });
    expect(created.status()).toBe(200);
    const user = (await created.json()) as { id: string };

    for (const path of ["/Routes/iam/*", "/IAM/Directory/Read", "/IAM/Users/Create"]) {
      const grant = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "user", principal_id: user.id, path },
      });
      expect(grant.status(), path).toBe(200);
    }

    const limited = await browser.newContext();
    const limitedPage = await limited.newPage();
    try {
      await loginLocal(limitedPage, username, password);
      await expect(consoleNav(limitedPage).getByRole("link", { name: "Users & Permissions" })).toBeVisible();
      await openIamPrincipals(limitedPage);
      await expect(limitedPage.getByRole("button", { name: "Directory", exact: true })).toBeVisible();
      await expect(limitedPage.getByRole("button", { name: "Add", exact: true })).toBeVisible();
      await expect(limitedPage.getByRole("button", { name: "Manage Grants" })).toBeVisible();
      await expect(limitedPage.getByRole("button", { name: "All tokens", exact: true })).toHaveCount(0);
      await expect(limitedPage.getByRole("button", { name: "JWT Signing Keys", exact: true })).toHaveCount(0);

      await limitedPage.getByRole("button", { name: "Add", exact: true }).click();
      const add = limitedPage.getByRole("dialog", { name: "Add principal" });
      await expect(add.getByLabel("Principal type")).toBeVisible();
      await add.getByLabel("Principal type").selectOption("user");
      await expect(add.getByLabel("Principal type").locator("option", { hasText: "Group" })).toHaveCount(0);
      await expect(add.getByLabel("Principal type").locator("option", { hasText: "Role" })).toHaveCount(0);
      await add.getByRole("button", { name: "Cancel" }).click();

      await limitedPage.getByRole("row", { name: /admin/ }).first().getByRole("checkbox").check();
      await limitedPage.getByRole("button", { name: "Manage Grants" }).click();
      const grants = limitedPage.getByRole("dialog", { name: "Manage Grants" });
      await grants.getByRole("combobox", { name: "Add New" }).click();
      await expect(limitedPage.getByRole("option", { name: "/*", exact: true })).toHaveCount(0);
      await expect(limitedPage.getByRole("option", { name: "/Routes/inventory", exact: true })).toHaveCount(0);
      await grants.getByRole("button", { name: "Close" }).last().click();

      await limitedPage.getByLabel("Filter Directory").fill("admin");
      await limitedPage.getByRole("row", { name: /admin/ }).first().click();
      const dialog = limitedPage.getByRole("dialog");
      await expect(dialog.getByRole("button", { name: "Save" })).toHaveCount(0);
      await expect(dialog.getByRole("button", { name: "Delete" })).toHaveCount(0);
      await expect(dialog.getByRole("button", { name: "Reset password" })).toHaveCount(0);
      await dialog.getByRole("button", { name: "Close" }).last().click();

      const denied = await limitedPage.request.post("/apps/iam/api/groups", {
        data: { name: `denied-${runId}` },
      });
      expect(denied.status()).toBe(403);
    } finally {
      await limited.close();
      await page.request.delete(`/apps/iam/api/users/${encodeURIComponent(user.id)}`);
    }
  });
});
