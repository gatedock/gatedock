PRAGMA foreign_keys = OFF;

ALTER TABLE users RENAME TO users_legacy;
ALTER TABLE groups RENAME TO groups_legacy;
ALTER TABLE group_members RENAME TO group_members_legacy;
ALTER TABLE roles RENAME TO roles_legacy;
ALTER TABLE role_assignments RENAME TO role_assignments_legacy;
ALTER TABLE role_nesting RENAME TO role_nesting_legacy;
ALTER TABLE grants RENAME TO grants_legacy;
ALTER TABLE api_tokens RENAME TO api_tokens_legacy;
ALTER TABLE service_accounts RENAME TO service_accounts_legacy;

DROP INDEX IF EXISTS idx_grants_principal;
DROP INDEX IF EXISTS idx_grants_lookup;
DROP INDEX IF EXISTS idx_tokens_owner;

CREATE TABLE principals (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  slug TEXT NOT NULL,
  display_name TEXT NOT NULL DEFAULT '',
  email TEXT,
  status TEXT NOT NULL DEFAULT 'active',
  managed_by TEXT,
  description TEXT,
  last_login_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (type, slug)
);
CREATE INDEX idx_principals_type ON principals(type);
CREATE INDEX idx_principals_status ON principals(status);

CREATE TABLE user_identities (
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
CREATE INDEX idx_user_identities_principal ON user_identities(principal_id);

CREATE TABLE principal_edges (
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
CREATE INDEX idx_principal_edges_subject ON principal_edges(subject_id);
CREATE INDEX idx_principal_edges_inherits ON principal_edges(inherits_from_id);

CREATE TABLE grants (
  id TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL,
  path TEXT NOT NULL,
  expires_at TEXT,
  created_by TEXT,
  note TEXT,
  created_at TEXT NOT NULL,
  FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
);
CREATE INDEX idx_grants_principal ON grants(principal_id);
CREATE INDEX idx_grants_path ON grants(path);

CREATE TABLE api_tokens (
  id TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL,
  name TEXT NOT NULL,
  token_prefix TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  scopes_json TEXT,
  expires_at TEXT,
  revoked_at TEXT,
  last_used_at TEXT,
  created_by TEXT,
  created_at TEXT NOT NULL,
  FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
);
CREATE INDEX idx_tokens_principal ON api_tokens(principal_id);

INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
SELECT id, 'user', username, display_name,
  CASE WHEN email = '' THEN NULL ELSE email END,
  CASE WHEN disabled != 0 THEN 'disabled' ELSE 'active' END,
  NULL, NULL, NULL, created_at, updated_at
FROM users_legacy;

INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
SELECT id, 'group', name, name, NULL, 'active', NULL,
  CASE WHEN description = '' THEN NULL ELSE description END,
  NULL, created_at, created_at
FROM groups_legacy;

INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
SELECT id, 'role',
  CASE WHEN app_id != '' THEN app_id || ':' || name ELSE name END,
  CASE WHEN label != '' THEN label ELSE name END,
  NULL, 'active',
  CASE WHEN app_id != '' THEN app_id ELSE NULL END,
  CASE WHEN description = '' THEN NULL ELSE description END,
  NULL, created_at, updated_at
FROM roles_legacy;

INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
SELECT id, 'service_account', name, name, NULL,
  CASE WHEN disabled != 0 THEN 'disabled' ELSE 'active' END,
  NULL,
  CASE WHEN description = '' THEN NULL ELSE description END,
  NULL, created_at, created_at
FROM service_accounts_legacy;

INSERT INTO user_identities (id, principal_id, provider, subject, password_hash, email, created_at, last_used_at)
SELECT id || ':local', id, 'local', username,
  CASE WHEN password_hash = '' THEN NULL ELSE password_hash END,
  CASE WHEN email = '' THEN NULL ELSE email END,
  created_at, NULL
FROM users_legacy
WHERE is_local != 0 OR password_hash != '';

INSERT INTO user_identities (id, principal_id, provider, subject, password_hash, email, created_at, last_used_at)
SELECT id || ':sso', id,
  CASE WHEN oidc_subject LIKE 'saml:%' THEN 'saml' ELSE 'oidc' END,
  oidc_subject, NULL,
  CASE WHEN email = '' THEN NULL ELSE email END,
  created_at, NULL
FROM users_legacy
WHERE oidc_subject != '';

INSERT INTO principal_edges (id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at)
SELECT 'gm:' || m.user_id || ':' || m.group_id, m.user_id, m.group_id,
  CASE WHEN g.idp_mapped != 0 THEN 'idp' ELSE 'manual' END,
  NULL, NULL, NULL, g.created_at
FROM group_members_legacy m
JOIN groups_legacy g ON g.id = m.group_id;

INSERT INTO principal_edges (id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at)
SELECT 'ra:' || principal_type || ':' || principal_id || ':' || role_id,
  principal_id, role_id, 'manual', NULL, NULL, NULL, datetime('now')
FROM role_assignments_legacy;

INSERT INTO principal_edges (id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at)
SELECT 'rn:' || parent_role_id || ':' || child_role_id,
  parent_role_id, child_role_id, 'manual', NULL, NULL, NULL, datetime('now')
FROM role_nesting_legacy;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT id, principal_id,
  CASE
    WHEN category = '*' OR category = '' THEN
      CASE WHEN path IN ('/*', '*', '') THEN '/*' ELSE path END
    WHEN category = 'Routes' THEN
      CASE
        WHEN app_id IN ('*', '') THEN
          CASE WHEN path IN ('/*', '*') THEN '/Routes/*'
               ELSE '/Routes' || CASE WHEN path LIKE '/%' THEN path ELSE '/' || path END
          END
        WHEN path IN ('/*', '*') THEN '/Routes/' || app_id || '/*'
        ELSE '/Routes/' || app_id || CASE WHEN path LIKE '/%' THEN path ELSE '/' || path END
      END
    WHEN path LIKE '/' || category || '%' THEN path
    WHEN path IN ('/*', '*') THEN '/' || category || '/*'
    ELSE '/' || category || CASE WHEN path LIKE '/%' THEN path ELSE '/' || path END
  END,
  NULL, NULL, NULL, created_at
FROM grants_legacy;

INSERT INTO api_tokens (id, principal_id, name, token_prefix, token_hash, scopes_json, expires_at, revoked_at, last_used_at, created_by, created_at)
SELECT id, owner_id, name, prefix, token_hash,
  CASE WHEN scopes_json IN ('', '[]', 'null') THEN NULL ELSE scopes_json END,
  expires_at, revoked_at, last_used_at,
  CASE WHEN created_by = '' THEN NULL ELSE created_by END,
  created_at
FROM api_tokens_legacy;

CREATE TABLE sessions_new (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  last_seen TEXT NOT NULL,
  ip TEXT NOT NULL DEFAULT '',
  user_agent TEXT NOT NULL DEFAULT '',
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);
INSERT INTO sessions_new SELECT id, user_id, created_at, expires_at, last_seen, ip, user_agent FROM sessions;
DROP TABLE sessions;
ALTER TABLE sessions_new RENAME TO sessions;

CREATE TABLE pins_new (
  user_id TEXT NOT NULL,
  app_id TEXT NOT NULL,
  path TEXT NOT NULL,
  label TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT '',
  pin_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, app_id, path),
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);
INSERT INTO pins_new SELECT user_id, app_id, path, label, category, pin_order FROM pins;
DROP TABLE pins;
ALTER TABLE pins_new RENAME TO pins;

CREATE TABLE user_preferences_new (
  user_id TEXT NOT NULL,
  namespace TEXT NOT NULL,
  key TEXT NOT NULL,
  value_json TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY (user_id, namespace, key),
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);
INSERT INTO user_preferences_new SELECT user_id, namespace, key, value_json, updated_at FROM user_preferences;
DROP TABLE user_preferences;
ALTER TABLE user_preferences_new RENAME TO user_preferences;

DROP TABLE group_members_legacy;
DROP TABLE role_assignments_legacy;
DROP TABLE role_nesting_legacy;
DROP TABLE grants_legacy;
DROP TABLE api_tokens_legacy;
DROP TABLE users_legacy;
DROP TABLE groups_legacy;
DROP TABLE roles_legacy;
DROP TABLE service_accounts_legacy;

CREATE TABLE IF NOT EXISTS user_prefs (
  user_id TEXT NOT NULL,
  key TEXT NOT NULL,
  value_json TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY (user_id, key),
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);

PRAGMA foreign_keys = ON;
