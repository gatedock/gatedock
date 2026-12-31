import type { AssignablePermission, Principal, PrincipalType } from "../types";

export const PRINCIPAL_TYPE_LABEL: Record<string, string> = {
  user: "User",
  group: "Group",
  role: "Role",
  service_account: "Service Account",
  app: "App",
};

export const ADDABLE_TYPES: { value: Exclude<PrincipalType, "app">; label: string }[] = [
  { value: "user", label: "User" },
  { value: "group", label: "Group" },
  { value: "role", label: "Role" },
  { value: "service_account", label: "Service Account" },
];

/** Label of the first IAM view button. */
export const PRINCIPALS_VIEW_LABEL = "Directory";

/** Label of the permission catalog view button. */
export const PERMISSIONS_VIEW_LABEL = "Permissions";

/** Label of the assertion signing keys view button. */
export const SIGNING_KEYS_VIEW_LABEL = "JWT Signing Keys";

export const TYPE_FILTERS: { value: "all" | PrincipalType; label: string }[] = [
  { value: "all", label: "All" },
  { value: "user", label: "User" },
  { value: "group", label: "Group" },
  { value: "role", label: "Role" },
  { value: "service_account", label: "Service Account" },
  { value: "app", label: "App" },
];

export function typeLabel(type: string): string {
  return PRINCIPAL_TYPE_LABEL[type] || type;
}

/** Type to pre-select in Add. All and App still ask the user to choose. */
export function initialAddType(filter: string): Exclude<PrincipalType, "app"> | "" {
  if (filter === "user" || filter === "group" || filter === "role" || filter === "service_account") {
    return filter;
  }
  return "";
}

export function principalHaystack(row: Principal): string {
  return [row.type, typeLabel(row.type), row.name, row.display_name, row.email, row.description, row.status, row.slug, row.label, row.managed_by]
    .filter(Boolean)
    .join(" ")
    .toLowerCase();
}

export function filterPrincipals(
  rows: Principal[],
  type: "all" | PrincipalType | string,
  query: string,
): Principal[] {
  const q = query.trim().toLowerCase();
  return rows.filter((row) => {
    if (type !== "all" && row.type !== type) return false;
    if (!q) return true;
    return principalHaystack(row).includes(q);
  });
}

export function catalogPaths(permissions: AssignablePermission[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const perm of permissions) {
    const path = (perm.path || "").trim();
    if (!path || seen.has(path)) continue;
    seen.add(path);
    out.push(path);
  }
  return out;
}

export function filterOptionLabels(options: { id: string; label: string }[], query: string) {
  const q = query.trim().toLowerCase();
  if (!q) return options;
  return options.filter((opt) => opt.label.toLowerCase().includes(q) || opt.id.toLowerCase().includes(q));
}

export function isCatalogPath(paths: string[], value: string): boolean {
  return paths.includes(value);
}

export function isBuiltInRole(row: { built_in?: boolean; managed_by?: string }): boolean {
  return Boolean(row.built_in || row.managed_by === "system");
}

export function isManagedRole(row: { built_in?: boolean; managed_by?: string; type?: string }): boolean {
  return row.type === "role" && !isBuiltInRole(row) && Boolean(row.managed_by);
}
