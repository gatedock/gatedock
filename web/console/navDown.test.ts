import assert from "node:assert/strict";
import test from "node:test";
import { APP_DOWN_TITLE, navItemDown, navLinkTitle } from "./src/navDown.ts";
import type { NavItem } from "./src/api.ts";

const healthy: NavItem = {
  app_id: "ipam",
  category: "Networking",
  label: "IP Networks",
  path: "/networks",
  href: "/apps/ipam/networks",
  order: 10,
  ui_mode: "mounted",
};

test("healthy nav links stay clickable and keep the page title", () => {
  assert.equal(navItemDown(healthy), false);
  assert.equal(navLinkTitle(healthy, "IP Networks"), "IP Networks");
});

test("down nav links are disabled and use the app-down tooltip", () => {
  const down = { ...healthy, down: true };
  assert.equal(navItemDown(down), true);
  assert.equal(navLinkTitle(down, "IP Networks"), APP_DOWN_TITLE);
  assert.match(APP_DOWN_TITLE, /down/i);
});
