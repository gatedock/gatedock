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
    await expect(page.getByRole("button", { name: "Reorder Name" })).toBeVisible();

    const headers = page.locator(".gd-table thead th");
    const before = await headers.allTextContents();
    const nameIndex = before.findIndex((text) => text.includes("Name"));
    const descriptionIndex = before.findIndex((text) => text.includes("Description"));
    expect(nameIndex).toBeGreaterThanOrEqual(0);
    expect(descriptionIndex).toBeGreaterThan(nameIndex);

    const save = page.waitForRequest((req) => {
      if (req.method() !== "PUT" || !req.url().includes("/api/me/preferences/grid/iam.principals")) {
        return false;
      }
      const body = req.postData() || "";
      const descriptionAt = body.indexOf('"description"');
      const nameAt = body.indexOf('"name"');
      return descriptionAt >= 0 && nameAt >= 0 && descriptionAt < nameAt;
    });
    const from = page.getByRole("button", { name: "Reorder Name" });
    const to = page.getByRole("button", { name: "Reorder Description" });
    const fromBox = await from.boundingBox();
    const toBox = await to.boundingBox();
    expect(fromBox).toBeTruthy();
    expect(toBox).toBeTruthy();
    await page.mouse.move(fromBox!.x + fromBox!.width / 2, fromBox!.y + fromBox!.height / 2);
    await page.mouse.down();
    await page.mouse.move(toBox!.x + toBox!.width / 2, toBox!.y + toBox!.height / 2, { steps: 16 });
    await page.mouse.up();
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
