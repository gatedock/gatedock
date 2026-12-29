package sqldb

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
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
	return s.EnsureBuiltInRoles(ctx)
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

	if s.dialect.Name() == "sqlite" {
		if err := s.upgradeLegacySQLite(ctx, conn); err != nil {
			return err
		}
	}

	if err := s.ensurePolicyMeta(ctx, conn); err != nil {
		return err
	}
	if err := s.migrateMountedUIMode(ctx, conn); err != nil {
		return err
	}
	return s.migrateTokenScopePaths(ctx, conn)
}

func (s *DB) upgradeLegacySQLite(ctx context.Context, conn *sql.Conn) error {
	_, _ = conn.ExecContext(ctx, `ALTER TABLE docked_apps ADD COLUMN openapi_json TEXT NOT NULL DEFAULT ''`)
	return s.ensureAuditColumns(ctx, conn)
}

func (s *DB) ensureAuditColumns(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, `PRAGMA table_info(audit_events)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	hasDeny := false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == "deny_reason" {
			hasDeny = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !hasDeny {
		if _, err := conn.ExecContext(ctx, `ALTER TABLE audit_events ADD COLUMN deny_reason TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

func (s *DB) migrateMountedUIMode(ctx context.Context, q sqlQueryExec) error {
	rows, err := q.QueryContext(ctx, `SELECT id, discovery_json FROM docked_apps WHERE discovery_json LIKE '%federated%'`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type row struct {
		id   string
		json string
	}
	var pending []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.json); err != nil {
			return err
		}
		pending = append(pending, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, r := range pending {
		updated, changed, err := rewriteMountedUIMode(r.json)
		if err != nil || !changed {
			continue
		}
		if _, err := q.ExecContext(ctx, s.rebind(`UPDATE docked_apps SET discovery_json=? WHERE id=?`), updated, r.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *DB) migrateTokenScopePaths(ctx context.Context, q sqlQueryExec) error {
	rows, err := q.QueryContext(ctx, `SELECT id, scopes_json FROM api_tokens WHERE scopes_json IS NOT NULL AND scopes_json <> ''`)
	if err != nil {
		// Table may not exist on a partial legacy DB before 0003; ignore.
		return nil
	}
	defer rows.Close()
	type row struct {
		id, raw string
	}
	var pending []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.raw); err != nil {
			return err
		}
		pending = append(pending, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_ = rows.Close()
	for _, r := range pending {
		converted, changed := rewriteTokenScopes(r.raw)
		if !changed {
			continue
		}
		if _, err := q.ExecContext(ctx, s.rebind(`UPDATE api_tokens SET scopes_json=? WHERE id=?`), converted, r.id); err != nil {
			return err
		}
	}
	return nil
}

func rewriteTokenScopes(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" || raw == "[]" {
		return raw, false
	}
	var paths []string
	if err := json.Unmarshal([]byte(raw), &paths); err == nil {
		return raw, false
	}
	var objs []map[string]any
	if err := json.Unmarshal([]byte(raw), &objs); err != nil {
		return raw, false
	}
	out := make([]string, 0, len(objs))
	for _, o := range objs {
		path, _ := o["path"].(string)
		app, _ := o["app_id"].(string)
		cat, _ := o["category"].(string)
		composed := path
		if app != "" || cat != "" {
			composed = composeLegacyPath(app, cat, path)
		}
		if composed != "" {
			out = append(out, composed)
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return raw, false
	}
	return string(b), true
}

func composeLegacyPath(appID, category, path string) string {
	path = strings.TrimSpace(path)
	if category == "*" || category == "" {
		if path == "" || path == "/*" || path == "*" {
			if appID == "" || appID == "*" {
				return "/*"
			}
			return "/Routes/" + appID + "/*"
		}
		if strings.HasPrefix(path, "/") {
			return path
		}
		return "/" + path
	}
	if category == "Routes" {
		if appID == "" || appID == "*" {
			if path == "" || path == "/*" || path == "*" {
				return "/Routes/*"
			}
			if strings.HasPrefix(path, "/") {
				return "/Routes" + path
			}
			return "/Routes/" + path
		}
		if path == "" || path == "/*" || path == "*" {
			return "/Routes/" + appID + "/*"
		}
		if strings.HasPrefix(path, "/") {
			return "/Routes/" + appID + path
		}
		return "/Routes/" + appID + "/" + path
	}
	if path == "" || path == "/*" || path == "*" {
		return "/" + category + "/*"
	}
	if strings.HasPrefix(path, "/"+category) {
		return path
	}
	if strings.HasPrefix(path, "/") {
		return "/" + category + path
	}
	return "/" + category + "/" + path
}

func rewriteMountedUIMode(raw string) (string, bool, error) {
	if raw == "" {
		return raw, false, nil
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return raw, false, err
	}
	mode, _ := doc["uiMode"].(string)
	if mode == "" {
		mode, _ = doc["defaultUIMode"].(string)
	}
	if mode != "federated" {
		return raw, false, nil
	}
	doc["uiMode"] = "mounted"
	doc["defaultUIMode"] = "mounted"
	out, err := json.Marshal(doc)
	if err != nil {
		return raw, false, err
	}
	return string(out), true, nil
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

type sqlQueryExec interface {
	sqlExec
	sqlQuery
}
