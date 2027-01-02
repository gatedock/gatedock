import assert from "node:assert/strict";
import { test } from "node:test";
import { filterInventoryApps, inventoryHaystack } from "./src/inventory/filterApps.ts";
import type { DockedApp } from "./src/types.ts";

const apps: DockedApp[] = [
  {
    id: "iam",
    base_url: "core://iam",
    discovery_json: JSON.stringify({ name: "Users & Permissions", version: "1.0.0", defaultUIMode: "mounted" }),
    healthy: true,
    core: true,
    enabled: true,
    version: "1.0.0",
    default_ui_mode: "mounted",
  },
  {
    id: "sandbox",
    base_url: "http://localhost:9090",
    discovery_json: JSON.stringify({ name: "Sandbox", version: "0.2.0", defaultUIMode: "iframe" }),
    healthy: false,
    core: false,
    enabled: true,
    provides: ["object-store"],
    requires: ["user-context"],
    dependents: ["files"],
  },
  {
    id: "legacy",
    base_url: "http://legacy.example",
    discovery_json: JSON.stringify({ name: "Legacy App" }),
    healthy: true,
    core: false,
    enabled: false,
  },
];

test("filterInventoryApps returns every row when the query is empty", () => {
  assert.equal(filterInventoryApps(apps, "").length, 3);
  assert.equal(filterInventoryApps(apps, "   ").length, 3);
});

test("filterInventoryApps matches any visible table text, case-insensitive", () => {
  assert.deepEqual(
    filterInventoryApps(apps, "SANDBOX").map((app) => app.id),
    ["sandbox"],
  );
  assert.deepEqual(
    filterInventoryApps(apps, "localhost:9090").map((app) => app.id),
    ["sandbox"],
  );
  assert.deepEqual(
    filterInventoryApps(apps, "iframe").map((app) => app.id),
    ["sandbox"],
  );
  assert.deepEqual(
    filterInventoryApps(apps, "down").map((app) => app.id),
    ["sandbox"],
  );
  assert.deepEqual(
    filterInventoryApps(apps, "object-store").map((app) => app.id),
    ["sandbox"],
  );
  assert.deepEqual(
    filterInventoryApps(apps, "disabled").map((app) => app.id),
    ["legacy"],
  );
  assert.deepEqual(
    filterInventoryApps(apps, "users & permissions").map((app) => app.id),
    ["iam"],
  );
});

test("inventoryHaystack includes id, name, base URL, status, and UI mode", () => {
  const haystack = inventoryHaystack(apps[1]);
  for (const part of ["sandbox", "http://localhost:9090", "down", "iframe", "object-store", "user-context", "files"]) {
    assert.equal(haystack.includes(part), true, part);
  }
});
