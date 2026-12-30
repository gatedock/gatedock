import { expect, test } from "@playwright/test";
import { ADMIN } from "../helpers";

test.describe("apps login redirect", () => {
  test("logged-out visit to a /apps page returns there after sign-in", async ({ page }) => {
    await page.goto("/apps/audit/");
    await expect(page).toHaveURL(/\/login\?return=/);
    expect(page.url()).toContain(encodeURIComponent("/apps/audit/"));

    await page.getByLabel("Username").fill(ADMIN.username);
    await page.getByLabel("Password").fill(ADMIN.password);
    await page.getByRole("button", { name: "Sign in" }).click();

    await expect(page).toHaveURL(/\/apps\/audit\/?/);
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();

    const cookies = await page.context().cookies();
    expect(cookies.find((c) => c.name === "gatedock_return")).toBeFalsy();
    expect(cookies.find((c) => c.name === "gatedock_session")?.value).toBeTruthy();
  });
});
