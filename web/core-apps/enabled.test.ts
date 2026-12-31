import assert from "node:assert/strict";
import { test } from "node:test";
import { enabledLabel } from "./src/inventory/enabled.ts";

test("enabledLabel maps enabled Docked Apps to yes", () => {
  assert.equal(enabledLabel(true), "yes");
  assert.equal(enabledLabel(undefined), "yes");
});

test("enabledLabel maps disabled Docked Apps to no", () => {
  assert.equal(enabledLabel(false), "no");
});
