import { expect, test } from "@playwright/test";
import {
  ADMIN,
  loginLocal,
  openIamPrincipals,
  openNav,
  showGridFilters,
  uniqueRunId,
} from "../helpers";

const NASTY = `<img src=x onerror=alert(1)>'"\\=HYPERLINK("x")`;

test.describe("IAM nasty principal names", () => {
  test("renders escaped names in Directory, dialogs, Who has, audit, and CSV", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    const runId = uniqueRunId();
    const groupName = `${NASTY}-${runId}`;
    const formulaName = `=HYPERLINK("x")-${runId}`;
    const roleName = `nasty-role-${runId}`;
    const roleLabel = `${NASTY}-role-${runId}`;

    const groupRes = await page.request.post("/apps/iam/api/groups", {
      data: { name: groupName, description: "nasty group" },
    });
    expect(groupRes.status(), await groupRes.text()).toBe(200);
    const group = await groupRes.json();

    const formulaRes = await page.request.post("/apps/iam/api/groups", {
      data: { name: formulaName },
    });
    expect(formulaRes.status(), await formulaRes.text()).toBe(200);
    const formulaGroup = await formulaRes.json();

    const roleRes = await page.request.post("/apps/iam/api/roles", {
      data: { name: roleName, label: roleLabel },
    });
    expect(roleRes.status(), await roleRes.text()).toBe(200);
    const role = await roleRes.json();

    try {
      const grant = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "group", principal_id: group.id, path: "/Routes/iam" },
      });
      expect(grant.status()).toBe(200);
      const roleGrant = await page.request.post("/apps/iam/api/grants", {
        data: { principal_type: "role", principal_id: role.id, path: "/Routes/iam" },
      });
      expect(roleGrant.status()).toBe(200);

      await openIamPrincipals(page);
      await page.getByLabel("Filter Directory").fill(runId);
      const groupRow = page.getByRole("row", { name: groupName });
      await expect(groupRow).toBeVisible();
      await expect(page.locator("img[src='x']")).toHaveCount(0);
      await expect(page.getByText(groupName, { exact: true }).first()).toBeVisible();

      await groupRow.click();
      const dialog = page.getByRole("dialog");
      await expect(dialog).toBeVisible();
      await expect(dialog.getByRole("heading", { name: `Group ${groupName}` })).toBeVisible();
      await expect(dialog.getByLabel("Name")).toHaveValue(groupName);
      await expect(dialog.locator("img[src='x']")).toHaveCount(0);
      await dialog.getByRole("button", { name: "Close" }).last().click();

      await page.getByRole("button", { name: "Add", exact: true }).click();
      const add = page.getByRole("dialog", { name: "Add principal" });
      await add.getByLabel("Principal type").selectOption("group");
      await expect(add.getByText(/512 characters/)).toHaveCount(0);
      await expect(add.getByText(/Letters, numbers, spaces/)).toHaveCount(0);
      await add.getByLabel("Name").fill("bad\u200bname");
      await expect(add.getByText("Contains a control or invisible character")).toBeVisible();
      await expect(add.getByRole("button", { name: "Create" })).toBeDisabled();
      await add.getByLabel("Name").fill(groupName);
      await expect(add.getByText("Contains a control or invisible character")).toHaveCount(0);
      await add.getByRole("button", { name: "Cancel" }).click();

      const downloadPromise = page.waitForEvent("download");
      await page.locator(".gd-table thead tr").first().click({ button: "right" });
      await page.getByRole("menuitem", { name: "Export CSV" }).click();
      const download = await downloadPromise;
      const stream = await download.createReadStream();
      const chunks: Buffer[] = [];
      for await (const chunk of stream!) chunks.push(Buffer.from(chunk));
      const directoryCsv = Buffer.concat(chunks).toString("utf8");
      expect(directoryCsv).toContain(groupName.replace(/"/g, '""'));
      expect(directoryCsv).toContain(`'=HYPERLINK(""x"")-${runId}`);

      await openNav(page, "Users & Permissions");
      await page.getByRole("button", { name: "Permissions", exact: true }).click();
      await page.getByLabel("Search permissions").fill("/Routes/iam");
      const holdersButton = page
        .getByRole("row")
        .filter({ has: page.getByRole("cell", { name: "/Routes/iam", exact: true }) })
        .getByRole("button", { name: "Who has this permission" });
      await holdersButton.click();
      const holders = page.getByTestId("gd-window");
      await expect(holders.getByRole("heading", { name: "Permission holders" })).toBeVisible();
      await expect(holders.getByText(groupName, { exact: true })).toBeVisible();
      await expect(holders.getByText(roleLabel, { exact: true })).toBeVisible();
      await expect(holders.locator("img[src='x']")).toHaveCount(0);
      await page.keyboard.press("Escape");

      await openNav(page, "Audit Log");
      await expect(page.getByRole("heading", { name: "Audit Log" })).toBeVisible();
      await showGridFilters(page);
      await page.getByLabel("Filter Note").fill(runId);
      await expect(page.getByText("onerror=alert(1)").first()).toBeVisible();
      await expect(page.getByText(runId).first()).toBeVisible();
      await expect(page.locator("img[src='x']")).toHaveCount(0);

      const auditCsv = await page.request.get(
        `/apps/audit/api/events.csv?audit_note=${encodeURIComponent(runId)}&columns=audit_note`,
      );
      expect(auditCsv.ok()).toBeTruthy();
      const auditBody = await auditCsv.text();
      expect(auditBody).toContain(runId);
      expect(auditBody).toContain("onerror=alert(1)");
    } finally {
      await page.request.delete(`/apps/iam/api/roles/${encodeURIComponent(role.id)}`);
      await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(group.id)}`);
      await page.request.delete(`/apps/iam/api/groups/${encodeURIComponent(formulaGroup.id)}`);
    }
  });
});
