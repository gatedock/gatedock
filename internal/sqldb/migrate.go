package sqldb

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed migrations/sqlite/*.sql migrations/postgres/*.sql migrations/mysql/*.sql
var migrationFS embed.FS

type migrationFile struct {
	Version string
	Name    string
	SQL     string
}

func loadMigrations(dialect string) ([]migrationFile, error) {
	dir := path.Join("migrations", dialect)
	entries, err := fs.ReadDir(migrationFS, dir)
	if err != nil {
		return nil, err
	}
	var out []migrationFile
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		body, err := migrationFS.ReadFile(path.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		version := e.Name()
		if i := strings.IndexByte(version, '_'); i > 0 {
			version = version[:i]
		}
		out = append(out, migrationFile{Version: version, Name: e.Name(), SQL: string(body)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	if len(out) == 0 {
		return nil, fmt.Errorf("no migrations for dialect %s", dialect)
	}
	return out, nil
}

func splitSQL(script string) []string {
	var stmts []string
	var b strings.Builder
	for _, line := range strings.Split(script, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "--") {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
		if strings.HasSuffix(trim, ";") {
			stmt := strings.TrimSpace(b.String())
			stmt = strings.TrimSuffix(stmt, ";")
			if stmt != "" {
				stmts = append(stmts, stmt)
			}
			b.Reset()
		}
	}
	if rest := strings.TrimSpace(b.String()); rest != "" {
		stmts = append(stmts, rest)
	}
	return stmts
}

func (s *DB) ensureMigrationsTable(ctx context.Context, exec sqlExec) error {
	var ddl string
	switch s.dialect.Name() {
	case "mysql":
		ddl = `CREATE TABLE IF NOT EXISTS schema_migrations (
  version VARCHAR(64) PRIMARY KEY,
  applied_at VARCHAR(64) NOT NULL
)`
	default:
		ddl = `CREATE TABLE IF NOT EXISTS schema_migrations (
  version TEXT PRIMARY KEY,
  applied_at TEXT NOT NULL
)`
	}
	_, err := exec.ExecContext(ctx, ddl)
	return err
}

func (s *DB) appliedMigrations(ctx context.Context, q sqlQuery) (map[string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out[v] = true
	}
	return out, rows.Err()
}

// Migrate applies embedded numbered SQL migrations under a dialect advisory lock.
func (s *DB) Migrate(ctx context.Context) error {
	if err := s.migrateSchema(ctx); err != nil {
		return err
	}
	// Seed after the migration connection is released so SQLite's single
	// connection is available for the built-in role upserts.
	if err := s.EnsureBuiltInRoles(ctx); err != nil {
		return err
	}
	if err := s.EnsureAppPrincipals(ctx); err != nil {
		return err
	}
	return s.EnsureDefaultWebConsole(ctx)
}

func (s *DB) migrateSchema(ctx context.Context) error {
	conn, err := s.sqlDB.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := s.dialect.AcquireMigrationLock(ctx, conn); err != nil {
		return fmt.Errorf("migration lock: %w", err)
	}
	defer func() { _ = s.dialect.ReleaseMigrationLock(ctx, conn) }()

	if err := s.ensureMigrationsTable(ctx, conn); err != nil {
		return err
	}

	applied, err := s.appliedMigrations(ctx, conn)
	if err != nil {
		return err
	}

	files, err := loadMigrations(s.dialect.Name())
	if err != nil {
		return err
	}

	for _, m := range files {
		if applied[m.Version] {
			continue
		}
		for _, stmt := range splitSQL(m.SQL) {
			if _, err := conn.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("migration %s: %w", m.Name, err)
			}
		}
		if _, err := conn.ExecContext(ctx, s.rebind(`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`), m.Version, fmtTime(now())); err != nil {
			return fmt.Errorf("record migration %s: %w", m.Name, err)
		}
	}

	return s.ensurePolicyMeta(ctx, conn)
}

func (s *DB) ensurePolicyMeta(ctx context.Context, exec sqlExec) error {
	q := s.dialect.InsertIgnore("policy_meta", "id, policy_version", "?, ?", "id")
	_, err := exec.ExecContext(ctx, s.rebind(q), 1, 1)
	return err
}

type sqlExec interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type sqlQuery interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
