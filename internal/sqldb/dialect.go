package sqldb

import (
	"context"
	"database/sql"
	"fmt"
)

// Dialect isolates SQL differences between SQLite, Postgres, and MySQL/MariaDB.
type Dialect interface {
	Name() string
	DriverName() string
	QuoteIdent(name string) string
	InsertIgnore(table, columns, placeholders, conflictCols string) string
	PreferencesUpsertSQL(quotedKey string) string
	PrefsUpsertSQL(quotedKey string) string
	AcquireMigrationLock(ctx context.Context, conn *sql.Conn) error
	ReleaseMigrationLock(ctx context.Context, conn *sql.Conn) error
	AfterOpen(ctx context.Context, db *sql.DB) error
	SupportsLastInsertID() bool
}

const migrationLockName = "gatedock_schema_migrate"
const migrationLockID = 872314060

type sqliteDialect struct{}

func (sqliteDialect) Name() string       { return "sqlite" }
func (sqliteDialect) DriverName() string { return "sqlite" }
func (sqliteDialect) QuoteIdent(name string) string {
	return `"` + name + `"`
}
func (sqliteDialect) InsertIgnore(table, columns, placeholders, _ string) string {
	return fmt.Sprintf("INSERT OR IGNORE INTO %s (%s) VALUES (%s)", table, columns, placeholders)
}
func (sqliteDialect) PreferencesUpsertSQL(quotedKey string) string {
	return fmt.Sprintf(`
INSERT INTO user_preferences (user_id, namespace, %s, value_json, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(user_id, namespace, %s) DO UPDATE SET
  value_json=excluded.value_json,
  updated_at=excluded.updated_at`, quotedKey, quotedKey)
}
func (sqliteDialect) PrefsUpsertSQL(quotedKey string) string {
	return fmt.Sprintf(`
INSERT INTO user_prefs (user_id, %s, value_json, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(user_id, %s) DO UPDATE SET
  value_json=excluded.value_json,
  updated_at=excluded.updated_at`, quotedKey, quotedKey)
}
func (sqliteDialect) AcquireMigrationLock(context.Context, *sql.Conn) error { return nil }
func (sqliteDialect) ReleaseMigrationLock(context.Context, *sql.Conn) error { return nil }
func (sqliteDialect) AfterOpen(ctx context.Context, db *sql.DB) error {
	for _, q := range []string{
		`PRAGMA foreign_keys = ON`,
		`PRAGMA journal_mode = WAL`,
		`PRAGMA busy_timeout = 5000`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
func (sqliteDialect) SupportsLastInsertID() bool { return true }

type postgresDialect struct{}

func (postgresDialect) Name() string       { return "postgres" }
func (postgresDialect) DriverName() string { return "pgx" }
func (postgresDialect) QuoteIdent(name string) string {
	return `"` + name + `"`
}
func (postgresDialect) InsertIgnore(table, columns, placeholders, conflictCols string) string {
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO NOTHING", table, columns, placeholders, conflictCols)
}
func (postgresDialect) PreferencesUpsertSQL(quotedKey string) string {
	return fmt.Sprintf(`
INSERT INTO user_preferences (user_id, namespace, %s, value_json, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(user_id, namespace, %s) DO UPDATE SET
  value_json=excluded.value_json,
  updated_at=excluded.updated_at`, quotedKey, quotedKey)
}
func (postgresDialect) PrefsUpsertSQL(quotedKey string) string {
	return fmt.Sprintf(`
INSERT INTO user_prefs (user_id, %s, value_json, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(user_id, %s) DO UPDATE SET
  value_json=excluded.value_json,
  updated_at=excluded.updated_at`, quotedKey, quotedKey)
}
func (postgresDialect) AcquireMigrationLock(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID)
	return err
}
func (postgresDialect) ReleaseMigrationLock(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, `SELECT pg_advisory_unlock($1)`, migrationLockID)
	return err
}
func (postgresDialect) AfterOpen(context.Context, *sql.DB) error { return nil }
func (postgresDialect) SupportsLastInsertID() bool               { return false }

type mysqlDialect struct{}

func (mysqlDialect) Name() string       { return "mysql" }
func (mysqlDialect) DriverName() string { return "mysql" }
func (mysqlDialect) QuoteIdent(name string) string {
	return "`" + name + "`"
}
func (mysqlDialect) InsertIgnore(table, columns, placeholders, _ string) string {
	return fmt.Sprintf("INSERT IGNORE INTO %s (%s) VALUES (%s)", table, columns, placeholders)
}
func (mysqlDialect) PreferencesUpsertSQL(quotedKey string) string {
	return fmt.Sprintf(`
INSERT INTO user_preferences (user_id, namespace, %s, value_json, updated_at)
VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
  value_json=VALUES(value_json),
  updated_at=VALUES(updated_at)`, quotedKey)
}
func (mysqlDialect) PrefsUpsertSQL(quotedKey string) string {
	return fmt.Sprintf(`
INSERT INTO user_prefs (user_id, %s, value_json, updated_at)
VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
  value_json=VALUES(value_json),
  updated_at=VALUES(updated_at)`, quotedKey)
}
func (mysqlDialect) AcquireMigrationLock(ctx context.Context, conn *sql.Conn) error {
	var got sql.NullInt64
	if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK(?, 60)`, migrationLockName).Scan(&got); err != nil {
		return err
	}
	if !got.Valid || got.Int64 != 1 {
		return fmt.Errorf("mysql GET_LOCK(%s) failed", migrationLockName)
	}
	return nil
}
func (mysqlDialect) ReleaseMigrationLock(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, `SELECT RELEASE_LOCK(?)`, migrationLockName)
	return err
}
func (mysqlDialect) AfterOpen(context.Context, *sql.DB) error { return nil }
func (mysqlDialect) SupportsLastInsertID() bool               { return true }

func dialectByName(name string) (Dialect, error) {
	switch name {
	case "sqlite":
		return sqliteDialect{}, nil
	case "postgres":
		return postgresDialect{}, nil
	case "mysql":
		return mysqlDialect{}, nil
	default:
		return nil, fmt.Errorf("unsupported database dialect %q", name)
	}
}
