import { expect, test } from "@playwright/test";
import { ADMIN, RESTRICTED, auditEvents, consoleNav, loginLocal, openIamPrincipals, uniqueRunId } from "../helpers";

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

      await openIamPrincipals(page);
      await page.getByLabel("Filter by type").selectOption("role");
      await page.getByLabel("Filter Directory").fill("fixture-mounted:viewer");
      await expect(page.getByRole("cell", { name: "fixture-mounted:viewer" }).first()).toBeVisible();
      await page.getByRole("row", { name: /fixture-mounted:viewer/ }).click();
      const managed = page.getByRole("dialog");
      await expect(managed.getByText("managed by fixture-mounted").first()).toBeVisible();
      await expect(managed.getByRole("button", { name: "Delete" })).toHaveCount(0);
      await managed.getByRole("button", { name: "Close" }).last().click();

      await page.getByRole("button", { name: "Add" }).click();
      const add = page.getByRole("dialog", { name: "Add principal" });
      await add.getByLabel("Principal type").selectOption("role");
      await add.getByLabel("Name").fill(customName);
      await add.getByLabel("Label").fill(customName);
      await add.getByRole("button", { name: "Create" }).click();
      const customDialog = page.getByRole("dialog");
      await expect(customDialog.getByLabel("Name")).toHaveValue(customName);

      const createdRoles = (await (await page.request.get("/apps/iam/api/roles")).json()) as Array<{
        id: string;
        name: string;
      }>;
      customId = createdRoles.find((r) => r.name === customName)?.id ?? "";
      expect(customId).toBeTruthy();

      const inherited = customDialog.locator("section").filter({ has: page.getByRole("heading", { name: "Inherited roles" }) });
      await inherited.getByRole("combobox", { name: "Add inherited role" }).click();
      await inherited.getByRole("combobox", { name: "Add inherited role" }).fill("fixture-mounted:viewer");
      await page.getByRole("option", { name: /fixture-mounted:viewer/ }).click();
      await inherited.getByRole("button", { name: "Add", exact: true }).click();
      await expect(inherited.getByRole("cell", { name: "fixture-mounted:viewer" }).first()).toBeVisible();

      const inheritEvents = await page.request.get(
        `/apps/audit/api/events?audit_note=${encodeURIComponent(customName)}`,
      );
      expect(inheritEvents.status()).toBe(200);
      const inheritNotes = (await auditEvents(inheritEvents)).map(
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
          data: { enabled: false },
        });
      }
      if (customId) {
        await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(customId)}`);
      }
    }
  });

  test("Authenticated inherits a role and the restricted user sees the fixture after reload", async ({
    page,
    browser,
  }) => {
    const runId = uniqueRunId();
    const roleName = `e2e-auth-inherit-${runId}`;
    let roleId = "";
    let authId = "";
    let mountedGrantId = "";
    const restricted = await browser.newContext();
    const restrictedPage = await restricted.newPage();
    try {
      const users = (await (await page.request.get("/apps/iam/api/users")).json()) as Array<{
        id: string;
        username: string;
      }>;
      const restrictedUser = users.find((u) => u.username === RESTRICTED.username);
      expect(restrictedUser).toBeTruthy();
      const grants = (await (
        await page.request.get(
          `/apps/iam/api/grants?principal_type=user&principal_id=${encodeURIComponent(restrictedUser!.id)}`,
        )
      ).json()) as Array<{ id: string; path: string }>;
      const mountedGrant = grants.find((g) => g.path === "/Routes/fixture-mounted/*");
      expect(mountedGrant, "restricted fixture-mounted grant").toBeTruthy();
      mountedGrantId = mountedGrant!.id;
      const revoked = await page.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(mountedGrantId)}`);
      expect(revoked.status()).toBe(200);
      mountedGrantId = "";

      await loginLocal(restrictedPage, RESTRICTED.username, RESTRICTED.password);
      await expect(consoleNav(restrictedPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toHaveCount(0);

      const created = await page.request.post("/apps/iam/api/roles", {
        data: { name: roleName, label: roleName },
      });
      expect(created.status()).toBe(200);
      roleId = ((await created.json()) as { id: string }).id;
      const grant = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "role", principal_id: roleId, path: "/Routes/fixture-mounted/*" },
      });
      expect(grant.status(), await grant.text()).toBe(200);

      const roles = (await (await page.request.get("/apps/iam/api/roles")).json()) as Array<{
        id: string;
        slug?: string;
      }>;
      authId = roles.find((r) => r.slug === "system:authenticated")?.id ?? "";
      expect(authId).toBeTruthy();

      await openIamPrincipals(page);
      await page.getByLabel("Filter by type").selectOption("role");
      await page.getByLabel("Filter Directory").fill("system:authenticated");
      await page.getByRole("row", { name: /system:authenticated/ }).click();
      const dialog = page.getByRole("dialog");
      const inherited = dialog.locator("section").filter({ has: page.getByRole("heading", { name: "Inherited roles" }) });
      await inherited.getByRole("combobox", { name: "Add inherited role" }).click();
      await inherited.getByRole("combobox", { name: "Add inherited role" }).fill(roleName);
      await page.getByRole("option", { name: new RegExp(roleName) }).click();
      await inherited.getByRole("button", { name: "Add", exact: true }).click();
      await expect(inherited.getByRole("cell", { name: roleName }).first()).toBeVisible();

      await restrictedPage.reload();
      await expect(consoleNav(restrictedPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toBeVisible();
    } finally {
      if (authId && roleId) {
        await page.request.delete(
          `/apps/iam/api/roles/${authId}/inherits?role_id=${encodeURIComponent(roleId)}`,
        );
      }
      if (roleId) {
        await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(roleId)}`);
      }
      if (!mountedGrantId) {
        const usersRes = await page.request.get("/apps/iam/api/users");
        if (usersRes.ok()) {
          const users = (await usersRes.json()) as Array<{ id: string; username: string }>;
          const restrictedUser = users.find((u) => u.username === RESTRICTED.username);
          if (restrictedUser) {
            await page.request.post("/apps/iam/api/grants", {
              data: {
                principal_type: "user",
                principal_id: restrictedUser.id,
                path: "/Routes/fixture-mounted/*",
              },
            });
          }
        }
      }
      await restricted.close();
    }
  });

  test("Anonymous inheritance asks for confirmation because permissions become public", async ({
    page,
  }) => {
    const runId = uniqueRunId();
    const roleName = `e2e-anon-ui-${runId}`;
    let roleId = "";
    try {
      const created = await page.request.post("/apps/iam/api/roles", {
        data: { name: roleName, label: roleName },
      });
      expect(created.status()).toBe(200);
      roleId = ((await created.json()) as { id: string }).id;

      await openIamPrincipals(page);
      await page.getByLabel("Filter by type").selectOption("role");
      await page.getByLabel("Filter Directory").fill("system:anonymous");
      await page.getByRole("row", { name: /system:anonymous/ }).click();
      const dialog = page.getByRole("dialog");
      const inherited = dialog.locator("section").filter({ has: page.getByRole("heading", { name: "Inherited roles" }) });
      await inherited.getByRole("combobox", { name: "Add inherited role" }).click();
      await inherited.getByRole("combobox", { name: "Add inherited role" }).fill(roleName);
      await page.getByRole("option", { name: new RegExp(roleName) }).click();
      page.once("dialog", async (prompt) => {
        expect(prompt.message()).toContain("public");
        await prompt.dismiss();
      });
      await inherited.getByRole("button", { name: "Add", exact: true }).click();
      await expect(inherited.getByRole("cell", { name: roleName })).toHaveCount(0);

      await inherited.getByRole("combobox", { name: "Add inherited role" }).click();
      await inherited.getByRole("combobox", { name: "Add inherited role" }).fill(roleName);
      await page.getByRole("option", { name: new RegExp(roleName) }).click();
      page.once("dialog", async (prompt) => {
        expect(prompt.message()).toContain("public");
        await prompt.accept();
      });
      await inherited.getByRole("button", { name: "Add", exact: true }).click();
      await expect(inherited.getByRole("cell", { name: roleName }).first()).toBeVisible();
    } finally {
      const rolesRes = await page.request.get("/apps/iam/api/roles");
      if (rolesRes.ok() && roleId) {
        const roles = (await rolesRes.json()) as Array<{ id: string; slug?: string }>;
        const anon = roles.find((r) => r.slug === "system:anonymous");
        if (anon) {
          await page.request.delete(
            `/apps/iam/api/roles/${anon.id}/inherits?role_id=${encodeURIComponent(roleId)}`,
          );
        }
        await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(roleId)}`);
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
      await openIamPrincipals(page);
      await page.getByRole("button", { name: "Add", exact: true }).click();
      let add = page.getByRole("dialog", { name: "Add principal" });
      await add.getByLabel("Principal type").selectOption("role");
      await add.getByLabel("Name").fill(nameA);
      await add.getByRole("button", { name: "Create" }).click();
      let created = page.getByRole("dialog", { name: `Role ${nameA}` });
      await expect(created).toBeVisible();
      await created.getByRole("button", { name: "Close" }).last().click();
      await expect(created).toHaveCount(0);

      await page.getByRole("button", { name: "Add", exact: true }).click();
      add = page.getByRole("dialog", { name: "Add principal" });
      await add.getByLabel("Principal type").selectOption("role");
      await add.getByLabel("Name").fill(nameB);
      await add.getByRole("button", { name: "Create" }).click();
      created = page.getByRole("dialog", { name: `Role ${nameB}` });
      await expect(created).toBeVisible();
      await created.getByRole("button", { name: "Close" }).last().click();
      await expect(created).toHaveCount(0);

      const roles = (await (await page.request.get("/apps/iam/api/roles")).json()) as Array<{
        id: string;
        name: string;
      }>;
      idA = roles.find((r) => r.name === nameA)?.id ?? "";
      idB = roles.find((r) => r.name === nameB)?.id ?? "";

      await page.getByLabel("Filter Directory").fill(nameA);
      await page.getByRole("row", { name: new RegExp(nameA) }).first().click();
      let inherited = page.getByRole("dialog").locator("section").filter({ has: page.getByRole("heading", { name: "Inherited roles" }) });
      await inherited.getByRole("combobox", { name: "Add inherited role" }).click();
      await inherited.getByRole("combobox", { name: "Add inherited role" }).fill(nameB);
      await page.getByRole("option", { name: new RegExp(nameB) }).click();
      await inherited.getByRole("button", { name: "Add", exact: true }).click();
      await expect(inherited.getByRole("cell", { name: nameB }).first()).toBeVisible();
      await page.getByRole("dialog").getByRole("button", { name: "Close" }).last().click();

      await page.getByLabel("Filter Directory").fill(nameB);
      await page.getByRole("row", { name: new RegExp(nameB) }).first().click();
      inherited = page.getByRole("dialog").locator("section").filter({ has: page.getByRole("heading", { name: "Inherited roles" }) });
      await inherited.getByRole("combobox", { name: "Add inherited role" }).click();
      await inherited.getByRole("combobox", { name: "Add inherited role" }).fill(nameA);
      await page.getByRole("option", { name: new RegExp(nameA) }).click();
      await inherited.getByRole("button", { name: "Add", exact: true }).click();
      await expect(page.getByRole("alert")).toContainText("cycle");
    } finally {
      if (idA) await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(idA)}`);
      if (idB) await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(idB)}`);
    }
  });

  test("principal dialog grants lock app-provided roles and work for users and groups", async ({
    page,
  }) => {
    await openIamPrincipals(page);
    await page.getByLabel("Filter by type").selectOption("role");
    await page.getByLabel("Filter Directory").fill("fixture-mounted:viewer");
    await page.getByRole("row", { name: /fixture-mounted:viewer/ }).getByRole("checkbox").check();
    await page.getByRole("button", { name: "Manage Grants" }).click();
    const managed = page.getByRole("dialog", { name: "Manage Grants" });
    await expect(managed.getByText("Grants on the selected roles are managed by their apps.")).toBeVisible();
    await expect(managed.getByRole("combobox", { name: "Add New" })).toHaveCount(0);
    await managed.getByRole("button", { name: "Close" }).last().click();
    await page.getByRole("button", { name: "Clear" }).click();

    await page.getByLabel("Filter by type").selectOption("user");
    await page.getByLabel("Filter Directory").fill("admin");
    await page.getByRole("row", { name: /admin/ }).first().getByRole("checkbox").check();
    await page.getByRole("button", { name: "Manage Grants" }).click();
    await expect(page.getByRole("dialog", { name: "Manage Grants" }).getByRole("combobox", { name: "Add New" })).toBeVisible();
    await page.getByRole("dialog", { name: "Manage Grants" }).getByRole("button", { name: "Close" }).last().click();

    await page.getByLabel("Filter by type").selectOption("group");
    await expect(page.getByLabel("Filter by type")).toHaveValue("group");
  });
});
