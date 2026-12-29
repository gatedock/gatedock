CREATE TABLE IF NOT EXISTS user_prefs (
  user_id VARCHAR(128) NOT NULL,
  `key` VARCHAR(128) NOT NULL,
  value_json TEXT NOT NULL,
  updated_at VARCHAR(64) NOT NULL,
  PRIMARY KEY (user_id, `key`),
  FOREIGN KEY (user_id) REFERENCES principals(id) ON DELETE CASCADE
);
