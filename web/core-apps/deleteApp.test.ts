import assert from "node:assert/strict";
import { test } from "node:test";
import { alsoDeleteGrantsLabel, deleteAppQuery, managedRoleDeleteLabel, soleGrantLabel } from "./src/inventory/deleteApp.ts";

test("delete dialog checkbox is checked by default and labels the grant count", () => {
  assert.equal(alsoDeleteGrantsLabel(3), "Also delete these 3 grants");
  assert.equal(deleteAppQuery(true), "?delete_grants=true");
  assert.equal(deleteAppQuery(false), "?delete_grants=false");
});

test("sole grant rows name the path and principal", () => {
  assert.equal(
    soleGrantLabel({
      id: "g1",
      principal_type: "user",
      principal_id: "u1",
      principal_name: "alice",
      path: "/Routes/books",
    }),
    "/Routes/books — user alice",
  );
});

test("managed role rows name the role and how many principals use it", () => {
  assert.equal(
    managedRoleDeleteLabel({ id: "r1", slug: "books:viewer", name: "Books Viewer", assignee_count: 2 }),
    "books:viewer — 2 principals assigned or inheriting",
  );
  assert.equal(
    managedRoleDeleteLabel({ id: "r2", slug: "books:admin", name: "Books Admin", assignee_count: 1 }),
    "books:admin — 1 principal assigned or inheriting",
  );
});
