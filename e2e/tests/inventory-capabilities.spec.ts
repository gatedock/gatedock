import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav } from "../helpers";

test.describe("App Inventory capabilities", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("shows provides, requires, dependents, and warns before disabling a provider", async ({ page }) => {
    await openNav(page, "Docked Apps");
    await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();

    const storeRow = page.getByRole("row").filter({ hasText: "Fixture Object Store" });
    await expect(storeRow.getByRole("cell", { name: "object-store" })).toBeVisible();
    await expect(storeRow.getByRole("cell", { name: "fixture-files" })).toBeVisible();

    const filesRow = page.getByRole("row").filter({ hasText: "Fixture Files" });
    await expect(filesRow.getByRole("cell", { name: "object-store" })).toBeVisible();
    await expect(filesRow.getByRole("cell", { name: "healthy" })).toBeVisible();

    await storeRow.getByRole("button", { name: "Edit Docked App" }).click();
    const edit = page.getByRole("dialog", { name: "Edit Docked App" });
    await expect(edit).toBeVisible();
    await edit.getByRole("switch", { name: "Enabled" }).click();
    await edit.getByRole("button", { name: "Save" }).click();

    const warn = page.getByRole("dialog", { name: "Disable fixture-store" });
    await expect(warn).toBeVisible();
    await expect(warn.getByText("fixture-files")).toBeVisible();
    await warn.getByRole("button", { name: "Cancel" }).click();
    await expect(warn).toHaveCount(0);
    await edit.getByRole("button", { name: "Cancel" }).click();
  });
});
