import { expect, test } from "@playwright/test";
import { ADMIN, auditEvents, hideGridFilters, loginLocal, openGridMenu, openNav, showGridFilters, uniqueRunId } from "../helpers";

test.describe("Core Docked App UI flows", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("IAM Admin grant persists after reload", async ({ page }) => {
    const roleName = `e2e-role-${uniqueRunId()}`;
    const created = await page.request.post("/apps/iam/api/roles", {
      data: { name: roleName, label: roleName },
    });
    expect(created.status()).toBe(200);
    const role = await created.json();

    try {
      await openNav(page, "Users & Permissions");
      await page.getByRole("button", { name: "Grants" }).click();
      const roleSelect = page.getByRole("combobox", { name: "Role" });
      const appSelect = page.getByRole("combobox", { name: "App" });
      await expect(roleSelect).toBeVisible();
      await roleSelect.selectOption({ label: roleName });
      await appSelect.selectOption("fixture-mounted");

      const available = page.locator(".gd-col").filter({ has: page.getByRole("heading", { name: "Available" }) });
      const fixtureGrant = available.getByRole("button", { name: /Mounted Fixture page \(\/Routes\/fixture-mounted\)/ });
      await expect(fixtureGrant).toBeVisible();
      await fixtureGrant.click();
      await page.getByRole("button", { name: "Grant →" }).click();

      const granted = page.locator(".gd-col").filter({ has: page.getByRole("heading", { name: "Granted" }) });
      await expect(granted.getByRole("button", { name: "/Routes/fixture-mounted", exact: true })).toBeVisible();

      await page.reload();
      await expect(page.getByRole("complementary", { name: "Console navigation" })).toBeVisible();
      await openNav(page, "Users & Permissions");
      await page.getByRole("button", { name: "Grants" }).click();
      await expect(page.getByRole("combobox", { name: "Role" })).toBeVisible();
      await page.getByRole("combobox", { name: "Role" }).selectOption({ label: roleName });
      await page.getByRole("combobox", { name: "App" }).selectOption("fixture-mounted");
      await expect(
        page
          .locator(".gd-col")
          .filter({ has: page.getByRole("heading", { name: "Granted" }) })
          .getByRole("button", { name: "/Routes/fixture-mounted", exact: true }),
      ).toBeVisible();

      const grants = await page.request.get(
        `/apps/iam/api/grants?principal_type=role&principal_id=${encodeURIComponent(role.id)}`,
      );
      expect(grants.status()).toBe(200);
      const list = (await grants.json()) as Array<{ path: string }>;
      expect(list.some((g) => g.path === "/Routes/fixture-mounted")).toBeTruthy();

      const grantEvents = await page.request.get(
        `/apps/audit/api/events?audit_note=${encodeURIComponent(roleName)}`,
      );
      expect(grantEvents.status()).toBe(200);
      const grantNotes = (await auditEvents(grantEvents)).map(
        (e) => `${e.path} ${e.audit_note ?? ""}`,
      );
      expect(
        grantNotes.some(
          (n) =>
            n.includes("grant.create") &&
            n.includes("/Routes/fixture-mounted") &&
            n.includes(roleName) &&
            n.includes(role.id),
        ),
      ).toBeTruthy();

      const iamFiltered = await page.request.get(
        `/apps/audit/api/events?app_id=iam&audit_note=${encodeURIComponent(roleName)}`,
      );
      expect(iamFiltered.status()).toBe(200);
      const iamRows = await auditEvents(iamFiltered);
      expect(iamRows.some((e) => e.app_id === "iam" && e.path === "grant.create")).toBeTruthy();

      await openNav(page, "Audit Log");
      await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
      await showGridFilters(page);
      const grantFilter = page.waitForRequest((req) => {
        if (!req.url().includes("/apps/audit/api/events")) return false;
        const params = new URL(req.url()).searchParams;
        return params.get("app_id") === "iam" && params.get("audit_note") === roleName;
      });
      await page.getByLabel("Filter App").selectOption("iam");
      await page.getByLabel("Filter Note").fill(roleName);
      await grantFilter;
      await expect(
        page.getByRole("cell", { name: new RegExp(`granted /Routes/fixture-mounted to role "${roleName}"`) }),
      ).toBeVisible();

      const grantsAfter = await page.request.get(
        `/apps/iam/api/grants?principal_type=role&principal_id=${encodeURIComponent(role.id)}`,
      );
      const grantList = (await grantsAfter.json()) as Array<{ id: string; path: string }>;
      const createdGrant = grantList.find((g) => g.path === "/Routes/fixture-mounted");
      expect(createdGrant).toBeTruthy();
      const revoked = await page.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(createdGrant!.id)}`);
      expect(revoked.status()).toBe(200);

      const revokeFilter = page.waitForRequest((req) => {
        if (!req.url().includes("/apps/audit/api/events")) return false;
        const params = new URL(req.url()).searchParams;
        return params.get("app_id") === "iam" && params.get("audit_note") === roleName;
      });
      await page.getByRole("button", { name: "Refresh" }).click();
      await revokeFilter;
      await expect(
        page.getByRole("cell", { name: new RegExp(`revoked /Routes/fixture-mounted from role "${roleName}"`) }),
      ).toBeVisible();
    } finally {
      await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(role.id)}`);
    }
  });

  test("Audit Log Viewer records and displays recent actions", async ({ page }) => {
    // Unique operands so the audit note cannot match a row from an earlier run.
    const a = 1000 + (Date.now() % 8000);
    const b = 1 + Math.floor(Math.random() * 90);
    const sum = a + b;
    const note = `fixture added ${a} + ${b} = ${sum}`;

    await openNav(page, "Mounted Fixture");
    await page.getByLabel("A", { exact: true }).fill(String(a));
    await page.getByLabel("B", { exact: true }).fill(String(b));
    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.locator(".result strong")).toHaveText(String(sum));

    await openNav(page, "Audit Log");
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
    await hideGridFilters(page);
    await expect(page.locator(".gd-grid-date-indicator")).toHaveText("Last 15m");
    await expect(page.getByPlaceholder("audit note contains")).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Filter", exact: true })).toHaveCount(0);
    await expect(page.getByLabel("Filter Note")).toHaveCount(0);
    await showGridFilters(page);
    const noteFilter = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events")) return false;
      return new URL(req.url()).searchParams.get("audit_note") === note;
    });
    await page.getByLabel("Filter Note").fill(note);
    await noteFilter;
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    await expect(page.getByRole("columnheader", { name: /Reorder Principal Principal/ })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /Principal Type/ })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /Channel/ })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /\bIP\b/ })).toBeVisible();
    const auditHeaders = (
      await page.locator("thead tr").first().locator("th").allTextContents()
    ).map((text) => text.replace(/⋮⋮/g, "").replace(/[↑↓]/g, "").trim());
    expect(auditHeaders.slice(0, 6)).toEqual(["Time", "Channel", "Console", "Principal Type", "Principal", "IP"]);
    await expect(page.getByRole("columnheader", { name: /Reorder Type Type/ })).toHaveCount(0);
    await expect(page.getByRole("cell", { name: "admin", exact: true })).toHaveCount(1);
    await expect(page.locator(".gd-badge").filter({ hasText: "User" }).first()).toBeVisible();
    await expect(page.getByRole("cell", { name: "Web" }).first()).toBeVisible();
    await expect(page.locator(".gd-badge").filter({ hasText: "allow" }).first()).toBeVisible();
    await page.getByLabel("Filter Outcome").selectOption("allow");
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    await expect(page.getByLabel("Filter Method")).toHaveValue("");
    await expect(page.getByLabel("Filter Status")).toHaveValue("");
    await expect(page.getByLabel("Filter Method").locator("option", { hasText: "POST" })).toHaveCount(1);
    const methodFilter = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events") || req.url().includes("/facets")) return false;
      return new URL(req.url()).searchParams.get("method") === "POST";
    });
    await page.getByLabel("Filter Method").selectOption("POST");
    await methodFilter;
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    const statusFilter = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events")) return false;
      return new URL(req.url()).searchParams.get("status_class") === "2xx";
    });
    await page.getByLabel("Filter Status").selectOption("2xx");
    await statusFilter;
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    const missFilter = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events")) return false;
      return new URL(req.url()).searchParams.get("status_class") === "4xx";
    });
    await page.getByLabel("Filter Status").selectOption("4xx");
    await missFilter;
    await expect(page.getByText("No matching rows")).toBeVisible();
    await page.getByLabel("Filter Status").selectOption("");
    await page.getByLabel("Filter Method").selectOption("");
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    await expect(page.getByLabel("Filter Principal Type").locator("option", { hasText: "User" })).toHaveCount(1);
    const principalTypeFilter = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events") || req.url().includes("/facets")) return false;
      return new URL(req.url()).searchParams.get("caller_type") === "user,pat";
    });
    await page.getByLabel("Filter Principal Type").selectOption("user,pat");
    await principalTypeFilter;
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    await page.getByLabel("Filter Principal Type").selectOption("");
    await expect(page.getByLabel("Filter Channel").locator("option", { hasText: "Web" })).toHaveCount(1);
    const channelFilter = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events") || req.url().includes("/facets")) return false;
      return new URL(req.url()).searchParams.get("channel") === "web";
    });
    await page.getByLabel("Filter Channel").selectOption("web");
    await channelFilter;
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    await page.getByLabel("Filter Channel").selectOption("");

    const missing = `no-such-audit-note-${Date.now()}`;
    await page.getByLabel("Filter Note").fill(missing);
    await expect(page.getByText("No matching rows")).toBeVisible();
    await expect(page.getByRole("button", { name: "Clear filters" })).toHaveCount(0);
    await expect(page.getByRole("columnheader", { name: /Note/ })).toBeVisible();
    await expect(page.getByLabel("Filter Note")).toBeVisible();
    await expect(page.getByRole("button", { name: "Grid actions" })).toHaveCount(0);
    await openGridMenu(page);
    await expect(page.getByRole("menuitem", { name: "Columns", exact: true })).toBeVisible();
    await expect(page.getByRole("menuitem", { name: "Reset columns" })).toBeVisible();
    await page.getByRole("menuitem", { name: "Columns", exact: true }).click();
    await expect(page.getByRole("group", { name: "Visible columns" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Show column Token" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Show column On behalf of" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Show column Type" })).toBeVisible();
    await page.getByRole("button", { name: "Hide column Note" }).click();
    await expect(page.getByRole("columnheader", { name: /Note/ })).toHaveCount(0);
    await page.getByRole("button", { name: "Show column Note" }).click();
    await expect(page.getByRole("columnheader", { name: /Note/ })).toBeVisible();
    await page.keyboard.press("Escape");
    await page.getByLabel("Filter Note").fill(note);
    await expect(page.getByLabel("Filter Note")).toHaveValue(note);
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);

    const loginEvents = await page.request.get("/apps/audit/api/events?event_type=auth&path=login&limit=20");
    expect(loginEvents.status()).toBe(200);
    const loginRows = await auditEvents(loginEvents);
    expect(loginRows.some((e) => e.path === "login" && e.method === "POST")).toBeTruthy();
    expect(loginRows.every((e) => e.method !== "AUTH")).toBeTruthy();
    await expect(page.getByLabel("Filter Method").locator("option", { hasText: "AUTH" })).toHaveCount(0);
  });

  test("Audit Log Viewer time range and auto-refresh", async ({ page }) => {
    const a = 1000 + (Date.now() % 8000);
    const b = 1 + Math.floor(Math.random() * 90);
    const sum = a + b;
    const note = `fixture added ${a} + ${b} = ${sum}`;

    await openNav(page, "Mounted Fixture");
    await page.getByLabel("A", { exact: true }).fill(String(a));
    await page.getByLabel("B", { exact: true }).fill(String(b));
    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.locator(".result strong")).toHaveText(String(sum));

    const firstLoad = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events")) return false;
      return Boolean(new URL(req.url()).searchParams.get("since"));
    });
    await openNav(page, "Audit Log");
    const initial = await firstLoad;
    expect(new URL(initial.url()).searchParams.get("since")).toBeTruthy();
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
    await hideGridFilters(page);
    await expect(page.locator(".gd-grid-date-indicator")).toHaveText("Last 15m");
    await expect(page.getByRole("button", { name: "Refresh" })).toBeVisible();
    await expect(page.getByRole("switch", { name: "Auto refresh" })).toHaveAttribute("aria-checked", "false");
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);

    await showGridFilters(page);
    await expect(page.getByLabel("Filter Time")).toHaveValue("15m");
    await page.getByLabel("Filter Note").fill(note);
    const last5m = page.waitForRequest(
      (req) => req.url().includes("/apps/audit/api/events") && req.url().includes("since="),
    );
    const methodFacets = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events/facets")) return false;
      const params = new URL(req.url()).searchParams;
      return params.get("field") === "method" && Boolean(params.get("since"));
    });
    await page.getByLabel("Filter Time").selectOption("5m");
    const first = await last5m;
    await methodFacets;
    expect(new URL(first.url()).searchParams.get("audit_note")).toBe(note);
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);

    await page.getByLabel("Filter Time").selectOption("__range__");
    const rangeDialog = page.getByRole("dialog", { name: "Time range" });
    await expect(rangeDialog).toBeVisible();
    expect(
      await rangeDialog.evaluate((dialog) => {
        const root = dialog.getRootNode();
        const grid =
          root instanceof ShadowRoot
            ? root.querySelector(".gd-grid")
            : document.querySelector(".gd-grid");
        return Boolean(grid) && !grid!.contains(dialog);
      }),
    ).toBe(true);
    await page.getByLabel("Start").fill("2020-01-01T00:00");
    await page.getByLabel("End").fill("2020-01-01T01:00");
    await page.getByRole("button", { name: "Apply" }).click();
    await expect(page.getByRole("cell", { name: note })).toHaveCount(0);
    await expect(page.getByText("No matching rows")).toBeVisible();
    await expect(page.getByLabel("Filter Note")).toBeVisible();
    await expect(page.getByRole("button", { name: "Clear filters" })).toHaveCount(0);

    await page.getByLabel("Filter Time").selectOption("all");
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);

    await page.getByLabel("Filter Time").selectOption("5m");
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    const refreshTick = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events")) return false;
      const params = new URL(req.url()).searchParams;
      return params.get("audit_note") === note && Boolean(params.get("since"));
    });
    await page.getByRole("switch", { name: "Auto refresh" }).click();
    await expect(page.getByRole("switch", { name: "Auto refresh" })).toHaveAttribute("aria-checked", "true");
    const tick = await refreshTick;
    expect(new URL(tick.url()).searchParams.get("since")).toBeTruthy();
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
  });

  test("Audit Log loads the next batch when scrolled", async ({ page }) => {
    const first = await page.request.get("/apps/audit/api/events?limit=1");
    expect(first.status()).toBe(200);
    const firstBody = (await first.json()) as { total?: number; total_capped?: boolean };
    if ((firstBody.total ?? 0) < 201 && !firstBody.total_capped) {
      for (let i = 0; i < 210; i++) {
        const hit = await page.request.get("/apps/fixture-mounted/");
        expect(hit.ok() || hit.status() === 404).toBeTruthy();
      }
    }

    await openNav(page, "Audit Log");
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
    await showGridFilters(page);
    await page.getByLabel("Filter Time").selectOption("all");
    await expect(page.getByText(/Showing /)).toBeVisible();
    const nextBatch = page.waitForRequest((req) => {
      if (!req.url().includes("/apps/audit/api/events")) return false;
      return Boolean(new URL(req.url()).searchParams.get("cursor"));
    });
    await page.locator(".gd-table-wrap").evaluate((el) => {
      el.scrollTop = el.scrollHeight;
    });
    await nextBatch;
    await expect(page.getByText(/Showing /)).toBeVisible();
  });
});
