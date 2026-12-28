import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav, uniqueRunId } from "../helpers";

test.describe("UI Modes", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("mounted Core Docked Apps and calc-react render and interact", async ({ page }) => {
    await openNav(page, "Users & Permissions");
    await expect(page.getByRole("heading", { name: "Users & Permissions" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Users" })).toBeVisible();

    await openNav(page, "Docked Apps");
    await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "calc-react", exact: true })).toHaveCount(1);

    await openNav(page, "Audit Log");
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();

    await openNav(page, "API Docs");
    await expect(page.getByRole("heading", { name: "API Docs" })).toBeVisible();

    await openNav(page, "React Calculator");
    await expect(page.getByRole("heading", { name: "React Calculator" })).toBeVisible();
    await page.getByLabel("A", { exact: true }).fill("12");
    await page.getByLabel("B", { exact: true }).fill("30");
    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.getByText("12 + 30 =")).toBeVisible();
    await expect(page.locator(".sum strong")).toHaveText("42");
  });

  test("server-rendered calc-php works inside its iframe", async ({ page }) => {
    await openNav(page, "PHP Calculator");
    const frame = page.frameLocator("iframe.viewport-iframe");
    await expect(frame.getByRole("heading", { name: "Add two numbers" })).toBeVisible();
    await frame.locator("input[name='a']").fill("7");
    await frame.locator("input[name='b']").fill("8");
    await frame.getByRole("button", { name: "Add" }).click();
    await expect(frame.getByText("7 + 8 =")).toBeVisible();
    await expect(frame.locator(".sum strong")).toHaveText("15");
  });

  test("api-only calc-api is reachable with a PAT and appears in API Docs", async ({ page }) => {
    await openNav(page, "API Docs");
    await expect(page.getByRole("heading", { name: "API Calculator" })).toBeVisible();
    await expect(page.getByText("/apps/calc-api/api/add").first()).toBeVisible();

    const mint = await page.request.post("/api/me/tokens", {
      data: { name: `calc-api-e2e-${uniqueRunId()}`, scopes: [{ path: "/Routes/calc-api/*" }], expires_in_days: 1 },
    });
    expect(mint.status()).toBe(200);
    const body = await mint.json();
    try {
      const add = await page.request.get("/apps/calc-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${body.token}` },
      });
      expect(add.status()).toBe(200);
      expect(await add.json()).toMatchObject({ a: 12, b: 30, sum: 42 });
    } finally {
      await page.request.delete(`/api/me/tokens/${body.id}`);
    }
  });
});
