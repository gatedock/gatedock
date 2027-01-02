package sqldb

import (
	"context"
	"fmt"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// EnsureBuiltInRoles seeds Anonymous, Authenticated, Global Administrator, and
// App Administrator if missing and repairs their immutable identity fields.
// Grants on Anonymous and Authenticated are left unchanged. Global
// Administrator always holds /*. App Administrator always holds its fixed set.
func (s *DB) EnsureBuiltInRoles(ctx context.Context) error {
	changed := false
	for _, spec := range iam.BuiltInRoles() {
		inserted, repaired, err := s.ensureBuiltInRole(ctx, spec)
		if err != nil {
			return err
		}
		if inserted || repaired {
			changed = true
		}
	}
	grantChanged, err := s.ensureGlobalAdminGrant(ctx)
	if err != nil {
		return err
	}
	appAdminChanged, err := s.ensureAppAdminGrants(ctx)
	if err != nil {
		return err
	}
	if !changed && !grantChanged && !appAdminChanged {
		return nil
	}
	return s.bumpPolicy(ctx, s.sqlDB)
}

func (s *DB) ensureGlobalAdminGrant(ctx context.Context) (bool, error) {
	role, err := s.GetRole(ctx, iam.BuiltInGlobalAdminID)
	if err == store.ErrNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	grants, err := s.ListPrincipalGrants(ctx, store.PrincipalRole, role.ID)
	if err != nil {
		return false, err
	}
	hasRoot := false
	changed := false
	for _, g := range grants {
		if g.Path == "/*" {
			hasRoot = true
			continue
		}
		if _, err := s.exec(ctx, `DELETE FROM grants WHERE id=?`, g.ID); err != nil {
			return false, err
		}
		changed = true
	}
	if hasRoot {
		return changed, nil
	}
	if _, err := s.exec(ctx, `
INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
VALUES (?, ?, ?, NULL, NULL, NULL, ?)`,
		iam.NewGrantID(), role.ID, "/*", fmtTime(now())); err != nil {
		return false, err
	}
	return true, nil
}

func (s *DB) ensureAppAdminGrants(ctx context.Context) (bool, error) {
	role, err := s.GetRole(ctx, iam.BuiltInAppAdminID)
	if err == store.ErrNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	grants, err := s.ListPrincipalGrants(ctx, store.PrincipalRole, role.ID)
	if err != nil {
		return false, err
	}
	want := map[string]bool{}
	for _, path := range iam.BuiltInAppAdminGrants() {
		want[path] = true
	}
	have := map[string]bool{}
	changed := false
	for _, g := range grants {
		if want[g.Path] {
			have[g.Path] = true
			continue
		}
		if _, err := s.exec(ctx, `DELETE FROM grants WHERE id=?`, g.ID); err != nil {
			return false, err
		}
		changed = true
	}
	for _, path := range iam.BuiltInAppAdminGrants() {
		if have[path] {
			continue
		}
		if _, err := s.exec(ctx, `
INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
VALUES (?, ?, ?, NULL, NULL, NULL, ?)`,
			iam.NewGrantID(), role.ID, path, fmtTime(now())); err != nil {
			return false, err
		}
		changed = true
	}
	return changed, nil
}

func (s *DB) ensureBuiltInRole(ctx context.Context, spec iam.BuiltInRole) (inserted, repaired bool, err error) {
	existing, err := s.getPrincipalBySlug(ctx, store.PrincipalRole, spec.Slug)
	if err != nil && err != store.ErrNotFound {
		return false, false, err
	}
	if err == store.ErrNotFound {
		if byID, idErr := s.GetPrincipal(ctx, spec.ID); idErr == nil && byID != nil {
			return false, false, fmt.Errorf("built-in role id %s is already used by %s %s", spec.ID, byID.Type, byID.Slug)
		} else if idErr != nil && idErr != store.ErrNotFound {
			return false, false, idErr
		}
		ts := fmtTime(now())
		q := s.dialect.InsertIgnore("principals",
			"id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at",
			"?, ?, ?, ?, NULL, ?, ?, ?, NULL, ?, ?", "id")
		res, err := s.exec(ctx, q,
			spec.ID, store.PrincipalRole, spec.Slug, spec.Label, s.enabledArg(true), iam.ManagedBySystem, spec.Description, ts, ts)
		if err != nil {
			return false, false, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			// Another replica inserted the same row; treat as already present.
			return false, false, nil
		}
		return true, false, nil
	}
	if existing.ManagedBy != "" && existing.ManagedBy != iam.ManagedBySystem {
		return false, false, fmt.Errorf("role slug %s is already managed by %s", spec.Slug, existing.ManagedBy)
	}
	needRepair := existing.ManagedBy != iam.ManagedBySystem ||
		existing.DisplayName != spec.Label ||
		existing.Description != spec.Description ||
		!existing.Enabled
	if !needRepair {
		return false, false, nil
	}
	_, err = s.exec(ctx, `
UPDATE principals SET display_name=?, enabled=?, managed_by=?, description=?, updated_at=?
WHERE id=? AND type=?`,
		spec.Label, s.enabledArg(true), iam.ManagedBySystem, spec.Description, fmtTime(now()), existing.ID, store.PrincipalRole)
	if err != nil {
		return false, false, err
	}
	return false, true, nil
}
