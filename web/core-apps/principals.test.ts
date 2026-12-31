import assert from "node:assert/strict";
import { test } from "node:test";
import {
  catalogPaths,
  filterOptionLabels,
  filterPrincipals,
  grantStatusNote,
  isCatalogPath,
  principalStatusNote,
} from "./src/iam/principals.ts";
import type { Principal } from "./src/types.ts";

const rows: Principal[] = [
  { type: "user", id: "u1", name: "admin", display_name: "Admin", email: "admin@example.test", status: "active" },
  { type: "group", id: "g1", name: "ops", display_name: "ops", description: "operators", status: "active" },
  { type: "role", id: "r1", name: "helpdesk", display_name: "Helpdesk", status: "active" },
  { type: "service_account", id: "s1", name: "billing-bot", display_name: "billing-bot", status: "active" },
  { type: "app", id: "iam", name: "iam", display_name: "iam", status: "active" },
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

test("grantStatusNote labels inactive and orphaned grants", () => {
  assert.equal(grantStatusNote({ status: "inactive", status_note: "provider app disabled" }), "provider app disabled");
  assert.equal(grantStatusNote({ status: "orphaned" }), "no provider");
  assert.equal(grantStatusNote({}), "");
});

test("principalStatusNote labels inactive app-managed roles", () => {
  assert.equal(principalStatusNote({ status: "inactive", status_note: "provider app disabled" }), "provider app disabled");
  assert.equal(principalStatusNote({ status: "inactive" }), "provider app disabled");
  assert.equal(principalStatusNote({ status: "active" }), "");
});

test("grant add accepts catalog paths only", () => {
  const paths = ["/*", "/Routes/iam/*"];
  assert.equal(isCatalogPath(paths, "/Routes/iam/*"), true);
  assert.equal(isCatalogPath(paths, "/custom/not-in-catalog"), false);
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
