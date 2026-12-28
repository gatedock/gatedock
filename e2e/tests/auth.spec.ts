import { expect, test } from "@playwright/test";
import { ADMIN, OIDC_USER, SAML_USER, consoleNav, loginLocal, logout } from "../helpers";

test.describe("authentication", () => {
  test("local username/password login and logout", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await expect(page.getByRole("button", { name: /Administrator|admin/i })).toBeVisible();
    await logout(page);
    await page.goto("/");
    await expect(page).toHaveURL(/\/login$/);
  });

  test("OIDC login through Dex provisions the user and loads the Console", async ({ page }) => {
    await page.goto("/login");
    await page.getByRole("link", { name: "Sign in with OIDC" }).click();
    await expect(page).toHaveURL(/localhost:5556/);
    await page.locator('input[name="login"]').fill(OIDC_USER.email);
    await page.locator('input[name="password"]').fill(OIDC_USER.password);
    await page.getByRole("button", { name: /login/i }).click();
    await expect(consoleNav(page)).toBeVisible();
    await expect(page.getByRole("button", { name: /OIDC User|oidc-user/i })).toBeVisible();
    await logout(page);
  });

  test("SAML 2.0 HTTP-POST login through the test IdP provisions the user", async ({ page }) => {
    await page.goto("/login");
    await page.getByRole("link", { name: "Sign in with SAML" }).click();
    await expect(page).toHaveURL(/localhost:8088/);
    await page.getByRole("textbox", { name: "Username" }).fill(SAML_USER.username);
    await page.getByRole("textbox", { name: "Password" }).fill(SAML_USER.password);
    await page.getByRole("button", { name: "Login" }).click();
    await expect(consoleNav(page)).toBeVisible();
    await expect(page.getByRole("button", { name: /SAML User|samluser/i })).toBeVisible();
    await logout(page);
  });
});
