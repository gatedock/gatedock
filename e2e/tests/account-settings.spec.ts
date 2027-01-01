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
    await expect(dialog.getByLabel("Expires in")).toHaveValue("30");
    await dialog.getByLabel("Expires in").selectOption("custom");
    await expect(dialog.getByLabel("Custom expiry days")).toBeVisible();
    await dialog.getByLabel("Custom expiry days").fill("14");
    await dialog.getByLabel("Expires in").selectOption("never");
    await expect(dialog.getByText("This token never expires. Revoke it when it's no longer needed.")).toBeVisible();
    await dialog.getByLabel("Name").fill(name);
    await dialog.getByLabel("Description").fill("e2e account settings token");
    await dialog.getByRole("button", { name: "Create", exact: true }).click();
    await expect(dialog.getByText("Token (shown once)")).toBeVisible();
    await expect(dialog.getByText("Copy this token now. You won't be able to see it again.")).toBeVisible();
    const tokenField = dialog.getByRole("textbox", { name: "Token" });
    await expect(tokenField).toBeVisible();
    await expect(tokenField).toHaveAttribute("readonly", "");
    const minted = await tokenField.inputValue();
    expect(minted.length).toBeGreaterThan(0);
    await dialog.getByRole("button", { name: "Copy token" }).click();
    await expect(dialog.getByText("Copied")).toBeVisible();
    const card = dialog.locator(".gd-token-card").filter({ hasText: name });
    await expect(card.getByText(name, { exact: true })).toBeVisible();
    await expect(card.getByText("e2e account settings token")).toBeVisible();
    await expect(card.getByText("Never expires")).toBeVisible();
    await expect(card.getByText(/Created /)).toBeVisible();
    await expect(card.getByText("Never used")).toBeVisible();
    await expect(card.getByRole("button", { name: "Revoke" })).toBeVisible();
    await expect(card.getByRole("button", { name: `Delete ${name}` })).toHaveCount(0);

    await card.getByRole("button", { name: "Revoke" }).click();
    await expect(card.getByText("Revoked")).toBeVisible();
    await expect(card.getByRole("button", { name: "Revoke" })).toHaveCount(0);

    page.once("dialog", (d) => d.accept());
    await card.getByRole("button", { name: `Delete ${name}` }).click();
    await expect(dialog.locator(".gd-token-card").filter({ hasText: name })).toHaveCount(0);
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
