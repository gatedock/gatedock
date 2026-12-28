import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav } from "../helpers";

test.describe("Core Docked App UI flows", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("IAM Admin grant persists after reload", async ({ page }) => {
    const roleName = `e2e-role-${Date.now()}`;
    const created = await page.request.post("/apps/iam/api/roles", {
      data: { name: roleName, label: roleName },
    });
    expect(created.status()).toBe(200);
    const role = await created.json();

    await openNav(page, "Users & Permissions");
    await page.getByRole("button", { name: "Grants" }).click();
    const roleSelect = page.getByRole("combobox", { name: "Role" });
    const appSelect = page.getByRole("combobox", { name: "App" });
    await expect(roleSelect).toBeVisible();
    await roleSelect.selectOption({ label: roleName });
    await appSelect.selectOption("calc-react");

    const available = page.locator(".gd-col").filter({ has: page.getByRole("heading", { name: "Available" }) });
    const calcGrant = available.getByRole("button", { name: /\/Routes\/calc-react\/Calc/ });
    await expect(calcGrant).toBeVisible();
    await calcGrant.click();
    await page.getByRole("button", { name: "Grant →" }).click();

    const granted = page.locator(".gd-col").filter({ has: page.getByRole("heading", { name: "Granted" }) });
    await expect(granted.getByRole("button", { name: "/Routes/calc-react/Calc" })).toBeVisible();

    await page.reload();
    await expect(page.getByRole("complementary", { name: "Console navigation" })).toBeVisible();
    await openNav(page, "Users & Permissions");
    await page.getByRole("button", { name: "Grants" }).click();
    await expect(page.getByRole("combobox", { name: "Role" })).toBeVisible();
    await page.getByRole("combobox", { name: "Role" }).selectOption({ label: roleName });
    await page.getByRole("combobox", { name: "App" }).selectOption("calc-react");
    await expect(
      page
        .locator(".gd-col")
        .filter({ has: page.getByRole("heading", { name: "Granted" }) })
        .getByRole("button", { name: "/Routes/calc-react/Calc" }),
    ).toBeVisible();

    const grants = await page.request.get(
      `/apps/iam/api/grants?principal_type=role&principal_id=${encodeURIComponent(role.id)}`,
    );
    expect(grants.status()).toBe(200);
    const list = (await grants.json()) as Array<{ path: string }>;
    expect(list.some((g) => g.path === "/Routes/calc-react/Calc")).toBeTruthy();
  });

  test("Audit Log Viewer records and displays recent actions", async ({ page }) => {
    await openNav(page, "React Calculator");
    await page.getByLabel("A", { exact: true }).fill("4");
    await page.getByLabel("B", { exact: true }).fill("5");
    await page.getByRole("button", { name: "Add" }).click();
    await expect(page.locator(".sum strong")).toHaveText("9");

    await openNav(page, "Audit Log");
    await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
    await page.getByPlaceholder("audit note contains").fill("added 4 + 5 = 9");
    await page.getByRole("button", { name: "Filter" }).click();
    await expect(page.getByRole("cell", { name: "added 4 + 5 = 9" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "admin" }).first()).toBeVisible();
  });
});
