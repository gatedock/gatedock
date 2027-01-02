import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openIamPrincipals, uniqueRunId } from "../helpers";

test.describe("IAM Principals", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("filters by type and search, and lists apps", async ({ page }) => {
    await openIamPrincipals(page);
    await expect(page.getByLabel("Filter Directory")).toHaveAttribute("placeholder", "Search...");
    await page.getByLabel("Filter Directory").fill("admin");
    await page.getByRole("row", { name: /admin/ }).first().click();
    const adminDialog = page.getByRole("dialog");
    await expect(adminDialog.getByRole("switch", { name: "Enabled" })).toBeVisible();
    const save = adminDialog.getByRole("button", { name: "Save" });
    await expect(save).toBeDisabled();
    const display = adminDialog.getByLabel("Display name");
    const originalDisplay = await display.inputValue();
    await display.fill(`${originalDisplay} edited`);
    await expect(save).toBeEnabled();
    await display.fill(originalDisplay);
    await expect(save).toBeDisabled();
    await adminDialog.getByRole("switch", { name: "Enabled" }).click();
    await expect(save).toBeEnabled();
    await adminDialog.getByRole("switch", { name: "Enabled" }).click();
    await expect(save).toBeDisabled();
    await display.fill(`${originalDisplay} edited`);
    await save.click();
    await expect(save).toBeDisabled();
    await expect(display).toHaveValue(`${originalDisplay} edited`);
    await display.fill(originalDisplay);
    await save.click();
    await expect(save).toBeDisabled();
    await expect(display).toHaveValue(originalDisplay);
    await adminDialog.getByRole("button", { name: "Close" }).last().click();
    await page.getByLabel("Filter Directory").fill("");
    await expect(page.getByRole("heading", { name: "Users & Permissions" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Directory" })).toBeVisible();
    await page.getByRole("button", { name: "JWT Signing Keys", exact: true }).click();
    await expect(page.getByRole("heading", { name: "JWT Signing Keys", exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Directory", exact: true }).click();
    await expect(page.getByLabel("Filter by type")).toBeVisible();
    await page.getByLabel("Filter by type").selectOption("user");
    await expect(page.getByRole("cell", { name: "admin", exact: true }).first()).toBeVisible();
    await expect(page.getByRole("cell", { name: "App", exact: true })).toHaveCount(0);
    await expect(page.getByRole("columnheader", { name: /Description/ })).toBeVisible();

    const runId = uniqueRunId();
    const groupName = `prin-desc-${runId}`;
    const description = `Directory description ${runId} with extra words that should stay on one line`;
    const created = await page.request.post("/apps/iam/api/groups", {
      data: { name: groupName, description },
    });
    expect(created.status()).toBe(200);
    const group = await created.json();
    try {
      await page.reload();
      await openIamPrincipals(page);
      await page.getByLabel("Filter by type").selectOption("all");
      await page.getByLabel("Filter Directory").fill(description);
      const row = page.getByRole("row", { name: new RegExp(groupName) }).first();
      await expect(row).toBeVisible();
      await expect(row.getByTitle(description)).toBeVisible();
    } finally {
      await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(group.id)}`);
    }

    await page.getByLabel("Filter by type").selectOption("app");
    await page.getByLabel("Filter Directory").fill("iam");
    await expect(page.getByRole("row", { name: /iam/ }).first()).toBeVisible();
    await page.getByRole("row", { name: /iam/ }).first().click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByRole("link", { name: "Open App Inventory" })).toBeVisible();
    await expect(dialog.getByRole("heading", { name: "Grants" })).toHaveCount(0);
    await expect(dialog.getByRole("heading", { name: "Member of" })).toBeVisible();
    await expect(dialog.getByText("Apps are not IAM grant principals")).toHaveCount(0);
    await dialog.getByRole("button", { name: "Close" }).last().click();
  });

  test("adds each principal type from the Add dialog", async ({ page }) => {
    const runId = uniqueRunId();
    const userName = `prin-user-${runId}`;
    const groupName = `prin-group-${runId}`;
    const roleName = `prin-role-${runId}`;
    const saName = `prin-sa-${runId}`;
    await openIamPrincipals(page);

    await page.getByRole("button", { name: "Add" }).click();
    const add = page.getByRole("dialog", { name: "Add principal" });
    await expect(add.getByLabel("Principal type")).toHaveValue("");
    await expect(add.getByRole("option", { name: "App" })).toHaveCount(0);
    await expect(add.getByText("Apps can't be added here.")).toHaveCount(0);
    await expect(add.getByText("Apps are created in App Inventory.")).toHaveCount(0);
    await expect(add.getByRole("button", { name: "Create" })).toBeDisabled();
    await add.getByRole("button", { name: "Cancel" }).click();

    await page.getByLabel("Filter by type").selectOption("user");
    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.getByRole("dialog", { name: "Add principal" }).getByLabel("Principal type")).toHaveValue("user");
    await expect(page.getByRole("dialog", { name: "Add principal" }).getByLabel("Username")).toBeVisible();
    await page.getByRole("dialog", { name: "Add principal" }).getByRole("button", { name: "Cancel" }).click();

    await page.getByLabel("Filter by type").selectOption("group");
    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.getByRole("dialog", { name: "Add principal" }).getByLabel("Principal type")).toHaveValue("group");
    await page.getByRole("dialog", { name: "Add principal" }).getByRole("button", { name: "Cancel" }).click();

    await page.getByLabel("Filter by type").selectOption("app");
    await expect(page.getByRole("button", { name: "Add" })).toBeVisible();
    await page.getByRole("button", { name: "Add" }).click();
    const appAdd = page.getByRole("dialog", { name: "Add principal" });
    await expect(
      appAdd.getByText("Apps can't be added here. An app's principal is created automatically when the app is docked."),
    ).toBeVisible();
    await expect(appAdd.getByRole("link", { name: /App Inventory/ })).toHaveCount(0);
    await expect(appAdd.getByRole("button", { name: /App Inventory/ })).toHaveCount(0);
    await expect(appAdd.getByRole("button", { name: "Create" })).toHaveCount(0);
    await appAdd.getByRole("button", { name: "Cancel" }).click();
    await page.getByLabel("Filter by type").selectOption("all");

    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.getByRole("dialog", { name: "Add principal" }).getByLabel("Principal type")).toBeVisible();

    await add.getByLabel("Principal type").selectOption("user");
    await expect(add.getByRole("button", { name: "Create" })).toBeDisabled();
    await add.getByLabel("Username").fill(userName);
    await expect(add.getByRole("button", { name: "Create" })).toBeDisabled();
    await add.getByLabel("Email").fill(`${userName}@example.test`);
    await add.getByLabel("Password").fill("prin-pw");
    await expect(add.getByRole("button", { name: "Create" })).toBeEnabled();
    await add.getByRole("button", { name: "Create" }).click();
    await expect(page.getByRole("dialog").getByText(userName).first()).toBeVisible();
    await page.getByRole("dialog").getByRole("button", { name: "Close" }).last().click();

    await page.getByRole("button", { name: "Add" }).click();
    await page.getByRole("dialog", { name: "Add principal" }).getByLabel("Principal type").selectOption("group");
    await expect(page.getByRole("dialog", { name: "Add principal" }).getByRole("button", { name: "Create" })).toBeDisabled();
    await page.getByRole("dialog", { name: "Add principal" }).getByLabel("Name").fill(groupName);
    await page.getByRole("dialog", { name: "Add principal" }).getByRole("button", { name: "Create" }).click();
    await expect(page.getByRole("dialog").getByLabel("Name")).toHaveValue(groupName);
    await page.getByRole("dialog").getByRole("button", { name: "Close" }).last().click();

    await page.getByRole("button", { name: "Add" }).click();
    await page.getByRole("dialog", { name: "Add principal" }).getByLabel("Principal type").selectOption("role");
    await page.getByRole("dialog", { name: "Add principal" }).getByLabel("Name").fill(roleName);
    await page.getByRole("dialog", { name: "Add principal" }).getByRole("button", { name: "Create" }).click();
    await expect(page.getByRole("dialog").getByLabel("Name")).toHaveValue(roleName);
    await page.getByRole("dialog").getByRole("button", { name: "Close" }).last().click();

    await page.getByRole("button", { name: "Add" }).click();
    await page.getByRole("dialog", { name: "Add principal" }).getByLabel("Principal type").selectOption("service_account");
    await page.getByRole("dialog", { name: "Add principal" }).getByLabel("Name").fill(saName);
    await page.getByRole("dialog", { name: "Add principal" }).getByRole("button", { name: "Create" }).click();
    await expect(page.getByRole("dialog").getByLabel("Name")).toHaveValue(saName);
    await page.getByRole("dialog").getByRole("button", { name: "Close" }).last().click();

    await page.getByLabel("Filter Directory").fill(userName);
    await expect(page.getByRole("row", { name: new RegExp(userName) }).first()).toBeVisible();
    await page.getByLabel("Filter Directory").fill(groupName);
    await expect(page.getByRole("row", { name: new RegExp(groupName) }).first()).toBeVisible();
    await page.getByLabel("Filter Directory").fill(roleName);
    await expect(page.getByRole("row", { name: new RegExp(roleName) }).first()).toBeVisible();
    await page.getByLabel("Filter Directory").fill(saName);
    await expect(page.getByRole("row", { name: new RegExp(saName) }).first()).toBeVisible();
  });

  test("selects Directory rows and manages grants for one principal", async ({ page }) => {
    await openIamPrincipals(page);
    const manage = page.getByRole("button", { name: "Manage Grants" });
    await expect(manage).toBeDisabled();
    await page.getByLabel("Filter Directory").fill("admin");
    const adminRow = page.getByRole("row", { name: /admin/ }).first();
    await adminRow.getByRole("checkbox").check();
    await expect(page.getByText("1 selected")).toBeVisible();
    await expect(manage).toBeEnabled();
    await adminRow.getByRole("cell", { name: "admin", exact: true }).click();
    await expect(page.getByRole("dialog").getByRole("switch", { name: "Enabled" })).toBeVisible();
    await page.getByRole("dialog").getByRole("button", { name: "Close" }).last().click();
    await manage.click();
    const grants = page.getByRole("dialog", { name: "Manage Grants" });
    await expect(grants.getByText("Administrator")).toBeVisible();
    await expect(grants.getByRole("cell", { name: "/*", exact: true })).toBeVisible();
    await expect(grants.getByPlaceholder("Search Permissions")).toBeVisible();
    const tableBox = await grants.locator(".gd-manage-grants-table").boundingBox();
    const dialogBox = await grants.boundingBox();
    expect(tableBox && dialogBox && tableBox.height > 224).toBeTruthy();
    expect(tableBox && dialogBox && tableBox.height > dialogBox.height * 0.4).toBeTruthy();
    const addBox = await grants.getByRole("combobox", { name: "Add New" }).boundingBox();
    expect(addBox && dialogBox && addBox.y > dialogBox.y + dialogBox.height * 0.7).toBeTruthy();
    await grants.getByRole("combobox", { name: "Add New" }).click();
    const options = page.getByRole("listbox", { name: "Add New options" });
    await expect(options).toBeVisible();
    const optionBox = await options.boundingBox();
    expect(optionBox && optionBox.height > 40 && optionBox.y >= 0).toBeTruthy();
    await grants.getByRole("heading", { name: "Grants", exact: true }).click();
    await expect(options).toHaveCount(0);
    await grants.getByRole("button", { name: "Close" }).last().click();
    await page.getByRole("button", { name: "Clear" }).click();
    await expect(manage).toBeDisabled();
  });

  test("adds and deletes a grant and a membership from the principal dialog", async ({ page }) => {
    const runId = uniqueRunId();
    const userName = `prin-mem-${runId}`;
    const groupName = `prin-mem-group-${runId}`;
    const createdUser = await page.request.post("/apps/iam/api/users", {
      data: {
        username: userName,
        email: `${userName}@example.test`,
        display_name: userName,
        password: "prin-pw",
      },
    });
    expect(createdUser.status()).toBe(200);
    const user = await createdUser.json();
    const createdGroup = await page.request.post("/apps/iam/api/groups", {
      data: { name: groupName, description: "principals" },
    });
    expect(createdGroup.status()).toBe(200);
    const group = await createdGroup.json();

    try {
      await openIamPrincipals(page);
      await page.getByLabel("Filter Directory").fill(userName);
      await page.getByRole("row", { name: new RegExp(userName) }).first().getByRole("checkbox").check();
      await page.getByRole("button", { name: "Manage Grants" }).click();
      const grants = page.getByRole("dialog", { name: "Manage Grants" });
      await grants.getByRole("combobox", { name: "Add New" }).click();
      await grants.getByRole("combobox", { name: "Add New" }).fill("/Routes/iam");
      await page.getByRole("option", { name: "/Routes/iam", exact: true }).click();
      await grants.getByRole("button", { name: "Add", exact: true }).click();
      await expect(grants.getByRole("cell", { name: "/Routes/iam", exact: true })).toBeVisible();

      page.once("dialog", async (prompt) => {
        expect(prompt.message()).toContain("/Routes/iam");
        await prompt.accept();
      });
      await grants.getByRole("row", { name: /\/Routes\/iam/ }).getByRole("button", { name: "Remove grant /Routes/iam" }).click();
      await expect(grants.getByRole("cell", { name: "/Routes/iam", exact: true })).toHaveCount(0);
      await grants.getByRole("button", { name: "Close" }).last().click();

      await page.getByRole("row", { name: new RegExp(userName) }).first().click();
      const dialog = page.getByRole("dialog");
      const memberOf = dialog.locator("section").filter({ has: page.getByRole("heading", { name: "Member of" }) });
      await memberOf.getByRole("combobox", { name: "Add membership" }).click();
      await memberOf.getByRole("combobox", { name: "Add membership" }).fill(groupName);
      await page.getByRole("option", { name: new RegExp(groupName) }).click();
      await memberOf.getByRole("button", { name: "Add", exact: true }).click();
      await expect(memberOf.getByRole("cell", { name: groupName, exact: true })).toBeVisible();

      page.once("dialog", async (prompt) => {
        await prompt.accept();
      });
      await memberOf.getByRole("row", { name: new RegExp(groupName) }).getByRole("button", { name: `Remove from ${groupName}` }).click();
      await expect(memberOf.getByRole("cell", { name: groupName, exact: true })).toHaveCount(0);
    } finally {
      await page.request.patch(`/apps/iam/api/users/${user.id}`, { data: { enabled: false } });
      await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(group.id)}`);
    }
  });

  test("grants a permission to an App principal", async ({ page }) => {
    const runId = uniqueRunId();
    const groupName = `prin-app-group-${runId}`;
    const createdGroup = await page.request.post("/apps/iam/api/groups", {
      data: { name: groupName, description: "app principals" },
    });
    expect(createdGroup.status()).toBe(200);
    const group = await createdGroup.json();

    try {
      await openIamPrincipals(page);
      await page.getByLabel("Filter by type").selectOption("app");
      await page.getByLabel("Filter Directory").fill("iam");
      await page.getByRole("row", { name: /iam/ }).first().getByRole("checkbox").check();
      await page.getByRole("button", { name: "Manage Grants" }).click();
      const grants = page.getByRole("dialog", { name: "Manage Grants" });
      await grants.getByLabel("Filter grants").fill("/Routes/iam");
      await grants.getByRole("combobox", { name: "Add New" }).click();
      await grants.getByRole("combobox", { name: "Add New" }).fill("/Routes/iam");
      await page.getByRole("option", { name: "/Routes/iam", exact: true }).click();
      await grants.getByRole("button", { name: "Add", exact: true }).click();
      const directGrant = grants.getByRole("row").filter({ hasText: "/Routes/iam" }).filter({ hasText: "direct" });
      await expect(directGrant).toBeVisible();

      page.once("dialog", async (prompt) => {
        expect(prompt.message()).toContain("/Routes/iam");
        await prompt.accept();
      });
      await directGrant.getByRole("button", { name: "Remove grant /Routes/iam" }).click();
      await expect(grants.getByRole("row").filter({ hasText: "/Routes/iam" }).filter({ hasText: "direct" })).toHaveCount(0);
      await grants.getByRole("button", { name: "Close" }).last().click();

      await page.getByRole("row", { name: /iam/ }).first().click();
      const dialog = page.getByRole("dialog");
      await expect(dialog.getByRole("link", { name: "Open App Inventory" })).toBeVisible();
      await expect(dialog.getByText("Apps are not IAM grant principals")).toHaveCount(0);
      const memberOf = dialog.locator("section").filter({ has: page.getByRole("heading", { name: "Member of" }) });
      await memberOf.getByRole("combobox", { name: "Add membership" }).click();
      await memberOf.getByRole("combobox", { name: "Add membership" }).fill(groupName);
      await page.getByRole("option", { name: new RegExp(groupName) }).click();
      await memberOf.getByRole("button", { name: "Add", exact: true }).click();
      await expect(memberOf.getByRole("cell", { name: groupName, exact: true })).toBeVisible();

      page.once("dialog", async (prompt) => {
        await prompt.accept();
      });
      await memberOf.getByRole("row", { name: new RegExp(groupName) }).getByRole("button", { name: `Remove from ${groupName}` }).click();
      await expect(memberOf.getByRole("cell", { name: groupName, exact: true })).toHaveCount(0);
    } finally {
      await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(group.id)}`);
    }
  });

  test("adds and removes a grant across several selected principals", async ({ page }) => {
    const runId = uniqueRunId();
    const userName = `prin-bulk-${runId}`;
    const groupName = `prin-bulk-group-${runId}`;
    const createdUser = await page.request.post("/apps/iam/api/users", {
      data: {
        username: userName,
        email: `${userName}@example.test`,
        display_name: userName,
        password: "prin-pw",
      },
    });
    expect(createdUser.status()).toBe(200);
    const user = await createdUser.json();
    const createdGroup = await page.request.post("/apps/iam/api/groups", {
      data: { name: groupName, description: "bulk grants" },
    });
    expect(createdGroup.status()).toBe(200);
    const group = await createdGroup.json();

    try {
      await openIamPrincipals(page);
      await page.getByLabel("Filter Directory").fill(runId);
      await page.getByRole("row", { name: new RegExp(userName) }).getByRole("checkbox").check();
      await page.getByRole("row", { name: new RegExp(groupName) }).getByRole("checkbox").check();
      await expect(page.getByText("2 selected")).toBeVisible();
      await page.getByRole("button", { name: "Manage Grants" }).click();
      const grants = page.getByRole("dialog", { name: "Manage Grants" });
      await expect(grants.getByText(userName)).toBeVisible();
      await expect(grants.getByText(groupName)).toBeVisible();
      await grants.getByRole("combobox", { name: "Add New" }).click();
      await grants.getByRole("combobox", { name: "Add New" }).fill("/Routes/iam");
      await page.getByRole("option", { name: "/Routes/iam", exact: true }).click();
      await grants.getByRole("button", { name: "Add", exact: true }).click();
      await expect(grants.getByRole("cell", { name: "2 of 2" })).toBeVisible();

      page.once("dialog", async (prompt) => {
        expect(prompt.message()).toContain("2 principals");
        await prompt.accept();
      });
      await grants.getByRole("button", { name: "Remove grant /Routes/iam" }).click();
      await expect(grants.getByRole("cell", { name: "/Routes/iam", exact: true })).toHaveCount(0);

      const userGrants = await page.request.get(
        `/apps/iam/api/grants?principal_type=user&principal_id=${encodeURIComponent(user.id)}`,
      );
      const groupGrants = await page.request.get(
        `/apps/iam/api/grants?principal_type=group&principal_id=${encodeURIComponent(group.id)}`,
      );
      const userList = ((await userGrants.json()) as Array<{ path: string }> | null) ?? [];
      const groupList = ((await groupGrants.json()) as Array<{ path: string }> | null) ?? [];
      expect(userList.some((g) => g.path === "/Routes/iam")).toBeFalsy();
      expect(groupList.some((g) => g.path === "/Routes/iam")).toBeFalsy();
    } finally {
      await page.request.patch(`/apps/iam/api/users/${user.id}`, { data: { enabled: false } });
      await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(group.id)}`);
    }
  });

  test("creates a service account token without a scope picker", async ({ page }) => {
    const runId = uniqueRunId();
    const saName = `prin-sa-tok-${runId}`;
    const created = await page.request.post("/apps/iam/api/service-accounts", {
      data: { name: saName, description: "token create flow" },
    });
    expect(created.status()).toBe(200);
    const sa = (await created.json()) as { id: string };

    try {
      await openIamPrincipals(page);
      await page.getByLabel("Filter Directory").fill(saName);
      await page.getByRole("row", { name: new RegExp(saName) }).first().click();
      const dialog = page.getByRole("dialog");
      const tokens = dialog.locator("section").filter({ has: page.getByRole("heading", { name: "Tokens" }) });
      await expect(tokens.getByRole("heading", { name: "Tokens" })).toBeVisible();
      await tokens.getByRole("button", { name: "Create token" }).click();
      await expect(tokens.locator(".gd-token-create")).toBeVisible();
      await expect(tokens.getByText("This token always has the same permissions as this service account.")).toBeVisible();
      await expect(tokens.getByText("Scopes cannot exceed this principal's effective permissions.")).toHaveCount(0);
      await expect(tokens.getByText("Scopes", { exact: true })).toHaveCount(0);
      await expect(tokens.locator(".gd-token-form-identity")).toBeVisible();
      await expect(tokens.getByLabel("Expires in")).toHaveValue("30");
      await tokens.getByLabel("Expires in").selectOption("custom");
      await expect(tokens.getByLabel("Custom expiry days")).toBeVisible();
      await tokens.getByLabel("Custom expiry days").fill("14");
      await tokens.getByLabel("Expires in").selectOption("never");
      await expect(tokens.getByText("This token never expires. Revoke it when it's no longer needed.")).toBeVisible();
      const tokenName = `sa-tok-${runId}`;
      await tokens.getByLabel("Name").fill(tokenName);
      await tokens.getByLabel("Description").fill("e2e service account token");
      await tokens.getByRole("button", { name: "Create token" }).click();
      await expect(tokens.getByText("Token (shown once)")).toBeVisible();
      await expect(tokens.getByText("Copy this token now. You won't be able to see it again.")).toBeVisible();
      const saTokenField = tokens.getByRole("textbox", { name: "Token" });
      await expect(saTokenField).toBeVisible();
      await expect(saTokenField).toHaveAttribute("readonly", "");
      await tokens.getByRole("button", { name: "Copy token" }).click();
      await expect(tokens.getByText("Copied")).toBeVisible();
      const saCard = tokens.locator(".gd-token-card").filter({ hasText: tokenName });
      await expect(saCard.getByText(tokenName, { exact: true })).toBeVisible();
      await expect(saCard.getByText("Never expires")).toBeVisible();
      await expect(saCard.getByText(/Created /)).toBeVisible();
      await expect(saCard.getByText("Never used")).toBeVisible();
      await expect(saCard.locator(".gd-token-card-principal")).toHaveCount(0);
      await expect(saCard.locator(".gd-token-card-scopes")).toHaveCount(0);
      await expect(saCard.getByRole("button", { name: "Revoke token" })).toBeVisible();
      await expect(saCard.getByRole("button", { name: "Delete token" })).toBeVisible();
      await saCard.getByRole("button", { name: "Revoke token" }).click();
      const revokeDialog = page.getByRole("dialog", { name: "Revoke token?" });
      await expect(revokeDialog.getByText(`${tokenName} stops working immediately. This can't be undone.`)).toBeVisible();
      await revokeDialog.getByRole("button", { name: "Revoke", exact: true }).click();
      await expect(saCard.getByText("Revoked")).toBeVisible();
      page.once("dialog", (d) => {
        expect(d.message()).toBe("Delete this token? It cannot be recovered.");
        void d.accept();
      });
      await saCard.getByRole("button", { name: "Delete token" }).click();
      await expect(tokens.locator(".gd-token-card").filter({ hasText: tokenName })).toHaveCount(0);
    } finally {
      await page.request.delete(`/apps/iam/api/service-accounts/${encodeURIComponent(sa.id)}`);
    }
  });

  test("lists all tokens as cards and filters by type and search", async ({ page }) => {
    const runId = uniqueRunId();
    const saName = `all-tok-sa-${runId}`;
    const created = await page.request.post("/apps/iam/api/service-accounts", {
      data: { name: saName, description: "all tokens cards" },
    });
    expect(created.status()).toBe(200);
    const sa = (await created.json()) as { id: string };
    const tokenName = `all-tok-${runId}`;
    const minted = await page.request.post("/apps/iam/api/tokens", {
      data: { name: tokenName, owner_type: "service_account", owner_id: sa.id, expires_in_days: null },
    });
    expect(minted.status()).toBe(200);
    const token = (await minted.json()) as { prefix?: string };

    try {
      await openIamPrincipals(page);
      await page.getByRole("button", { name: "All tokens", exact: true }).click();
      await expect(page.getByLabel("Principal type")).toBeVisible();
      await expect(page.getByLabel("Search tokens")).toBeVisible();
      await expect(page.locator(".gd-table")).toHaveCount(0);
      await page.getByLabel("Principal type").selectOption("service_account");
      await page.getByLabel("Search tokens").fill(saName);
      const card = page.locator(".gd-token-card").filter({ hasText: tokenName });
      await expect(card.getByText(tokenName, { exact: true })).toBeVisible();
      await expect(card.getByText("Service Account")).toBeVisible();
      await expect(card.getByText(saName)).toBeVisible();
      await expect(card.getByText("Never expires")).toBeVisible();
      await expect(card.getByText("Never used")).toBeVisible();
      if (token.prefix) {
        await page.getByLabel("Search tokens").fill(token.prefix);
        await expect(card.getByText(tokenName, { exact: true })).toBeVisible();
      }
      await page.getByLabel("Principal type").selectOption("user");
      await expect(page.locator(".gd-token-card").filter({ hasText: tokenName })).toHaveCount(0);
      await page.getByLabel("Principal type").selectOption("service_account");
      await page.getByLabel("Search tokens").fill(saName);
      await expect(card.getByText(tokenName, { exact: true })).toBeVisible();
      await card.getByRole("button", { name: "Revoke token" }).click();
      const revokeDialog = page.getByRole("dialog", { name: "Revoke token?" });
      await expect(revokeDialog.getByText(`${tokenName} stops working immediately. This can't be undone.`)).toBeVisible();
      await revokeDialog.getByRole("button", { name: "Revoke", exact: true }).click();
      await expect(card.getByText("Revoked")).toBeVisible();
      page.once("dialog", (d) => {
        expect(d.message()).toBe("Delete this token? It cannot be recovered.");
        void d.accept();
      });
      await card.getByRole("button", { name: "Delete token" }).click();
      await expect(page.locator(".gd-token-card").filter({ hasText: tokenName })).toHaveCount(0);
    } finally {
      await page.request.delete(`/apps/iam/api/service-accounts/${encodeURIComponent(sa.id)}`);
    }
  });

  test("creates an app token without a scope picker", async ({ page }) => {
    const runId = uniqueRunId();
    await openIamPrincipals(page);
    await page.getByLabel("Filter by type").selectOption("app");
    await page.getByLabel("Filter Directory").fill("iam");
    await page.getByRole("row", { name: /iam/ }).first().click();
    const dialog = page.getByRole("dialog");
    const tokens = dialog.locator("section").filter({ has: page.getByRole("heading", { name: "Tokens" }) });
    await expect(tokens.getByRole("heading", { name: "Tokens" })).toBeVisible();
    await tokens.getByRole("button", { name: "Create token" }).click();
    await expect(tokens.locator(".gd-token-create")).toBeVisible();
    await expect(tokens.getByText("This token always has the same permissions as this app.")).toBeVisible();
    await expect(tokens.getByText("Scopes cannot exceed this principal's effective permissions.")).toHaveCount(0);
    await expect(tokens.getByText("Scopes", { exact: true })).toHaveCount(0);
    await expect(tokens.locator(".gd-token-form-identity")).toBeVisible();
    await expect(tokens.getByLabel("Expires in")).toHaveValue("30");
    await tokens.getByLabel("Expires in").selectOption("custom");
    await expect(tokens.getByLabel("Custom expiry days")).toBeVisible();
    await tokens.getByLabel("Custom expiry days").fill("14");
    await tokens.getByLabel("Expires in").selectOption("never");
    await expect(tokens.getByText("This token never expires. Revoke it when it's no longer needed.")).toBeVisible();
    const tokenName = `app-tok-${runId}`;
    await tokens.getByLabel("Name").fill(tokenName);
    await tokens.getByLabel("Description").fill("e2e app token");
    await tokens.getByRole("button", { name: "Create token" }).click();
    await expect(tokens.getByText("Token (shown once)")).toBeVisible();
    await expect(tokens.getByText("Copy this token now. You won't be able to see it again.")).toBeVisible();
    const appTokenField = tokens.getByRole("textbox", { name: "Token" });
    await expect(appTokenField).toBeVisible();
    await expect(appTokenField).toHaveAttribute("readonly", "");
    await tokens.getByRole("button", { name: "Copy token" }).click();
    await expect(tokens.getByText("Copied")).toBeVisible();
    const appCard = tokens.locator(".gd-token-card").filter({ hasText: tokenName });
    await expect(appCard.getByText(tokenName, { exact: true })).toBeVisible();
    await expect(appCard.getByText("Never expires")).toBeVisible();
    await expect(appCard.getByText(/Created /)).toBeVisible();
    await expect(appCard.getByText("Never used")).toBeVisible();
    await expect(appCard.locator(".gd-token-card-principal")).toHaveCount(0);
    await expect(appCard.locator(".gd-token-card-scopes")).toHaveCount(0);
    await expect(appCard.getByRole("button", { name: "Revoke token" })).toBeVisible();
    await expect(appCard.getByRole("button", { name: "Delete token" })).toBeVisible();
  });
});
