package iam

import (
	"strings"

	"github.com/gatedock/gatedock/internal/store"
)

const (
	RoleNoteAppDisabled = "app disabled"
)

// AppDisabled reports whether appID is installed and currently disabled.
func AppDisabled(apps []store.DockedApp, appID string) bool {
	if appID == "" || IsBuiltInManagedBy(appID) {
		return false
	}
	for _, a := range apps {
		if a.ID == appID {
			return !a.Enabled
		}
	}
	return false
}

// ManagedRoleInactive reports whether p is an app-managed role whose app is disabled.
func ManagedRoleInactive(p store.Principal, apps []store.DockedApp) bool {
	if p.Type != store.PrincipalRole || p.ManagedBy == "" || IsBuiltInPrincipal(p) {
		return false
	}
	return AppDisabled(apps, p.ManagedBy)
}

// AppPrincipalInactive reports whether p is the App principal of a disabled Docked App.
func AppPrincipalInactive(p store.Principal, apps []store.DockedApp) bool {
	if p.Type != store.PrincipalApp {
		return false
	}
	return AppDisabled(apps, p.ID)
}

// SnapshotPrincipals copies principals and marks app-managed roles and App
// principals of disabled apps as not enabled in the snapshot only. An App
// principal is active only when principals.enabled and docked_apps.enabled
// are both true. Stored rows are unchanged.
func SnapshotPrincipals(principals []store.Principal, apps []store.DockedApp) []store.Principal {
	if len(principals) == 0 {
		return principals
	}
	out := make([]store.Principal, len(principals))
	copy(out, principals)
	for i := range out {
		if ManagedRoleInactive(out[i], apps) || AppPrincipalInactive(out[i], apps) {
			out[i].Enabled = false
		}
	}
	return out
}

// FilterInactiveManagedRoleGrants drops grants that sit on app-managed roles
// or App principals whose Docked App is disabled.
func FilterInactiveManagedRoleGrants(grants []store.Grant, principals []store.Principal, apps []store.DockedApp) []store.Grant {
	if len(grants) == 0 {
		return grants
	}
	inactive := map[string]bool{}
	for _, p := range principals {
		if ManagedRoleInactive(p, apps) || AppPrincipalInactive(p, apps) {
			inactive[p.ID] = true
		}
	}
	if len(inactive) == 0 {
		return grants
	}
	out := make([]store.Grant, 0, len(grants))
	for _, g := range grants {
		if inactive[g.PrincipalID] {
			continue
		}
		out = append(out, g)
	}
	return out
}

// RoutesGrantForApp reports whether path is exactly /Routes/<app-id> or starts
// with /Routes/<app-id>/. /Routes/ipam does not match /Routes/ipam2.
func RoutesGrantForApp(path, appID string) bool {
	if appID == "" {
		return false
	}
	path = normalizePath(path)
	prefix := "/Routes/" + appID
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}
