import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav, uniqueRunId } from "../helpers";

test.describe("IAM app-provided and custom roles", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("app-provided role is read-only and custom inheritance grants access", async ({
    page,
    browser,
  }) => {
    const runId = uniqueRunId();
    const customName = `e2e-helpdesk-${runId}`;
    const username = `e2e-inherit-${runId}`;
    const password = `pw-${runId}`;
    let customId = "";
    let userId = "";

    try {
      const rolesRes = await page.request.get("/apps/iam/api/roles");
      expect(rolesRes.status()).toBe(200);
      const roles = (await rolesRes.json()) as Array<{
        id: string;
        slug?: string;
        name: string;
        managed_by?: string;
        label: string;
      }>;
      const viewer = roles.find((r) => r.slug === "fixture-mounted:viewer");
      expect(viewer, "fixture-mounted:viewer should be live-synced").toBeTruthy();
      expect(viewer!.managed_by).toBe("fixture-mounted");

      await openNav(page, "Users & Permissions");
      await page.getByRole("button", { name: "Roles" }).click();
      await expect(page.getByRole("cell", { name: "fixture-mounted:viewer" }).first()).toBeVisible();
      await expect(page.getByText("managed by fixture-mounted").first()).toBeVisible();
      await page.getByRole("row", { name: /fixture-mounted:viewer/ }).click();
      await expect(page.getByText("read-only").first()).toBeVisible();
      await expect(page.getByRole("button", { name: "Delete custom role" })).toHaveCount(0);

      await page.getByPlaceholder("helpdesk-tier-1").fill(customName);
      await page.getByPlaceholder("Helpdesk Tier 1").fill(customName);
      await page.getByRole("button", { name: "Create custom role" }).click();
      await expect(page.getByRole("row", { name: new RegExp(customName) }).first()).toBeVisible();

      const createdRoles = (await (await page.request.get("/apps/iam/api/roles")).json()) as Array<{
        id: string;
        name: string;
      }>;
      customId = createdRoles.find((r) => r.name === customName)?.id ?? "";
      expect(customId).toBeTruthy();

      await page.getByRole("row", { name: new RegExp(customName) }).first().click();
      await page.getByLabel("Inherit role").selectOption(viewer!.id);
      await page.getByRole("button", { name: "Add inheritance" }).click();
      await expect(page.getByRole("heading", { name: "Inherited roles" })).toBeVisible();
      await expect(page.getByRole("cell", { name: "fixture-mounted:viewer" }).first()).toBeVisible();

      const inheritEvents = await page.request.get(
        `/apps/audit/api/events?audit_note=${encodeURIComponent(customName)}`,
      );
      expect(inheritEvents.status()).toBe(200);
      const inheritNotes = ((await inheritEvents.json()) as Array<{ path: string; audit_note?: string }>).map(
        (e) => `${e.path} ${e.audit_note ?? ""}`,
      );
      expect(
        inheritNotes.some(
          (n) => n.includes("role.inherit") && n.includes(customName) && n.includes("fixture-mounted:viewer"),
        ),
      ).toBeTruthy();

      const createdUser = await page.request.post("/apps/iam/api/users", {
        data: {
          username,
          email: `${username}@example.com`,
          display_name: username,
          password,
        },
      });
      expect(createdUser.status()).toBe(200);
      userId = ((await createdUser.json()) as { id: string }).id;
      const assigned = await page.request.post(`/apps/iam/api/users/${userId}/roles`, {
        data: { role_id: customId },
      });
      expect(assigned.status()).toBe(200);

      const inheritSession = await browser.newContext();
      const inheritPage = await inheritSession.newPage();
      await loginLocal(inheritPage, username, password);
      await expect(
        inheritPage.getByRole("complementary", { name: "Console navigation" }).getByRole("link", {
          name: "Mounted Fixture",
        }),
      ).toBeVisible();
      await inheritSession.close();
    } finally {
      if (userId) {
        await page.request.patch(`/apps/iam/api/users/${userId}`, {
          data: { disabled: true },
        });
      }
      if (customId) {
        await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(customId)}`);
      }
    }
  });

  test("cycle rejection is shown when inheriting roles", async ({ page }) => {
    const runId = uniqueRunId();
    const nameA = `e2e-cycle-a-${runId}`;
    const nameB = `e2e-cycle-b-${runId}`;
    let idA = "";
    let idB = "";
    try {
      await openNav(page, "Users & Permissions");
      await page.getByRole("button", { name: "Roles" }).click();
      await page.getByPlaceholder("helpdesk-tier-1").fill(nameA);
      await page.getByRole("button", { name: "Create custom role" }).click();
      await expect(page.getByRole("row", { name: new RegExp(nameA) }).first()).toBeVisible();
      await page.getByPlaceholder("helpdesk-tier-1").fill(nameB);
      await page.getByRole("button", { name: "Create custom role" }).click();
      await expect(page.getByRole("row", { name: new RegExp(nameB) }).first()).toBeVisible();

      const roles = (await (await page.request.get("/apps/iam/api/roles")).json()) as Array<{
        id: string;
        name: string;
      }>;
      idA = roles.find((r) => r.name === nameA)?.id ?? "";
      idB = roles.find((r) => r.name === nameB)?.id ?? "";

      await page.getByRole("row", { name: new RegExp(nameA) }).first().click();
      await page.getByLabel("Inherit role").selectOption(idB);
      await page.getByRole("button", { name: "Add inheritance" }).click();
      await expect(page.getByRole("heading", { name: "Inherited roles" })).toBeVisible();
      await expect(page.getByRole("cell", { name: nameB }).first()).toBeVisible();

      await page.getByRole("row", { name: new RegExp(nameB) }).first().click();
      await page.getByLabel("Inherit role").selectOption(idA);
      await page.getByRole("button", { name: "Add inheritance" }).click();
      await expect(page.getByRole("alert")).toContainText("cycle");
    } finally {
      if (idA) await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(idA)}`);
      if (idB) await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(idB)}`);
    }
  });

  test("Grants tab manages multiple principal types and locks app-provided roles", async ({
    page,
  }) => {
    await openNav(page, "Users & Permissions");
    await page.getByRole("button", { name: "Grants" }).click();
    await expect(page.getByRole("combobox", { name: "Principal Type" })).toBeVisible();
    await expect(page.getByRole("combobox", { name: "Role" })).toBeVisible();

    const roles = (await (await page.request.get("/apps/iam/api/roles")).json()) as Array<{
      id: string;
      slug?: string;
      label: string;
      managed_by?: string;
    }>;
    const viewer = roles.find((r) => r.slug === "fixture-mounted:viewer");
    expect(viewer).toBeTruthy();

    await page.getByRole("combobox", { name: "Role" }).selectOption(viewer!.id);
    await page.getByRole("combobox", { name: "App" }).selectOption("fixture-mounted");
    await expect(page.getByText("Grants on this role are managed by fixture-mounted")).toBeVisible();
    await expect(page.getByRole("button", { name: "Grant →" })).toBeDisabled();
    await expect(page.getByRole("button", { name: "← Revoke" })).toBeDisabled();
    await expect(
      page
        .locator(".gd-col")
        .filter({ has: page.getByRole("heading", { name: "Granted" }) })
        .getByRole("button", { name: "/Routes/fixture-mounted/Use" }),
    ).toBeVisible();

    await page.getByRole("combobox", { name: "Principal Type" }).selectOption("user");
    await expect(page.getByRole("combobox", { name: "User" })).toBeVisible();
    await page.getByRole("combobox", { name: "User" }).selectOption({ label: "admin" });
    await expect(page.getByRole("button", { name: "Grant →" })).toBeEnabled();

    await page.getByRole("combobox", { name: "Principal Type" }).selectOption("group");
    await expect(page.getByRole("combobox", { name: "Group" })).toBeVisible();
  });
});
