package sqldb

import (
	"context"
	"database/sql"
	"time"

	"github.com/gatedock/gatedock/internal/store"
	"github.com/jmoiron/sqlx"
)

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

func (s *DB) txExec(ctx context.Context, tx *sqlx.Tx, query string, args ...any) (sql.Result, error) {
	return tx.ExecContext(ctx, s.rebind(query), args...)
}

// --- Users ---

func (s *DB) CreateUser(ctx context.Context, u *store.User) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now()
	}
	u.UpdatedAt = now()
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO users (id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.ID, u.Username, u.Email, u.DisplayName, u.PasswordHash, boolInt(u.Disabled), boolInt(u.IsLocal),
			u.OIDCSubject, fmtTime(u.CreatedAt), fmtTime(u.UpdatedAt))
		return err
	})
}

func (s *DB) GetUser(ctx context.Context, id string) (*store.User, error) {
	return s.scanUser(s.queryRow(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users WHERE id = ?`, id))
}

func (s *DB) GetUserByUsername(ctx context.Context, username string) (*store.User, error) {
	return s.scanUser(s.queryRow(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users WHERE username = ?`, username))
}

func (s *DB) GetUserByOIDCSubject(ctx context.Context, subject string) (*store.User, error) {
	if subject == "" {
		return nil, store.ErrNotFound
	}
	return s.scanUser(s.queryRow(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users WHERE oidc_subject = ?`, subject))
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
	rows, err := s.query(ctx, `SELECT id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at FROM users ORDER BY username`)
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `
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
	})
}

func (s *DB) SetUserPassword(ctx context.Context, userID, passwordHash string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE users SET password_hash=?, updated_at=? WHERE id=?`, passwordHash, fmtTime(now()), userID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		return nil
	})
}

// --- Groups ---

func (s *DB) CreateGroup(ctx context.Context, g *store.Group) error {
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now()
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `INSERT INTO `+s.groupsTable()+` (id, name, description, idp_mapped, created_at) VALUES (?, ?, ?, ?, ?)`,
			g.ID, g.Name, g.Description, boolInt(g.IdPMapped), fmtTime(g.CreatedAt))
		return err
	})
}

func (s *DB) GetGroup(ctx context.Context, id string) (*store.Group, error) {
	return s.scanGroup(s.queryRow(ctx, `SELECT id, name, description, idp_mapped, created_at FROM `+s.groupsTable()+` WHERE id=?`, id))
}

func (s *DB) GetGroupByName(ctx context.Context, name string) (*store.Group, error) {
	return s.scanGroup(s.queryRow(ctx, `SELECT id, name, description, idp_mapped, created_at FROM `+s.groupsTable()+` WHERE name=?`, name))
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
	rows, err := s.query(ctx, `SELECT id, name, description, idp_mapped, created_at FROM `+s.groupsTable()+` ORDER BY name`)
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE `+s.groupsTable()+` SET name=?, description=?, idp_mapped=? WHERE id=?`,
			g.Name, g.Description, boolInt(g.IdPMapped), g.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		return nil
	})
}

func (s *DB) DeleteGroup(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM `+s.groupsTable()+` WHERE id=?`, id)
		return err
	})
}

func (s *DB) AddUserToGroup(ctx context.Context, userID, groupID string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		q := s.dialect.InsertIgnore("group_members", "user_id, group_id", "?, ?", "user_id, group_id")
		_, err := s.txExec(ctx, tx, q, userID, groupID)
		return err
	})
}

func (s *DB) RemoveUserFromGroup(ctx context.Context, userID, groupID string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM group_members WHERE user_id=? AND group_id=?`, userID, groupID)
		return err
	})
}

func (s *DB) ListUserGroups(ctx context.Context, userID string) ([]store.Group, error) {
	rows, err := s.query(ctx, `
SELECT g.id, g.name, g.description, g.idp_mapped, g.created_at
FROM `+s.groupsTable()+` g JOIN group_members m ON m.group_id = g.id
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
	rows, err := s.query(ctx, `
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO roles (id, name, label, description, app_id, is_preset, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.ID, r.Name, r.Label, r.Description, r.AppID, boolInt(r.IsPreset), fmtTime(r.CreatedAt), fmtTime(r.UpdatedAt))
		return err
	})
}

func (s *DB) GetRole(ctx context.Context, id string) (*store.Role, error) {
	var r store.Role
	var preset int
	var created, updated string
	err := s.queryRow(ctx, `SELECT id, name, label, description, app_id, is_preset, created_at, updated_at FROM roles WHERE id=?`, id).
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
	rows, err := s.query(ctx, `SELECT id, name, label, description, app_id, is_preset, created_at, updated_at FROM roles ORDER BY name`)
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE roles SET name=?, label=?, description=?, updated_at=? WHERE id=?`,
			r.Name, r.Label, r.Description, fmtTime(r.UpdatedAt), r.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		return nil
	})
}

func (s *DB) DeleteRole(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM roles WHERE id=?`, id)
		return err
	})
}

func (s *DB) AssignRole(ctx context.Context, principalType, principalID, roleID string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		q := s.dialect.InsertIgnore("role_assignments", "principal_type, principal_id, role_id", "?, ?, ?", "principal_type, principal_id, role_id")
		_, err := s.txExec(ctx, tx, q, principalType, principalID, roleID)
		return err
	})
}

func (s *DB) UnassignRole(ctx context.Context, principalType, principalID, roleID string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM role_assignments WHERE principal_type=? AND principal_id=? AND role_id=?`,
			principalType, principalID, roleID)
		return err
	})
}

func (s *DB) ListPrincipalRoles(ctx context.Context, principalType, principalID string) ([]store.Role, error) {
	rows, err := s.query(ctx, `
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
	rows, err := s.query(ctx, `SELECT principal_type, principal_id, role_id FROM role_assignments WHERE role_id=?`, roleID)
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		q := s.dialect.InsertIgnore("role_nesting", "parent_role_id, child_role_id", "?, ?", "parent_role_id, child_role_id")
		_, err := s.txExec(ctx, tx, q, parentRoleID, childRoleID)
		return err
	})
}

// --- Grants ---

func (s *DB) CreateGrant(ctx context.Context, g *store.Grant) error {
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now()
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO grants (id, principal_type, principal_id, app_id, category, path, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
			g.ID, g.PrincipalType, g.PrincipalID, g.AppID, g.Category, g.Path, fmtTime(g.CreatedAt))
		return err
	})
}

func (s *DB) DeleteGrant(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM grants WHERE id=?`, id)
		return err
	})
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
	rows, err := s.query(ctx, q, args...)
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
