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

test("appFormErrors rejects invalid and reserved App IDs", () => {
  assert.equal(appFormErrors({ id: "Wiki", baseURL: "https://app.example.com", metadataURL: "" }).id, "Must be lowercase");
  assert.equal(appFormErrors({ id: "wiki:east", baseURL: "https://app.example.com", metadataURL: "" }).id, "Can't contain a colon");
  assert.equal(appFormErrors({ id: "iam", baseURL: "https://app.example.com", metadataURL: "" }).id, "Reserved App ID");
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
