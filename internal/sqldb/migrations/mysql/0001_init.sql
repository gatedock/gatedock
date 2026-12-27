CREATE TABLE IF NOT EXISTS users (
  id VARCHAR(128) PRIMARY KEY,
  username VARCHAR(128) NOT NULL UNIQUE,
  email VARCHAR(128) NOT NULL DEFAULT '',
  display_name VARCHAR(128) NOT NULL DEFAULT '',
  password_hash VARCHAR(255) NOT NULL DEFAULT '',
  disabled INTEGER NOT NULL DEFAULT 0,
  is_local INTEGER NOT NULL DEFAULT 1,
  oidc_subject VARCHAR(128) NOT NULL DEFAULT '',
  created_at VARCHAR(64) NOT NULL,
  updated_at VARCHAR(64) NOT NULL
);

CREATE TABLE IF NOT EXISTS `groups` (
  id VARCHAR(128) PRIMARY KEY,
  name VARCHAR(128) NOT NULL UNIQUE,
  description TEXT NOT NULL,
  idp_mapped INTEGER NOT NULL DEFAULT 0,
  created_at VARCHAR(64) NOT NULL
);

CREATE TABLE IF NOT EXISTS group_members (
  user_id VARCHAR(128) NOT NULL,
  group_id VARCHAR(128) NOT NULL,
  PRIMARY KEY (user_id, group_id),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  FOREIGN KEY (group_id) REFERENCES `groups`(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS roles (
  id VARCHAR(128) PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  label VARCHAR(128) NOT NULL DEFAULT '',
  description TEXT NOT NULL,
  app_id VARCHAR(128) NOT NULL DEFAULT '',
  is_preset INTEGER NOT NULL DEFAULT 0,
  created_at VARCHAR(64) NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  UNIQUE KEY uniq_roles_name_app (name, app_id)
);

CREATE TABLE IF NOT EXISTS role_assignments (
  principal_type VARCHAR(32) NOT NULL,
  principal_id VARCHAR(128) NOT NULL,
  role_id VARCHAR(128) NOT NULL,
  PRIMARY KEY (principal_type, principal_id, role_id),
  FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS role_nesting (
  parent_role_id VARCHAR(128) NOT NULL,
  child_role_id VARCHAR(128) NOT NULL,
  PRIMARY KEY (parent_role_id, child_role_id),
  FOREIGN KEY (parent_role_id) REFERENCES roles(id) ON DELETE CASCADE,
  FOREIGN KEY (child_role_id) REFERENCES roles(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS grants (
  id VARCHAR(128) PRIMARY KEY,
  principal_type VARCHAR(32) NOT NULL,
  principal_id VARCHAR(128) NOT NULL,
  app_id VARCHAR(128) NOT NULL,
  category VARCHAR(128) NOT NULL,
  path VARCHAR(255) NOT NULL,
  created_at VARCHAR(64) NOT NULL,
  KEY idx_grants_principal (principal_type, principal_id),
  KEY idx_grants_lookup (app_id, category, path)
);

CREATE TABLE IF NOT EXISTS sessions (
  id VARCHAR(128) PRIMARY KEY,
  user_id VARCHAR(128) NOT NULL,
  created_at VARCHAR(64) NOT NULL,
  expires_at VARCHAR(64) NOT NULL,
  last_seen VARCHAR(64) NOT NULL,
  ip VARCHAR(128) NOT NULL DEFAULT '',
  user_agent VARCHAR(255) NOT NULL DEFAULT '',
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS api_tokens (
  id VARCHAR(128) PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  token_hash VARCHAR(128) NOT NULL UNIQUE,
  prefix VARCHAR(64) NOT NULL,
  owner_type VARCHAR(32) NOT NULL,
  owner_id VARCHAR(128) NOT NULL,
  scopes_json TEXT NOT NULL,
  expires_at VARCHAR(64),
  revoked_at VARCHAR(64),
  last_used_at VARCHAR(64),
  created_at VARCHAR(64) NOT NULL,
  created_by VARCHAR(128) NOT NULL DEFAULT '',
  KEY idx_tokens_owner (owner_type, owner_id)
);

CREATE TABLE IF NOT EXISTS docked_apps (
  id VARCHAR(128) PRIMARY KEY,
  base_url VARCHAR(255) NOT NULL,
  discovery_path VARCHAR(128) NOT NULL DEFAULT '/.well-known/gatedock',
  discovery_key VARCHAR(128) NOT NULL DEFAULT '',
  nav_prefix VARCHAR(128) NOT NULL DEFAULT '',
  category_override VARCHAR(128) NOT NULL DEFAULT '',
  core INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1,
  discovery_json LONGTEXT NOT NULL,
  permissions_json LONGTEXT NOT NULL,
  openapi_json LONGTEXT NOT NULL,
  last_discovery_at VARCHAR(64),
  stale INTEGER NOT NULL DEFAULT 0,
  healthy INTEGER NOT NULL DEFAULT 0,
  health_message TEXT NOT NULL,
  created_at VARCHAR(64) NOT NULL,
  updated_at VARCHAR(64) NOT NULL
);

CREATE TABLE IF NOT EXISTS pins (
  user_id VARCHAR(128) NOT NULL,
  app_id VARCHAR(128) NOT NULL,
  path VARCHAR(255) NOT NULL,
  label VARCHAR(128) NOT NULL,
  category VARCHAR(128) NOT NULL DEFAULT '',
  pin_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, app_id, path),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS user_preferences (
  user_id VARCHAR(128) NOT NULL,
  namespace VARCHAR(128) NOT NULL,
  `key` VARCHAR(128) NOT NULL,
  value_json TEXT NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  PRIMARY KEY (user_id, namespace, `key`),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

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
  decision VARCHAR(32) NOT NULL DEFAULT '',
  deny_reason VARCHAR(128) NOT NULL DEFAULT '',
  source_ip VARCHAR(128) NOT NULL DEFAULT '',
  latency_ms INTEGER NOT NULL DEFAULT 0,
  audit_note TEXT NOT NULL,
  event_type VARCHAR(32) NOT NULL DEFAULT 'request',
  detail_json TEXT NOT NULL,
  KEY idx_audit_ts (timestamp),
  KEY idx_audit_user (actor_user_id),
  KEY idx_audit_app (app_id)
);

CREATE TABLE IF NOT EXISTS service_accounts (
  id VARCHAR(128) PRIMARY KEY,
  name VARCHAR(128) NOT NULL UNIQUE,
  description TEXT NOT NULL,
  disabled INTEGER NOT NULL DEFAULT 0,
  created_at VARCHAR(64) NOT NULL
);
