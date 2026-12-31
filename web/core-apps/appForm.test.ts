import assert from "node:assert/strict";
import { test } from "node:test";
import { appFormErrors, appFormValid } from "./src/inventory/appForm.ts";

test("appFormValid requires App ID and Base URL", () => {
  assert.equal(appFormValid({ id: "", baseURL: "https://app.example.com", metadataURL: "" }), false);
  assert.equal(appFormValid({ id: "wiki", baseURL: "", metadataURL: "" }), false);
  assert.equal(appFormValid({ id: "wiki", baseURL: "https://app.example.com", metadataURL: "" }), true);
});

test("appFormErrors rejects a relative Metadata URL", () => {
  const errors = appFormErrors({
    id: "wiki",
    baseURL: "https://app.example.com",
    metadataURL: "/metadata.json",
  });
  assert.equal(errors.metadataURL, "Metadata URL must be an absolute http or https URL.");
});

test("appFormValid accepts an empty or absolute Metadata URL", () => {
  assert.equal(
    appFormValid({
      id: "wiki",
      baseURL: "https://app.example.com",
      metadataURL: "https://app.example.com/gatedock-metadata.php",
    }),
    true,
  );
});
