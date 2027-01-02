import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openNav } from "../helpers";

test.describe("Docked Apps toolbar", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("search filters the inventory table and toolbar actions stay available", async ({ page }) => {
    await openNav(page, "Docked Apps");
    await expect(page.getByRole("heading", { name: "Docked Apps" })).toBeVisible();

    const search = page.getByLabel("Search Docked Apps");
    await expect(search).toHaveAttribute("placeholder", "Search...");
    await expect(page.getByRole("button", { name: "Refresh discovery" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Add Docked App" })).toBeVisible();

    await search.fill("iam");
    await expect(page.getByRole("row").filter({ hasText: "iam" })).toBeVisible();
    await expect(page.getByRole("row").filter({ hasText: "audit" })).toHaveCount(0);

    await search.fill("no-such-docked-app");
    await expect(page.getByText("No matching rows")).toBeVisible();

    await search.fill("");
    await expect(page.getByRole("row").filter({ hasText: "audit" })).toBeVisible();
  });
});
