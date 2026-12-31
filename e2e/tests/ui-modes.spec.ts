import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, createLocalUser, grantPath, loginLocal, newLoggedInPage, openNav, showGridFilters, uniqueRunId } from "../helpers";

test.describe("UI Modes", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("mounted Core Docked Apps and fixture-mounted render and interact", async ({ page }) => {
    await openNav(page, "Users & Permissions");
    await expect(page.getByRole("heading", { name: "Users & Permissions" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Directory" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Add" })).toBeVisible();

    await openNav(page, "Docked Apps");
    await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "fixture-mounted", exact: true })).toHaveCount(1);
    await page.getByRole("button", { name: "Add Docked App" }).click();
    const addDialog = page.getByRole("dialog", { name: "Add Docked App" });
    await expect(addDialog).toBeVisible();
    await expect(addDialog.getByRole("group", { name: "General" })).toBeVisible();
    await expect(addDialog.getByRole("textbox", { name: "App ID" })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /App ID/ })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /Health/ })).toBeVisible();
    await expect(addDialog.getByLabel("Base URL")).toBeVisible();
    await expect(addDialog.getByRole("switch", { name: "Enabled" })).toHaveAttribute("aria-checked", "true");
    await expect(addDialog.getByPlaceholder(/\/\.well-known\/gatedock\/metadata\.json$/)).toBeHidden();
    await expect(addDialog.getByLabel("Nav Link Label Override")).toBeHidden();
    await addDialog.getByLabel("Base URL").fill("https://app.example.com/portal");
    await addDialog.getByText("Advanced", { exact: true }).click();
    const metadata = addDialog.getByPlaceholder("https://app.example.com/portal/.well-known/gatedock/metadata.json");
    await expect(metadata).toBeVisible();
    await expect(addDialog.getByLabel("Nav Link Label Override")).toBeVisible();
    await expect(addDialog.locator(".gd-nav-label-preview-value")).toHaveText("Nav Link");
    await expect(
      addDialog.getByText("Optional. {label} is replaced by the nav link's label, so you can add a prefix, a suffix, or both."),
    ).toBeVisible();
    await expect(
      page.getByText("Optional. Leave empty to use the default metadata path. It can be any same-origin URL that returns gatedock metadata json."),
    ).toBeVisible();
    await addDialog.getByLabel("Base URL").fill("https://app.example.com/portal/");
    await expect(
      addDialog.getByPlaceholder("https://app.example.com/portal/.well-known/gatedock/metadata.json"),
    ).toBeVisible();
    await addDialog.getByRole("textbox", { name: "App ID" }).fill("");
    await addDialog.getByLabel("Base URL").press("Enter");
    await expect(addDialog).toBeVisible();
    await expect(addDialog.getByText("App ID is required.")).toBeVisible();
    await expect(addDialog.getByRole("alert").filter({ hasText: "Couldn't save — see error above" })).toBeVisible();
    const enterId = `e2e-enter-${uniqueRunId()}`;
    await addDialog.getByRole("textbox", { name: "App ID" }).fill(enterId);
    await addDialog.getByLabel("Base URL").fill("http://127.0.0.1:8091");
    await addDialog.getByLabel("Base URL").press("Enter");
    await expect(addDialog).toHaveCount(0);
    await expect(page.getByRole("cell", { name: enterId, exact: true })).toBeVisible();
    await page.request.delete(`/apps/inventory/api/apps/${enterId}`);
    await page.reload();
    await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
    await page.getByRole("button", { name: "Add Docked App" }).click();
    await expect(addDialog).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(addDialog).toHaveCount(0);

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
      const editButton = page.getByRole("row").filter({ hasText: phpId }).getByRole("button", { name: "Edit Docked App" });
      await expect(editButton).toHaveAttribute("title", "Edit Docked App");
      await expect(editButton).not.toHaveText("Edit Docked App");
      await editButton.click();
      const editDialog = page.getByRole("dialog", { name: "Edit Docked App" });
      await expect(editDialog).toBeVisible();
      await expect(editDialog.getByRole("textbox", { name: "App ID" })).toBeDisabled();
      await expect(editDialog.getByPlaceholder("http://127.0.0.1:8091/.well-known/gatedock/metadata.json")).toBeVisible();
      await expect(editDialog.getByPlaceholder("http://127.0.0.1:8091/.well-known/gatedock/metadata.json")).toHaveValue(
        "http://127.0.0.1:8091/gatedock-metadata.php",
      );
      await editDialog.getByRole("button", { name: "Cancel" }).click();
      await expect(editDialog).toHaveCount(0);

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
    const viewBox = await viewMetadata.boundingBox();
    expect(viewBox?.width ?? 0).toBeGreaterThanOrEqual(28);
    expect(viewBox?.height ?? 0).toBeGreaterThanOrEqual(28);
    const glyphBox = await viewMetadata.locator("svg").boundingBox();
    expect(glyphBox?.width ?? 0).toBeGreaterThanOrEqual(14);
    expect(glyphBox?.height ?? 0).toBeGreaterThanOrEqual(14);
    const refreshMetadata = mountedRow.getByRole("button", { name: "Refresh metadata" });
    await expect(refreshMetadata).toHaveAttribute("title", "Refresh metadata");
    await expect(refreshMetadata).not.toHaveText("Refresh");
    await expect(mountedRow.getByRole("button", { name: "Edit Docked App" })).toBeVisible();
    await expect(mountedRow.getByRole("button", { name: "Remove Docked App" })).toBeVisible();
    await refreshMetadata.click();
    await expect(mountedRow.getByRole("cell", { name: "fixture-mounted", exact: true })).toBeVisible();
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

    await page.getByRole("row").filter({ has: page.getByRole("cell", { name: "iam", exact: true }) }).getByRole("button", { name: "View metadata" }).click();
    const coreDialog = page.getByRole("dialog", { name: "Metadata for iam" });
    await expect(coreDialog).toBeVisible();
    await expect(coreDialog.getByText("Built-In", { exact: true })).toBeVisible();
    await expect(coreDialog.locator(".gd-json")).toContainText("core://iam/entry.tsx");
    await expect(coreDialog.locator(".gd-json")).not.toContainText("/ui/iam.js");
    await expect(coreDialog.getByText("In-process")).toHaveCount(0);
    await coreDialog.getByRole("button", { name: "Close" }).click();
    await expect(coreDialog).toHaveCount(0);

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

    await openNav(page, "Other Module");
    await expect(page.getByRole("heading", { name: "Other Module" })).toBeVisible();
    await expect(page.locator("[data-page-path]")).toHaveText("/other");
    await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toHaveCount(0);

    await openNav(page, "Mounted Fixture");
    await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Other Module" })).toHaveCount(0);
  });

  test("Docked Apps Health column shows disabled badges", async ({ page }) => {
    const runId = uniqueRunId();
    const offId = `e2e-off-${runId}`;
    try {
      const created = await page.request.post("/apps/inventory/api/apps", {
        data: {
          id: offId,
          base_url: "http://127.0.0.1:8091",
          enabled: false,
        },
      });
      expect(created.status()).toBe(200);
      const createdApp = (await created.json()) as { enabled?: boolean };
      expect(createdApp.enabled).toBe(false);

      const list = await page.request.get("/apps/inventory/api/apps");
      expect(list.status()).toBe(200);
      const apps = (await list.json()) as Array<{ id: string; enabled?: boolean }>;
      expect(apps.find((app) => app.id === "fixture-mounted")?.enabled).toBe(true);
      expect(apps.find((app) => app.id === offId)?.enabled).toBe(false);

      await openNav(page, "Docked Apps");
      await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
      await expect(page.getByRole("columnheader", { name: /Enabled/ })).toHaveCount(0);

      const mountedRow = page.getByRole("row").filter({ has: page.getByRole("cell", { name: "fixture-mounted", exact: true }) });
      await expect(mountedRow.locator(".gd-badge").filter({ hasText: /^(healthy|down)$/ })).toBeVisible();
      const offRow = page.getByRole("row").filter({ has: page.getByRole("cell", { name: offId, exact: true }) });
      await expect(offRow.locator(".gd-badge-neutral").filter({ hasText: /^disabled$/ })).toBeVisible();
      await expect(offRow.locator(".gd-badge").filter({ hasText: /^(healthy|down)$/ })).toHaveCount(0);

      await showGridFilters(page);
      await expect(page.getByLabel("Filter Health").locator("option", { hasText: "healthy" })).toHaveCount(1);
      await expect(page.getByLabel("Filter Health").locator("option", { hasText: "down" })).toHaveCount(1);
      await expect(page.getByLabel("Filter Health").locator("option", { hasText: "disabled" })).toHaveCount(1);
      await page.getByLabel("Filter Health").selectOption("disabled");
      await expect(offRow).toBeVisible();
      await expect(mountedRow).toHaveCount(0);
      await page.getByLabel("Filter Health").selectOption("healthy");
      await expect(mountedRow).toBeVisible();
      await expect(offRow).toHaveCount(0);
      await page.getByLabel("Filter Health").selectOption("");

      await page.getByRole("columnheader", { name: /Health/ }).click();
      const healthValues = await page.locator("tbody tr").evaluateAll((rows) =>
        rows.map((row) => {
          const badges = Array.from(row.querySelectorAll(".gd-badge")).map((badge) => badge.textContent?.trim() ?? "");
          return badges.find((text) => text === "disabled" || text === "down" || text === "healthy") ?? "";
        }),
      );
      const firstDisabled = healthValues.indexOf("disabled");
      const lastHealthyOrDown = Math.max(healthValues.lastIndexOf("healthy"), healthValues.lastIndexOf("down"));
      expect(firstDisabled).toBeGreaterThanOrEqual(0);
      expect(lastHealthyOrDown).toBeGreaterThanOrEqual(0);
      expect(firstDisabled).toBeLessThan(lastHealthyOrDown);
    } finally {
      await page.request.delete(`/apps/inventory/api/apps/${offId}`);
    }
  });

  test("reloading a mounted Docked App Page keeps the Web Console", async ({ page }) => {
    await openNav(page, "Mounted Fixture");
    await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
    await expect(page).toHaveURL(/\/apps\/fixture-mounted\/?/);
    await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toHaveClass(/active/);

    await page.reload();
    await expect(consoleNav(page)).toBeVisible();
    await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
    await expect(page).toHaveURL(/\/apps\/fixture-mounted\/?/);
    await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toHaveClass(/active/);
    await expect(page.locator("pre")).toHaveCount(0);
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

    // PAT scopes intersect the owner's grants. A user with fixture-api can call
    // it with a matching scope and is denied with a mounted-only scope.
    const runId = uniqueRunId();
    const username = `pat-scope-${runId}`;
    const password = `pw-${runId}`;
    const scopedUser = await createLocalUser(page.request, username, password);
    await grantPath(page.request, scopedUser.id, "/IAM/Tokens/CreateSelf");
    await grantPath(page.request, scopedUser.id, "/Routes/fixture-api/*");
    await grantPath(page.request, scopedUser.id, "/Routes/fixture-mounted/*");
    const scoped = await newLoggedInPage(browser, username, password);
    let allowed: { id: string; token: string } | undefined;
    let deniedTok: { id: string; token: string } | undefined;
    try {
      const allowedMint = await scoped.page.request.post("/api/me/tokens", {
        data: { name: `scoped-fixture-api-${runId}`, scopes: [{ path: "/Routes/fixture-api/*" }], expires_in_days: 1 },
      });
      expect(allowedMint.status()).toBe(200);
      allowed = await allowedMint.json();
      const add = await scoped.page.request.get("/apps/fixture-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${allowed!.token}` },
      });
      expect(add.status()).toBe(200);

      const deniedMint = await scoped.page.request.post("/api/me/tokens", {
        data: { name: `scoped-fixture-mounted-${runId}`, scopes: [{ path: "/Routes/fixture-mounted/*" }], expires_in_days: 1 },
      });
      expect(deniedMint.status()).toBe(200);
      deniedTok = await deniedMint.json();
      const denied = await scoped.page.request.get("/apps/fixture-api/api/add?a=12&b=30", {
        headers: { Authorization: `Bearer ${deniedTok!.token}` },
      });
      expect(denied.status()).toBe(403);
    } finally {
      if (allowed?.id) {
        await scoped.page.request.delete(`/api/me/tokens/${allowed.id}`);
      }
      if (deniedTok?.id) {
        await scoped.page.request.delete(`/api/me/tokens/${deniedTok.id}`);
      }
      await scoped.context.close();
      await page.request.delete(`/apps/iam/api/users/${encodeURIComponent(scopedUser.id)}`);
    }
  });
});
