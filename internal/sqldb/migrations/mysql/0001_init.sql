CREATE TABLE IF NOT EXISTS principals (
  id VARCHAR(128) PRIMARY KEY,
  type VARCHAR(32) NOT NULL,
  slug VARCHAR(640) NOT NULL,
  slug_ci VARCHAR(640) GENERATED ALWAYS AS (LOWER(slug)) STORED,
  display_name VARCHAR(512) NOT NULL DEFAULT '',
  email VARCHAR(255) NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  managed_by VARCHAR(128) NULL,
  description TEXT NULL,
  last_login_at VARCHAR(64) NULL,
  created_at VARCHAR(64) NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  UNIQUE KEY uniq_principals_type_slug (type, slug),
  UNIQUE KEY uniq_principals_type_slug_ci (type, slug_ci),
  KEY idx_principals_type (type),
  KEY idx_principals_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS user_identities (
  id VARCHAR(128) PRIMARY KEY,
  principal_id VARCHAR(128) NOT NULL,
  provider VARCHAR(191) NOT NULL,
  subject VARCHAR(191) NOT NULL,
  password_hash VARCHAR(255) NULL,
  email VARCHAR(255) NULL,
  created_at VARCHAR(64) NOT NULL,
  last_used_at VARCHAR(64) NULL,
  UNIQUE KEY uniq_user_identities_provider_subject (provider, subject),
  KEY idx_user_identities_principal (principal_id),
  CONSTRAINT fk_user_identities_principal FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS principal_edges (
  id VARCHAR(191) PRIMARY KEY,
  subject_id VARCHAR(128) NOT NULL,
  inherits_from_id VARCHAR(128) NOT NULL,
  source VARCHAR(16) NOT NULL DEFAULT 'manual',
  expires_at VARCHAR(64) NULL,
  created_by VARCHAR(128) NULL,
  note TEXT NULL,
  created_at VARCHAR(64) NOT NULL,
  UNIQUE KEY uniq_principal_edges (subject_id, inherits_from_id, source),
  KEY idx_principal_edges_subject (subject_id),
  KEY idx_principal_edges_inherits (inherits_from_id),
  CONSTRAINT fk_principal_edges_subject FOREIGN KEY (subject_id) REFERENCES principals(id) ON DELETE CASCADE,
  CONSTRAINT fk_principal_edges_inherits FOREIGN KEY (inherits_from_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS grants (
  id VARCHAR(128) PRIMARY KEY,
  principal_id VARCHAR(128) NOT NULL,
  path VARCHAR(512) NOT NULL,
  expires_at VARCHAR(64) NULL,
  created_by VARCHAR(128) NULL,
  note TEXT NULL,
  created_at VARCHAR(64) NOT NULL,
  KEY idx_grants_principal (principal_id),
  KEY idx_grants_path (path),
  CONSTRAINT fk_grants_principal FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS api_tokens (
  id VARCHAR(128) PRIMARY KEY,
  principal_id VARCHAR(128) NOT NULL,
  name VARCHAR(128) NOT NULL,
  description TEXT NOT NULL,
  token_prefix VARCHAR(64) NOT NULL,
  token_hash VARCHAR(128) NOT NULL,
  scopes_json TEXT NULL,
  scopes_updated_at VARCHAR(64) NULL,
  expires_at VARCHAR(64) NULL,
  revoked_at VARCHAR(64) NULL,
  last_used_at VARCHAR(64) NULL,
  created_by VARCHAR(128) NULL,
  created_at VARCHAR(64) NOT NULL,
  UNIQUE KEY uniq_api_tokens_hash (token_hash),
  KEY idx_tokens_principal (principal_id),
  CONSTRAINT fk_api_tokens_principal FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS sessions (
  id VARCHAR(128) PRIMARY KEY,
  user_id VARCHAR(128) NOT NULL,
  created_at VARCHAR(64) NOT NULL,
  expires_at VARCHAR(64) NOT NULL,
  last_seen VARCHAR(64) NOT NULL,
  ip VARCHAR(128) NOT NULL DEFAULT '',
  user_agent VARCHAR(255) NOT NULL DEFAULT '',
  CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS pins (
  user_id VARCHAR(128) NOT NULL,
  app_id VARCHAR(128) NOT NULL,
  path VARCHAR(255) NOT NULL,
  label VARCHAR(128) NOT NULL,
  category VARCHAR(128) NOT NULL DEFAULT '',
  pin_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, app_id, path),
  CONSTRAINT pins_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS user_preferences (
  user_id VARCHAR(128) NOT NULL,
  namespace VARCHAR(128) NOT NULL,
  `key` VARCHAR(128) NOT NULL,
  value_json TEXT NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  PRIMARY KEY (user_id, namespace, `key`),
  CONSTRAINT user_preferences_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS docked_apps (
  id VARCHAR(128) PRIMARY KEY,
  base_url VARCHAR(255) NOT NULL,
  metadata_url VARCHAR(2048) NULL,
  metadata_etag VARCHAR(255) NULL,
  nav_label_override VARCHAR(512) NOT NULL DEFAULT '',
  category_override VARCHAR(128) NOT NULL DEFAULT '',
  core INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1,
  discovery_json LONGTEXT NOT NULL,
  permissions_json LONGTEXT NOT NULL,
  openapi_json LONGTEXT NOT NULL,
  app_version VARCHAR(64) NOT NULL DEFAULT '',
  default_ui_mode VARCHAR(32) NOT NULL DEFAULT 'server-rendered',
  provides_json LONGTEXT NOT NULL,
  requires_json LONGTEXT NOT NULL,
  packages_json LONGTEXT NOT NULL,
  last_discovery_at VARCHAR(64),
  healthy INTEGER NOT NULL DEFAULT 1,
  health_failures INTEGER NOT NULL DEFAULT 0,
  health_message TEXT NOT NULL,
  created_at VARCHAR(64) NOT NULL,
  updated_at VARCHAR(64) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS audit_events (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  timestamp VARCHAR(64) NOT NULL,
  request_id VARCHAR(128) NOT NULL DEFAULT '',
  parent_request_id VARCHAR(128) NOT NULL DEFAULT '',
  actor_user_id VARCHAR(128) NOT NULL DEFAULT '',
  actor_username VARCHAR(128) NOT NULL DEFAULT '',
  caller_type VARCHAR(32) NOT NULL DEFAULT '',
  token_id VARCHAR(128) NOT NULL DEFAULT '',
  on_behalf_of VARCHAR(128) NOT NULL DEFAULT '',
  app_id VARCHAR(128) NOT NULL DEFAULT '',
  method VARCHAR(16) NOT NULL DEFAULT '',
  path VARCHAR(255) NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 0,
  outcome VARCHAR(32) NOT NULL DEFAULT '',
  source_ip VARCHAR(128) NOT NULL DEFAULT '',
  latency_ms INTEGER NOT NULL DEFAULT 0,
  audit_note TEXT NOT NULL,
  event_type VARCHAR(32) NOT NULL DEFAULT 'request',
  detail_json TEXT NOT NULL,
  channel VARCHAR(128) NOT NULL DEFAULT '',
  console VARCHAR(128) NOT NULL DEFAULT '',
  KEY idx_audit_ts (timestamp),
  KEY idx_audit_user (actor_user_id),
  KEY idx_audit_app (app_id),
  KEY idx_audit_ts_id (timestamp, id),
  KEY idx_audit_channel (channel),
  KEY idx_audit_console (console)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS policy_meta (
  id INTEGER PRIMARY KEY,
  policy_version INTEGER NOT NULL,
  CONSTRAINT policy_meta_singleton CHECK (id = 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS login_states (
  id VARCHAR(128) PRIMARY KEY,
  kind VARCHAR(32) NOT NULL,
  payload TEXT NOT NULL,
  expires_at VARCHAR(64) NOT NULL,
  KEY idx_login_states_exp (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS gateway_meta (
  `key` VARCHAR(128) PRIMARY KEY,
  value TEXT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS web_consoles (
  id VARCHAR(128) PRIMARY KEY,
  display_name VARCHAR(255) NOT NULL,
  prefix VARCHAR(191) NOT NULL,
  script_module VARCHAR(512) NOT NULL DEFAULT '',
  stylesheet VARCHAR(512) NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  nav_tags_include_json TEXT NOT NULL,
  nav_tags_exclude_json TEXT NOT NULL,
  allow_anonymous INTEGER NOT NULL DEFAULT 0,
  default_app VARCHAR(128) NOT NULL DEFAULT '',
  direct_paths_json TEXT NOT NULL,
  builtin INTEGER NOT NULL DEFAULT 0,
  created_at VARCHAR(64) NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  UNIQUE KEY uniq_web_consoles_prefix (prefix)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Built-in App Administrator. EnsureBuiltInRoles also seeds and repairs this role.
INSERT IGNORE INTO principals (
  id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
) VALUES (
  'rol_system_app_admin', 'role', 'system:app-admin', 'App Administrator', NULL, 1, 'system',
  'Built-in immutable role that docks and manages apps in App Inventory and hands out access to Docked Apps. Cannot administer IAM beyond that.',
  NULL, '2027-01-02T00:00:00Z', '2027-01-02T00:00:00Z'
);
INSERT IGNORE INTO grants (id, principal_id, path, expires_at, created_by, note, created_at) VALUES
  ('grt_00000000000000000000000000000a01', 'rol_system_app_admin', '/Routes/inventory/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a02', 'rol_system_app_admin', '/Routes/iam/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a03', 'rol_system_app_admin', '/IAM/Directory/Read', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a04', 'rol_system_app_admin', '/IAM/Grants/Routes/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a05', 'rol_system_app_admin', '/IAM/Groups/Create', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a06', 'rol_system_app_admin', '/IAM/Groups/ModifyMembers', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a07', 'rol_system_app_admin', '/IAM/Groups/ModifyRoles', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a08', 'rol_system_app_admin', '/IAM/Users/ModifyGroups', NULL, NULL, NULL, '2027-01-02T00:00:00Z'),
  ('grt_00000000000000000000000000000a09', 'rol_system_app_admin', '/IAM/Users/ModifyRoles', NULL, NULL, NULL, '2027-01-02T00:00:00Z');
