SET FOREIGN_KEY_CHECKS = 0;

RENAME TABLE users TO users_legacy;
RENAME TABLE `groups` TO groups_legacy;
RENAME TABLE group_members TO group_members_legacy;
RENAME TABLE roles TO roles_legacy;
RENAME TABLE role_assignments TO role_assignments_legacy;
RENAME TABLE role_nesting TO role_nesting_legacy;
RENAME TABLE grants TO grants_legacy;
RENAME TABLE api_tokens TO api_tokens_legacy;
RENAME TABLE service_accounts TO service_accounts_legacy;

ALTER TABLE grants_legacy DROP INDEX idx_grants_principal;
ALTER TABLE grants_legacy DROP INDEX idx_grants_lookup;
ALTER TABLE api_tokens_legacy DROP INDEX idx_tokens_owner;

CREATE TABLE principals (
  id VARCHAR(128) PRIMARY KEY,
  type VARCHAR(32) NOT NULL,
  slug VARCHAR(128) NOT NULL,
  display_name VARCHAR(255) NOT NULL DEFAULT '',
  email VARCHAR(255) NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'active',
  managed_by VARCHAR(128) NULL,
  description TEXT NULL,
  last_login_at VARCHAR(64) NULL,
  created_at VARCHAR(64) NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  UNIQUE KEY uniq_principals_type_slug (type, slug),
  KEY idx_principals_type (type),
  KEY idx_principals_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE user_identities (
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

CREATE TABLE principal_edges (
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

CREATE TABLE grants (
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

CREATE TABLE api_tokens (
  id VARCHAR(128) PRIMARY KEY,
  principal_id VARCHAR(128) NOT NULL,
  name VARCHAR(128) NOT NULL,
  token_prefix VARCHAR(64) NOT NULL,
  token_hash VARCHAR(128) NOT NULL,
  scopes_json TEXT NULL,
  expires_at VARCHAR(64) NULL,
  revoked_at VARCHAR(64) NULL,
  last_used_at VARCHAR(64) NULL,
  created_by VARCHAR(128) NULL,
  created_at VARCHAR(64) NOT NULL,
  UNIQUE KEY uniq_api_tokens_hash (token_hash),
  KEY idx_tokens_principal (principal_id),
  CONSTRAINT fk_api_tokens_principal FOREIGN KEY (principal_id) REFERENCES principals(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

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
  CASE WHEN app_id != '' THEN CONCAT(app_id, ':', name) ELSE name END,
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
SELECT CONCAT(id, ':local'), id, 'local', username,
  CASE WHEN password_hash = '' THEN NULL ELSE password_hash END,
  CASE WHEN email = '' THEN NULL ELSE email END,
  created_at, NULL
FROM users_legacy
WHERE is_local != 0 OR password_hash != '';

INSERT INTO user_identities (id, principal_id, provider, subject, password_hash, email, created_at, last_used_at)
SELECT CONCAT(id, ':sso'), id,
  CASE WHEN oidc_subject LIKE 'saml:%' THEN 'saml' ELSE 'oidc' END,
  oidc_subject, NULL,
  CASE WHEN email = '' THEN NULL ELSE email END,
  created_at, NULL
FROM users_legacy
WHERE oidc_subject != '';

INSERT INTO principal_edges (id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at)
SELECT CONCAT('gm:', m.user_id, ':', m.group_id), m.user_id, m.group_id,
  CASE WHEN g.idp_mapped != 0 THEN 'idp' ELSE 'manual' END,
  NULL, NULL, NULL, g.created_at
FROM group_members_legacy m
JOIN groups_legacy g ON g.id = m.group_id;

INSERT INTO principal_edges (id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at)
SELECT CONCAT('ra:', a.principal_type, ':', a.principal_id, ':', a.role_id),
  a.principal_id, a.role_id, 'manual', NULL, NULL, NULL, p.created_at
FROM role_assignments_legacy a
JOIN principals p ON p.id = a.principal_id;

INSERT INTO principal_edges (id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at)
SELECT CONCAT('rn:', parent_role_id, ':', child_role_id),
  parent_role_id, child_role_id, 'manual', NULL, NULL, NULL, DATE_FORMAT(UTC_TIMESTAMP(), '%Y-%m-%dT%H:%i:%sZ')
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
               ELSE CONCAT('/Routes', CASE WHEN g.path LIKE '/%' THEN g.path ELSE CONCAT('/', g.path) END)
          END
        WHEN g.path IN ('/*', '*') THEN CONCAT('/Routes/', g.app_id, '/*')
        ELSE CONCAT('/Routes/', g.app_id, CASE WHEN g.path LIKE '/%' THEN g.path ELSE CONCAT('/', g.path) END)
      END
    WHEN g.path LIKE CONCAT('/', g.category, '%') THEN g.path
    WHEN g.path IN ('/*', '*') THEN CONCAT('/', g.category, '/*')
    ELSE CONCAT('/', g.category, CASE WHEN g.path LIKE '/%' THEN g.path ELSE CONCAT('/', g.path) END)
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

ALTER TABLE sessions DROP FOREIGN KEY sessions_ibfk_1;
ALTER TABLE sessions ADD CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE;

ALTER TABLE pins DROP FOREIGN KEY pins_ibfk_1;
ALTER TABLE pins ADD CONSTRAINT pins_user_id_fkey FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE;

ALTER TABLE user_preferences DROP FOREIGN KEY user_preferences_ibfk_1;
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
  user_id VARCHAR(128) NOT NULL,
  `key` VARCHAR(128) NOT NULL,
  value_json TEXT NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  PRIMARY KEY (user_id, `key`),
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);

SET FOREIGN_KEY_CHECKS = 1;
