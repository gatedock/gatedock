package sqldb

import (
	"context"
	"fmt"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// EnsureBuiltInRoles seeds Anonymous and Authenticated if missing and repairs
// their immutable identity fields. Grants on those roles are left unchanged.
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
	if !changed {
		return nil
	}
	return s.bumpPolicy(ctx, s.sqlDB)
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
			"id, type, slug, display_name, email, status, managed_by, description, last_login_at, created_at, updated_at",
			"?, ?, ?, ?, NULL, ?, ?, ?, NULL, ?, ?", "id")
		res, err := s.exec(ctx, q,
			spec.ID, store.PrincipalRole, spec.Slug, spec.Label, store.PrincipalActive, iam.ManagedBySystem, spec.Description, ts, ts)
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
		existing.Status != store.PrincipalActive
	if !needRepair {
		return false, false, nil
	}
	_, err = s.exec(ctx, `
UPDATE principals SET display_name=?, status=?, managed_by=?, description=?, updated_at=?
WHERE id=? AND type=?`,
		spec.Label, store.PrincipalActive, iam.ManagedBySystem, spec.Description, fmtTime(now()), existing.ID, store.PrincipalRole)
	if err != nil {
		return false, false, err
	}
	return false, true, nil
}
