import assert from "node:assert/strict";
import { test } from "node:test";
import { formatDependents, formatProvides, formatRequires, healthLabel } from "./src/inventory/health.ts";

test("healthLabel keeps healthy and down for enabled Docked Apps", () => {
  assert.equal(healthLabel({ enabled: true, healthy: true }), "healthy");
  assert.equal(healthLabel({ enabled: true, healthy: false }), "down");
  assert.equal(healthLabel({ healthy: true }), "healthy");
});

test("healthLabel shows disabled instead of healthy or down", () => {
  assert.equal(healthLabel({ enabled: false, healthy: true }), "disabled");
  assert.equal(healthLabel({ enabled: false, healthy: false }), "disabled");
});

test("healthLabel shows degraded when a hard require is unmet", () => {
  assert.equal(healthLabel({ enabled: true, healthy: true, degraded: true }), "degraded");
  assert.equal(healthLabel({ enabled: true, healthy: false, degraded: true }), "down");
});

test("capability columns format provides, requires, and dependents", () => {
  assert.equal(formatProvides({ provides: ["object-store", { type: "user-context" }] }), "object-store, user-context");
  assert.equal(formatRequires({ requires: ["object-store"] }), "object-store");
  assert.equal(formatDependents({ dependents: ["files", "photos"] }), "files, photos");
  assert.equal(formatProvides({}), "—");
});
