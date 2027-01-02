package iam

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/gatedock/gatedock/internal/store"
)

// PermissionReason explains one way a principal holds a permission.
type PermissionReason struct {
	Kind      string       `json:"kind"`
	Kinds     []string     `json:"kinds"`
	Summary   string       `json:"summary"`
	GrantPath string       `json:"grant_path"`
	GrantID   string       `json:"grant_id,omitempty"`
	Chain     []ExplainHop `json:"chain"`
}

// PermissionHolder is one principal that Explain says holds a permission.
type PermissionHolder struct {
	PrincipalType string             `json:"principal_type"`
	PrincipalID   string             `json:"principal_id"`
	Name          string             `json:"name"`
	DisplayName   string             `json:"display_name"`
	Reasons       []PermissionReason `json:"reasons"`
}

// PrincipalsWithPermission lists Users, Groups, Roles, and Service Accounts
// that hold path. Evaluation reuses PolicySnapshot.Explain.
func (s *Service) PrincipalsWithPermission(ctx context.Context, path string) ([]PermissionHolder, error) {
	path = normalizePath(path)
	snap := s.snapshot(ctx)
	if snap == nil {
		return nil, store.ErrNotFound
	}
	out := make([]PermissionHolder, 0)
	for _, p := range snap.Principals {
		if !p.Enabled {
			continue
		}
		ex := snap.Explain(p.ID, path)
		if !ex.Allowed || len(ex.Chains) == 0 {
			continue
		}
		holder := PermissionHolder{
			PrincipalType: p.Type,
			PrincipalID:   p.ID,
			Name:          p.Slug,
			DisplayName:   p.DisplayName,
			Reasons:       reasonsFromExplain(ex, path),
		}
		if holder.DisplayName == "" {
			holder.DisplayName = p.Slug
		}
		out = append(out, holder)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PrincipalType != out[j].PrincipalType {
			return principalTypeOrder(out[i].PrincipalType) < principalTypeOrder(out[j].PrincipalType)
		}
		return strings.ToLower(out[i].DisplayName) < strings.ToLower(out[j].DisplayName)
	})
	return out, nil
}

func principalTypeOrder(t string) int {
	switch t {
	case store.PrincipalUser:
		return 0
	case store.PrincipalGroup:
		return 1
	case store.PrincipalRole:
		return 2
	case store.PrincipalService:
		return 3
	case store.PrincipalApp:
		return 4
	default:
		return 9
	}
}

func reasonsFromExplain(ex ExplainResult, requested string) []PermissionReason {
	seen := map[string]bool{}
	var reasons []PermissionReason
	for _, chain := range ex.Chains {
		if len(chain) < 2 {
			continue
		}
		grant := chain[len(chain)-1]
		grantPath := grant.Slug
		if grantPath == "" {
			grantPath = grant.DisplayName
		}
		key := grant.PrincipalID + "|" + grantPath + "|" + chainKey(chain)
		if seen[key] {
			continue
		}
		seen[key] = true
		kinds := reasonKinds(chain, grantPath, requested)
		reasons = append(reasons, PermissionReason{
			Kind:      primaryKind(kinds),
			Kinds:     kinds,
			Summary:   reasonSummary(chain, grantPath, requested, kinds),
			GrantPath: grantPath,
			GrantID:   grant.PrincipalID,
			Chain:     chain,
		})
	}
	return reasons
}

func chainKey(chain []ExplainHop) string {
	parts := make([]string, 0, len(chain))
	for _, h := range chain {
		parts = append(parts, h.PrincipalID)
	}
	return strings.Join(parts, ">")
}

func reasonKinds(chain []ExplainHop, grantPath, requested string) []string {
	var kinds []string
	roleHops := 0
	groupHops := 0
	// Skip the subject (index 0) and the grant hop (last).
	for i := 1; i < len(chain)-1; i++ {
		switch chain[i].Type {
		case store.PrincipalGroup:
			groupHops++
		case store.PrincipalRole:
			roleHops++
		}
	}
	if grantPath == requested {
		kinds = append(kinds, "direct")
	}
	if isWildcardGrant(grantPath) {
		kinds = append(kinds, "wildcard")
	}
	if groupHops > 0 {
		kinds = append(kinds, "group")
	}
	if roleHops > 0 {
		kinds = append(kinds, "role")
	}
	if roleHops > 1 {
		kinds = append(kinds, "inheritance")
	}
	if len(kinds) == 0 {
		kinds = append(kinds, "direct")
	}
	return kinds
}

func primaryKind(kinds []string) string {
	for _, want := range []string{"inheritance", "role", "group", "wildcard", "direct"} {
		for _, k := range kinds {
			if k == want {
				return k
			}
		}
	}
	return "direct"
}

func isWildcardGrant(path string) bool {
	return path == "/*" || path == "*" || strings.HasSuffix(path, "/*")
}

func reasonSummary(chain []ExplainHop, grantPath, requested string, kinds []string) string {
	grantLabel := "direct grant " + grantPath
	if isWildcardGrant(grantPath) {
		grantLabel = "wildcard grant " + grantPath
	}
	var via []string
	for i := 1; i < len(chain)-1; i++ {
		h := chain[i]
		name := h.DisplayName
		if name == "" {
			name = h.Slug
		}
		switch h.Type {
		case store.PrincipalGroup:
			via = append(via, "group "+name)
		case store.PrincipalRole:
			if IsBuiltInManagedBy(builtInManagedBy(h)) || isBuiltInHop(h) {
				via = append(via, "built-in role "+builtInHopLabel(h))
			} else {
				via = append(via, "role "+name)
			}
		default:
			if name != "" {
				via = append(via, name)
			}
		}
	}
	if len(via) == 0 {
		return grantLabel
	}
	prefix := strings.Join(via, " → ")
	if strings.HasPrefix(via[0], "built-in role ") {
		return fmt.Sprintf("via %s", prefix)
	}
	if containsKind(kinds, "inheritance") {
		return fmt.Sprintf("custom role inheritance %s via %s", prefix, grantLabel)
	}
	return fmt.Sprintf("%s via %s", prefix, grantLabel)
}

func isBuiltInHop(h ExplainHop) bool {
	return h.Slug == BuiltInAnonymousSlug || h.Slug == BuiltInAuthenticatedSlug || h.Slug == BuiltInGlobalAdminSlug ||
		h.Slug == BuiltInAppAdminSlug ||
		h.PrincipalID == BuiltInAnonymousID || h.PrincipalID == BuiltInAuthenticatedID || h.PrincipalID == BuiltInGlobalAdminID ||
		h.PrincipalID == BuiltInAppAdminID
}

func builtInHopLabel(h ExplainHop) string {
	if h.DisplayName != "" {
		return h.DisplayName
	}
	if h.Slug == BuiltInAuthenticatedSlug || h.PrincipalID == BuiltInAuthenticatedID {
		return BuiltInAuthenticatedLabel
	}
	if h.Slug == BuiltInGlobalAdminSlug || h.PrincipalID == BuiltInGlobalAdminID {
		return BuiltInGlobalAdminLabel
	}
	if h.Slug == BuiltInAppAdminSlug || h.PrincipalID == BuiltInAppAdminID {
		return BuiltInAppAdminLabel
	}
	return BuiltInAnonymousLabel
}

func builtInManagedBy(h ExplainHop) string {
	if isBuiltInHop(h) {
		return ManagedBySystem
	}
	return ""
}

func containsKind(kinds []string, want string) bool {
	for _, k := range kinds {
		if k == want {
			return true
		}
	}
	return false
}
