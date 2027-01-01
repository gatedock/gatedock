/** JSON shapes returned by GateDock Core Docked App `/apps/{iam,inventory,audit}/api/*` endpoints. */

export type User = {
  id: string;
  username: string;
  email: string;
  display_name: string;
  enabled: boolean;
};

export type EffectiveGrant = {
  app_id: string;
  category: string;
  path: string;
  inherited: boolean;
  inherited_from?: string;
  source_type: string;
  source_id?: string;
  source_name: string;
  grant_id?: string;
};

export type Group = {
  id: string;
  name: string;
  description: string;
};

export type Role = {
  id: string;
  name: string;
  label: string;
  description?: string;
  app_id: string;
  managed_by?: string;
  slug?: string;
  is_preset: boolean;
  built_in?: boolean;
};

export type ServiceAccount = {
  id: string;
  name: string;
  description: string;
  enabled: boolean;
};

export type Grant = {
  id: string;
  principal_type: string;
  principal_id: string;
  path: string;
  app_id?: string;
  category?: string;
};

export type ManagedRoleDelete = {
  id: string;
  slug: string;
  name: string;
  assignee_count: number;
};

export type CapabilityProvide = {
  type: string;
  metadata?: unknown;
};

export type CapabilityRequire = {
  capability: string;
  reason?: string;
};

export type DockedApp = {
  id: string;
  base_url?: string;
  metadata_url?: string;
  metadata_etag?: string;
  nav_label_override?: string;
  discovery_json: string;
  last_discovery_at?: string;
  health_message?: string;
  healthy: boolean;
  core: boolean;
  enabled?: boolean;
  version?: string;
  default_ui_mode?: string;
  provides_json?: string;
  requires_json?: string;
  packages_json?: string;
  provides?: Array<string | CapabilityProvide>;
  requires?: Array<string | CapabilityRequire>;
  dependents?: string[];
  last_provider_dependents?: string[];
  degraded?: boolean;
  degraded_reason?: string;
};

export type DiscoveryDoc = {
  name?: string;
  version?: string;
  defaultUIMode?: string;
};

export type PermissionNode = {
  path: string;
};

export type PermissionCategory = {
  category: string;
  children?: PermissionNode[];
};

export type PermissionsCatalog = {
  categories: PermissionCategory[];
};

export type AssignablePermission = {
  path: string;
  category: string;
  wildcard: boolean;
  apps?: string[];
};

export type PermissionReason = {
  kind: string;
  kinds: string[];
  summary: string;
  grant_path: string;
  grant_id?: string;
};

export type PermissionHolder = {
  principal_type: string;
  principal_id: string;
  name: string;
  display_name: string;
  reasons: PermissionReason[];
};

export type PrincipalType = "user" | "group" | "role" | "service_account" | "app";

export type Principal = {
  type: PrincipalType | string;
  id: string;
  name: string;
  display_name: string;
  email?: string;
  description?: string;
  enabled: boolean;
  status_note?: string;
  managed_by?: string;
  built_in?: boolean;
  slug?: string;
  label?: string;
};

export type RoleMember = {
  principal_type: string;
  principal_id: string;
  name: string;
  display_name: string;
};

export type Token = {
  id: string;
  name: string;
  description?: string;
  prefix: string;
  owner_type?: string;
  owner_id?: string;
  owner_name?: string;
  scopes?: { path: string; covered?: boolean }[];
  created_at: string;
  expires_at?: string | null;
  last_used_at?: string | null;
  revoked_at?: string | null;
};

export type MintedToken = {
  id: string;
  name: string;
  token: string;
  prefix?: string;
};

export type AuditEvent = {
  id?: number;
  timestamp: string;
  event_type: string;
  actor_user_id?: string;
  actor_username: string;
  caller_type?: string;
  token_id?: string;
  on_behalf_of?: string;
  source_ip?: string;
  app_id: string;
  method: string;
  path: string;
  status: number;
  outcome: string;
  audit_note?: string;
  channel?: string;
  console?: string;
};

export type OpenAPIOperation = {
  method: string;
  path: string;
  summary?: string;
  gateway_path: string;
};

export type CatalogApp = {
  id: string;
  name: string;
  version?: string;
  spec_url: string;
  operations: OpenAPIOperation[];
};

export type OpenAPICatalog = {
  apps: CatalogApp[];
};
