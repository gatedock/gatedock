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
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,
  subject TEXT NOT NULL,
  password_hash TEXT,
  email TEXT,
  created_at TEXT NOT NULL,
  last_used_at TEXT,
  UNIQUE (provider, subject)
);
CREATE INDEX idx_user_identities_principal ON user_identities(principal_id);

CREATE TABLE principal_edges (
  id TEXT PRIMARY KEY,
  subject_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  inherits_from_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  source TEXT NOT NULL DEFAULT 'manual',
  expires_at TEXT,
  created_by TEXT,
  note TEXT,
  created_at TEXT NOT NULL,
  UNIQUE (subject_id, inherits_from_id, source)
);
CREATE INDEX idx_principal_edges_subject ON principal_edges(subject_id);
CREATE INDEX idx_principal_edges_inherits ON principal_edges(inherits_from_id);

CREATE TABLE grants (
  id TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  path TEXT NOT NULL,
  expires_at TEXT,
  created_by TEXT,
  note TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX idx_grants_principal ON grants(principal_id);
CREATE INDEX idx_grants_path ON grants(path);

CREATE TABLE api_tokens (
  id TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  token_prefix TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  scopes_json TEXT,
  expires_at TEXT,
  revoked_at TEXT,
  last_used_at TEXT,
  created_by TEXT,
  created_at TEXT NOT NULL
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
SELECT 'ra:' || a.principal_type || ':' || a.principal_id || ':' || a.role_id,
  a.principal_id, a.role_id, 'manual', NULL, NULL, NULL, p.created_at
FROM role_assignments_legacy a
JOIN principals p ON p.id = a.principal_id;

INSERT INTO principal_edges (id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at)
SELECT 'rn:' || parent_role_id || ':' || child_role_id,
  parent_role_id, child_role_id, 'manual', NULL, NULL, NULL, NOW()::text
FROM role_nesting_legacy;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT g.id, g.principal_id,
  CASE
    WHEN g.category = '*' OR g.category = '' THEN
      CASE WHEN g.path IN ('/*', '*', '') THEN '/*' ELSE g.path END
    WHEN g.category = 'Routes' THEN
      CASE
        WHEN g.app_id IN ('*', '') THEN
          CASE WHEN g.path IN ('/*', '*') THEN '/Routes/*'
               ELSE '/Routes' || CASE WHEN g.path LIKE '/%' THEN g.path ELSE '/' || g.path END
          END
        WHEN g.path IN ('/*', '*') THEN '/Routes/' || g.app_id || '/*'
        ELSE '/Routes/' || g.app_id || CASE WHEN g.path LIKE '/%' THEN g.path ELSE '/' || g.path END
      END
    WHEN g.path LIKE '/' || g.category || '%' THEN g.path
    WHEN g.path IN ('/*', '*') THEN '/' || g.category || '/*'
    ELSE '/' || g.category || CASE WHEN g.path LIKE '/%' THEN g.path ELSE '/' || g.path END
  END,
  NULL, NULL, NULL, g.created_at
FROM grants_legacy g
JOIN principals p ON p.id = g.principal_id;

INSERT INTO api_tokens (id, principal_id, name, token_prefix, token_hash, scopes_json, expires_at, revoked_at, last_used_at, created_by, created_at)
SELECT t.id, t.owner_id, t.name, t.prefix, t.token_hash,
  CASE WHEN t.scopes_json IN ('', '[]', 'null') THEN NULL ELSE t.scopes_json END,
  t.expires_at, t.revoked_at, t.last_used_at,
  CASE WHEN t.created_by = '' THEN NULL ELSE t.created_by END,
  t.created_at
FROM api_tokens_legacy t
JOIN principals p ON p.id = t.owner_id;

ALTER TABLE sessions DROP CONSTRAINT IF EXISTS sessions_user_id_fkey;
ALTER TABLE sessions ADD CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE;

ALTER TABLE pins DROP CONSTRAINT IF EXISTS pins_user_id_fkey;
ALTER TABLE pins ADD CONSTRAINT pins_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE;

ALTER TABLE user_preferences DROP CONSTRAINT IF EXISTS user_preferences_user_id_fkey;
ALTER TABLE user_preferences ADD CONSTRAINT user_preferences_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE;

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
