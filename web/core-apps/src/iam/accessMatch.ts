export type IAMAccessPermissions = {
  directory_read: boolean;
  users_create: boolean;
  users_edit: boolean;
  users_disable: boolean;
  users_delete: boolean;
  users_modify_groups: boolean;
  users_modify_roles: boolean;
  users_reset_password: boolean;
  users_tokens_view: boolean;
  users_tokens_revoke: boolean;
  users_tokens_edit_scopes: boolean;
  users_tokens_delete: boolean;
  groups_create: boolean;
  groups_edit: boolean;
  groups_delete: boolean;
  groups_modify_members: boolean;
  groups_modify_roles: boolean;
  roles_create: boolean;
  roles_edit: boolean;
  roles_delete: boolean;
  roles_modify_members: boolean;
  grants: boolean;
  service_accounts_create: boolean;
  service_accounts_edit: boolean;
  service_accounts_delete: boolean;
  service_accounts_manage_tokens: boolean;
  tokens_read: boolean;
  tokens_revoke: boolean;
  tokens_create: boolean;
  tokens_create_self: boolean;
  signing_keys_manage: boolean;
  audit_read: boolean;
};

export type IAMAccess = {
  user_id: string;
  full: boolean;
  effective: string[];
  permissions: IAMAccessPermissions;
};

function normalizePath(path: string): string {
  const trimmed = path.trim();
  if (!trimmed) return "";
  return trimmed.startsWith("/") ? trimmed : `/${trimmed}`;
}

/** Same wildcard rules as Gateway MatchPath. */
export function matchPath(grantPath: string, requestPath: string): boolean {
  const grant = normalizePath(grantPath);
  const request = normalizePath(requestPath);
  if (grant === "/*" || grant === "*") return true;
  if (grant === request) return true;
  if (grant.endsWith("/*")) {
    const prefix = grant.slice(0, -2);
    if (!prefix) return true;
    return request === prefix || request.startsWith(`${prefix}/`);
  }
  return false;
}

export function holdsPath(access: IAMAccess, path: string): boolean {
  if (access.full) return true;
  return access.effective.some((grant) => matchPath(grant, path));
}

export function grantAdminPath(grantPath: string): string {
  const path = normalizePath(grantPath);
  if (path === "/*" || path === "/") return "/IAM/Grants/*";
  return `/IAM/Grants${path}`;
}

export function canDelegate(access: IAMAccess, grantPath: string): boolean {
  return holdsPath(access, grantPath) || holdsPath(access, grantAdminPath(grantPath));
}

export function canCreateAnyPrincipal(access: IAMAccess): boolean {
  const p = access.permissions;
  return p.users_create || p.groups_create || p.roles_create || p.service_accounts_create;
}

export function canManageGroupMembers(access: IAMAccess, groupID: string): boolean {
  return (
    access.permissions.groups_modify_members ||
    access.permissions.users_modify_groups ||
    holdsPath(access, `/IAM/Groups/${groupID}/ModifyMembers`)
  );
}
