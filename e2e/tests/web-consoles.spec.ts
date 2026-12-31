import { expect, test } from "@playwright/test";
import { ADMIN, consoleNav, loginLocal, logout, openNav } from "../helpers";

test.describe("admin-configured Web Consoles", () => {
  test("second Web Console at /ops serves a scoped nav", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.request.delete("/apps/inventory/api/consoles/ops");

    const created = await page.request.post("/apps/inventory/api/consoles", {
      data: {
        id: "ops",
        display_name: "Ops Console",
        prefix: "/ops",
        script_module: "/apps/fixture-mounted/ui/ops-console.js",
        nav_tags_include: ["ops"],
      },
    });
    expect(created.status(), await created.text()).toBe(200);

    try {
      await page.goto("/ops");
      await expect(page.getByRole("heading", { name: "Ops Console" })).toBeVisible();
      const nav = page.getByRole("navigation", { name: "Console navigation" });
      await expect(nav.getByText("Mounted Fixture")).toBeVisible();
      await expect(nav.getByText("Users & Permissions")).toHaveCount(0);
      await expect(nav.getByText("Docked Apps")).toHaveCount(0);

      await page.goto("/");
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toBeVisible();
    } finally {
      await page.request.delete("/apps/inventory/api/consoles/ops");
    }
  });

  test("ops Web Console keeps /ops on page URLs, reload, and login return", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.request.delete("/apps/inventory/api/consoles/ops");

    const created = await page.request.post("/apps/inventory/api/consoles", {
      data: {
        id: "ops",
        display_name: "Ops Console",
        prefix: "/ops",
        nav_tags_include: ["ops"],
      },
    });
    expect(created.status(), await created.text()).toBe(200);

    try {
      await page.goto("/ops");
      await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toBeVisible();
      await openNav(page, "Mounted Fixture");
      await expect(page).toHaveURL(/\/ops\/apps\/fixture-mounted\/?/);
      await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();

      await page.reload();
      await expect(page).toHaveURL(/\/ops\/apps\/fixture-mounted\/?/);
      await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Mounted Fixture" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toHaveCount(0);

      await logout(page);
      await page.goto("/ops/apps/fixture-mounted/");
      await expect(page).toHaveURL(/\/login\?return=/);
      expect(page.url()).toContain(encodeURIComponent("/ops/apps/fixture-mounted/"));
      await page.getByLabel("Username").fill(ADMIN.username);
      await page.getByLabel("Password").fill(ADMIN.password);
      await page.getByRole("button", { name: "Sign in" }).click();
      await expect(page).toHaveURL(/\/ops\/apps\/fixture-mounted\/?/);
      await expect(page.getByRole("heading", { name: "Mounted Fixture" })).toBeVisible();
      await expect(consoleNav(page).getByRole("link", { name: "Users & Permissions" })).toHaveCount(0);
    } finally {
      await page.request.delete("/apps/inventory/api/consoles/ops");
    }
  });

  test("Default Docked App keeps legacy URLs inside Web Console chrome", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.request.delete("/apps/inventory/api/consoles/desk");

    const created = await page.request.post("/apps/inventory/api/consoles", {
      data: {
        id: "desk",
        display_name: "Desk Console",
        prefix: "/desk",
        default_app: "fixture-ssr",
      },
    });
    expect(created.status(), await created.text()).toBe(200);

    try {
      await page.goto("/desk/other.php");
      await expect(page).toHaveURL(/\/desk\/other\.php$/);
      await expect(consoleNav(page)).toBeVisible();
      const frame = page.frameLocator("iframe.viewport-iframe");
      await expect(frame.getByRole("heading", { name: "Legacy other" })).toBeVisible();
      await expect(frame.locator("#legacy-logo")).toHaveJSProperty("naturalWidth", 1);

      await frame.getByRole("link", { name: "Next page" }).click();
      await expect(frame.getByRole("heading", { name: "Legacy next" })).toBeVisible();
      await expect(page).toHaveURL(/\/desk\/other\.php$/);

      await page.reload();
      await expect(page).toHaveURL(/\/desk\/other\.php$/);
      await expect(consoleNav(page)).toBeVisible();
      await expect(page.frameLocator("iframe.viewport-iframe").getByRole("heading", { name: "Legacy other" })).toBeVisible();
    } finally {
      await page.request.delete("/apps/inventory/api/consoles/desk");
    }
  });

  test("signed-out Default Docked App path returns after sign-in", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.request.delete("/apps/inventory/api/consoles/test");
    const created = await page.request.post("/apps/inventory/api/consoles", {
      data: {
        id: "test",
        display_name: "Test Console",
        prefix: "/test",
        default_app: "fixture-ssr",
        allow_anonymous: true,
      },
    });
    expect(created.status(), await created.text()).toBe(200);

    try {
      await logout(page);
      await page.goto("/test/other.php");
      await expect(page).toHaveURL(/\/login\?return=/);
      expect(page.url()).toContain(encodeURIComponent("/test/other.php"));
      await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
      await expect(page.locator("iframe.viewport-iframe")).toHaveCount(0);

      await page.getByLabel("Username").fill(ADMIN.username);
      await page.getByLabel("Password").fill(ADMIN.password);
      await page.getByRole("button", { name: "Sign in" }).click();
      await expect(page).toHaveURL(/\/test\/other\.php$/);
      await expect(consoleNav(page)).toBeVisible();
      await expect(page.frameLocator("iframe.viewport-iframe").getByRole("heading", { name: "Legacy other" })).toBeVisible();

      await page.context().clearCookies();
      await page.context().addCookies([
        {
          name: "gatedock_session",
          value: "stale-session-id",
          url: "http://localhost:8080",
        },
      ]);
      const frame = page.locator("iframe.viewport-iframe");
      await frame.evaluate((el: HTMLIFrameElement) => {
        el.contentWindow?.location.reload();
      });
      await expect(page).toHaveURL(/\/login\?/);
      expect(page.url()).toContain(encodeURIComponent("/test/other.php"));
      expect(page.url()).toContain("reason=expired");
      await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
      await expect(page.locator("iframe.viewport-iframe")).toHaveCount(0);
    } finally {
      await page.request.post("/api/auth/login", {
        data: { username: ADMIN.username, password: ADMIN.password, return: "/" },
      });
      await page.request.delete("/apps/inventory/api/consoles/test");
    }
  });

  test("dialog fields keep focus while typing", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.goto("/apps/inventory/consoles");
    await page.getByRole("button", { name: "Add Web Console" }).click();
    const dialog = page.getByRole("dialog", { name: "Add Web Console" });
    await expect(dialog).toBeVisible();
    const bodyFits = await dialog.locator(".gd-grid-dialog-body").evaluate((body) => body.scrollWidth <= body.clientWidth);
    expect(bodyFits).toBe(true);

    const sectionStyle = await dialog.locator(".gd-form-section").evaluateAll((sections) =>
      sections.map((section) => {
        const legend = section.querySelector("legend");
        const label = section.querySelector(".gd-field");
        const legendStyle = legend ? getComputedStyle(legend) : null;
        const labelStyle = label ? getComputedStyle(label) : null;
        const sectionStyle = getComputedStyle(section);
        return {
          legendSize: legendStyle ? Number.parseFloat(legendStyle.fontSize) : 0,
          legendWeight: legendStyle?.fontWeight ?? "",
          labelSize: labelStyle ? Number.parseFloat(labelStyle.fontSize) : 0,
          borderTopWidth: sectionStyle.borderTopWidth,
          borderTopStyle: sectionStyle.borderTopStyle,
        };
      }),
    );
    expect(sectionStyle).toHaveLength(4);
    await expect(dialog.getByRole("group", { name: "General" })).toBeVisible();
    await expect(dialog.getByRole("textbox", { name: /^Console ID/ })).toBeVisible();
    await expect(dialog.getByRole("switch", { name: "Enabled" })).toHaveAttribute("aria-checked", "true");
    await expect(dialog.getByRole("switch", { name: "Allow anonymous" })).toHaveAttribute("aria-checked", "false");
    await expect(dialog.getByText("Disabled Web Consoles are not served.")).toBeVisible();
    await expect(dialog.getByText("Visitors without a session can open this Web Console.")).toBeVisible();
    await dialog.getByRole("switch", { name: "Allow anonymous" }).click();
    await expect(dialog.getByRole("switch", { name: "Allow anonymous" })).toHaveAttribute("aria-checked", "true");
    await dialog.getByRole("switch", { name: "Allow anonymous" }).press(" ");
    await expect(dialog.getByRole("switch", { name: "Allow anonymous" })).toHaveAttribute("aria-checked", "false");
    await expect(dialog.getByRole("group", { name: "Custom Implementation" })).toBeVisible();
    await expect(dialog.getByRole("group", { name: "Navigation Tags" })).toBeVisible();
    await expect(dialog.getByRole("group", { name: "Backend" })).toBeVisible();
    await expect(dialog.getByText("Only show nav items with these tags. Leave empty to show all.")).toBeVisible();
    await expect(dialog.getByText("Hide nav items with these tags.")).toBeVisible();
    const columns = dialog.locator(".gd-tag-columns");
    await expect(columns).toBeVisible();
    const stacked = await columns.evaluate((el) => getComputedStyle(el).gridTemplateColumns.split(" ").length === 1);
    expect(stacked).toBe(false);
    const includeTag = dialog.getByRole("textbox", { name: "New include tag" });
    const scriptModule = dialog.getByRole("textbox", { name: /^Script Module/ });
    const tagBox = await includeTag.boundingBox();
    const scriptBox = await scriptModule.boundingBox();
    expect(tagBox && scriptBox && tagBox.width < scriptBox.width / 2).toBe(true);
    await expect(dialog.getByRole("button", { name: "Add tag", exact: true })).toHaveCount(2);
    await includeTag.fill("ops");
    await includeTag.press("Enter");
    await expect(dialog).toBeVisible();
    const includeColumn = dialog.locator(".gd-tag-columns > div").nth(0);
    const excludeColumn = dialog.locator(".gd-tag-columns > div").nth(1);
    const includeChip = includeColumn.getByRole("button", { name: "ops", exact: true });
    await expect(includeChip).toHaveAttribute("title", "Click to remove");
    await expect(excludeColumn.getByRole("button", { name: "ops", exact: true })).toHaveCount(0);
    await includeChip.click();
    await expect(dialog.locator(".gd-tag-confirm").getByRole("alert")).toContainText("Remove tag 'ops'?");
    await dialog.locator(".gd-tag-confirm").getByRole("button", { name: "Cancel" }).click();
    await expect(includeChip).toBeVisible();
    await dialog.getByRole("textbox", { name: "New exclude tag" }).fill("self-serv");
    await excludeColumn.getByRole("button", { name: "Add tag", exact: true }).click();
    const excludeChip = excludeColumn.getByRole("button", { name: "self-serv", exact: true });
    await expect(excludeChip).toHaveAttribute("title", "Click to remove");
    await expect(includeColumn.getByRole("button", { name: "self-serv", exact: true })).toHaveCount(0);
    const tagTitles = await dialog.locator(".gd-tag-columns .gd-grid-chip").evaluateAll((chips) =>
      chips.map((chip) => chip.getAttribute("title")),
    );
    expect(tagTitles.length).toBeGreaterThan(0);
    expect(tagTitles.every((title) => title === "Click to remove")).toBe(true);
    await excludeChip.click();
    await expect(dialog.locator(".gd-tag-confirm").getByRole("alert")).toContainText("Remove tag 'self-serv'?");
    await dialog.locator(".gd-tag-confirm").getByRole("button", { name: "Cancel" }).click();
    await expect(excludeChip).toBeVisible();
    await excludeChip.click();
    await dialog.locator(".gd-tag-confirm").getByRole("button", { name: "Remove tag" }).click();
    await expect(excludeChip).toHaveCount(0);
    await dialog.getByRole("textbox", { name: "New exclude tag" }).fill("ops");
    await excludeColumn.getByRole("button", { name: "Add tag", exact: true }).click();
    await expect(dialog.getByRole("alert")).toContainText(/both lists/i);
    await expect(dialog.getByRole("textbox", { name: /^Script Module/ })).toBeVisible();
    await expect(dialog.getByRole("textbox", { name: /^Stylesheet/ })).toBeVisible();
    await expect(dialog.getByText("JS module served through GateDock. Leave blank to use the built-in Web Console.")).toBeVisible();
    await expect(dialog.getByText("Optional stylesheet served through GateDock, loaded before the Script Module.")).toBeVisible();
    await expect(dialog.getByRole("textbox", { name: /^Script Module/ })).toHaveAttribute("placeholder", "/apps/my-console/console.js");
    await expect(dialog.getByRole("textbox", { name: /^Stylesheet/ })).toHaveAttribute("placeholder", "/apps/my-console/theme.css");
    expect(sectionStyle[0]?.borderTopWidth).toBe("0px");
    expect(sectionStyle[1]?.borderTopWidth).toBe("1px");
    expect(sectionStyle[2]?.borderTopWidth).toBe("1px");
    expect(sectionStyle[3]?.borderTopWidth).toBe("1px");
    expect(sectionStyle[1]?.borderTopStyle).toBe("solid");
    for (const section of sectionStyle) {
      expect(section.legendSize).toBeGreaterThan(section.labelSize);
      expect(section.legendSize).toBeGreaterThanOrEqual(16.8);
      expect(section.legendSize).toBeLessThanOrEqual(17.6);
      expect(Number.parseInt(section.legendWeight, 10)).toBeGreaterThanOrEqual(600);
    }

    const name = dialog.getByRole("textbox", { name: /^Display name/ });
    await name.click();
    await name.pressSequentially("Ops Console");
    await expect(name).toHaveValue("Ops Console");
    await expect(name).toBeFocused();

    const prefix = dialog.getByRole("textbox", { name: /^Prefix/ });
    await prefix.click();
    await prefix.press("ControlOrMeta+A");
    await prefix.pressSequentially("/ops-desk");
    await expect(prefix).toHaveValue("/ops-desk");
    await expect(prefix).toBeFocused();

    await expect(dialog.getByRole("combobox", { name: /^Default Docked App/ })).toBeVisible();
    await expect(dialog.getByText("Docked App that serves any path under this Web Console's prefix that isn't an /apps/ URL.")).toBeVisible();
    await expect(dialog.getByText("Comma-separated paths served directly by the Default Docked App, without the Web Console frame. Sign-in, permissions, and audit still apply.")).toBeVisible();
    const raw = dialog.getByRole("textbox", { name: /^Direct Paths/ });
    await raw.click();
    await raw.pressSequentially("/download/*, *.csv");
    await expect(raw).toHaveValue("/download/*, *.csv");
    await expect(raw).toBeFocused();
    const stillFits = await dialog.locator(".gd-grid-dialog-body").evaluate((body) => body.scrollWidth <= body.clientWidth);
    expect(stillFits).toBe(true);
  });

  test("admin can create, edit, and delete a Web Console in the dialog", async ({ page }) => {
    await loginLocal(page, ADMIN.username, ADMIN.password);
    await page.goto("/apps/inventory/consoles");
    await expect(page.getByRole("heading", { name: "Web Consoles" })).toBeVisible();
    const gridFits = await page.locator(".gd-consoles-grid .gd-table-wrap").evaluate((wrap) => wrap.scrollWidth <= wrap.clientWidth + 1);
    expect(gridFits).toBe(true);
    await expect(page.getByRole("columnheader", { name: "Actions" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "default", exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Add Web Console" })).toBeVisible();

    const defaultRow = page.getByRole("row").filter({ hasText: "default" });
    await defaultRow.getByRole("button", { name: "Edit" }).click();
    const builtin = page.getByRole("dialog", { name: /Edit / });
    await expect(builtin.getByRole("textbox", { name: /^Console ID/ })).toBeDisabled();
    await expect(builtin.getByRole("button", { name: "Delete" })).toHaveCount(0);
    await builtin.getByRole("button", { name: "Cancel" }).click();
    await expect(builtin).toHaveCount(0);

    const id = `dlg${Date.now().toString(36).slice(-6)}`;
    await page.request.delete(`/apps/inventory/api/consoles/${id}`);

    await page.getByRole("button", { name: "Add Web Console" }).click();
    const dialog = page.getByRole("dialog", { name: "Add Web Console" });
    await expect(dialog).toBeVisible();
    await expect(dialog.getByRole("button", { name: "Save" })).toBeVisible();
    await expect(dialog.getByRole("button", { name: "Cancel" })).toBeVisible();
    await dialog.getByRole("textbox", { name: /^Console ID/ }).fill(id);
    await dialog.getByRole("textbox", { name: /^Display name/ }).fill("Dialog Console");
    await dialog.getByRole("textbox", { name: /^Prefix/ }).fill("/api");
    await dialog.locator(".gd-grid-dialog-body").evaluate((body) => {
      body.scrollTop = body.scrollHeight;
    });
    await dialog.getByRole("button", { name: "Save" }).click();
    const saveError = dialog.getByRole("alert").filter({ hasText: "Couldn't save — see error above" });
    await expect(saveError).toBeVisible();
    const fieldError = dialog.locator(".gd-field-error");
    await expect(fieldError).toContainText(/reserved|prefix/i);
    await expect(fieldError).toBeInViewport();
    await saveError.click();
    await expect(dialog.getByRole("textbox", { name: /^Prefix/ })).toBeFocused();

    await dialog.getByRole("textbox", { name: /^Prefix/ }).fill(`/${id}`);
    await dialog.getByRole("textbox", { name: /^Direct Paths/ }).fill(" /download/* , , *.csv ");
    await expect(saveError).toHaveCount(0);
    await dialog.getByRole("button", { name: "Save" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(page.getByRole("cell", { name: id, exact: true })).toBeVisible();
    const created = await page.request.get(`/apps/inventory/api/consoles/${id}`);
    expect(created.ok()).toBe(true);
    expect((await created.json()).direct_paths).toEqual(["/download/*", "*.csv"]);

    const row = page.getByRole("row").filter({ hasText: id });
    await row.getByRole("button", { name: "Edit" }).click();
    const edit = page.getByRole("dialog", { name: /Edit / });
    await expect(edit).toBeVisible();
    await expect(edit.getByRole("textbox", { name: /^Direct Paths/ })).toHaveValue("/download/*, *.csv");
    await edit.getByRole("textbox", { name: /^Display name/ }).fill("Dialog Console Edited");
    await edit.getByRole("button", { name: "Save" }).click();
    await expect(edit).toHaveCount(0);
    await expect(page.getByRole("cell", { name: "Dialog Console Edited" })).toBeVisible();

    await row.getByRole("button", { name: "Edit" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Delete" }).click();
    await expect(page.getByRole("alert")).toContainText("Delete this Web Console");
    await page.getByRole("button", { name: "Delete Web Console" }).click();
    await expect(page.getByRole("cell", { name: id, exact: true })).toHaveCount(0);
  });
});
