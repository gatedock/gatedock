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

/** Type to pre-select in Add. All asks the user to choose. App cannot be added here. */
export function initialAddType(filter: string): Exclude<PrincipalType, "app"> | "" {
  if (filter === "user" || filter === "group" || filter === "role" || filter === "service_account") {
    return filter;
  }
  return "";
}

export const APP_PRINCIPAL_ADD_MESSAGE =
  "Apps can't be added here. An app's principal is created automatically when the app is docked.";

export function principalHaystack(row: Principal): string {
  return [row.type, typeLabel(row.type), row.name, row.display_name, row.email, row.description, principalEnabledLabel(row), row.slug, row.label, row.managed_by]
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

export function isComputedBuiltInRole(row: { slug?: string; name?: string }): boolean {
  return row.slug === "system:anonymous" || row.slug === "system:authenticated" || row.name === "anonymous" || row.name === "authenticated";
}

export function isGlobalAdminRole(row: { slug?: string; name?: string; id?: string }): boolean {
  return row.slug === "system:global-admin" || row.name === "global-admin" || row.id === "rol_system_global_admin";
}

export function isAppAdminRole(row: { slug?: string; name?: string; id?: string }): boolean {
  return row.slug === "system:app-admin" || row.name === "app-admin" || row.id === "rol_system_app_admin";
}

export function isAssignableBuiltInRole(row: { slug?: string; name?: string; id?: string }): boolean {
  return isGlobalAdminRole(row) || isAppAdminRole(row);
}

export function isManagedRole(row: { built_in?: boolean; managed_by?: string; type?: string }): boolean {
  return row.type === "role" && !isBuiltInRole(row) && Boolean(row.managed_by);
}

export function principalEnabledLabel(row: { enabled?: boolean }): "Enabled" | "Disabled" {
  return row.enabled === false ? "Disabled" : "Enabled";
}

export function principalStatusNote(row: { enabled?: boolean; status_note?: string }): string {
  if (row.status_note) return row.status_note;
  return "";
}

export type PrincipalInfoFields = {
  email: string;
  displayName: string;
  enabled: boolean;
  name: string;
  label: string;
  description: string;
};

/** Editable info as loaded into the principal dialog. */
export function principalInfoSnapshot(row: {
  type: string;
  name: string;
  display_name: string;
  email?: string;
  description?: string;
  enabled: boolean;
  label?: string;
}): PrincipalInfoFields {
  return {
    email: row.email ?? "",
    displayName: row.display_name ?? "",
    enabled: row.enabled !== false,
    name: row.name,
    label: row.label || row.display_name,
    description: row.description ?? "",
  };
}

/** True when an editable info field differs from the loaded principal. */
export function principalInfoChanged(
  type: string,
  current: PrincipalInfoFields,
  loaded: PrincipalInfoFields,
): boolean {
  if (type === "user") {
    return (
      current.email !== loaded.email ||
      current.displayName !== loaded.displayName ||
      current.enabled !== loaded.enabled
    );
  }
  if (type === "group") {
    return current.name !== loaded.name || current.description !== loaded.description;
  }
  if (type === "role") {
    return (
      current.name !== loaded.name ||
      current.label !== loaded.label ||
      current.description !== loaded.description
    );
  }
  if (type === "service_account") {
    return (
      current.name !== loaded.name ||
      current.description !== loaded.description ||
      current.enabled !== loaded.enabled
    );
  }
  return false;
}

/** Create stays disabled until the Add dialog has the fields that type requires. */
export function canCreatePrincipal(
  type: string,
  fields: { username: string; password: string; name: string },
): boolean {
  if (type === "user") return Boolean(fields.username.trim() && fields.password);
  if (type === "group" || type === "role" || type === "service_account") return Boolean(fields.name.trim());
  return false;
}
