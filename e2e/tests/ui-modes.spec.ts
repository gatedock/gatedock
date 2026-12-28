import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav, uniqueRunId } from "../helpers";

test.describe("UI Modes", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("mounted Core Docked Apps and fixture-mounted render and interact", async ({ page }) => {
    await openNav(page, "Users & Permissions");
    await expect(page.getByRole("heading", { name: "Users & Permissions" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Users" })).toBeVisible();

    await openNav(page, "Docked Apps");
    await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "fixture-mounted", exact: true })).toHaveCount(1);

    await openNav(page, "Audit Log");
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();

    await openNav(page, "API Docs");
    await expect(page.getByRole("heading", { name: "API Docs" })).toBeVisible();

    await openNav(page, "Mounted Fixture");
    await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
    await page.getByLabel("A", { exact: true }).fill("12");
    await page.getByLabel("B", { exact: true }).fill("30");
    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.getByText("12 + 30 =")).toBeVisible();
    await expect(page.locator(".result strong")).toHaveText("42");
  });

  test("server-rendered fixture-ssr works inside its iframe", async ({ page }) => {
    await openNav(page, "SSR Fixture");
    const frame = page.frameLocator("iframe.viewport-iframe");
    await expect(frame.getByRole("heading", { name: "SSR Fixture" })).toBeVisible();
    await expect(frame.getByText("Signed in via GateDock as")).toBeVisible();
    await expect(frame.locator("strong").filter({ hasText: /^admin$/ })).toBeVisible();
    const message = `e2e-ssr-${uniqueRunId()}`;
    await frame.getByLabel("Message").fill(message);
    await frame.getByRole("button", { name: "Echo" }).click();
    await expect(frame.getByText(`Echo: ${message}`)).toBeVisible();
  });

  test("api-only fixture-api is reachable with a PAT and appears in API Docs", async ({ page }) => {
    await openNav(page, "API Docs");
    await expect(page.getByRole("heading", { name: "Fixture API" })).toBeVisible();
    await expect(page.getByText("/apps/fixture-api/api/add").first()).toBeVisible();

    const mint = await page.request.post("/api/me/tokens", {
      data: { name: `fixture-api-e2e-${uniqueRunId()}`, scopes: [{ path: "/Routes/fixture-api/*" }], expires_in_days: 1 },
    });
    expect(mint.status()).toBe(200);
    const body = await mint.json();
    const other = await page.request.post("/api/me/tokens", {
      data: { name: `fixture-mounted-e2e-${uniqueRunId()}`, scopes: [{ path: "/Routes/fixture-mounted/*" }], expires_in_days: 1 },
    });
    expect(other.status()).toBe(200);
    const otherBody = await other.json();
    try {
      const add = await page.request.get("/apps/fixture-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${body.token}` },
      });
      expect(add.status()).toBe(200);
      expect(await add.json()).toMatchObject({ a: 12, b: 30, sum: 42 });

      const denied = await page.request.get("/apps/fixture-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${otherBody.token}` },
      });
      expect(denied.status()).toBe(403);
    } finally {
      await page.request.delete(`/api/me/tokens/${body.id}`);
      await page.request.delete(`/api/me/tokens/${otherBody.id}`);
    }
  });
});
