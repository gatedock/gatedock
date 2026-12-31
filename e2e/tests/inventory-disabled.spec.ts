import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav, uniqueRunId } from "../helpers";

test.describe("Disabled Docked App refresh", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("disabled apps keep stored metadata and disable refresh actions", async ({ page }) => {
    const appId = `e2e-disabled-${uniqueRunId()}`;
    try {
      const created = await page.request.post("/apps/inventory/api/apps", {
        data: { id: appId, base_url: "http://127.0.0.1:8091" },
      });
      expect(created.status()).toBe(200);

      const disabled = await page.request.patch(`/apps/inventory/api/apps/${appId}`, {
        data: { enabled: false },
      });
      expect(disabled.status()).toBe(200);

      const refresh = await page.request.post(`/apps/inventory/api/apps/${appId}/refresh`);
      expect(refresh.status()).toBe(409);
      expect(await refresh.text()).toContain("enable this Docked App to refresh");

      await openNav(page, "Docked Apps");
      await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
      const row = page.getByRole("row").filter({ hasText: appId });
      const refreshMetadata = row.getByRole("button", { name: "Refresh metadata" });
      await expect(refreshMetadata).toBeDisabled();
      await expect(refreshMetadata).toHaveAttribute("title", "Enable this Docked App to refresh");

      await page.getByRole("button", { name: "Refresh Discovery" }).click();
      await expect(refreshMetadata).toBeDisabled();

      await row.getByRole("button", { name: "View metadata" }).click();
      const dialog = page.getByRole("dialog", { name: `Metadata for ${appId}` });
      await expect(dialog).toBeVisible();
      await expect(dialog.locator(".gd-json")).toContainText("Mounted Fixture");
      const dialogRefresh = dialog.getByRole("button", { name: "Refresh" });
      await expect(dialogRefresh).toBeDisabled();
      await expect(dialogRefresh).toHaveAttribute("title", "Enable this Docked App to refresh");
      await dialog.getByRole("button", { name: "Close" }).click();

      const enabled = await page.request.patch(`/apps/inventory/api/apps/${appId}`, {
        data: { enabled: true },
      });
      expect(enabled.status()).toBe(200);
      await page.reload();
      await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();
      const enabledRow = page.getByRole("row").filter({ hasText: appId });
      await expect(enabledRow.getByRole("button", { name: "Refresh metadata" })).toBeEnabled();
      await expect(enabledRow.getByRole("button", { name: "Refresh metadata" })).toHaveAttribute(
        "title",
        "Refresh metadata",
      );
    } finally {
      await page.request.delete(`/apps/inventory/api/apps/${appId}`);
    }
  });
});
