import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav, uniqueRunId } from "../helpers";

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
      const fixtureGrant = available.getByRole("button", { name: /\/Routes\/fixture-mounted\/Use/ });
      await expect(fixtureGrant).toBeVisible();
      await fixtureGrant.click();
      await page.getByRole("button", { name: "Grant →" }).click();

      const granted = page.locator(".gd-col").filter({ has: page.getByRole("heading", { name: "Granted" }) });
      await expect(granted.getByRole("button", { name: "/Routes/fixture-mounted/Use" })).toBeVisible();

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
          .getByRole("button", { name: "/Routes/fixture-mounted/Use" }),
      ).toBeVisible();

      const grants = await page.request.get(
        `/apps/iam/api/grants?principal_type=role&principal_id=${encodeURIComponent(role.id)}`,
      );
      expect(grants.status()).toBe(200);
      const list = (await grants.json()) as Array<{ path: string }>;
      expect(list.some((g) => g.path === "/Routes/fixture-mounted/Use")).toBeTruthy();

      const grantEvents = await page.request.get(
        `/apps/audit/api/events?audit_note=${encodeURIComponent(roleName)}`,
      );
      expect(grantEvents.status()).toBe(200);
      const grantNotes = ((await grantEvents.json()) as Array<{ path: string; audit_note?: string }>).map(
        (e) => `${e.path} ${e.audit_note ?? ""}`,
      );
      expect(
        grantNotes.some(
          (n) =>
            n.includes("grant.create") &&
            n.includes("/Routes/fixture-mounted/Use") &&
            n.includes(roleName) &&
            n.includes(role.id),
        ),
      ).toBeTruthy();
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
    await page.getByPlaceholder("audit note contains").fill(note);
    await page.getByRole("button", { name: "Filter" }).click();
    await expect(page.getByRole("cell", { name: note })).toHaveCount(1);
    await expect(page.getByRole("cell", { name: "admin", exact: true })).toHaveCount(1);
  });
});
