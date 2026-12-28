// Package sqlite opens the default SQLite store (pure Go, CGO-free).
// Query logic lives in internal/sqldb so Postgres and MySQL share it.
package sqlite

import "github.com/gatedock/gatedock/internal/sqldb"

// DB is the SQLite-backed store.
type DB = sqldb.DB

// Open opens (or creates) a SQLite database at path.
func Open(path string) (*DB, error) {
	return sqldb.OpenSQLite(path)
}
