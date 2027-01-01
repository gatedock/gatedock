import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openIamPrincipals, openNav } from "../helpers";

test.describe("Slug identifiers", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("dock dialog shows a live App ID error", async ({ page }) => {
    await openNav(page, "Docked Apps");
    await page.getByRole("button", { name: "Add Docked App" }).click();
    const add = page.getByRole("dialog", { name: "Add Docked App" });
    await add.getByRole("textbox", { name: "App ID" }).fill("Wiki");
    await expect(add.getByText("Must be lowercase")).toBeVisible();
    await add.getByRole("textbox", { name: "App ID" }).fill("iam");
    await expect(add.getByText("Reserved App ID")).toBeVisible();
    await add.getByRole("textbox", { name: "App ID" }).fill("wiki:east");
    await expect(add.getByText("Can't contain a colon")).toBeVisible();
    await add.getByRole("textbox", { name: "App ID" }).fill("wiki");
    await expect(add.getByText("Must be lowercase")).toHaveCount(0);
    await expect(add.getByText("Reserved App ID")).toHaveCount(0);
    await expect(add.getByText("Can't contain a colon")).toHaveCount(0);
  });

  test("custom role Name uses the slug rule live", async ({ page }) => {
    await openIamPrincipals(page);
    await page.getByRole("button", { name: "Add", exact: true }).click();
    const add = page.getByRole("dialog", { name: "Add principal" });
    await add.getByLabel("Principal type").selectOption("role");
    await add.getByLabel("Name").fill("Helpdesk Tier 1");
    await expect(add.getByText("Must be lowercase")).toBeVisible();
    await expect(add.getByRole("button", { name: "Create" })).toBeDisabled();
    await add.getByLabel("Name").fill("helpdesk:ops");
    await expect(add.getByText("Can't contain a colon")).toBeVisible();
    await add.getByLabel("Name").fill("helpdesk-tier-1");
    await expect(add.getByText("Must be lowercase")).toHaveCount(0);
    await expect(add.getByText("Can't contain a colon")).toHaveCount(0);
    await add.getByLabel("Label").fill(`Ops "quoted"`);
    await expect(add.getByRole("button", { name: "Create" })).toBeEnabled();
  });
});
