import assert from "node:assert/strict";
import { test } from "node:test";
import {
  canCreateAnyPrincipal,
  canDelegate,
  canManageGroupMembers,
  grantAdminPath,
  holdsPath,
  matchPath,
  type IAMAccess,
} from "./src/iam/accessMatch.ts";

const limited: IAMAccess = {
  user_id: "u1",
  full: false,
  effective: ["/Routes/iam", "/IAM/Directory/Read", "/IAM/Users/Create", "/IAM/Groups/grp_ops/ModifyMembers", "/IAM/Grants/Accounting/*"],
  permissions: {
    directory_read: true,
    users_create: true,
    users_edit: false,
    users_disable: false,
    users_delete: false,
    users_modify_groups: false,
    users_modify_roles: false,
    users_reset_password: false,
    groups_create: false,
    groups_edit: false,
    groups_delete: false,
    groups_modify_members: false,
    groups_modify_roles: false,
    roles_create: false,
    roles_edit: false,
    roles_delete: false,
    roles_modify_members: false,
    grants: false,
    service_accounts_create: false,
    service_accounts_edit: false,
    service_accounts_delete: false,
    service_accounts_manage_tokens: false,
    tokens_read: false,
    tokens_revoke: false,
    tokens_create: false,
    tokens_create_self: false,
    signing_keys_manage: false,
    audit_read: false,
  },
};

test("matchPath follows Gateway wildcard rules", () => {
  assert.equal(matchPath("/IAM/Users/*", "/IAM/Users/Create"), true);
  assert.equal(matchPath("/IAM/*", "/IAM/Directory/Read"), true);
  assert.equal(matchPath("/*", "/Accounting/800101"), true);
  assert.equal(matchPath("/IAM/Users/Create", "/IAM/Users/Edit"), false);
});

test("limited IAM access can create users and manage one group", () => {
  assert.equal(canCreateAnyPrincipal(limited), true);
  assert.equal(holdsPath(limited, "/IAM/Users/Edit"), false);
  assert.equal(canManageGroupMembers(limited, "grp_ops"), true);
  assert.equal(canManageGroupMembers(limited, "grp_other"), false);
  assert.equal(canDelegate(limited, "/Accounting/800101"), true);
  assert.equal(canDelegate(limited, "/IAM/Users/Create"), true);
  assert.equal(canDelegate(limited, "/Routes/inventory"), false);
  assert.equal(grantAdminPath("/Accounting/*"), "/IAM/Grants/Accounting/*");
});
