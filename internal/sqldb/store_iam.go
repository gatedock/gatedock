package sqldb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/gatedock/gatedock/internal/iam"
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

func principalStatus(disabled bool) string {
	if disabled {
		return store.PrincipalDisabled
	}
	return store.PrincipalActive
}

func (s *DB) GetPrincipal(ctx context.Context, id string) (*store.Principal, error) {
	return s.scanPrincipal(s.queryRow(ctx, `
SELECT id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE id=?`, id))
}

func (s *DB) ListPrincipals(ctx context.Context) ([]store.Principal, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at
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
	var created, updated string
	if err := row.Scan(&p.ID, &p.Type, &p.Slug, &p.DisplayName, &email, &p.Status, &managed, &desc, &last, &created, &updated); err != nil {
		return nil, err
	}
	p.Email = deref(email)
	p.ManagedBy = deref(managed)
	p.Description = deref(desc)
	p.LastLoginAt = parseTimePtr(last)
	p.CreatedAt = parseTime(created)
	p.UpdatedAt = parseTime(updated)
	return &p, nil
}

func (s *DB) getPrincipalBySlug(ctx context.Context, typ, slug string) (*store.Principal, error) {
	return s.scanPrincipal(s.queryRow(ctx, `
SELECT id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at
FROM principals WHERE type=? AND slug=?`, typ, slug))
}

func (s *DB) loadUser(ctx context.Context, p *store.Principal) (*store.User, error) {
	u := &store.User{
		ID: p.ID, Username: p.Slug, Email: p.Email, DisplayName: p.DisplayName,
		Disabled: p.Status == store.PrincipalDisabled, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, NULL, NULL, NULL, ?, ?)`,
			u.ID, store.PrincipalUser, u.Username, u.DisplayName, nullStr(u.Email), principalStatus(u.Disabled),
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
SELECT id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at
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
UPDATE principals SET slug=?, display_name=?, email=?, status=?, updated_at=? WHERE id=? AND type=?`,
			u.Username, u.DisplayName, nullStr(u.Email), principalStatus(u.Disabled), fmtTime(u.UpdatedAt), u.ID, store.PrincipalUser)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		if u.Disabled {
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
INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, NULL, ?, NULL, ?, ?)`,
			g.ID, store.PrincipalGroup, g.Name, g.Name, store.PrincipalActive, nullStr(desc), fmtTime(g.CreatedAt), fmtTime(g.CreatedAt))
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
	p, err := s.getPrincipalBySlug(ctx, store.PrincipalGroup, name)
	if err != nil {
		return nil, err
	}
	return s.groupFromPrincipal(ctx, p)
}

func (s *DB) ListGroups(ctx context.Context) ([]store.Group, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at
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
SELECT p.id, p.type, p.slug, p.display_name, p.email, p.status, p.managed_by, p.description, p.last_login_at, p.created_at, p.updated_at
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
	return store.Role{
		ID: p.ID, Name: name, Label: p.DisplayName, Description: p.Description,
		AppID: p.ManagedBy, IsPreset: p.ManagedBy != "", CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func (s *DB) CreateRole(ctx context.Context, r *store.Role) error {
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, ?, ?, NULL, ?, ?)`,
			r.ID, store.PrincipalRole, roleSlug(r), label, store.PrincipalActive, nullStr(r.AppID), nullStr(r.Description),
			fmtTime(r.CreatedAt), fmtTime(r.UpdatedAt))
		return err
	})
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
SELECT id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at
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
	r.UpdatedAt = now()
	label := r.Label
	if label == "" {
		label = r.Name
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE principals SET slug=?, display_name=?, description=?, updated_at=? WHERE id=? AND type=?`,
			roleSlug(r), label, nullStr(r.Description), fmtTime(r.UpdatedAt), r.ID, store.PrincipalRole)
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
		_, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE id=? AND type=?`, id, store.PrincipalRole)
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
SELECT p.id, p.type, p.slug, p.display_name, p.email, p.status, p.managed_by, p.description, p.last_login_at, p.created_at, p.updated_at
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

func (s *DB) DeletePrincipalEdge(ctx context.Context, subjectID, inheritsFromID, source string) error {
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

func (s *DB) DeleteGrant(ctx context.Context, id string) error {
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
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, NULL, ?, NULL, ?, ?)`,
			sa.ID, store.PrincipalService, sa.Name, sa.Name, principalStatus(sa.Disabled), nullStr(sa.Description),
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
		Disabled: p.Status == store.PrincipalDisabled, CreatedAt: p.CreatedAt,
	}, nil
}

func (s *DB) ListServiceAccounts(ctx context.Context) ([]store.ServiceAccount, error) {
	rows, err := s.query(ctx, `
SELECT id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at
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
			Disabled: p.Status == store.PrincipalDisabled, CreatedAt: p.CreatedAt,
		})
	}
	return out, rows.Err()
}

func (s *DB) UpdateServiceAccount(ctx context.Context, sa *store.ServiceAccount) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE principals SET slug=?, display_name=?, description=?, status=?, updated_at=? WHERE id=? AND type=?`,
			sa.Name, sa.Name, nullStr(sa.Description), principalStatus(sa.Disabled), fmtTime(now()), sa.ID, store.PrincipalService)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		if sa.Disabled {
			_, err = s.txExec(ctx, tx, `UPDATE api_tokens SET revoked_at=? WHERE principal_id=? AND revoked_at IS NULL`, fmtTime(now()), sa.ID)
		}
		return err
	})
}
