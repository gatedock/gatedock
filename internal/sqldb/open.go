// Package sqldb implements store.Store with database/sql and sqlx.
// SQLite is the default; Postgres and MySQL/MariaDB share the same query layer.
package sqldb

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

func init() {
	sqlx.BindDriver("sqlite", sqlx.QUESTION)
}

// DB is a SQL-backed Store.
type DB struct {
	db      *sqlx.DB
	sqlDB   *sql.DB
	dialect Dialect
	target  Target
}

// Open connects using a database URL or SQLite path and applies migrations.
func Open(rawURL string) (*DB, error) {
	target, err := ParseURL(rawURL)
	if err != nil {
		return nil, err
	}
	return openTarget(target)
}

// OpenSQLite opens a SQLite database at path (including ":memory:").
func OpenSQLite(path string) (*DB, error) {
	return Open(path)
}

func openTarget(target Target) (*DB, error) {
	dialect, err := dialectByName(target.Dialect)
	if err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open(target.Driver, target.DSN)
	if err != nil {
		return nil, err
	}
	if target.Dialect == "sqlite" {
		sqlDB.SetMaxOpenConns(1)
	} else {
		sqlDB.SetMaxOpenConns(10)
		sqlDB.SetMaxIdleConns(5)
	}
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if err := dialect.AfterOpen(context.Background(), sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	s := &DB{
		db:      sqlx.NewDb(sqlDB, dialect.DriverName()),
		sqlDB:   sqlDB,
		dialect: dialect,
		target:  target,
	}
	if err := s.Migrate(context.Background()); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *DB) Close() error { return s.sqlDB.Close() }

// DialectName returns sqlite, postgres, or mysql.
func (s *DB) DialectName() string { return s.dialect.Name() }

func (s *DB) rebind(q string) string { return s.db.Rebind(q) }

func (s *DB) ident(name string) string { return s.dialect.QuoteIdent(name) }

func (s *DB) groupsTable() string { return s.ident("groups") }

func (s *DB) keyCol() string { return s.ident("key") }

func (s *DB) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.db.ExecContext(ctx, s.rebind(query), args...)
}

func (s *DB) query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, s.rebind(query), args...)
}

func (s *DB) queryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, s.rebind(query), args...)
}

func (s *DB) withTx(ctx context.Context, fn func(*sqlx.Tx) error) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *DB) bumpPolicy(ctx context.Context, exec sqlExec) error {
	_, err := exec.ExecContext(ctx, s.rebind(`UPDATE policy_meta SET policy_version = policy_version + 1 WHERE id = 1`))
	return err
}

func (s *DB) withPolicyTx(ctx context.Context, fn func(*sqlx.Tx) error) error {
	return s.withTx(ctx, func(tx *sqlx.Tx) error {
		if err := fn(tx); err != nil {
			return err
		}
		return s.bumpPolicy(ctx, tx)
	})
}
