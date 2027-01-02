CREATE TABLE IF NOT EXISTS principals (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  slug TEXT NOT NULL,
  display_name TEXT NOT NULL DEFAULT '',
  email TEXT,
  enabled INTEGER NOT NULL DEFAULT 1,
  managed_by TEXT,
  description TEXT,
  last_login_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (type, slug)
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_principals_type_slug_ci ON principals(type, lower(slug));
CREATE INDEX IF NOT EXISTS idx_principals_type ON principals(type);
CREATE INDEX IF NOT EXISTS idx_principals_enabled ON principals(enabled);

CREATE TABLE IF NOT EXISTS user_identities (
  id TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL,
  provider TEXT NOT NULL,
  subject TEXT NOT NULL,
  password_hash TEXT,
  email TEXT,
  created_at TEXT NOT NULL,
  last_used_at TEXT,
  UNIQUE (provider, subject),
  FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_user_identities_principal ON user_identities(principal_id);

CREATE TABLE IF NOT EXISTS principal_edges (
  id TEXT PRIMARY KEY,
  subject_id TEXT NOT NULL,
  inherits_from_id TEXT NOT NULL,
  source TEXT NOT NULL DEFAULT 'manual',
  expires_at TEXT,
  created_by TEXT,
  note TEXT,
  created_at TEXT NOT NULL,
  UNIQUE (subject_id, inherits_from_id, source),
  FOREIGN KEY (subject_id) REFERENCES principals(id) ON DELETE CASCADE,
  FOREIGN KEY (inherits_from_id) REFERENCES principals(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_principal_edges_subject ON principal_edges(subject_id);
CREATE INDEX IF NOT EXISTS idx_principal_edges_inherits ON principal_edges(inherits_from_id);

CREATE TABLE IF NOT EXISTS grants (
  id TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL,
  path TEXT NOT NULL,
  expires_at TEXT,
  created_by TEXT,
  note TEXT,
  created_at TEXT NOT NULL,
  FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_grants_principal ON grants(principal_id);
CREATE INDEX IF NOT EXISTS idx_grants_path ON grants(path);

CREATE TABLE IF NOT EXISTS api_tokens (
  id TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  token_prefix TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  scopes_json TEXT,
  scopes_updated_at TEXT,
  expires_at TEXT,
  revoked_at TEXT,
  last_used_at TEXT,
  created_by TEXT,
  created_at TEXT NOT NULL,
  FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_tokens_principal ON api_tokens(principal_id);

CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  last_seen TEXT NOT NULL,
  ip TEXT NOT NULL DEFAULT '',
  user_agent TEXT NOT NULL DEFAULT '',
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS pins (
  user_id TEXT NOT NULL,
  app_id TEXT NOT NULL,
  path TEXT NOT NULL,
  label TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT '',
  pin_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, app_id, path),
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS user_preferences (
  user_id TEXT NOT NULL,
  namespace TEXT NOT NULL,
  key TEXT NOT NULL,
  value_json TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY (user_id, namespace, key),
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS docked_apps (
  id TEXT PRIMARY KEY,
  base_url TEXT NOT NULL,
  metadata_url TEXT,
  metadata_etag TEXT,
  nav_label_override TEXT NOT NULL DEFAULT '',
  category_override TEXT NOT NULL DEFAULT '',
  core INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1,
  discovery_json TEXT NOT NULL DEFAULT '',
  permissions_json TEXT NOT NULL DEFAULT '',
  openapi_json TEXT NOT NULL DEFAULT '',
  app_version TEXT NOT NULL DEFAULT '',
  default_ui_mode TEXT NOT NULL DEFAULT 'server-rendered',
  provides_json TEXT NOT NULL DEFAULT '[]',
  requires_json TEXT NOT NULL DEFAULT '[]',
  packages_json TEXT NOT NULL DEFAULT '[]',
  last_discovery_at TEXT,
  healthy INTEGER NOT NULL DEFAULT 1,
  health_failures INTEGER NOT NULL DEFAULT 0,
  health_message TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS audit_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  timestamp TEXT NOT NULL,
  request_id TEXT NOT NULL DEFAULT '',
  parent_request_id TEXT NOT NULL DEFAULT '',
  actor_user_id TEXT NOT NULL DEFAULT '',
  actor_username TEXT NOT NULL DEFAULT '',
  caller_type TEXT NOT NULL DEFAULT '',
  token_id TEXT NOT NULL DEFAULT '',
  on_behalf_of TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  method TEXT NOT NULL DEFAULT '',
  path TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 0,
  outcome TEXT NOT NULL DEFAULT '',
  source_ip TEXT NOT NULL DEFAULT '',
  latency_ms INTEGER NOT NULL DEFAULT 0,
  audit_note TEXT NOT NULL DEFAULT '',
  event_type TEXT NOT NULL DEFAULT 'request',
  detail_json TEXT NOT NULL DEFAULT '',
  channel TEXT NOT NULL DEFAULT '',
  console TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_audit_ts ON audit_events(timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_user ON audit_events(actor_user_id);
CREATE INDEX IF NOT EXISTS idx_audit_app ON audit_events(app_id);
CREATE INDEX IF NOT EXISTS idx_audit_ts_id ON audit_events(timestamp, id);
CREATE INDEX IF NOT EXISTS idx_audit_channel ON audit_events(channel);
CREATE INDEX IF NOT EXISTS idx_audit_console ON audit_events(console);

CREATE TABLE IF NOT EXISTS policy_meta (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  policy_version INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS login_states (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  payload TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_login_states_exp ON login_states(expires_at);

CREATE TABLE IF NOT EXISTS gateway_meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS web_consoles (
  id TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  prefix TEXT NOT NULL UNIQUE,
  script_module TEXT NOT NULL DEFAULT '',
  stylesheet TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  nav_tags_include_json TEXT NOT NULL DEFAULT '[]',
  nav_tags_exclude_json TEXT NOT NULL DEFAULT '[]',
  allow_anonymous INTEGER NOT NULL DEFAULT 0,
  default_app TEXT NOT NULL DEFAULT '',
  direct_paths_json TEXT NOT NULL DEFAULT '[]',
  builtin INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

-- Built-in App Administrator. EnsureBuiltInRoles also seeds and repairs this role.
INSERT OR IGNORE INTO principals (
  id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
) VALUES (
  'rol_system_app_admin', 'role', 'system:app-admin', 'App Administrator', NULL, 1, 'system',
  'Built-in immutable role that docks and manages apps in App Inventory and hands out access to Docked Apps. Cannot administer IAM beyond that.',
  NULL, '2027-01-02T00:00:00Z', '2027-01-02T00:00:00Z'
);
INSERT OR IGNORE INTO grants (id, principal_id, path, expires_at, created_by, note, created_at) VALUES
  ('grt_00000000000000000000000000000a01', 'rol_system_app_admin', '/Routes/inventory/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a02', 'rol_system_app_admin', '/Routes/iam/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a03', 'rol_system_app_admin', '/IAM/Directory/Read', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a04', 'rol_system_app_admin', '/IAM/Grants/Routes/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a05', 'rol_system_app_admin', '/IAM/Groups/Create', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a06', 'rol_system_app_admin', '/IAM/Groups/ModifyMembers', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a07', 'rol_system_app_admin', '/IAM/Groups/ModifyRoles', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a08', 'rol_system_app_admin', '/IAM/Users/ModifyGroups', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a09', 'rol_system_app_admin', '/IAM/Users/ModifyRoles', NULL, NULL, NULL, '2027-01-02T00:00:00Z');
