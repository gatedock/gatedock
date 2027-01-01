export const UNCOVERED_SCOPE_NOTE = "You no longer have this permission, so this scope has no effect.";

export type TokenScopeView = {
  path: string;
  covered?: boolean;
};

export type TokenScopeInput = string | TokenScopeView;

export function tokenScopePath(scope: TokenScopeInput): string {
  return typeof scope === "string" ? scope : scope.path;
}

/** Coverage comes from the API. A missing flag is treated as covered so the UI does not recompute grants. */
export function tokenScopeCovered(scope: TokenScopeInput): boolean {
  return typeof scope === "string" ? true : scope.covered !== false;
}

export function tokenScopePaths(scopes: readonly TokenScopeInput[] | undefined): string[] {
  return (scopes ?? []).map(tokenScopePath).filter(Boolean);
}

export function uncoveredScopePaths(scopes: readonly TokenScopeInput[] | undefined): string[] {
  return (scopes ?? []).filter((scope) => !tokenScopeCovered(scope)).map(tokenScopePath);
}
