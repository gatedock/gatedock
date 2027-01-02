package sqldb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/slug"
	"github.com/gatedock/gatedock/internal/store"
	"github.com/jmoiron/sqlx"
)

func normalizePrincipalType(t string) string {
	switch t {
	case "service", store.PrincipalService:
		return store.PrincipalService
	default:
		return t
	}
}

func (s *DB) GetPrincipal(ctx context.Context, id string) (*store.Principal, error) {
	return s.scanPrincipal(s.queryRow(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE id=?`, id))
}

func (s *DB) ListPrincipals(ctx context.Context) ([]store.Principal, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals ORDER BY type, slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Principal
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *DB) scanPrincipal(row *sql.Row) (*store.Principal, error) {
	p, err := scanPrincipalRow(row)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	return p, err
}

type principalScanner interface {
	Scan(dest ...any) error
}

func scanPrincipalRow(row principalScanner) (*store.Principal, error) {
	var p store.Principal
	var email, managed, desc, last sql.NullString
	var enabled sqlBool
	var created, updated string
	if err := row.Scan(&p.ID, &p.Type, &p.Slug, &p.DisplayName, &email, &enabled, &managed, &desc, &last, &created, &updated); err != nil {
		return nil, err
	}
	p.Email = deref(email)
	p.Enabled = enabled.B
	p.ManagedBy = deref(managed)
	p.Description = deref(desc)
	p.LastLoginAt = parseTimePtr(last)
	p.CreatedAt = parseTime(created)
	p.UpdatedAt = parseTime(updated)
	return &p, nil
}

func (s *DB) getPrincipalBySlug(ctx context.Context, typ, slug string) (*store.Principal, error) {
	return s.scanPrincipal(s.queryRow(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=? AND slug=?`, typ, slug))
}

func (s *DB) listPrincipalSlugs(ctx context.Context, typ string) ([]store.Principal, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=?`, typ)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Principal
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *DB) findPrincipalByFoldedSlug(ctx context.Context, typ, slug string) (*store.Principal, error) {
	list, err := s.listPrincipalSlugs(ctx, typ)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if iam.NamesEqualFold(list[i].Slug, slug) {
			p := list[i]
			return &p, nil
		}
	}
	return nil, store.ErrNotFound
}

func (s *DB) slugTaken(ctx context.Context, typ, slug, exceptID string) (bool, error) {
	list, err := s.listPrincipalSlugs(ctx, typ)
	if err != nil {
		return false, err
	}
	for _, p := range list {
		if exceptID != "" && p.ID == exceptID {
			continue
		}
		if iam.NamesEqualFold(p.Slug, slug) {
			return true, nil
		}
	}
	return false, nil
}

func (s *DB) dockedAppIDs(ctx context.Context) ([]string, error) {
	apps, err := s.ListDockedApps(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(apps))
	for _, app := range apps {
		ids = append(ids, app.ID)
	}
	return ids, nil
}

func (s *DB) loadUser(ctx context.Context, p *store.Principal) (*store.User, error) {
	u := &store.User{
		ID: p.ID, Username: p.Slug, Email: p.Email, DisplayName: p.DisplayName,
		Enabled: p.Enabled, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
	rows, err := s.query(ctx, `
SELECT provider, subject, password_hash FROM user_identities WHERE principal_id=?`, p.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var provider, subject string
		var hash sql.NullString
		if err := rows.Scan(&provider, &subject, &hash); err != nil {
			return nil, err
		}
		if provider == "local" {
			u.IsLocal = true
			u.PasswordHash = deref(hash)
			if u.Username == "" {
				u.Username = subject
			}
		} else if u.OIDCSubject == "" {
			u.OIDCSubject = subject
		}
	}
	return u, rows.Err()
}

func (s *DB) CreateUser(ctx context.Context, u *store.User) error {
	if u.ID == "" {
		u.ID = iam.NewUserID()
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now()
	}
	u.UpdatedAt = now()
	u.Enabled = true
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, NULL, NULL, NULL, ?, ?)`,
			u.ID, store.PrincipalUser, u.Username, u.DisplayName, nullStr(u.Email), s.enabledArg(u.Enabled),
			fmtTime(u.CreatedAt), fmtTime(u.UpdatedAt))
		if err != nil {
			return err
		}
		if u.IsLocal || u.PasswordHash != "" {
			_, err = s.txExec(ctx, tx, `
INSERT INTO user_identities (id, principal_id, provider, subject, password_hash, email, created_at, last_used_at)
VALUES (?, ?, 'local', ?, ?, ?, ?, NULL)`,
				iam.NewIdentityID(), u.ID, u.Username, nullStr(u.PasswordHash), nullStr(u.Email), fmtTime(u.CreatedAt))
			if err != nil {
				return err
			}
		}
		if u.OIDCSubject != "" {
			provider := "oidc"
			if strings.HasPrefix(u.OIDCSubject, "saml:") {
				provider = "saml"
			}
			_, err = s.txExec(ctx, tx, `
INSERT INTO user_identities (id, principal_id, provider, subject, password_hash, email, created_at, last_used_at)
VALUES (?, ?, ?, ?, NULL, ?, ?, NULL)`,
				iam.NewIdentityID(), u.ID, provider, u.OIDCSubject, nullStr(u.Email), fmtTime(u.CreatedAt))
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *DB) GetUser(ctx context.Context, id string) (*store.User, error) {
	p, err := s.GetPrincipal(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Type != store.PrincipalUser {
		return nil, store.ErrNotFound
	}
	return s.loadUser(ctx, p)
}

func (s *DB) GetUserByUsername(ctx context.Context, username string) (*store.User, error) {
	p, err := s.getPrincipalBySlug(ctx, store.PrincipalUser, username)
	if err != nil {
		return nil, err
	}
	return s.loadUser(ctx, p)
}

func (s *DB) GetUserByOIDCSubject(ctx context.Context, subject string) (*store.User, error) {
	if subject == "" {
		return nil, store.ErrNotFound
	}
	var principalID string
	err := s.queryRow(ctx, `SELECT principal_id FROM user_identities WHERE subject=? AND provider <> 'local'`, subject).Scan(&principalID)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.GetUser(ctx, principalID)
}

func (s *DB) ListUsers(ctx context.Context) ([]store.User, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=? ORDER BY slug`, store.PrincipalUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var principals []store.Principal
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		principals = append(principals, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]store.User, 0, len(principals))
	for i := range principals {
		u, err := s.loadUser(ctx, &principals[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, nil
}

func (s *DB) UpdateUser(ctx context.Context, u *store.User) error {
	u.UpdatedAt = now()
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `
UPDATE principals SET slug=?, display_name=?, email=?, enabled=?, updated_at=? WHERE id=? AND type=?`,
			u.Username, u.DisplayName, nullStr(u.Email), s.enabledArg(u.Enabled), fmtTime(u.UpdatedAt), u.ID, store.PrincipalUser)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		if !u.Enabled {
			if _, err := s.txExec(ctx, tx, `DELETE FROM sessions WHERE user_id=?`, u.ID); err != nil {
				return err
			}
			if _, err := s.txExec(ctx, tx, `UPDATE api_tokens SET revoked_at=? WHERE principal_id=? AND revoked_at IS NULL`, fmtTime(now()), u.ID); err != nil {
				return err
			}
		}
		_, err = s.txExec(ctx, tx, `UPDATE user_identities SET email=? WHERE principal_id=?`, nullStr(u.Email), u.ID)
		if err != nil {
			return err
		}
		if u.OIDCSubject != "" {
			provider := "oidc"
			if strings.HasPrefix(u.OIDCSubject, "saml:") {
				provider = "saml"
			}
			q := s.dialect.InsertIgnore("user_identities", "id, principal_id, provider, subject, password_hash, email, created_at, last_used_at",
				"?, ?, ?, ?, NULL, ?, ?, NULL", "provider, subject")
			_, err = s.txExec(ctx, tx, q, iam.NewIdentityID(), u.ID, provider, u.OIDCSubject, nullStr(u.Email), fmtTime(now()))
		}
		return err
	})
}

func (s *DB) SetUserPassword(ctx context.Context, userID, passwordHash string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE user_identities SET password_hash=? WHERE principal_id=? AND provider='local'`, passwordHash, userID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			_, err = s.txExec(ctx, tx, `
INSERT INTO user_identities (id, principal_id, provider, subject, password_hash, email, created_at, last_used_at)
SELECT ?, id, 'local', slug, ?, email, ?, NULL FROM principals WHERE id=? AND type=?`,
				iam.NewIdentityID(), passwordHash, fmtTime(now()), userID, store.PrincipalUser)
			if err != nil {
				return err
			}
		}
		_, err = s.txExec(ctx, tx, `UPDATE principals SET updated_at=? WHERE id=?`, fmtTime(now()), userID)
		return err
	})
}

func (s *DB) CreateGroup(ctx context.Context, g *store.Group) error {
	name, err := iam.NormalizePrincipalName(g.Name)
	if err != nil {
		return err
	}
	taken, err := s.slugTaken(ctx, store.PrincipalGroup, name, "")
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("group name %q is already used", name)
	}
	g.Name = name
	if g.ID == "" {
		g.ID = iam.NewGroupID()
	}
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now()
	}
	desc := g.Description
	if g.IdPMapped && desc == "" {
		desc = "Synced from IdP"
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, NULL, ?, NULL, ?, ?)`,
			g.ID, store.PrincipalGroup, g.Name, g.Name, s.enabledArg(true), nullStr(desc), fmtTime(g.CreatedAt), fmtTime(g.CreatedAt))
		return err
	})
}

func (s *DB) groupFromPrincipal(ctx context.Context, p *store.Principal) (*store.Group, error) {
	g := &store.Group{ID: p.ID, Name: p.Slug, Description: p.Description, CreatedAt: p.CreatedAt}
	var n int
	_ = s.queryRow(ctx, `SELECT COUNT(1) FROM principal_edges WHERE inherits_from_id=? AND source=?`, p.ID, store.EdgeSourceIdP).Scan(&n)
	g.IdPMapped = n > 0 || p.Description == "Synced from IdP"
	return g, nil
}

func (s *DB) GetGroup(ctx context.Context, id string) (*store.Group, error) {
	p, err := s.GetPrincipal(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Type != store.PrincipalGroup {
		return nil, store.ErrNotFound
	}
	return s.groupFromPrincipal(ctx, p)
}

func (s *DB) GetGroupByName(ctx context.Context, name string) (*store.Group, error) {
	if normalized, err := iam.NormalizePrincipalName(name); err == nil {
		name = normalized
	} else {
		name = strings.TrimSpace(name)
	}
	p, err := s.findPrincipalByFoldedSlug(ctx, store.PrincipalGroup, name)
	if err != nil {
		return nil, err
	}
	return s.groupFromPrincipal(ctx, p)
}

func (s *DB) ListGroups(ctx context.Context) ([]store.Group, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=? ORDER BY slug`, store.PrincipalGroup)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var principals []store.Principal
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		principals = append(principals, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = rows.Close()
	var out []store.Group
	for i := range principals {
		g, err := s.groupFromPrincipal(ctx, &principals[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *g)
	}
	return out, nil
}

func (s *DB) UpdateGroup(ctx context.Context, g *store.Group) error {
	existing, err := s.GetGroup(ctx, g.ID)
	if err != nil {
		return err
	}
	if g.Name != existing.Name {
		name, err := iam.NormalizePrincipalName(g.Name)
		if err != nil {
			return err
		}
		taken, err := s.slugTaken(ctx, store.PrincipalGroup, name, g.ID)
		if err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("group name %q is already used", name)
		}
		g.Name = name
	}
	desc := g.Description
	if g.IdPMapped && desc == "" {
		desc = "Synced from IdP"
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE principals SET slug=?, display_name=?, description=?, updated_at=? WHERE id=? AND type=?`,
			g.Name, g.Name, nullStr(desc), fmtTime(now()), g.ID, store.PrincipalGroup)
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
		_, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE id=? AND type=?`, id, store.PrincipalGroup)
		return err
	})
}

func (s *DB) DeleteUser(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE id=? AND type=?`, id, store.PrincipalUser)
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

func (s *DB) AddUserToGroup(ctx context.Context, userID, groupID string) error {
	source := store.EdgeSourceManual
	if g, err := s.GetGroup(ctx, groupID); err == nil && g.IdPMapped {
		source = store.EdgeSourceIdP
	}
	return s.CreatePrincipalEdge(ctx, &store.PrincipalEdge{
		ID: iam.NewEdgeID(), SubjectID: userID, InheritsFromID: groupID, Source: source,
	})
}

func (s *DB) RemoveUserFromGroup(ctx context.Context, userID, groupID string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM principal_edges WHERE subject_id=? AND inherits_from_id=?`, userID, groupID)
		return err
	})
}

func (s *DB) ListUserGroups(ctx context.Context, userID string) ([]store.Group, error) {
	rows, err := s.query(ctx, `
SELECT p.id, p.type, p.slug, p.display_name, p.email, p.enabled, p.managed_by, p.description, p.last_login_at, p.created_at, p.updated_at
FROM principals p JOIN principal_edges e ON e.inherits_from_id = p.id
WHERE e.subject_id=? AND p.type=? ORDER BY p.slug`, userID, store.PrincipalGroup)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var principals []store.Principal
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		principals = append(principals, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = rows.Close()
	var out []store.Group
	for i := range principals {
		g, err := s.groupFromPrincipal(ctx, &principals[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *g)
	}
	return out, nil
}

func (s *DB) ListGroupMembers(ctx context.Context, groupID string) ([]store.User, error) {
	rows, err := s.query(ctx, `
SELECT p.id FROM principals p JOIN principal_edges e ON e.subject_id = p.id
WHERE e.inherits_from_id=? AND p.type=? ORDER BY p.slug`, groupID, store.PrincipalUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []store.User
	for _, id := range ids {
		u, err := s.GetUser(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, nil
}

func roleSlug(r *store.Role) string {
	if r.AppID != "" {
		return r.AppID + ":" + r.Name
	}
	return r.Name
}

func (s *DB) roleFromPrincipal(p *store.Principal) store.Role {
	name := p.Slug
	if p.ManagedBy != "" {
		name = strings.TrimPrefix(p.Slug, p.ManagedBy+":")
	}
	builtIn := iam.IsBuiltInManagedBy(p.ManagedBy)
	appID := p.ManagedBy
	if builtIn {
		appID = ""
	}
	return store.Role{
		ID: p.ID, Name: name, Label: p.DisplayName, Description: p.Description,
		AppID: appID, ManagedBy: p.ManagedBy, Slug: p.Slug,
		IsPreset: p.ManagedBy != "" && !builtIn, BuiltIn: builtIn,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func (s *DB) CreateRole(ctx context.Context, r *store.Role) error {
	if r.AppID != "" || r.ManagedBy != "" {
		return store.ImmutableRoleError{AppID: firstNonEmpty(r.ManagedBy, r.AppID), Action: "create"}
	}
	name, err := iam.NormalizeCustomRoleName(r.Name)
	if err != nil {
		return err
	}
	if iam.IsReservedRoleName(name) || iam.IsReservedRoleName(r.Label) {
		return fmt.Errorf("role name %q is reserved for a built-in system role", name)
	}
	appIDs, err := s.dockedAppIDs(ctx)
	if err != nil {
		return err
	}
	if prefix, used := iam.CustomRoleUsesAppPrefix(name, appIDs); used {
		return fmt.Errorf("custom role name cannot use the reserved %s: prefix", prefix)
	}
	taken, err := s.slugTaken(ctx, store.PrincipalRole, name, "")
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("role name %q is already used", name)
	}
	if strings.TrimSpace(r.Label) != "" {
		label, err := iam.NormalizePrincipalName(r.Label)
		if err != nil {
			return fmt.Errorf("role label: %w", err)
		}
		r.Label = label
	}
	r.Name = name
	if r.ID == "" {
		r.ID = iam.NewRoleID()
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now()
	}
	r.UpdatedAt = now()
	label := r.Label
	if label == "" {
		label = r.Name
	}
	r.Slug = r.Name
	r.ManagedBy = ""
	r.AppID = ""
	r.IsPreset = false
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, NULL, ?, NULL, ?, ?)`,
			r.ID, store.PrincipalRole, r.Name, label, s.enabledArg(true), nullStr(r.Description),
			fmtTime(r.CreatedAt), fmtTime(r.UpdatedAt))
		return err
	})
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func (s *DB) GetRole(ctx context.Context, id string) (*store.Role, error) {
	p, err := s.GetPrincipal(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Type != store.PrincipalRole {
		return nil, store.ErrNotFound
	}
	r := s.roleFromPrincipal(p)
	return &r, nil
}

func (s *DB) ListRoles(ctx context.Context) ([]store.Role, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=? ORDER BY slug`, store.PrincipalRole)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Role
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s.roleFromPrincipal(p))
	}
	return out, rows.Err()
}

func (s *DB) UpdateRole(ctx context.Context, r *store.Role) error {
	existing, err := s.GetRole(ctx, r.ID)
	if err != nil {
		return err
	}
	if iam.IsBuiltInManagedBy(existing.ManagedBy) {
		return store.BuiltInRoleError{Name: existing.Label, Action: "rename or edit"}
	}
	if existing.ManagedBy != "" {
		return store.ImmutableRoleError{AppID: existing.ManagedBy, Action: "edit"}
	}
	name := r.Name
	if strings.TrimSpace(name) == "" {
		name = existing.Name
	}
	if name != existing.Name {
		normalized, err := iam.NormalizeCustomRoleName(name)
		if err != nil {
			return err
		}
		name = normalized
		if iam.IsReservedRoleName(name) {
			return fmt.Errorf("role name %q is reserved for a built-in system role", name)
		}
		appIDs, err := s.dockedAppIDs(ctx)
		if err != nil {
			return err
		}
		if prefix, used := iam.CustomRoleUsesAppPrefix(name, appIDs); used {
			return fmt.Errorf("custom role name cannot use the reserved %s: prefix", prefix)
		}
		taken, err := s.slugTaken(ctx, store.PrincipalRole, name, r.ID)
		if err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("role name %q is already used", name)
		}
	}
	if r.Label != existing.Label && strings.TrimSpace(r.Label) != "" {
		if iam.IsReservedRoleName(r.Label) {
			return fmt.Errorf("role name %q is reserved for a built-in system role", r.Label)
		}
		label, err := iam.NormalizePrincipalName(r.Label)
		if err != nil {
			return fmt.Errorf("role label: %w", err)
		}
		r.Label = label
	}
	r.Name = name
	r.UpdatedAt = now()
	label := r.Label
	if label == "" {
		label = r.Name
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE principals SET slug=?, display_name=?, description=?, updated_at=? WHERE id=? AND type=? AND (managed_by IS NULL OR managed_by='')`,
			r.Name, label, nullStr(r.Description), fmtTime(r.UpdatedAt), r.ID, store.PrincipalRole)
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
	existing, err := s.GetRole(ctx, id)
	if err != nil {
		return err
	}
	if iam.IsBuiltInManagedBy(existing.ManagedBy) {
		return store.BuiltInRoleError{Name: existing.Label, Action: "delete"}
	}
	if existing.ManagedBy != "" {
		return store.ImmutableRoleError{AppID: existing.ManagedBy, Action: "delete"}
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE id=? AND type=? AND (managed_by IS NULL OR managed_by='')`, id, store.PrincipalRole)
		return err
	})
}

func (s *DB) AssignRole(ctx context.Context, principalType, principalID, roleID string) error {
	_ = principalType
	return s.CreatePrincipalEdge(ctx, &store.PrincipalEdge{
		ID: iam.NewEdgeID(), SubjectID: principalID, InheritsFromID: roleID, Source: store.EdgeSourceManual,
	})
}

func (s *DB) UnassignRole(ctx context.Context, principalType, principalID, roleID string) error {
	_ = principalType
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM principal_edges WHERE subject_id=? AND inherits_from_id=?`, principalID, roleID)
		return err
	})
}

func (s *DB) ListPrincipalRoles(ctx context.Context, principalType, principalID string) ([]store.Role, error) {
	_ = principalType
	rows, err := s.query(ctx, `
SELECT p.id, p.type, p.slug, p.display_name, p.email, p.enabled, p.managed_by, p.description, p.last_login_at, p.created_at, p.updated_at
FROM principals p JOIN principal_edges e ON e.inherits_from_id = p.id
WHERE e.subject_id=? AND p.type=? ORDER BY p.slug`, principalID, store.PrincipalRole)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Role
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s.roleFromPrincipal(p))
	}
	return out, rows.Err()
}

func (s *DB) ListRoleAssignees(ctx context.Context, roleID string) ([]store.RoleAssignment, error) {
	rows, err := s.query(ctx, `
SELECT p.type, e.subject_id, e.inherits_from_id
FROM principal_edges e JOIN principals p ON p.id = e.subject_id
WHERE e.inherits_from_id=?`, roleID)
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
	return s.CreatePrincipalEdge(ctx, &store.PrincipalEdge{
		ID: iam.NewEdgeID(), SubjectID: parentRoleID, InheritsFromID: childRoleID, Source: store.EdgeSourceManual,
	})
}

func (s *DB) RemoveRoleNesting(ctx context.Context, parentRoleID, childRoleID string) error {
	if err := s.rejectBuiltInEdge(ctx, parentRoleID, childRoleID); err != nil {
		return err
	}
	if err := s.rejectManagedSubject(ctx, parentRoleID, "edit inheritance of"); err != nil {
		return err
	}
	return s.DeletePrincipalEdge(ctx, parentRoleID, childRoleID, "")
}

func (s *DB) ListPrincipalEdges(ctx context.Context) ([]store.PrincipalEdge, error) {
	rows, err := s.query(ctx, `
SELECT id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at FROM principal_edges`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.PrincipalEdge
	for rows.Next() {
		var e store.PrincipalEdge
		var exp, createdBy, note sql.NullString
		var created string
		if err := rows.Scan(&e.ID, &e.SubjectID, &e.InheritsFromID, &e.Source, &exp, &createdBy, &note, &created); err != nil {
			return nil, err
		}
		e.ExpiresAt = parseTimePtr(exp)
		e.CreatedBy = deref(createdBy)
		e.Note = deref(note)
		e.CreatedAt = parseTime(created)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *DB) wouldCycle(ctx context.Context, subjectID, inheritsFromID string) (bool, error) {
	if subjectID == inheritsFromID {
		return true, nil
	}
	edges, err := s.ListPrincipalEdges(ctx)
	if err != nil {
		return false, err
	}
	adj := map[string][]string{}
	nowTs := now()
	for _, e := range edges {
		if e.ExpiresAt != nil && !e.ExpiresAt.After(nowTs) {
			continue
		}
		adj[e.SubjectID] = append(adj[e.SubjectID], e.InheritsFromID)
	}
	seen := map[string]bool{}
	var walk func(string) bool
	walk = func(id string) bool {
		if id == subjectID {
			return true
		}
		if seen[id] {
			return false
		}
		seen[id] = true
		for _, next := range adj[id] {
			if walk(next) {
				return true
			}
		}
		return false
	}
	return walk(inheritsFromID), nil
}

func (s *DB) CreatePrincipalEdge(ctx context.Context, e *store.PrincipalEdge) error {
	if e.Source == "" {
		e.Source = store.EdgeSourceManual
	}
	if e.CreatedAt.IsZero() {
		e.CreatedAt = now()
	}
	if e.ID == "" {
		e.ID = iam.NewEdgeID()
	}
	if err := s.ensurePrincipalExists(ctx, e.SubjectID); err != nil {
		return err
	}
	if err := s.rejectBuiltInEdge(ctx, e.SubjectID, e.InheritsFromID); err != nil {
		return err
	}
	if err := s.rejectManagedSubject(ctx, e.SubjectID, "edit inheritance of"); err != nil {
		return err
	}
	cycle, err := s.wouldCycle(ctx, e.SubjectID, e.InheritsFromID)
	if err != nil {
		return err
	}
	if cycle {
		return store.ErrCycle
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		q := s.dialect.InsertIgnore("principal_edges",
			"id, subject_id, inherits_from_id, source, expires_at, created_by, note, created_at",
			"?, ?, ?, ?, ?, ?, ?, ?", "subject_id, inherits_from_id, source")
		var exp any
		if e.ExpiresAt != nil {
			exp = fmtTime(*e.ExpiresAt)
		}
		_, err := s.txExec(ctx, tx, q, e.ID, e.SubjectID, e.InheritsFromID, e.Source, exp, nullStr(e.CreatedBy), nullStr(e.Note), fmtTime(e.CreatedAt))
		return err
	})
}

func (s *DB) rejectManagedSubject(ctx context.Context, principalID, action string) error {
	p, err := s.GetPrincipal(ctx, principalID)
	if err == store.ErrNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	// Built-in roles may inherit other roles; app-provided roles stay immutable.
	if p.Type == store.PrincipalRole && p.ManagedBy != "" && !iam.IsBuiltInManagedBy(p.ManagedBy) {
		return store.ImmutableRoleError{AppID: p.ManagedBy, Action: action}
	}
	return nil
}

func (s *DB) rejectManagedGrantPrincipal(ctx context.Context, principalID, action string) error {
	p, err := s.GetPrincipal(ctx, principalID)
	if err == store.ErrNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	// Built-in roles accept grants; only app-provided roles are grant-immutable.
	if p.Type == store.PrincipalRole && p.ManagedBy != "" && !iam.IsBuiltInManagedBy(p.ManagedBy) {
		return store.ImmutableRoleError{AppID: p.ManagedBy, Action: action}
	}
	return nil
}

func (s *DB) rejectBuiltInEdge(ctx context.Context, subjectID, inheritsFromID string) error {
	if err := s.rejectIfBuiltIn(ctx, inheritsFromID, "assign or inherit"); err != nil {
		return err
	}
	target, err := s.GetPrincipal(ctx, inheritsFromID)
	if err != nil && err != store.ErrNotFound {
		return err
	}
	subject, subErr := s.GetPrincipal(ctx, subjectID)
	if subErr != nil && subErr != store.ErrNotFound {
		return subErr
	}
	if target != nil && iam.IsAssignableBuiltInPrincipal(*target) && subject != nil && subject.Type == store.PrincipalRole {
		return store.BuiltInRoleError{Name: firstNonEmpty(target.DisplayName, target.Slug), Action: "inherit"}
	}
	if subject == nil || !iam.IsBuiltInPrincipal(*subject) {
		return nil
	}
	if iam.IsAssignableBuiltInPrincipal(*subject) {
		return store.BuiltInRoleError{Name: firstNonEmpty(subject.DisplayName, subject.Slug), Action: "edit inheritance of"}
	}
	if target == nil {
		return nil
	}
	if target.Type != store.PrincipalRole {
		return store.BuiltInRoleError{Name: firstNonEmpty(subject.DisplayName, subject.Slug), Action: "inherit a non-role principal"}
	}
	return nil
}

func (s *DB) rejectIfBuiltIn(ctx context.Context, principalID, action string) error {
	p, err := s.GetPrincipal(ctx, principalID)
	if err == store.ErrNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if iam.IsComputedBuiltInPrincipal(*p) {
		return store.BuiltInRoleError{Name: firstNonEmpty(p.DisplayName, p.Slug), Action: action}
	}
	return nil
}

func (s *DB) rejectImmutableBuiltInGrant(ctx context.Context, principalID, action string) error {
	p, err := s.GetPrincipal(ctx, principalID)
	if err == store.ErrNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if iam.IsImmutableGrantPrincipal(*p) {
		return store.BuiltInRoleError{Name: firstNonEmpty(p.DisplayName, p.Slug), Action: action}
	}
	return nil
}

func (s *DB) DeletePrincipalEdge(ctx context.Context, subjectID, inheritsFromID, source string) error {
	if err := s.rejectBuiltInEdge(ctx, subjectID, inheritsFromID); err != nil {
		return err
	}
	if err := s.rejectManagedSubject(ctx, subjectID, "edit inheritance of"); err != nil {
		return err
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		if source == "" {
			_, err := s.txExec(ctx, tx, `DELETE FROM principal_edges WHERE subject_id=? AND inherits_from_id=?`, subjectID, inheritsFromID)
			return err
		}
		_, err := s.txExec(ctx, tx, `DELETE FROM principal_edges WHERE subject_id=? AND inherits_from_id=? AND source=?`, subjectID, inheritsFromID, source)
		return err
	})
}

func fillGrantDerived(g *store.Grant) {
	g.Category, g.AppID, _ = iam.SplitPath(g.Path)
}

func (s *DB) CreateGrant(ctx context.Context, g *store.Grant) error {
	if g.ID == "" {
		g.ID = iam.NewGrantID()
	}
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now()
	}
	path := strings.TrimSpace(g.Path)
	if g.AppID != "" || g.Category != "" {
		if composed := iam.ComposePath(g.AppID, g.Category, g.Path); composed != "" {
			path = composed
		}
	}
	if err := iam.ValidateResolvedPath(path); err != nil {
		return err
	}
	g.Path = path
	if g.PrincipalID == "" {
		return fmt.Errorf("principal_id required")
	}
	if err := s.ensurePrincipalExists(ctx, g.PrincipalID); err != nil {
		return err
	}
	p, err := s.GetPrincipal(ctx, g.PrincipalID)
	if err != nil {
		return err
	}
	if g.PrincipalType != "" && normalizePrincipalType(g.PrincipalType) != p.Type {
		return fmt.Errorf("principal_type does not match principal")
	}
	g.PrincipalType = p.Type
	if err := s.rejectManagedGrantPrincipal(ctx, g.PrincipalID, "add grants to"); err != nil {
		return err
	}
	if err := s.rejectImmutableBuiltInGrant(ctx, g.PrincipalID, "change grants on"); err != nil {
		return err
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		var exp any
		if g.ExpiresAt != nil {
			exp = fmtTime(*g.ExpiresAt)
		}
		_, err := s.txExec(ctx, tx, `
INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
			g.ID, g.PrincipalID, g.Path, exp, nullStr(g.CreatedBy), nullStr(g.Note), fmtTime(g.CreatedAt))
		if err != nil {
			return err
		}
		fillGrantDerived(g)
		return nil
	})
}

func (s *DB) GetGrant(ctx context.Context, id string) (*store.Grant, error) {
	var g store.Grant
	var exp, createdBy, note sql.NullString
	var created string
	err := s.queryRow(ctx, `
SELECT g.id, g.principal_id, g.path, g.expires_at, g.created_by, g.note, g.created_at, p.type
FROM grants g JOIN principals p ON p.id = g.principal_id WHERE g.id=?`, id).
		Scan(&g.ID, &g.PrincipalID, &g.Path, &exp, &createdBy, &note, &created, &g.PrincipalType)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	g.ExpiresAt = parseTimePtr(exp)
	g.CreatedBy = deref(createdBy)
	g.Note = deref(note)
	g.CreatedAt = parseTime(created)
	fillGrantDerived(&g)
	return &g, nil
}

func (s *DB) DeleteGrant(ctx context.Context, id string) error {
	g, err := s.GetGrant(ctx, id)
	if err != nil {
		return err
	}
	if err := s.rejectManagedGrantPrincipal(ctx, g.PrincipalID, "remove grants from"); err != nil {
		return err
	}
	if err := s.rejectImmutableBuiltInGrant(ctx, g.PrincipalID, "change grants on"); err != nil {
		return err
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM grants WHERE id=?`, id)
		return err
	})
}

func (s *DB) ListAllGrants(ctx context.Context) ([]store.Grant, error) {
	return s.ListGrants(ctx, store.GrantFilter{})
}

func (s *DB) ListGrants(ctx context.Context, filter store.GrantFilter) ([]store.Grant, error) {
	q := `
SELECT g.id, g.principal_id, g.path, g.expires_at, g.created_by, g.note, g.created_at, p.type
FROM grants g JOIN principals p ON p.id = g.principal_id WHERE 1=1`
	var args []any
	if filter.PrincipalID != "" {
		q += ` AND g.principal_id=?`
		args = append(args, filter.PrincipalID)
	}
	if filter.PrincipalType != "" {
		q += ` AND p.type=?`
		args = append(args, normalizePrincipalType(filter.PrincipalType))
	}
	if filter.Path != "" {
		q += ` AND g.path=?`
		args = append(args, filter.Path)
	}
	q += ` ORDER BY g.path`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Grant
	for rows.Next() {
		var g store.Grant
		var exp, createdBy, note sql.NullString
		var created string
		if err := rows.Scan(&g.ID, &g.PrincipalID, &g.Path, &exp, &createdBy, &note, &created, &g.PrincipalType); err != nil {
			return nil, err
		}
		g.ExpiresAt = parseTimePtr(exp)
		g.CreatedBy = deref(createdBy)
		g.Note = deref(note)
		g.CreatedAt = parseTime(created)
		fillGrantDerived(&g)
		if filter.AppID != "" && g.AppID != filter.AppID && g.AppID != "*" {
			continue
		}
		if filter.Category != "" && g.Category != filter.Category && g.Category != "*" {
			continue
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *DB) ListPrincipalGrants(ctx context.Context, principalType, principalID string) ([]store.Grant, error) {
	return s.ListGrants(ctx, store.GrantFilter{PrincipalType: principalType, PrincipalID: principalID})
}

func (s *DB) CreateServiceAccount(ctx context.Context, sa *store.ServiceAccount) error {
	if sa.ID == "" {
		sa.ID = iam.NewServiceAccountID()
	}
	if sa.CreatedAt.IsZero() {
		sa.CreatedAt = now()
	}
	sa.Enabled = true
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, NULL, ?, NULL, ?, ?)`,
			sa.ID, store.PrincipalService, sa.Name, sa.Name, s.enabledArg(sa.Enabled), nullStr(sa.Description),
			fmtTime(sa.CreatedAt), fmtTime(sa.CreatedAt))
		return err
	})
}

func (s *DB) GetServiceAccount(ctx context.Context, id string) (*store.ServiceAccount, error) {
	p, err := s.GetPrincipal(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Type != store.PrincipalService {
		return nil, store.ErrNotFound
	}
	return &store.ServiceAccount{
		ID: p.ID, Name: p.Slug, Description: p.Description,
		Enabled: p.Enabled, CreatedAt: p.CreatedAt,
	}, nil
}

func (s *DB) ListServiceAccounts(ctx context.Context) ([]store.ServiceAccount, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=? ORDER BY slug`, store.PrincipalService)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.ServiceAccount
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, store.ServiceAccount{
			ID: p.ID, Name: p.Slug, Description: p.Description,
			Enabled: p.Enabled, CreatedAt: p.CreatedAt,
		})
	}
	return out, rows.Err()
}

func (s *DB) DeleteServiceAccount(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE id=? AND type=?`, id, store.PrincipalService)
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

func (s *DB) UpdateServiceAccount(ctx context.Context, sa *store.ServiceAccount) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE principals SET slug=?, display_name=?, description=?, enabled=?, updated_at=? WHERE id=? AND type=?`,
			sa.Name, sa.Name, nullStr(sa.Description), s.enabledArg(sa.Enabled), fmtTime(now()), sa.ID, store.PrincipalService)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		if !sa.Enabled {
			_, err = s.txExec(ctx, tx, `UPDATE api_tokens SET revoked_at=? WHERE principal_id=? AND revoked_at IS NULL`, fmtTime(now()), sa.ID)
		}
		return err
	})
}

func appRoleSlug(appID, roleSlug string) string {
	return appID + ":" + roleSlug
}

func (s *DB) txQuery(ctx context.Context, tx *sqlx.Tx, query string, args ...any) (*sql.Rows, error) {
	return tx.QueryContext(ctx, s.rebind(query), args...)
}

// SyncAppRoles upserts app-provided roles for appID and removes undeclared ones.
func (s *DB) SyncAppRoles(ctx context.Context, appID string, roles []store.AppProvidedRole) (bool, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return false, fmt.Errorf("app id required")
	}
	wanted := map[string]store.AppProvidedRole{}
	for _, r := range roles {
		roleID := strings.TrimSpace(r.Slug)
		if roleID == "" || strings.TrimSpace(r.Name) == "" {
			return false, fmt.Errorf("app-provided role requires slug and name")
		}
		if err := slug.Validate(roleID); err != nil {
			return false, fmt.Errorf("app-provided role id %q %s", roleID, err.Error())
		}
		normalizedName, err := iam.NormalizePrincipalName(r.Name)
		if err != nil {
			return false, fmt.Errorf("app-provided role name %q: %w", r.Name, err)
		}
		r.Name = normalizedName
		if _, dup := wanted[roleID]; dup {
			return false, fmt.Errorf("duplicate app-provided role slug %q", roleID)
		}
		perms := make([]string, 0, len(r.Permissions))
		seenPerm := map[string]bool{}
		for _, p := range r.Permissions {
			p = strings.TrimSpace(p)
			if err := iam.ValidateResolvedPath(p); err != nil {
				return false, err
			}
			if seenPerm[p] {
				continue
			}
			seenPerm[p] = true
			perms = append(perms, p)
		}
		r.Slug = roleID
		r.Permissions = perms
		wanted[roleID] = r
	}

	changed := false
	err := s.withTx(ctx, func(tx *sqlx.Tx) error {
		existing, err := s.listManagedRolesTx(ctx, tx, appID)
		if err != nil {
			return err
		}
		bySlug := map[string]store.Principal{}
		for _, p := range existing {
			roleSlug := strings.TrimPrefix(p.Slug, appID+":")
			bySlug[roleSlug] = p
		}

		for slug, decl := range wanted {
			canon := appRoleSlug(appID, slug)
			cur, ok := bySlug[slug]
			if !ok {
				id := iam.NewRoleID()
				ts := fmtTime(now())
				if _, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, ?, ?, NULL, ?, ?)`,
					id, store.PrincipalRole, canon, decl.Name, s.enabledArg(true), appID, nullStr(decl.Description), ts, ts); err != nil {
					return err
				}
				if err := s.replaceRoleGrantsTx(ctx, tx, id, decl.Permissions); err != nil {
					return err
				}
				changed = true
				continue
			}
			if cur.DisplayName != decl.Name || cur.Description != decl.Description || cur.Slug != canon {
				if _, err := s.txExec(ctx, tx, `
UPDATE principals SET slug=?, display_name=?, description=?, managed_by=?, updated_at=? WHERE id=?`,
					canon, decl.Name, nullStr(decl.Description), appID, fmtTime(now()), cur.ID); err != nil {
					return err
				}
				changed = true
			}
			same, err := s.roleGrantsMatchTx(ctx, tx, cur.ID, decl.Permissions)
			if err != nil {
				return err
			}
			if !same {
				if err := s.replaceRoleGrantsTx(ctx, tx, cur.ID, decl.Permissions); err != nil {
					return err
				}
				changed = true
			}
		}

		for slug, cur := range bySlug {
			if _, keep := wanted[slug]; keep {
				continue
			}
			if _, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE id=? AND type=? AND managed_by=?`, cur.ID, store.PrincipalRole, appID); err != nil {
				return err
			}
			changed = true
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if changed {
		if err := s.bumpPolicy(ctx, s.db); err != nil {
			return true, err
		}
	}
	return changed, nil
}

func (s *DB) listManagedRolesTx(ctx context.Context, tx *sqlx.Tx, appID string) ([]store.Principal, error) {
	rows, err := s.txQuery(ctx, tx, `
SELECT id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=? AND managed_by=?`, store.PrincipalRole, appID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Principal
	for rows.Next() {
		p, err := scanPrincipalRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *DB) roleGrantsMatchTx(ctx context.Context, tx *sqlx.Tx, roleID string, want []string) (bool, error) {
	rows, err := s.txQuery(ctx, tx, `SELECT path FROM grants WHERE principal_id=?`, roleID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return false, err
		}
		have[path] = true
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	if len(have) != len(want) {
		return false, nil
	}
	for _, p := range want {
		if !have[p] {
			return false, nil
		}
	}
	return true, nil
}

func (s *DB) replaceRoleGrantsTx(ctx context.Context, tx *sqlx.Tx, roleID string, paths []string) error {
	if _, err := s.txExec(ctx, tx, `DELETE FROM grants WHERE principal_id=?`, roleID); err != nil {
		return err
	}
	ts := fmtTime(now())
	for _, path := range paths {
		if _, err := s.txExec(ctx, tx, `
INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
VALUES (?, ?, ?, NULL, NULL, NULL, ?)`, iam.NewGrantID(), roleID, path, ts); err != nil {
			return err
		}
	}
	return nil
}
