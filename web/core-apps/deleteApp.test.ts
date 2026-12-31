import assert from "node:assert/strict";
import { test } from "node:test";
import { alsoDeleteRoutesGrantsLabel, deleteAppQuery, managedRoleDeleteLabel } from "./src/inventory/deleteApp.ts";

test("delete dialog checkbox is checked by default and labels the /Routes grant count", () => {
  assert.equal(alsoDeleteRoutesGrantsLabel("books", 3), "Also delete 3 grants under /Routes/books/");
  assert.equal(deleteAppQuery(true), "?delete_grants=true");
  assert.equal(deleteAppQuery(false), "?delete_grants=false");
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
