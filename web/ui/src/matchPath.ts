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

/** True when any live grant covers path, honoring wildcards. */
export function coveredByGrants(path: string, grants: readonly string[], full = false): boolean {
  if (full) return true;
  return grants.some((grant) => matchPath(grant, path));
}

export function grantAdminPath(grantPath: string): string {
  const path = normalizePath(grantPath);
  if (path === "/*" || path === "/") return "/IAM/Grants/*";
  return `/IAM/Grants${path}`;
}

export function canDelegateGrant(
  access: { full?: boolean; effective?: readonly string[] },
  grantPath: string,
): boolean {
  const grants = access.effective ?? [];
  return coveredByGrants(grantPath, grants, Boolean(access.full)) || coveredByGrants(grantAdminPath(grantPath), grants, Boolean(access.full));
}
