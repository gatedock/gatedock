import { expect, test } from "@playwright/test";
import { ADMIN } from "../helpers";

test.describe("apps login redirect", () => {
  test("logged-out visit to a /apps page returns there after sign-in", async ({ page }) => {
    await page.goto("/apps/audit/");
    await expect(page).toHaveURL(/\/login\?return=/);
    expect(page.url()).toContain(encodeURIComponent("/apps/audit/"));
    expect(page.url()).not.toContain("reason=");
    await expect(page.getByText("Your session expired.")).toHaveCount(0);
    await expect(page.getByText("Sign in to continue where you left off.")).toHaveCount(0);

    await page.getByLabel("Username").fill(ADMIN.username);
    await page.getByLabel("Password").fill(ADMIN.password);
    await page.getByRole("button", { name: "Sign in" }).click();

    await expect(page).toHaveURL(/\/apps\/audit\/?/);
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();

    const cookies = await page.context().cookies();
    expect(cookies.find((c) => c.name === "gatedock_return")).toBeFalsy();
    expect(cookies.find((c) => c.name === "gatedock_session")?.value).toBeTruthy();
  });

  test("two tabs keep independent return paths", async ({ browser }) => {
    const context = await browser.newContext();
    const first = await context.newPage();
    const second = await context.newPage();
    await first.goto("/apps/audit/");
    await second.goto("/apps/iam/");
    await expect(first).toHaveURL(/\/login\?return=/);
    await expect(second).toHaveURL(/\/login\?return=/);
    expect(first.url()).toContain(encodeURIComponent("/apps/audit/"));
    expect(second.url()).toContain(encodeURIComponent("/apps/iam/"));

    await first.getByLabel("Username").fill(ADMIN.username);
    await first.getByLabel("Password").fill(ADMIN.password);
    await first.getByRole("button", { name: "Sign in" }).click();
    await expect(first).toHaveURL(/\/apps\/audit\/?/);

    await second.getByLabel("Username").fill(ADMIN.username);
    await second.getByLabel("Password").fill(ADMIN.password);
    await second.getByRole("button", { name: "Sign in" }).click();
    await expect(second).toHaveURL(/\/apps\/iam\/?/);
    await context.close();
  });

  test("stale session cookie shows the expired sign-in message and returns to the original page", async ({
    page,
  }) => {
    await page.context().addCookies([
      {
        name: "gatedock_session",
        value: "stale-session-id",
        url: "http://localhost:8080",
      },
    ]);
    await page.goto("/apps/audit/");
    await expect(page).toHaveURL(/\/login\?/);
    expect(page.url()).toContain("reason=expired");
    expect(page.url()).toContain(encodeURIComponent("/apps/audit/"));
    const expired = page.getByRole("alert").filter({
      hasText: "Your session expired.",
    });
    await expect(expired).toBeVisible();
    await expect(expired).toHaveCSS("color", "rgb(185, 28, 28)");
    await expect(expired).not.toContainText("Sign in to continue where you left off.");
    const continueHint = page.getByText("Sign in to continue where you left off.");
    await expect(continueHint).toBeVisible();
    await expect(continueHint).toHaveCSS("color", "rgb(100, 116, 139)");

    await page.getByLabel("Username").fill(ADMIN.username);
    await page.getByLabel("Password").fill(ADMIN.password);
    await page.getByRole("button", { name: "Sign in" }).click();

    await expect(page).toHaveURL(/\/apps\/audit\/?/);
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
  });

  test("stale Console session shows the expired sign-in message", async ({ page }) => {
    await page.context().addCookies([
      {
        name: "gatedock_session",
        value: "stale-session-id",
        url: "http://localhost:8080",
      },
    ]);
    await page.goto("/");
    await expect(page).toHaveURL(/\/login\?reason=expired/);
    await expect(page.getByRole("alert").filter({ hasText: "Your session expired." })).toBeVisible();
    await expect(page.getByText("Sign in to continue where you left off.")).toBeVisible();
  });

  test("Chrome DevTools probe does not steal the post-login return path", async ({ page }) => {
    await page.goto("/apps/audit/");
    await expect(page).toHaveURL(/\/login\?return=/);
    expect(page.url()).toContain(encodeURIComponent("/apps/audit/"));

    const probe = await page.request.get("/.well-known/appspecific/com.chrome.devtools.json");
    expect(probe.status()).toBe(404);
    expect(probe.headers()["location"]).toBeUndefined();

    await page.evaluate(async () => {
      await fetch("/.well-known/appspecific/com.chrome.devtools.json");
      await fetch("/apps/audit/", { headers: { Accept: "application/json" } });
    });

    await expect(page).toHaveURL(/\/login\?return=/);
    expect(page.url()).toContain(encodeURIComponent("/apps/audit/"));

    await page.getByLabel("Username").fill(ADMIN.username);
    await page.getByLabel("Password").fill(ADMIN.password);
    await page.getByRole("button", { name: "Sign in" }).click();

    await expect(page).toHaveURL(/\/apps\/audit\/?/);
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
  });

  test("unknown login reason text is not rendered", async ({ page }) => {
    await page.goto("/login?reason=%3Cscript%3Ealert(1)%3C%2Fscript%3E");
    await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
    await expect(page.getByText("Your session expired.")).toHaveCount(0);
    await expect(page.getByText("Sign in to continue where you left off.")).toHaveCount(0);
    await expect(page.locator("body")).not.toContainText("alert(1)");
  });
});
