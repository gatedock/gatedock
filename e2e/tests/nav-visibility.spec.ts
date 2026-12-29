import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal, uniqueRunId } from "../helpers";

test.describe("nav Page visibility", () => {
  test("hides a Page without the path grant, hides it with only the path grant when requiredPermission is missing, and shows it with both", async ({
    browser,
  }) => {
    const admin = await browser.newContext();
    const adminPage = await admin.newPage();
    await loginLocal(adminPage, ADMIN.username, ADMIN.password);

    const runId = uniqueRunId();
    const username = `nav-vis-${runId}`;
    const password = `pw-${runId}`;
    const userRes = await adminPage.request.post("/apps/iam/api/users", {
      data: {
        username,
        email: `${username}@example.com`,
        display_name: "Nav Visibility",
        password,
      },
    });
    expect(userRes.status()).toBe(200);
    const userId = ((await userRes.json()) as { id: string }).id;

    const userCtx = await browser.newContext();
    const userPage = await userCtx.newPage();
    const grantIds: string[] = [];
    try {
      await loginLocal(userPage, username, password);
      await expect(consoleNav(userPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toHaveCount(0);
      await expect(consoleNav(userPage).getByRole("link", { name: "Gated Fixture", exact: true })).toHaveCount(0);

      const pathGrant = await adminPage.request.post("/apps/iam/api/grants", {
        data: { principal_type: "user", principal_id: userId, path: "/Routes/fixture-mounted/*" },
      });
      expect(pathGrant.status()).toBe(200);
      grantIds.push(((await pathGrant.json()) as { id: string }).id);

      await userPage.reload();
      await expect(consoleNav(userPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toBeVisible();
      await expect(consoleNav(userPage).getByRole("link", { name: "Gated Fixture", exact: true })).toHaveCount(0);

      const extra = await adminPage.request.post("/apps/iam/api/grants", {
        data: { principal_type: "user", principal_id: userId, path: "/Accounting" },
      });
      expect(extra.status()).toBe(200);
      grantIds.push(((await extra.json()) as { id: string }).id);

      await userPage.reload();
      await expect(consoleNav(userPage).getByRole("link", { name: "Mounted Fixture", exact: true })).toBeVisible();
      await expect(consoleNav(userPage).getByRole("link", { name: "Gated Fixture", exact: true })).toBeVisible();
    } finally {
      for (const id of grantIds) {
        await adminPage.request.delete(`/apps/iam/api/grants?id=${encodeURIComponent(id)}`);
      }
      await userCtx.close();
      await admin.close();
    }
  });
});
