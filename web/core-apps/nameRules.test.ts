import assert from "node:assert/strict";
import { test } from "node:test";
import {
  MAX_PRINCIPAL_NAME_LEN,
  NAME_ERROR,
  isNameServerError,
  nameErrorFromServer,
  serverErrorTargetsLabel,
  validatePrincipalName,
} from "./src/iam/nameRules.ts";

test("empty and whitespace-only names stay quiet", () => {
  assert.equal(validatePrincipalName(""), null);
  assert.equal(validatePrincipalName("   "), null);
});

test("accepts printable names including LDAP, quotes, and symbols", () => {
  const accepted = [
    `cn=Smith\\, John,ou=groups,dc=example,dc=edu`,
    `urn:mace:example.edu:group:staff`,
    `Helpdesk Tier 1`,
    `Ops "quoted"`,
    `back\\slash`,
    `<>&;$'{}`,
    `=HYPERLINK("x")`,
    `<img src=x onerror=alert(1)>'"\\=HYPERLINK("x")`,
    `voip:admin`,
    `  padded  `,
    "Café",
  ];
  for (const name of accepted) {
    assert.equal(validatePrincipalName(name), null, name);
  }
});

test("NFC-normalizes before measuring length", () => {
  const decomposed = "Cafe\u0301";
  assert.equal(validatePrincipalName(decomposed), null);
  const max = "a".repeat(MAX_PRINCIPAL_NAME_LEN);
  assert.equal(validatePrincipalName(max), null);
  assert.equal(validatePrincipalName(max + "a"), NAME_ERROR.tooLong);
});

test("rejects control and invisible characters", () => {
  const rejected = [
    "line\nbreak",
    "tab\there",
    "nul\x00byte",
    "zwsp\u200bname",
    "rtl\u202ename",
    "lri\u2066name",
    "bom\ufeffname",
    "nbsp\u00a0name",
  ];
  for (const name of rejected) {
    assert.equal(validatePrincipalName(name), NAME_ERROR.control, JSON.stringify(name));
  }
});

test("custom roles reject reserved names and non-slug names", () => {
  assert.equal(validatePrincipalName("anonymous", { kind: "custom-role" }), NAME_ERROR.reserved);
  assert.equal(validatePrincipalName("authenticated", { kind: "custom-role" }), NAME_ERROR.reserved);
  assert.equal(validatePrincipalName("global-admin", { kind: "custom-role" }), NAME_ERROR.reserved);
  assert.equal(validatePrincipalName("app-admin", { kind: "custom-role" }), NAME_ERROR.reserved);
  assert.equal(validatePrincipalName("Anonymous", { kind: "custom-role" }), "Must be lowercase");
  assert.equal(validatePrincipalName("Helpdesk Tier 1", { kind: "custom-role" }), "Must be lowercase");
  assert.equal(validatePrincipalName("global-admin", { kind: "role-label" }), NAME_ERROR.reserved);
  assert.equal(validatePrincipalName("app-admin", { kind: "role-label" }), NAME_ERROR.reserved);
  assert.equal(validatePrincipalName("App Administrator", { kind: "role-label" }), NAME_ERROR.reserved);
  assert.equal(validatePrincipalName("iam:ops", { kind: "custom-role" }), "Can't contain a colon");
  assert.equal(validatePrincipalName("VOIP:admin", { kind: "custom-role", appIds: ["voip"] }), "Can't contain a colon");
  assert.equal(validatePrincipalName("other:admin", { kind: "custom-role", appIds: ["voip"] }), "Can't contain a colon");
  assert.equal(validatePrincipalName("helpdesk-tier-1", { kind: "custom-role" }), null);
  assert.equal(validatePrincipalName("Anonymous", { kind: "principal" }), null);
  assert.equal(validatePrincipalName("iam:ops", { kind: "role-label" }), null);
  assert.equal(validatePrincipalName(`Ops "quoted"`, { kind: "role-label" }), null);
});

test("maps server errors onto the same short field messages", () => {
  assert.equal(
    nameErrorFromServer("name contains a control or invisible Unicode character"),
    NAME_ERROR.control,
  );
  assert.equal(nameErrorFromServer("name must be at most 512 characters"), NAME_ERROR.tooLong);
  assert.equal(nameErrorFromServer('role name "Anonymous" is reserved for a built-in system role', "custom-role"), NAME_ERROR.reserved);
  assert.equal(nameErrorFromServer("custom role name cannot use the reserved iam: prefix", "custom-role"), NAME_ERROR.reservedPrefix);
  assert.equal(nameErrorFromServer('role name "helpdesk" is already used', "custom-role"), "A role with this name already exists");
  assert.equal(nameErrorFromServer('group name "ops" is already used'), "A group with this name already exists");
  assert.equal(nameErrorFromServer('role label: name contains a control or invisible Unicode character', "role-label"), NAME_ERROR.control);
  assert.equal(isNameServerError('group name "ops" is already used'), true);
  assert.equal(isNameServerError("Create failed"), false);
  assert.equal(serverErrorTargetsLabel("role label: name is required"), true);
  assert.equal(serverErrorTargetsLabel("name is required"), false);
});
