import { api } from "../api";
import type { IAMAccess, IAMAccessPermissions } from "./accessMatch";

export type { IAMAccess, IAMAccessPermissions };
export {
  canCreateAnyPrincipal,
  canDelegate,
  canManageGroupMembers,
  grantAdminPath,
  holdsPath,
  matchPath,
} from "./accessMatch";

const EMPTY_PERMISSIONS: IAMAccessPermissions = {
  directory_read: false,
  users_create: false,
  users_edit: false,
  users_disable: false,
  users_delete: false,
  users_modify_groups: false,
  users_modify_roles: false,
  users_reset_password: false,
  users_tokens_view: false,
  users_tokens_revoke: false,
  users_tokens_edit_scopes: false,
  users_tokens_delete: false,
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
};

export const EMPTY_ACCESS: IAMAccess = {
  user_id: "",
  full: false,
  effective: [],
  permissions: EMPTY_PERMISSIONS,
};

export async function loadIAMAccess(): Promise<IAMAccess> {
  const res = await api<IAMAccess>("/apps/iam/api/access");
  return {
    user_id: res?.user_id ?? "",
    full: Boolean(res?.full),
    effective: res?.effective ?? [],
    permissions: { ...EMPTY_PERMISSIONS, ...(res?.permissions ?? {}) },
  };
}
