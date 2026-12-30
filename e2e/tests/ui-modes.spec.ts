import { expect, test } from "@playwright/test";
import { ADMIN, RESTRICTED, loginLocal, newLoggedInPage, openNav, uniqueRunId } from "../helpers";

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
    await page.getByRole("button", { name: "Add Docked App" }).click();
    await expect(page.getByRole("textbox", { name: "App ID" })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /App ID/ })).toBeVisible();
    await expect(page.getByLabel("Base URL")).toBeVisible();
    await expect(page.getByPlaceholder(/\/\.well-known\/gatedock\/metadata\.json$/)).toBeHidden();
    await page.getByLabel("Base URL").fill("https://app.example.com/portal");
    await page.getByText("Advanced", { exact: true }).click();
    const metadata = page.getByPlaceholder("https://app.example.com/portal/.well-known/gatedock/metadata.json");
    await expect(metadata).toBeVisible();
    await expect(page.getByText("It can be any same-origin URL, such as a PHP script.")).toBeVisible();
    await page.getByLabel("Base URL").fill("https://app.example.com/portal/");
    await expect(
      page.getByPlaceholder("https://app.example.com/portal/.well-known/gatedock/metadata.json"),
    ).toBeVisible();

    const runId = uniqueRunId();
    const phpId = `e2e-php-${runId}`;
    try {
      const created = await page.request.post("/apps/inventory/api/apps", {
        data: {
          id: phpId,
          base_url: "http://127.0.0.1:8091",
          metadata_url: "http://127.0.0.1:8091/gatedock-metadata.php",
        },
      });
      expect(created.status()).toBe(200);
      const app = (await created.json()) as { metadata_url?: string; discovery_json?: string };
      expect(app.metadata_url).toBe("http://127.0.0.1:8091/gatedock-metadata.php");
      expect(app.discovery_json ?? "").toContain("Mounted Fixture");

      await page.reload();
      await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
      await page.getByRole("row").filter({ hasText: phpId }).getByRole("button", { name: "Edit" }).click();
      await expect(page.getByPlaceholder("http://127.0.0.1:8091/.well-known/gatedock/metadata.json")).toBeVisible();
      await expect(page.getByPlaceholder("http://127.0.0.1:8091/.well-known/gatedock/metadata.json")).toHaveValue(
        "http://127.0.0.1:8091/gatedock-metadata.php",
      );

      const cross = await page.request.post("/apps/inventory/api/apps", {
        data: {
          id: `e2e-cross-${runId}`,
          base_url: "http://127.0.0.1:8091",
          metadata_url: "http://127.0.0.1:8092/gatedock-metadata.php",
        },
      });
      expect(cross.status()).toBe(400);
      expect(await cross.text()).toContain("same origin");
    } finally {
      await page.request.delete(`/apps/inventory/api/apps/${phpId}`);
    }
    await page.reload();
    await expect(page.getByRole("complementary", { name: "Console navigation" })).toBeVisible();

    await openNav(page, "Docked Apps");
    await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
    const mountedRow = page.getByRole("row").filter({ hasText: "fixture-mounted" });
    const viewMetadata = mountedRow.getByRole("button", { name: "View metadata" });
    await expect(viewMetadata).toHaveAttribute("title", "View metadata");
    await expect(viewMetadata).not.toHaveText("View metadata");
    await viewMetadata.click();
    const metadataDialog = page.getByRole("dialog", { name: "Metadata for fixture-mounted" });
    await expect(metadataDialog).toBeVisible();
    await expect(
      metadataDialog.getByText("http://127.0.0.1:8091/.well-known/gatedock/metadata.json", { exact: true }),
    ).toBeVisible();
    await expect(metadataDialog.getByText("Last fetched")).toBeVisible();
    await expect(metadataDialog.getByText('"fixture-mounted"', { exact: true })).toBeVisible();
    await expect(metadataDialog.locator(".gd-json")).toContainText("Mounted Fixture");
    await expect(metadataDialog.locator(".gd-json-key").first()).toBeVisible();
    await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
    await metadataDialog.getByRole("button", { name: "Copy" }).click();
    await expect(metadataDialog.getByRole("button", { name: "Copied" })).toBeVisible();
    const copied = await page.evaluate(() => navigator.clipboard.readText());
    expect(copied).toContain('"name": "Mounted Fixture"');
    await metadataDialog.getByRole("button", { name: "Refresh" }).click();
    await expect(metadataDialog.locator(".gd-json")).toContainText("Mounted Fixture");
    await metadataDialog.getByRole("button", { name: "Close" }).click();
    await expect(metadataDialog).toHaveCount(0);

    const badId = `e2e-bad-meta-${uniqueRunId()}`;
    try {
      const createdBad = await page.request.post("/apps/inventory/api/apps", {
        data: {
          id: badId,
          base_url: "http://127.0.0.1:8091",
          metadata_url: "http://127.0.0.1:8091/gatedock-metadata-bad.json",
        },
      });
      expect(createdBad.status()).toBe(200);
      await page.reload();
      await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
      await page.getByRole("row").filter({ hasText: badId }).getByRole("button", { name: "View metadata" }).click();
      const badDialog = page.getByRole("dialog", { name: `Metadata for ${badId}` });
      await expect(badDialog).toBeVisible();
      await badDialog.getByRole("button", { name: "Refresh" }).click();
      await expect(badDialog.getByRole("alert")).toBeVisible();
    } finally {
      await page.request.delete(`/apps/inventory/api/apps/${badId}`);
    }
    await page.reload();
    await expect(page.getByRole("complementary", { name: "Console navigation" })).toBeVisible();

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

  test("api-only fixture-api is reachable with a PAT and appears in API Docs", async ({ page, browser }) => {
    await openNav(page, "API Docs");
    await expect(page.getByRole("heading", { name: "Fixture API" })).toBeVisible();
    await expect(page.getByText("/apps/fixture-api/api/add").first()).toBeVisible();

    const mint = await page.request.post("/api/me/tokens", {
      data: { name: `fixture-api-e2e-${uniqueRunId()}`, scopes: [{ path: "/Routes/fixture-api/*" }], expires_in_days: 1 },
    });
    expect(mint.status()).toBe(200);
    const body = await mint.json();
    try {
      const add = await page.request.get("/apps/fixture-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${body.token}` },
      });
      expect(add.status()).toBe(200);
      expect(await add.json()).toMatchObject({ a: 12, b: 30, sum: 42 });
    } finally {
      await page.request.delete(`/api/me/tokens/${body.id}`);
    }

    // PAT scopes intersect the owner's grants. The restricted user can call
    // fixture-api with a matching scope and is denied with a mounted-only scope.
    const restricted = await newLoggedInPage(browser, RESTRICTED.username, RESTRICTED.password);
    const runId = uniqueRunId();
    let allowed: { id: string; token: string } | undefined;
    let deniedTok: { id: string; token: string } | undefined;
    try {
      const allowedMint = await restricted.page.request.post("/api/me/tokens", {
        data: { name: `restricted-fixture-api-${runId}`, scopes: [{ path: "/Routes/fixture-api/*" }], expires_in_days: 1 },
      });
      expect(allowedMint.status()).toBe(200);
      allowed = await allowedMint.json();
      const add = await restricted.page.request.get("/apps/fixture-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${allowed!.token}` },
      });
      expect(add.status()).toBe(200);

      const deniedMint = await restricted.page.request.post("/api/me/tokens", {
        data: { name: `restricted-fixture-mounted-${runId}`, scopes: [{ path: "/Routes/fixture-mounted/*" }], expires_in_days: 1 },
      });
      expect(deniedMint.status()).toBe(200);
      deniedTok = await deniedMint.json();
      const denied = await restricted.page.request.get("/apps/fixture-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${deniedTok!.token}` },
      });
      expect(denied.status()).toBe(403);
    } finally {
      if (allowed?.id) {
        await restricted.page.request.delete(`/api/me/tokens/${allowed.id}`);
      }
      if (deniedTok?.id) {
        await restricted.page.request.delete(`/api/me/tokens/${deniedTok.id}`);
      }
      await restricted.context.close();
    }
  });
});
