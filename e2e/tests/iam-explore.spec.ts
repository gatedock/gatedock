import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav, uniqueRunId } from "../helpers";

test.describe("IAM Permissions", () => {
  test("lists permissions, filters, opens holders overlay, and deep-links", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);

    const runId = uniqueRunId();
    const userName = `explore-user-${runId}`;
    const groupName = `explore-group-${runId}`;
    const roleName = `explore-role-${runId}`;
    const roleLabel = `Explore Role ${runId}`;

    const userRes = await page.request.post("/apps/iam/api/users", {
      data: {
        username: userName,
        email: `${userName}@example.test`,
        display_name: userName,
        password: "explore-pw",
      },
    });
    expect(userRes.status()).toBe(200);
    const user = await userRes.json();

    const groupRes = await page.request.post("/apps/iam/api/groups", {
      data: { Name: groupName, Description: "explore" },
    });
    expect(groupRes.status()).toBe(200);
    const group = await groupRes.json();

    const roleRes = await page.request.post("/apps/iam/api/roles", {
      data: { name: roleName, label: roleLabel },
    });
    expect(roleRes.status()).toBe(200);
    const role = await roleRes.json();

    try {
      const grant = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "role", principal_id: role.id, path: "/Accounting/*" },
      });
      expect(grant.status()).toBe(200);
      const member = await page.request.post(`/apps/iam/api/users/${user.id}/groups`, {
        data: { group_id: group.id },
      });
      expect(member.status()).toBe(200);
      const groupGrant = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "group", principal_id: group.id, path: "/Accounting/*" },
      });
      expect(groupGrant.status()).toBe(200);
      const userRole = await page.request.post(`/apps/iam/api/users/${user.id}/roles`, {
        data: { role_id: role.id },
      });
      expect(userRole.status()).toBe(200);

      await openNav(page, "Users & Permissions");
      await page.getByRole("button", { name: "Permissions", exact: true }).click();
      await expect(page.getByRole("heading", { name: "Permissions", exact: true })).toBeVisible();
      await page.getByLabel("Search permissions").fill("/Routes/iam");
      await expect(page.getByRole("cell", { name: "/Routes/iam", exact: true })).toBeVisible();
      await page.getByLabel("Search permissions").fill("");
      await expect(page.getByRole("cell", { name: "/Accounting/800101", exact: true })).toBeVisible();

      await page.getByLabel("Search permissions").fill("800101");
      await expect(page.getByRole("cell", { name: "/Accounting/800101", exact: true })).toBeVisible();
      await expect(page.getByRole("cell", { name: "/Routes/iam", exact: true })).toHaveCount(0);

      const holdersButton = page
        .getByRole("row")
        .filter({ has: page.getByRole("cell", { name: "/Accounting/800101", exact: true }) })
        .getByRole("button", { name: "Who has this permission" });
      await expect(holdersButton).toHaveAttribute("title", "Who has this permission");
      await holdersButton.click();
      const dialog = page.getByTestId("gd-window");
      await expect(dialog).toBeVisible();
      await expect(page.getByTestId("gd-window-backdrop")).toBeVisible();
      await expect(dialog).toHaveAttribute("aria-modal", "true");
      await expect(dialog.getByRole("heading", { name: "Permission holders" })).toBeVisible();
      await expect(page.getByRole("dialog", { name: "Who has /Accounting/800101" })).toBeVisible();
      await expect(dialog.getByRole("cell", { name: userName, exact: true })).toBeVisible();
      await expect(dialog.getByRole("cell", { name: groupName, exact: true })).toBeVisible();
      await expect(dialog.getByRole("cell", { name: roleLabel, exact: true })).toBeVisible();
      await expect(dialog.getByRole("cell", { name: "Administrator", exact: true })).toBeVisible();
      await expect(dialog.getByText(/wildcard grant \/Accounting\/\*/).first()).toBeVisible();
      await expect(dialog.getByText(/wildcard grant \/\*/).first()).toBeVisible();
      await expect(dialog.getByText(/group /).first()).toBeVisible();
      await expect(dialog.getByText(/role /).first()).toBeVisible();

      const principalHeader = dialog.getByRole("columnheader", { name: /Principal/ }).first();
      const headerBox = await principalHeader.boundingBox();
      expect(headerBox).toBeTruthy();
      const clickX = headerBox!.x + 16;
      const clickY = headerBox!.y + headerBox!.height / 2;
      await page.mouse.click(clickX, clickY, { button: "right" });
      const menu = page.getByRole("menu", { name: "Grid actions" });
      await expect(menu).toBeVisible();
      const menuBox = await menu.boundingBox();
      expect(menuBox).toBeTruthy();
      expect(Math.abs(menuBox!.x - clickX)).toBeLessThan(24);
      expect(Math.abs(menuBox!.y - clickY)).toBeLessThan(24);
      expect(menuBox!.x).toBeGreaterThanOrEqual(0);
      expect(menuBox!.y).toBeGreaterThanOrEqual(0);
      expect(menuBox!.x + menuBox!.width).toBeLessThanOrEqual(page.viewportSize()!.width);
      expect(menuBox!.y + menuBox!.height).toBeLessThanOrEqual(page.viewportSize()!.height);
      await page.keyboard.press("Escape");
      await expect(menu).toHaveCount(0);

      await page.keyboard.press("Escape");
      await expect(dialog).toHaveCount(0);

      const deepLink = `/apps/iam/permissions?path=${encodeURIComponent("/Accounting/800101")}`;
      await page.goto(deepLink);
      await expect(page.getByRole("heading", { name: "Permission holders" })).toBeVisible();
      await expect(page.getByRole("cell", { name: userName, exact: true })).toBeVisible();
      await expect(page.getByText(/wildcard grant \/Accounting\/\*/).first()).toBeVisible();
    } finally {
      await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(role.id)}`);
      await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(group.id)}`);
    }
  });
});
