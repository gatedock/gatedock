import assert from "node:assert/strict";
import { test } from "node:test";
import {
  APP_PRINCIPAL_ADD_MESSAGE,
  canCreatePrincipal,
  catalogPaths,
  filterOptionLabels,
  filterPrincipals,
  initialAddType,
  isCatalogPath,
  principalEnabledLabel,
  principalInfoChanged,
  principalInfoSnapshot,
  principalStatusNote,
  PRINCIPALS_VIEW_LABEL,
} from "./src/iam/principals.ts";
import type { Principal } from "./src/types.ts";

const rows: Principal[] = [
  { type: "user", id: "u1", name: "admin", display_name: "Admin", email: "admin@example.test", enabled: true },
  { type: "group", id: "g1", name: "ops", display_name: "ops", description: "operators", enabled: true },
  { type: "role", id: "r1", name: "helpdesk", display_name: "Helpdesk", description: "ticket desk", enabled: true },
  { type: "service_account", id: "s1", name: "billing-bot", display_name: "billing-bot", enabled: true },
  { type: "app", id: "iam", name: "iam", display_name: "iam", enabled: true },
];

test("filterPrincipals matches type and search text", () => {
  assert.equal(filterPrincipals(rows, "all", "").length, 5);
  assert.deepEqual(
    filterPrincipals(rows, "user", "").map((r) => r.id),
    ["u1"],
  );
  assert.deepEqual(
    filterPrincipals(rows, "all", "bill").map((r) => r.id),
    ["s1"],
  );
  assert.deepEqual(
    filterPrincipals(rows, "group", "oper").map((r) => r.id),
    ["g1"],
  );
  assert.deepEqual(
    filterPrincipals(rows, "all", "ticket desk").map((r) => r.id),
    ["r1"],
  );
  assert.equal(filterPrincipals(rows, "app", "admin").length, 0);
});

test("catalogPaths keeps unique permission paths including wildcards", () => {
  assert.deepEqual(
    catalogPaths([
      { path: "/*", category: "*", wildcard: true },
      { path: "/Routes/iam/*", category: "Routes", wildcard: true },
      { path: "/Routes/iam/*", category: "Routes", wildcard: true },
      { path: "/Accounting/800101", category: "Accounting", wildcard: false },
    ]),
    ["/*", "/Routes/iam/*", "/Accounting/800101"],
  );
});

test("Add preselects the current type filter except All and App", () => {
  assert.equal(PRINCIPALS_VIEW_LABEL, "Directory");
  assert.equal(initialAddType("user"), "user");
  assert.equal(initialAddType("group"), "group");
  assert.equal(initialAddType("role"), "role");
  assert.equal(initialAddType("service_account"), "service_account");
  assert.equal(initialAddType("all"), "");
  assert.equal(initialAddType("app"), "");
  assert.match(APP_PRINCIPAL_ADD_MESSAGE, /created automatically when the app is docked/);
});

test("principalStatusNote labels app-disabled principals", () => {
  assert.equal(principalStatusNote({ enabled: false, status_note: "app disabled" }), "app disabled");
  assert.equal(principalStatusNote({ enabled: false }), "");
  assert.equal(principalStatusNote({ enabled: true }), "");
  assert.equal(principalEnabledLabel({ enabled: true }), "Enabled");
  assert.equal(principalEnabledLabel({ enabled: false }), "Disabled");
});

test("apps stay in the principals list as grant-capable rows", () => {
  assert.deepEqual(
    filterPrincipals(rows, "app", "iam").map((r) => r.id),
    ["iam"],
  );
});

test("grant add accepts catalog paths only", () => {
  const paths = ["/*", "/Routes/iam/*"];
  assert.equal(isCatalogPath(paths, "/Routes/iam/*"), true);
  assert.equal(isCatalogPath(paths, "/custom/not-in-catalog"), false);
});

test("Save stays off until an editable info field differs from the loaded principal", () => {
  const user = principalInfoSnapshot({
    type: "user",
    name: "admin",
    display_name: "Administrator",
    email: "admin@example.test",
    enabled: true,
  });
  assert.equal(principalInfoChanged("user", user, user), false);
  assert.equal(principalInfoChanged("user", { ...user, displayName: "Admin" }, user), true);
  assert.equal(principalInfoChanged("user", { ...user, displayName: "Administrator" }, user), false);
  assert.equal(principalInfoChanged("user", { ...user, enabled: false }, user), true);

  const group = principalInfoSnapshot({
    type: "group",
    name: "ops",
    display_name: "ops",
    description: "operators",
    enabled: true,
  });
  assert.equal(principalInfoChanged("group", { ...group, description: "operators" }, group), false);
  assert.equal(principalInfoChanged("group", { ...group, name: "operations" }, group), true);

  const role = principalInfoSnapshot({
    type: "role",
    name: "helpdesk",
    display_name: "Helpdesk",
    label: "Helpdesk",
    description: "ticket desk",
    enabled: true,
  });
  assert.equal(principalInfoChanged("role", { ...role, label: "Help desk" }, role), true);
  assert.equal(principalInfoChanged("app", role, role), false);
});

test("Create stays off until the Add dialog has the required fields", () => {
  assert.equal(canCreatePrincipal("", { username: "a", password: "b", name: "c" }), false);
  assert.equal(canCreatePrincipal("user", { username: "a", password: "", name: "" }), false);
  assert.equal(canCreatePrincipal("user", { username: "a", password: "b", name: "" }), true);
  assert.equal(canCreatePrincipal("group", { username: "", password: "", name: "  " }), false);
  assert.equal(canCreatePrincipal("group", { username: "", password: "", name: "ops" }), true);
  assert.equal(canCreatePrincipal("role", { username: "", password: "", name: "helpdesk" }), true);
  assert.equal(canCreatePrincipal("service_account", { username: "", password: "", name: "bot" }), true);
});

test("filterOptionLabels matches id or label as you type", () => {
  const options = [
    { id: "u1", label: "admin" },
    { id: "g1", label: "ops" },
  ];
  assert.deepEqual(
    filterOptionLabels(options, "ADM").map((o) => o.id),
    ["u1"],
  );
});
