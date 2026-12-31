import assert from "node:assert/strict";
import { test } from "node:test";
import {
  DISABLED_REFRESH_TITLE,
  appIsEnabled,
  refreshMetadataTitle,
} from "./src/inventory/refresh.ts";

test("disabled Docked Apps cannot be refreshed", () => {
  assert.equal(appIsEnabled({ enabled: false }), false);
  assert.equal(appIsEnabled({ enabled: true }), true);
  assert.equal(appIsEnabled({}), true);
  assert.equal(refreshMetadataTitle(false), DISABLED_REFRESH_TITLE);
  assert.equal(refreshMetadataTitle(true), "Refresh metadata");
  assert.equal(DISABLED_REFRESH_TITLE, "Enable this Docked App to refresh");
});
