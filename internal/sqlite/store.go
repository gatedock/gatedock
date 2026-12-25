// Package sqlite implements store.Store with modernc.org/sqlite (pure Go).
package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/store"
	_ "modernc.org/sqlite"
)

// DB wraps a SQLite-backed Store.
type DB struct {
	db *sql.DB
}

// Open opens (or creates) a SQLite database at path.
func Open(path string) (*DB, error) {
	dsn := path
	if path != ":memory:" && !strings.Contains(path, "?") {
		dsn = path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	s := &DB{db: db}
	if err := s.Migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *DB) Close() error { return s.db.Close() }

func (s *DB) Migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, schemaSQL); err != nil {
		return err
	}
	// Additive migrations for databases created before openapi_json existed.
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE docked_apps ADD COLUMN openapi_json TEXT NOT NULL DEFAULT ''`)
	if err := s.migrateMountedUIMode(ctx); err != nil {
		return err
	}
	return s.ensureAuditColumns(ctx)
}

// migrateMountedUIMode rewrites cached App Discovery uiMode "federated" to "mounted".
func (s *DB) migrateMountedUIMode(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, discovery_json FROM docked_apps WHERE discovery_json LIKE '%federated%'`)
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
		if _, err := s.db.ExecContext(ctx, `UPDATE docked_apps SET discovery_json=? WHERE id=?`, updated, r.id); err != nil {
			return err
		}
	}
	return nil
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
	if mode != "federated" {
		return raw, false, nil
	}
	doc["uiMode"] = "mounted"
	out, err := json.Marshal(doc)
	if err != nil {
		return raw, false, err
	}
	return string(out), true, nil
}

func (s *DB) ensureAuditColumns(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(audit_events)`)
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
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE audit_events ADD COLUMN deny_reason TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

func now() time.Time { return time.Now().UTC() }
func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}
func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t
}
func parseTimePtr(s sql.NullString) *time.Time {
	if !s.Valid || s.String == "" {
		return nil
	}
	t := parseTime(s.String)
	return &t
}
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Users ---

func (s *DB) CreateUser(ctx context.Context, u *store.User) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now()
	}
	u.UpdatedAt = now()
	_, err := s.db.ExecContext(ctx, `
INSERT INTO users (id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.Username, u.Email, u.DisplayName, u.PasswordHash, boolInt(u.Disabled), boolInt(u.IsLocal),
		u.OIDCSubject, fmtTime(u.CreatedAt), fmtTime(u.UpdatedAt))
	return err
}

func (s *DB) GetUser(ctx context.Context, id string) (*store.User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users WHERE id = ?`, id))
}

func (s *DB) GetUserByUsername(ctx context.Context, username string) (*store.User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users WHERE username = ?`, username))
}

func (s *DB) GetUserByOIDCSubject(ctx context.Context, subject string) (*store.User, error) {
	if subject == "" {
		return nil, store.ErrNotFound
	}
	return s.scanUser(s.db.QueryRowContext(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users WHERE oidc_subject = ?`, subject))
}

func (s *DB) scanUser(row *sql.Row) (*store.User, error) {
	var u store.User
	var disabled, isLocal int
	var created, updated string
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.PasswordHash, &disabled, &isLocal, &u.OIDCSubject, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Disabled = disabled != 0
	u.IsLocal = isLocal != 0
	u.CreatedAt = parseTime(created)
	u.UpdatedAt = parseTime(updated)
	return &u, nil
}

func (s *DB) ListUsers(ctx context.Context) ([]store.User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.User
	for rows.Next() {
		var u store.User
		var disabled, isLocal int
		var created, updated string
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.PasswordHash, &disabled, &isLocal, &u.OIDCSubject, &created, &updated); err != nil {
			return nil, err
		}
		u.Disabled = disabled != 0
		u.IsLocal = isLocal != 0
		u.CreatedAt = parseTime(created)
		u.UpdatedAt = parseTime(updated)
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *DB) UpdateUser(ctx context.Context, u *store.User) error {
	u.UpdatedAt = now()
	res, err := s.db.ExecContext(ctx, `
UPDATE users SET email=?, display_name=?, disabled=?, oidc_subject=?, updated_at=? WHERE id=?`,
		u.Email, u.DisplayName, boolInt(u.Disabled), u.OIDCSubject, fmtTime(u.UpdatedAt), u.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *DB) SetUserPassword(ctx context.Context, userID, passwordHash string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash=?, updated_at=? WHERE id=?`, passwordHash, fmtTime(now()), userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// --- Groups ---

func (s *DB) CreateGroup(ctx context.Context, g *store.Group) error {
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO groups (id, name, description, idp_mapped, created_at) VALUES (?, ?, ?, ?, ?)`,
		g.ID, g.Name, g.Description, boolInt(g.IdPMapped), fmtTime(g.CreatedAt))
	return err
}

func (s *DB) GetGroup(ctx context.Context, id string) (*store.Group, error) {
	return s.scanGroup(s.db.QueryRowContext(ctx, `SELECT id, name, description, idp_mapped, created_at FROM groups WHERE id=?`, id))
}

func (s *DB) GetGroupByName(ctx context.Context, name string) (*store.Group, error) {
	return s.scanGroup(s.db.QueryRowContext(ctx, `SELECT id, name, description, idp_mapped, created_at FROM groups WHERE name=?`, name))
}

func (s *DB) scanGroup(row *sql.Row) (*store.Group, error) {
	var g store.Group
	var idp int
	var created string
	err := row.Scan(&g.ID, &g.Name, &g.Description, &idp, &created)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	g.IdPMapped = idp != 0
	g.CreatedAt = parseTime(created)
	return &g, nil
}

func (s *DB) ListGroups(ctx context.Context) ([]store.Group, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, description, idp_mapped, created_at FROM groups ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Group
	for rows.Next() {
		var g store.Group
		var idp int
		var created string
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &idp, &created); err != nil {
			return nil, err
		}
		g.IdPMapped = idp != 0
		g.CreatedAt = parseTime(created)
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *DB) UpdateGroup(ctx context.Context, g *store.Group) error {
	res, err := s.db.ExecContext(ctx, `UPDATE groups SET name=?, description=?, idp_mapped=? WHERE id=?`,
		g.Name, g.Description, boolInt(g.IdPMapped), g.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *DB) DeleteGroup(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM groups WHERE id=?`, id)
	return err
}

func (s *DB) AddUserToGroup(ctx context.Context, userID, groupID string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO group_members (user_id, group_id) VALUES (?, ?)`, userID, groupID)
	return err
}

func (s *DB) RemoveUserFromGroup(ctx context.Context, userID, groupID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM group_members WHERE user_id=? AND group_id=?`, userID, groupID)
	return err
}

func (s *DB) ListUserGroups(ctx context.Context, userID string) ([]store.Group, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT g.id, g.name, g.description, g.idp_mapped, g.created_at
FROM groups g JOIN group_members m ON m.group_id = g.id
WHERE m.user_id = ? ORDER BY g.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Group
	for rows.Next() {
		var g store.Group
		var idp int
		var created string
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &idp, &created); err != nil {
			return nil, err
		}
		g.IdPMapped = idp != 0
		g.CreatedAt = parseTime(created)
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *DB) ListGroupMembers(ctx context.Context, groupID string) ([]store.User, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT u.id, u.username, u.email, u.display_name, u.password_hash, u.disabled, u.is_local, u.oidc_subject, u.created_at, u.updated_at
FROM users u JOIN group_members m ON m.user_id = u.id
WHERE m.group_id = ? ORDER BY u.username`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.User
	for rows.Next() {
		var u store.User
		var disabled, isLocal int
		var created, updated string
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.PasswordHash, &disabled, &isLocal, &u.OIDCSubject, &created, &updated); err != nil {
			return nil, err
		}
		u.Disabled = disabled != 0
		u.IsLocal = isLocal != 0
		u.CreatedAt = parseTime(created)
		u.UpdatedAt = parseTime(updated)
		out = append(out, u)
	}
	return out, rows.Err()
}

// --- Roles ---

func (s *DB) CreateRole(ctx context.Context, r *store.Role) error {
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now()
	}
	r.UpdatedAt = now()
	_, err := s.db.ExecContext(ctx, `
INSERT INTO roles (id, name, label, description, app_id, is_preset, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.Name, r.Label, r.Description, r.AppID, boolInt(r.IsPreset), fmtTime(r.CreatedAt), fmtTime(r.UpdatedAt))
	return err
}

func (s *DB) GetRole(ctx context.Context, id string) (*store.Role, error) {
	var r store.Role
	var preset int
	var created, updated string
	err := s.db.QueryRowContext(ctx, `SELECT id, name, label, description, app_id, is_preset, created_at, updated_at FROM roles WHERE id=?`, id).
		Scan(&r.ID, &r.Name, &r.Label, &r.Description, &r.AppID, &preset, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	r.IsPreset = preset != 0
	r.CreatedAt = parseTime(created)
	r.UpdatedAt = parseTime(updated)
	return &r, nil
}

func (s *DB) ListRoles(ctx context.Context) ([]store.Role, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, label, description, app_id, is_preset, created_at, updated_at FROM roles ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Role
	for rows.Next() {
		var r store.Role
		var preset int
		var created, updated string
		if err := rows.Scan(&r.ID, &r.Name, &r.Label, &r.Description, &r.AppID, &preset, &created, &updated); err != nil {
			return nil, err
		}
		r.IsPreset = preset != 0
		r.CreatedAt = parseTime(created)
		r.UpdatedAt = parseTime(updated)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *DB) UpdateRole(ctx context.Context, r *store.Role) error {
	r.UpdatedAt = now()
	res, err := s.db.ExecContext(ctx, `UPDATE roles SET name=?, label=?, description=?, updated_at=? WHERE id=?`,
		r.Name, r.Label, r.Description, fmtTime(r.UpdatedAt), r.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *DB) DeleteRole(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM roles WHERE id=?`, id)
	return err
}

func (s *DB) AssignRole(ctx context.Context, principalType, principalID, roleID string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO role_assignments (principal_type, principal_id, role_id) VALUES (?, ?, ?)`,
		principalType, principalID, roleID)
	return err
}

func (s *DB) UnassignRole(ctx context.Context, principalType, principalID, roleID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM role_assignments WHERE principal_type=? AND principal_id=? AND role_id=?`,
		principalType, principalID, roleID)
	return err
}

func (s *DB) ListPrincipalRoles(ctx context.Context, principalType, principalID string) ([]store.Role, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT r.id, r.name, r.label, r.description, r.app_id, r.is_preset, r.created_at, r.updated_at
FROM roles r JOIN role_assignments a ON a.role_id = r.id
WHERE a.principal_type=? AND a.principal_id=? ORDER BY r.name`, principalType, principalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Role
	for rows.Next() {
		var r store.Role
		var preset int
		var created, updated string
		if err := rows.Scan(&r.ID, &r.Name, &r.Label, &r.Description, &r.AppID, &preset, &created, &updated); err != nil {
			return nil, err
		}
		r.IsPreset = preset != 0
		r.CreatedAt = parseTime(created)
		r.UpdatedAt = parseTime(updated)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *DB) ListRoleAssignees(ctx context.Context, roleID string) ([]store.RoleAssignment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT principal_type, principal_id, role_id FROM role_assignments WHERE role_id=?`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.RoleAssignment
	for rows.Next() {
		var a store.RoleAssignment
		if err := rows.Scan(&a.PrincipalType, &a.PrincipalID, &a.RoleID); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *DB) AddRoleNesting(ctx context.Context, parentRoleID, childRoleID string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO role_nesting (parent_role_id, child_role_id) VALUES (?, ?)`, parentRoleID, childRoleID)
	return err
}

// --- Grants ---

func (s *DB) CreateGrant(ctx context.Context, g *store.Grant) error {
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now()
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO grants (id, principal_type, principal_id, app_id, category, path, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		g.ID, g.PrincipalType, g.PrincipalID, g.AppID, g.Category, g.Path, fmtTime(g.CreatedAt))
	return err
}

func (s *DB) DeleteGrant(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM grants WHERE id=?`, id)
	return err
}

func (s *DB) ListGrants(ctx context.Context, filter store.GrantFilter) ([]store.Grant, error) {
	q := `SELECT id, principal_type, principal_id, app_id, category, path, created_at FROM grants WHERE 1=1`
	var args []any
	if filter.AppID != "" {
		q += ` AND app_id=?`
		args = append(args, filter.AppID)
	}
	if filter.Category != "" {
		q += ` AND category=?`
		args = append(args, filter.Category)
	}
	if filter.Path != "" {
		q += ` AND path=?`
		args = append(args, filter.Path)
	}
	if filter.PrincipalType != "" {
		q += ` AND principal_type=?`
		args = append(args, filter.PrincipalType)
	}
	if filter.PrincipalID != "" {
		q += ` AND principal_id=?`
		args = append(args, filter.PrincipalID)
	}
	q += ` ORDER BY app_id, category, path`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanGrants(rows)
}

func (s *DB) ListPrincipalGrants(ctx context.Context, principalType, principalID string) ([]store.Grant, error) {
	return s.ListGrants(ctx, store.GrantFilter{PrincipalType: principalType, PrincipalID: principalID})
}

func scanGrants(rows *sql.Rows) ([]store.Grant, error) {
	var out []store.Grant
	for rows.Next() {
		var g store.Grant
		var created string
		if err := rows.Scan(&g.ID, &g.PrincipalType, &g.PrincipalID, &g.AppID, &g.Category, &g.Path, &created); err != nil {
			return nil, err
		}
		g.CreatedAt = parseTime(created)
		out = append(out, g)
	}
	return out, rows.Err()
}

// --- Sessions ---

func (s *DB) CreateSession(ctx context.Context, sess *store.Session) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO sessions (id, user_id, created_at, expires_at, last_seen, ip, user_agent)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sess.ID, sess.UserID, fmtTime(sess.CreatedAt), fmtTime(sess.ExpiresAt), fmtTime(sess.LastSeen), sess.IP, sess.UserAgent)
	return err
}

func (s *DB) GetSession(ctx context.Context, id string) (*store.Session, error) {
	var sess store.Session
	var created, expires, lastSeen string
	err := s.db.QueryRowContext(ctx, `SELECT id, user_id, created_at, expires_at, last_seen, ip, user_agent FROM sessions WHERE id=?`, id).
		Scan(&sess.ID, &sess.UserID, &created, &expires, &lastSeen, &sess.IP, &sess.UserAgent)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sess.CreatedAt = parseTime(created)
	sess.ExpiresAt = parseTime(expires)
	sess.LastSeen = parseTime(lastSeen)
	return &sess, nil
}

func (s *DB) TouchSession(ctx context.Context, id string, lastSeen time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET last_seen=? WHERE id=?`, fmtTime(lastSeen), id)
	return err
}

func (s *DB) DeleteSession(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id=?`, id)
	return err
}

func (s *DB) DeleteUserSessions(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id=?`, userID)
	return err
}

// --- Tokens ---

func (s *DB) CreateToken(ctx context.Context, t *store.APIToken) error {
	var exp, rev, used any
	if t.ExpiresAt != nil {
		exp = fmtTime(*t.ExpiresAt)
	}
	if t.RevokedAt != nil {
		rev = fmtTime(*t.RevokedAt)
	}
	if t.LastUsedAt != nil {
		used = fmtTime(*t.LastUsedAt)
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO api_tokens (id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.TokenHash, t.Prefix, t.OwnerType, t.OwnerID, t.ScopesJSON, exp, rev, used, fmtTime(t.CreatedAt), t.CreatedBy)
	return err
}

func (s *DB) GetTokenByHash(ctx context.Context, hash string) (*store.APIToken, error) {
	return s.scanToken(s.db.QueryRowContext(ctx, `
SELECT id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by
FROM api_tokens WHERE token_hash=?`, hash))
}

func (s *DB) GetToken(ctx context.Context, id string) (*store.APIToken, error) {
	return s.scanToken(s.db.QueryRowContext(ctx, `
SELECT id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by
FROM api_tokens WHERE id=?`, id))
}

func (s *DB) scanToken(row *sql.Row) (*store.APIToken, error) {
	var t store.APIToken
	var exp, rev, used sql.NullString
	var created string
	err := row.Scan(&t.ID, &t.Name, &t.TokenHash, &t.Prefix, &t.OwnerType, &t.OwnerID, &t.ScopesJSON, &exp, &rev, &used, &created, &t.CreatedBy)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.ExpiresAt = parseTimePtr(exp)
	t.RevokedAt = parseTimePtr(rev)
	t.LastUsedAt = parseTimePtr(used)
	t.CreatedAt = parseTime(created)
	return &t, nil
}

func (s *DB) ListTokens(ctx context.Context, filter store.TokenFilter) ([]store.APIToken, error) {
	q := `SELECT id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by FROM api_tokens WHERE 1=1`
	var args []any
	if filter.OwnerType != "" {
		q += ` AND owner_type=?`
		args = append(args, filter.OwnerType)
	}
	if filter.OwnerID != "" {
		q += ` AND owner_id=?`
		args = append(args, filter.OwnerID)
	}
	if !filter.IncludeRevoked {
		q += ` AND revoked_at IS NULL`
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.APIToken
	for rows.Next() {
		var t store.APIToken
		var exp, rev, used sql.NullString
		var created string
		if err := rows.Scan(&t.ID, &t.Name, &t.TokenHash, &t.Prefix, &t.OwnerType, &t.OwnerID, &t.ScopesJSON, &exp, &rev, &used, &created, &t.CreatedBy); err != nil {
			return nil, err
		}
		t.ExpiresAt = parseTimePtr(exp)
		t.RevokedAt = parseTimePtr(rev)
		t.LastUsedAt = parseTimePtr(used)
		t.CreatedAt = parseTime(created)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *DB) RevokeToken(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE api_tokens SET revoked_at=? WHERE id=? AND revoked_at IS NULL`, fmtTime(now()), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *DB) TouchToken(ctx context.Context, id string, lastUsed time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at=? WHERE id=?`, fmtTime(lastUsed), id)
	return err
}

// --- Docked Apps ---

func (s *DB) CreateDockedApp(ctx context.Context, a *store.DockedApp) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now()
	}
	a.UpdatedAt = now()
	var last any
	if a.LastDiscoveryAt != nil {
		last = fmtTime(*a.LastDiscoveryAt)
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO docked_apps (id, base_url, discovery_path, discovery_key, nav_prefix, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, last_discovery_at, stale, healthy, health_message, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.BaseURL, a.DiscoveryPath, a.DiscoveryKey, a.NavPrefix, a.CategoryOverride, boolInt(a.Core), boolInt(a.Enabled),
		a.DiscoveryJSON, a.PermissionsJSON, a.OpenAPIJSON, last, boolInt(a.Stale), boolInt(a.Healthy), a.HealthMessage,
		fmtTime(a.CreatedAt), fmtTime(a.UpdatedAt))
	return err
}

func (s *DB) GetDockedApp(ctx context.Context, id string) (*store.DockedApp, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, base_url, discovery_path, discovery_key, nav_prefix, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, last_discovery_at, stale, healthy, health_message, created_at, updated_at
FROM docked_apps WHERE id=?`, id)
	return scanDockedApp(row)
}

func scanDockedApp(row *sql.Row) (*store.DockedApp, error) {
	var a store.DockedApp
	var core, enabled, stale, healthy int
	var last sql.NullString
	var created, updated string
	err := row.Scan(&a.ID, &a.BaseURL, &a.DiscoveryPath, &a.DiscoveryKey, &a.NavPrefix, &a.CategoryOverride,
		&core, &enabled, &a.DiscoveryJSON, &a.PermissionsJSON, &a.OpenAPIJSON, &last, &stale, &healthy, &a.HealthMessage, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.Core = core != 0
	a.Enabled = enabled != 0
	a.Stale = stale != 0
	a.Healthy = healthy != 0
	a.LastDiscoveryAt = parseTimePtr(last)
	a.CreatedAt = parseTime(created)
	a.UpdatedAt = parseTime(updated)
	return &a, nil
}

func (s *DB) ListDockedApps(ctx context.Context) ([]store.DockedApp, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, base_url, discovery_path, discovery_key, nav_prefix, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, last_discovery_at, stale, healthy, health_message, created_at, updated_at
FROM docked_apps ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.DockedApp
	for rows.Next() {
		var a store.DockedApp
		var core, enabled, stale, healthy int
		var last sql.NullString
		var created, updated string
		if err := rows.Scan(&a.ID, &a.BaseURL, &a.DiscoveryPath, &a.DiscoveryKey, &a.NavPrefix, &a.CategoryOverride,
			&core, &enabled, &a.DiscoveryJSON, &a.PermissionsJSON, &a.OpenAPIJSON, &last, &stale, &healthy, &a.HealthMessage, &created, &updated); err != nil {
			return nil, err
		}
		a.Core = core != 0
		a.Enabled = enabled != 0
		a.Stale = stale != 0
		a.Healthy = healthy != 0
		a.LastDiscoveryAt = parseTimePtr(last)
		a.CreatedAt = parseTime(created)
		a.UpdatedAt = parseTime(updated)
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *DB) UpdateDockedApp(ctx context.Context, a *store.DockedApp) error {
	a.UpdatedAt = now()
	var last any
	if a.LastDiscoveryAt != nil {
		last = fmtTime(*a.LastDiscoveryAt)
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE docked_apps SET base_url=?, discovery_path=?, discovery_key=?, nav_prefix=?, category_override=?,
  core=?, enabled=?, discovery_json=?, permissions_json=?, openapi_json=?, last_discovery_at=?, stale=?, healthy=?, health_message=?, updated_at=?
WHERE id=?`,
		a.BaseURL, a.DiscoveryPath, a.DiscoveryKey, a.NavPrefix, a.CategoryOverride,
		boolInt(a.Core), boolInt(a.Enabled), a.DiscoveryJSON, a.PermissionsJSON, a.OpenAPIJSON, last,
		boolInt(a.Stale), boolInt(a.Healthy), a.HealthMessage, fmtTime(a.UpdatedAt), a.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *DB) DeleteDockedApp(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM docked_apps WHERE id=?`, id)
	return err
}

// --- User preferences ---

func (s *DB) ListUserPreferences(ctx context.Context, userID, namespace string) ([]store.UserPreference, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if namespace == "" {
		rows, err = s.db.QueryContext(ctx, `
SELECT namespace, key, value_json, updated_at FROM user_preferences
WHERE user_id=? ORDER BY namespace, key`, userID)
	} else {
		rows, err = s.db.QueryContext(ctx, `
SELECT namespace, key, value_json, updated_at FROM user_preferences
WHERE user_id=? AND namespace=? ORDER BY key`, userID, namespace)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.UserPreference
	for rows.Next() {
		var (
			p   store.UserPreference
			raw string
			ts  string
		)
		if err := rows.Scan(&p.Namespace, &p.Key, &raw, &ts); err != nil {
			return nil, err
		}
		p.Value = json.RawMessage(raw)
		p.UpdatedAt = parseTime(ts)
		out = append(out, p)
	}
	if out == nil {
		out = []store.UserPreference{}
	}
	return out, rows.Err()
}

func (s *DB) UpsertUserPreferences(ctx context.Context, userID, namespace string, values map[string]json.RawMessage) error {
	if namespace == "" {
		return fmt.Errorf("namespace required")
	}
	if len(values) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ts := fmtTime(now())
	for key, raw := range values {
		if key == "" {
			return fmt.Errorf("preference key required")
		}
		if len(raw) == 0 {
			raw = json.RawMessage("null")
		}
		if !json.Valid(raw) {
			return fmt.Errorf("invalid JSON for key %q", key)
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO user_preferences (user_id, namespace, key, value_json, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(user_id, namespace, key) DO UPDATE SET
  value_json=excluded.value_json,
  updated_at=excluded.updated_at`,
			userID, namespace, key, string(raw), ts); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// --- Pins ---

func (s *DB) ListPins(ctx context.Context, userID string) ([]store.Pin, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT app_id, path, label, category, pin_order FROM pins WHERE user_id=? ORDER BY pin_order, label`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Pin
	for rows.Next() {
		var p store.Pin
		if err := rows.Scan(&p.AppID, &p.Path, &p.Label, &p.Category, &p.Order); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *DB) SetPins(ctx context.Context, userID string, pins []store.Pin) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM pins WHERE user_id=?`, userID); err != nil {
		return err
	}
	for i, p := range pins {
		order := p.Order
		if order == 0 {
			order = i
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO pins (user_id, app_id, path, label, category, pin_order) VALUES (?, ?, ?, ?, ?, ?)`,
			userID, p.AppID, p.Path, p.Label, p.Category, order); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// --- Audit ---

func (s *DB) InsertAudit(ctx context.Context, e *store.AuditEvent) error {
	if e.Timestamp.IsZero() {
		e.Timestamp = now()
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO audit_events (timestamp, request_id, parent_request_id, actor_user_id, actor_username, caller_type, token_id,
  on_behalf_of, app_id, method, path, status, decision, deny_reason, source_ip, latency_ms, audit_note, event_type, detail_json)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		fmtTime(e.Timestamp), e.RequestID, e.ParentRequestID, e.ActorUserID, e.ActorUsername, e.CallerType, e.TokenID,
		e.OnBehalfOf, e.AppID, e.Method, e.Path, e.Status, e.Decision, e.DenyReason, e.SourceIP, e.LatencyMS, e.AuditNote, e.EventType, e.DetailJSON)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	e.ID = id
	return nil
}

func (s *DB) ListAudit(ctx context.Context, filter store.AuditFilter) ([]store.AuditEvent, error) {
	q := `SELECT id, timestamp, request_id, parent_request_id, actor_user_id, actor_username, caller_type, token_id,
  on_behalf_of, app_id, method, path, status, decision, deny_reason, source_ip, latency_ms, audit_note, event_type, detail_json
FROM audit_events WHERE 1=1`
	var args []any
	if filter.UserID != "" {
		q += ` AND actor_user_id=?`
		args = append(args, filter.UserID)
	}
	if filter.AppID != "" {
		q += ` AND app_id=?`
		args = append(args, filter.AppID)
	}
	if filter.Decision != "" {
		q += ` AND decision=?`
		args = append(args, filter.Decision)
	}
	if filter.Path != "" {
		q += ` AND path LIKE ?`
		args = append(args, "%"+filter.Path+"%")
	}
	if filter.AuditNote != "" {
		q += ` AND audit_note LIKE ?`
		args = append(args, "%"+filter.AuditNote+"%")
	}
	q += ` ORDER BY id DESC`
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	q += fmt.Sprintf(` LIMIT %d`, limit)
	if filter.Offset > 0 {
		q += fmt.Sprintf(` OFFSET %d`, filter.Offset)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.AuditEvent
	for rows.Next() {
		var e store.AuditEvent
		var ts string
		if err := rows.Scan(&e.ID, &ts, &e.RequestID, &e.ParentRequestID, &e.ActorUserID, &e.ActorUsername, &e.CallerType, &e.TokenID,
			&e.OnBehalfOf, &e.AppID, &e.Method, &e.Path, &e.Status, &e.Decision, &e.DenyReason, &e.SourceIP, &e.LatencyMS, &e.AuditNote, &e.EventType, &e.DetailJSON); err != nil {
			return nil, err
		}
		e.Timestamp = parseTime(ts)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *DB) DeleteAuditBefore(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM audit_events WHERE timestamp < ?`, fmtTime(before))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// --- Service accounts ---

func (s *DB) CreateServiceAccount(ctx context.Context, sa *store.ServiceAccount) error {
	if sa.CreatedAt.IsZero() {
		sa.CreatedAt = now()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO service_accounts (id, name, description, disabled, created_at) VALUES (?, ?, ?, ?, ?)`,
		sa.ID, sa.Name, sa.Description, boolInt(sa.Disabled), fmtTime(sa.CreatedAt))
	return err
}

func (s *DB) GetServiceAccount(ctx context.Context, id string) (*store.ServiceAccount, error) {
	var sa store.ServiceAccount
	var disabled int
	var created string
	err := s.db.QueryRowContext(ctx, `SELECT id, name, description, disabled, created_at FROM service_accounts WHERE id=?`, id).
		Scan(&sa.ID, &sa.Name, &sa.Description, &disabled, &created)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sa.Disabled = disabled != 0
	sa.CreatedAt = parseTime(created)
	return &sa, nil
}

func (s *DB) ListServiceAccounts(ctx context.Context) ([]store.ServiceAccount, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, description, disabled, created_at FROM service_accounts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.ServiceAccount
	for rows.Next() {
		var sa store.ServiceAccount
		var disabled int
		var created string
		if err := rows.Scan(&sa.ID, &sa.Name, &sa.Description, &disabled, &created); err != nil {
			return nil, err
		}
		sa.Disabled = disabled != 0
		sa.CreatedAt = parseTime(created)
		out = append(out, sa)
	}
	return out, rows.Err()
}

func (s *DB) UpdateServiceAccount(ctx context.Context, sa *store.ServiceAccount) error {
	res, err := s.db.ExecContext(ctx, `UPDATE service_accounts SET name=?, description=?, disabled=? WHERE id=?`,
		sa.Name, sa.Description, boolInt(sa.Disabled), sa.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// Ensure unused import for encoding/json kept for potential future use.
var _ = json.Marshal
