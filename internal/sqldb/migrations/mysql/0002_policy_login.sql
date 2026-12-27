CREATE TABLE IF NOT EXISTS policy_meta (
  id INTEGER PRIMARY KEY,
  policy_version INTEGER NOT NULL,
  CONSTRAINT policy_meta_singleton CHECK (id = 1)
);

CREATE TABLE IF NOT EXISTS login_states (
  id VARCHAR(128) PRIMARY KEY,
  kind VARCHAR(32) NOT NULL,
  payload TEXT NOT NULL,
  expires_at VARCHAR(64) NOT NULL,
  KEY idx_login_states_exp (expires_at)
);

CREATE TABLE IF NOT EXISTS gateway_meta (
  `key` VARCHAR(128) PRIMARY KEY,
  value TEXT NOT NULL
);
