package iam

import (
	"strings"

	"github.com/gatedock/gatedock/internal/store"
)

// Built-in system roles. They always exist, start with no grants, and receive
// computed membership instead of principal_edges rows. They may inherit custom
// or app-provided roles; no principal may inherit a built-in role.
const (
	ManagedBySystem = "system"

	BuiltInAnonymousID     = "rol_system_anonymous"
	BuiltInAuthenticatedID = "rol_system_authenticated"
	BuiltInGlobalAdminID   = "rol_system_global_admin"

	BuiltInAnonymousSlug      = "system:anonymous"
	BuiltInAuthenticatedSlug  = "system:authenticated"
	BuiltInGlobalAdminSlug    = "system:global-admin"
	BuiltInAnonymousName      = "anonymous"
	BuiltInAuthenticatedName  = "authenticated"
	BuiltInGlobalAdminName    = "global-admin"
	BuiltInAnonymousLabel     = "Anonymous"
	BuiltInAuthenticatedLabel = "Authenticated"
	BuiltInGlobalAdminLabel   = "Global Administrator"

	AnonymousActorID   = "anonymous"
	AnonymousActorName = "anonymous"
)

// BuiltInRole describes one seeded system role.
type BuiltInRole struct {
	ID          string
	Slug        string
	Name        string
	Label       string
	Description string
}

// BuiltInRoles is the canonical seed list.
func BuiltInRoles() []BuiltInRole {
	return []BuiltInRole{
		{
			ID: BuiltInAnonymousID, Slug: BuiltInAnonymousSlug, Name: BuiltInAnonymousName,
			Label:       BuiltInAnonymousLabel,
			Description: "Built-in role for requests without a valid session or token. Empty by default.",
		},
		{
			ID: BuiltInAuthenticatedID, Slug: BuiltInAuthenticatedSlug, Name: BuiltInAuthenticatedName,
			Label:       BuiltInAuthenticatedLabel,
			Description: "Built-in role for every signed-in user and service account. Empty by default.",
		},
		{
			ID: BuiltInGlobalAdminID, Slug: BuiltInGlobalAdminSlug, Name: BuiltInGlobalAdminName,
			Label:       BuiltInGlobalAdminLabel,
			Description: "Built-in immutable role that holds /*. Assigned to the bootstrap administrator.",
		},
	}
}

// IsComputedBuiltInRole reports whether r is Anonymous or Authenticated.
// Those roles receive computed membership and cannot be assigned.
func IsComputedBuiltInRole(r store.Role) bool {
	if !IsBuiltInRole(r) {
		return false
	}
	return r.ID == BuiltInAnonymousID || r.ID == BuiltInAuthenticatedID ||
		r.Slug == BuiltInAnonymousSlug || r.Slug == BuiltInAuthenticatedSlug
}

// IsComputedBuiltInPrincipal reports whether p is Anonymous or Authenticated.
func IsComputedBuiltInPrincipal(p store.Principal) bool {
	if !IsBuiltInPrincipal(p) {
		return false
	}
	return p.ID == BuiltInAnonymousID || p.ID == BuiltInAuthenticatedID ||
		p.Slug == BuiltInAnonymousSlug || p.Slug == BuiltInAuthenticatedSlug
}

// IsGlobalAdminRole reports whether r is the built-in Global Administrator role.
func IsGlobalAdminRole(r store.Role) bool {
	return r.ID == BuiltInGlobalAdminID || r.Slug == BuiltInGlobalAdminSlug
}

// IsGlobalAdminPrincipal reports whether p is the built-in Global Administrator role.
func IsGlobalAdminPrincipal(p store.Principal) bool {
	return p.Type == store.PrincipalRole && (p.ID == BuiltInGlobalAdminID || p.Slug == BuiltInGlobalAdminSlug)
}

// IsBuiltInManagedBy reports whether managed_by marks a GateDock system role.
func IsBuiltInManagedBy(managedBy string) bool {
	return managedBy == ManagedBySystem
}

// IsBuiltInPrincipal reports whether p is a built-in Anonymous or Authenticated role.
func IsBuiltInPrincipal(p store.Principal) bool {
	return p.Type == store.PrincipalRole && IsBuiltInManagedBy(p.ManagedBy)
}

// IsBuiltInRole reports whether r is a built-in system role.
func IsBuiltInRole(r store.Role) bool {
	return r.BuiltIn || IsBuiltInManagedBy(r.ManagedBy)
}

// IsReservedRoleName reports whether a custom role may not use this name or label.
func IsReservedRoleName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "anonymous", "authenticated", "global administrator", "global-admin",
		BuiltInAnonymousSlug, BuiltInAuthenticatedSlug, BuiltInGlobalAdminSlug:
		return true
	default:
		return false
	}
}

// IsAnonymousCaller reports whether the caller type is the unauthenticated visitor.
func IsAnonymousCaller(callerType string) bool {
	return callerType == store.CallerAnonymous
}
