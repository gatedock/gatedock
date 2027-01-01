import { expect, test } from "@playwright/test";
import { ADMIN, RESTRICTED, createLocalUser, grantPath, loginLocal, uniqueRunId } from "../helpers";

test.describe("Account Settings personal access tokens", () => {
  test("create, revoke, and delete a personal access token", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const runId = uniqueRunId();
    const name = `acct-pat-${runId}`;

    await page.locator(".user-menu-trigger").click();
    await page.getByRole("menuitem", { name: "Account Settings" }).click();
    const dialog = page.getByRole("dialog", { name: "Account Settings" });
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("Administrator", { exact: true })).toBeVisible();
    await expect(dialog.getByText("admin", { exact: true })).toBeVisible();
    await expect(dialog.getByRole("heading", { name: "Personal access tokens" })).toBeVisible();

    await dialog.getByRole("button", { name: "Create token" }).click();
    await expect(dialog.locator(".gd-token-create")).toBeVisible();
    const form = dialog.locator(".gd-token-form");
    await expect(form).toBeVisible();
    await expect(form.getByText("This token always has the same permissions as this service account.")).toHaveCount(0);
    await expect(form.getByText("This token always has the same permissions as this app.")).toHaveCount(0);
    await expect(dialog.locator("table")).toHaveCount(0);
    await expect(form.locator(".gd-token-form-identity")).toBeVisible();
    const identity = form.locator(".gd-token-form-identity");
    const nameBox = await identity.locator(".gd-token-field").nth(0).boundingBox();
    const descriptionBox = await identity.locator(".gd-token-field").nth(1).boundingBox();
    expect(nameBox && descriptionBox).toBeTruthy();
    const rowWidth = nameBox!.width + descriptionBox!.width;
    expect(nameBox!.width / rowWidth).toBeGreaterThan(0.27);
    expect(nameBox!.width / rowWidth).toBeLessThan(0.33);
    expect(descriptionBox!.width / rowWidth).toBeGreaterThan(0.67);
    expect(descriptionBox!.width / rowWidth).toBeLessThan(0.73);
    await expect(form.getByLabel("Name")).toBeVisible();
    await expect(form.getByLabel("Description")).toBeVisible();
    await expect(form.getByLabel("Expires in")).toHaveValue("30");
    await expect(form.getByRole("option", { name: "1 day" })).toHaveCount(1);
    await expect(form.getByRole("option", { name: "7 days" })).toHaveCount(1);
    await expect(form.getByRole("option", { name: "365 days" })).toHaveCount(1);
    await expect(form.getByRole("option", { name: "Never" })).toHaveCount(1);
    await expect(form.getByRole("option", { name: "Custom…" })).toHaveCount(1);
    await expect(form.getByText("Scopes", { exact: true })).toBeVisible();
    await form.getByLabel("Expires in").selectOption("custom");
    await expect(form.getByLabel("Custom expiry days")).toBeVisible();
    await form.getByLabel("Custom expiry days").fill("14");
    await form.getByLabel("Expires in").selectOption("never");
    await expect(form.getByText("This token never expires. Revoke it when it's no longer needed.")).toBeVisible();
    await form.getByLabel("Name").fill(name);
    await form.getByLabel("Description").fill("e2e account settings token");
    await form.getByRole("button", { name: "Manage scopes" }).click();
    const scopesDialog = page.getByRole("dialog", { name: "Manage scopes" });
    await expect(scopesDialog).toBeVisible();
    await scopesDialog.getByRole("combobox", { name: "Add New" }).click();
    const createOptions = page.getByRole("listbox", { name: "Add New options" });
    await expect(createOptions).toBeVisible();
    const scopePath = (await createOptions.getByRole("option").first().innerText()).trim();
    await createOptions.getByRole("option", { name: scopePath, exact: true }).click();
    await scopesDialog.getByRole("button", { name: "Add" }).click();
    await expect(scopesDialog.getByText(scopePath)).toBeVisible();
    await scopesDialog.locator(".gd-grid-dialog-action-buttons").getByRole("button", { name: "Close" }).click();
    await expect(form.locator(".gd-token-card-scope").filter({ hasText: scopePath })).toBeVisible();
    await form.getByRole("button", { name: "Create token" }).click();
    const shownOnce = dialog.locator(".gd-token-once");
    await expect(shownOnce).toBeVisible();
    await expect(shownOnce.getByText("Token (shown once)")).toBeVisible();
    await expect(shownOnce.getByText("Copy this token now. You won't be able to see it again.")).toBeVisible();
    const tokenField = shownOnce.getByRole("textbox", { name: "Token" });
    await expect(tokenField).toBeVisible();
    await expect(tokenField).toHaveAttribute("readonly", "");
    await expect(tokenField).toHaveClass(/gd-token-once-value/);
    const minted = await tokenField.inputValue();
    expect(minted.length).toBeGreaterThan(0);
    await shownOnce.getByRole("button", { name: "Copy token" }).click();
    await expect(shownOnce.getByText("Copied")).toBeVisible();
    const card = dialog.locator(".gd-token-card").filter({ hasText: name });
    await expect(card).toBeVisible();
    await expect(card.locator(".gd-token-card-name")).toHaveText(name);
    await expect(card.getByText("e2e account settings token")).toBeVisible();
    await expect(card.getByText("Never expires")).toBeVisible();
    await expect(card.getByText(/Created /)).toBeVisible();
    await expect(card.getByText("Never used")).toBeVisible();
    await expect(card.locator(".gd-token-card-principal")).toHaveCount(0);
    await expect(card.locator(".gd-token-card-scope").filter({ hasText: scopePath })).toBeVisible();
    await expect(card.getByRole("button", { name: "Edit scopes" })).toBeVisible();
    await expect(card.getByRole("button", { name: "Revoke token" })).toBeVisible();
    await expect(card.getByRole("button", { name: "Delete token" })).toBeVisible();

    await card.getByRole("button", { name: "Edit scopes" }).click();
    const editDialog = page.getByRole("dialog", { name: "Manage scopes" });
    await expect(editDialog).toBeVisible();
    await editDialog.getByRole("combobox", { name: "Add New" }).click();
    const editOptions = page.getByRole("listbox", { name: "Add New options" });
    await expect(editOptions).toBeVisible();
    const extraScope = (await editOptions.getByRole("option").first().innerText()).trim();
    await editOptions.getByRole("option", { name: extraScope, exact: true }).click();
    await editDialog.getByRole("button", { name: "Add" }).click();
    await expect(editDialog.getByText(extraScope)).toBeVisible();
    await editDialog.locator(".gd-grid-dialog-action-buttons").getByRole("button", { name: "Close" }).click();
    await expect(card.locator(".gd-token-card-scope").filter({ hasText: extraScope })).toBeVisible();
    await expect(card.getByText(/Scopes changed /)).toBeVisible();

    await card.getByRole("button", { name: "Revoke token" }).click();
    const revokeDialog = page.getByRole("dialog", { name: "Revoke token?" });
    await expect(revokeDialog).toBeVisible();
    await expect(revokeDialog.getByText(`${name} stops working immediately. This can't be undone.`)).toBeVisible();
    await revokeDialog.getByRole("button", { name: "Revoke", exact: true }).click();
    await expect(card.getByText("Revoked")).toBeVisible();
    await expect(card.getByRole("button", { name: "Revoke token" })).toHaveCount(0);

    page.once("dialog", (d) => {
      expect(d.message()).toBe("Delete this token? It cannot be recovered.");
      void d.accept();
    });
    await card.getByRole("button", { name: "Delete token" }).click();
    await expect(dialog.locator(".gd-token-card").filter({ hasText: name })).toHaveCount(0);
  });

  test("uncovered PAT scopes are highlighted and can stay on save", async ({ page, browser }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const runId = uniqueRunId();
    const username = `pat-stale-${runId}`;
    const password = `pw-${runId}`;
    const tokenName = `stale-pat-${runId}`;
    const user = await createLocalUser(page.request, username, password);
    await grantPath(page.request, user.id, "/IAM/Tokens/CreateSelf");
    const routeGrant = await grantPath(page.request, user.id, "/Routes/fixture-api/*");

    const limited = await browser.newContext();
    const limitedPage = await limited.newPage();
    try {
      await loginLocal(limitedPage, username, password);
      const minted = await limitedPage.request.post("/api/me/tokens", {
        data: { name: tokenName, scopes: [{ path: "/Routes/fixture-api/*" }] },
      });
      expect(minted.status(), `mint stale PAT: ${minted.status()}`).toBe(200);

      const revoked = await page.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(routeGrant.id)}`);
      expect(revoked.status(), `revoke fixture-api grant: ${revoked.status()}`).toBe(200);

      await limitedPage.reload();
      await limitedPage.locator(".user-menu-trigger").click();
      await limitedPage.getByRole("menuitem", { name: "Account Settings" }).click();
      const dialog = limitedPage.getByRole("dialog", { name: "Account Settings" });
      const card = dialog.locator(".gd-token-card").filter({ hasText: tokenName });
      const chip = card.locator(".gd-token-card-scope").filter({ hasText: "/Routes/fixture-api/*" });
      await expect(chip).toHaveClass(/gd-token-card-scope-uncovered/);
      await expect(chip).toHaveAttribute("title", "You no longer have this permission, so this scope has no effect.");

      await card.getByRole("button", { name: "Edit scopes" }).click();
      const editDialog = limitedPage.getByRole("dialog", { name: "Manage scopes" });
      const row = editDialog.locator("tr").filter({ hasText: "/Routes/fixture-api/*" });
      await expect(row).toHaveClass(/gd-scope-uncovered/);
      await expect(editDialog.getByText("You no longer have this permission, so this scope has no effect.")).toBeVisible();
      await expect(editDialog.getByRole("button", { name: "Remove scope /Routes/fixture-api/*" })).toBeVisible();

      await editDialog.getByRole("combobox", { name: "Add New" }).click();
      const options = limitedPage.getByRole("listbox", { name: "Add New options" });
      await expect(options).toBeVisible();
      await expect(options.getByRole("option", { name: "/Routes/fixture-api/*" })).toHaveCount(0);
      await options.getByRole("option", { name: "/IAM/Tokens/CreateSelf", exact: true }).click();
      await editDialog.getByRole("button", { name: "Add" }).click();
      await expect(editDialog.getByText("/IAM/Tokens/CreateSelf")).toBeVisible();
      await expect(editDialog.getByText("/Routes/fixture-api/*")).toBeVisible();
      await editDialog.locator(".gd-grid-dialog-action-buttons").getByRole("button", { name: "Close" }).click();
      await expect(card.locator(".gd-token-card-scope-uncovered").filter({ hasText: "/Routes/fixture-api/*" })).toBeVisible();
      await expect(card.locator(".gd-token-card-scope").filter({ hasText: "/IAM/Tokens/CreateSelf" })).toBeVisible();
    } finally {
      await limited.close();
      await page.request.delete(`/apps/iam/api/users/${encodeURIComponent(user.id)}`);
    }
  });

  test("restricted user can open Account Settings without a create button", async ({ page, browser }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const limited = await browser.newContext();
    const limitedPage = await limited.newPage();
    try {
      await loginLocal(limitedPage, RESTRICTED.username, RESTRICTED.password);
      await limitedPage.locator(".user-menu-trigger").click();
      await limitedPage.getByRole("menuitem", { name: "Account Settings" }).click();
      const dialog = limitedPage.getByRole("dialog", { name: "Account Settings" });
      await expect(dialog).toBeVisible();
      await expect(dialog.getByRole("button", { name: "Create token" })).toHaveCount(0);

      const denied = await limitedPage.request.post("/api/me/tokens", {
        data: { name: `restricted-denied-${uniqueRunId()}` },
      });
      expect(denied.status()).toBe(403);
    } finally {
      await limited.close();
    }
  });

  test("CreateSelf grant shows the Account Settings create button", async ({ page, browser }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const runId = uniqueRunId();
    const username = `pat-self-${runId}`;
    const password = `pw-${runId}`;
    const user = await createLocalUser(page.request, username, password);
    await grantPath(page.request, user.id, "/IAM/Tokens/CreateSelf");

    const limited = await browser.newContext();
    const limitedPage = await limited.newPage();
    try {
      await loginLocal(limitedPage, username, password);
      await limitedPage.locator(".user-menu-trigger").click();
      await limitedPage.getByRole("menuitem", { name: "Account Settings" }).click();
      await expect(limitedPage.getByRole("dialog", { name: "Account Settings" }).getByRole("button", { name: "Create token" })).toBeVisible();
    } finally {
      await limited.close();
      await page.request.delete(`/apps/iam/api/users/${encodeURIComponent(user.id)}`);
    }
  });
});
