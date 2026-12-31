import assert from "node:assert/strict";
import { test } from "node:test";
import { inheritedGrantRows, unionDirectGrants } from "./src/iam/manageGrants.ts";

test("unions direct grants and counts holders", () => {
  const rows = unionDirectGrants([
    [
      { id: "a", path: "/Routes/iam", principalId: "u1" },
      { id: "b", path: "/Routes/audit", principalId: "u1" },
    ],
    [{ id: "c", path: "/Routes/iam", principalId: "u2" }],
  ]);
  assert.deepEqual(
    rows.map((row) => [row.path, row.count]),
    [
      ["/Routes/audit", 1],
      ["/Routes/iam", 2],
    ],
  );
});

test("lists inherited grants that are not also direct", () => {
  const rows = inheritedGrantRows(new Set(["/Routes/iam"]), [
    {
      app_id: "",
      category: "",
      path: "/Routes/iam",
      inherited: false,
      source_type: "user",
      source_name: "pat",
    },
    {
      app_id: "",
      category: "",
      path: "/*",
      inherited: true,
      source_type: "role",
      source_name: "role:GateDock Administrator",
    },
  ]);
  assert.deepEqual(rows, [{ path: "/*", source: "role:GateDock Administrator" }]);
});
