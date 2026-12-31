import assert from "node:assert/strict";
import { test } from "node:test";
import { healthLabel } from "./src/inventory/health.ts";

test("healthLabel keeps healthy and down for enabled Docked Apps", () => {
  assert.equal(healthLabel({ enabled: true, healthy: true }), "healthy");
  assert.equal(healthLabel({ enabled: true, healthy: false }), "down");
  assert.equal(healthLabel({ healthy: true }), "healthy");
});

test("healthLabel shows disabled instead of healthy or down", () => {
  assert.equal(healthLabel({ enabled: false, healthy: true }), "disabled");
  assert.equal(healthLabel({ enabled: false, healthy: false }), "disabled");
});
