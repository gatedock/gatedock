import { expect, test } from "@playwright/test";
import { ADMIN, loginLocal, openIamPrincipals, openNav } from "../helpers";

test.describe("User preferences", () => {
  test.beforeEach(async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
  });

  test("grid column order persists across reload", async ({ page }) => {
    const resetGrid = await page.request.delete("/api/me/preferences/grid/iam.principals");
    expect([204, 404]).toContain(resetGrid.status());
    await openIamPrincipals(page);
    await expect(page.getByRole("columnheader", { name: /Type/ })).toBeVisible();

    const headers = page.locator(".gd-table thead th");
    const before = await headers.allTextContents();
    const nameIndex = before.findIndex((text) => text.includes("Name"));
    const descriptionIndex = before.findIndex((text) => text.includes("Description"));
    expect(nameIndex).toBeGreaterThanOrEqual(0);
    expect(descriptionIndex).toBeGreaterThan(nameIndex);

    const save = page.waitForRequest(
      (req) =>
        req.method() === "PUT" && req.url().includes("/api/me/preferences/grid/iam.principals"),
    );
    await page.getByRole("button", { name: "Reorder Name" }).dragTo(page.getByRole("button", { name: "Reorder Description" }));
    await save;

    const moved = await headers.allTextContents();
    expect(moved.findIndex((text) => text.includes("Description"))).toBeLessThan(
      moved.findIndex((text) => text.includes("Name")),
    );

    await page.reload();
    await openIamPrincipals(page);
    await expect(page.getByRole("columnheader", { name: /Name/ })).toBeVisible();
    const persisted = await page.locator(".gd-table thead th").allTextContents();
    expect(persisted.findIndex((text) => text.includes("Description"))).toBeLessThan(
      persisted.findIndex((text) => text.includes("Name")),
    );

    const stored = await page.request.get("/api/me/preferences/grid/iam.principals");
    expect(stored.ok()).toBeTruthy();
    const body = (await stored.json()) as { namespace: string; value: { columnOrder?: string[] } };
    expect(body.namespace).toBe("grid");
    expect(body.value.columnOrder?.indexOf("description")).toBeLessThan(body.value.columnOrder?.indexOf("name") ?? -1);
  });

  test("mounted Docked App preferences helper uses the app id namespace", async ({ page }) => {
    const resetPref = await page.request.delete("/api/me/preferences/fixture-mounted/note");
    expect([204, 404]).toContain(resetPref.status());
    await openNav(page, "Mounted Fixture");
    await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
    await expect(page.locator("[data-pref-value]")).toHaveText("(none)");

    await page.locator("[data-pref-note]").fill("hello-pref");
    await page.getByRole("button", { name: "Save preference" }).click();
    await expect(page.locator("[data-pref-value]")).toHaveText("hello-pref");

    const stored = await page.request.get("/api/me/preferences/fixture-mounted/note");
    expect(stored.ok()).toBeTruthy();
    const body = (await stored.json()) as { namespace: string; key: string; value: string };
    expect(body).toMatchObject({ namespace: "fixture-mounted", key: "note", value: "hello-pref" });

    await page.reload();
    await openNav(page, "Mounted Fixture");
    await expect(page.locator("[data-pref-value]")).toHaveText("hello-pref");

    await page.getByRole("button", { name: "Clear preference" }).click();
    await expect(page.locator("[data-pref-value]")).toHaveText("(none)");
  });
});
