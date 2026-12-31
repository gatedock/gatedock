package iam

import (
	"sort"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/store"
)

const (
	GrantStatusInactive = "inactive"
	GrantStatusOrphaned = "orphaned"

	GrantNoteProviderDisabled = "provider app disabled"
	GrantNoteNoProvider       = "no provider"
)

// CatalogProvider is one Docked App and the catalog paths it currently provides.
type CatalogProvider struct {
	AppID   string
	Enabled bool
	Paths   []string
}

// ProviderIndex maps catalog paths to the apps that provide them.
type ProviderIndex struct {
	byPath  map[string][]string
	enabled map[string]bool
}

// ProvidersFromApps builds a provider index from stored Docked App catalogs.
func ProvidersFromApps(apps []store.DockedApp) *ProviderIndex {
	in := make([]CatalogProvider, 0, len(apps))
	for _, a := range apps {
		in = append(in, CatalogProvider{
			AppID:   a.ID,
			Enabled: a.Enabled,
			Paths:   discovery.StoredCatalogPaths(a),
		})
	}
	return NewProviderIndex(in)
}

// NewProviderIndex indexes catalog paths by providing app.
func NewProviderIndex(apps []CatalogProvider) *ProviderIndex {
	idx := &ProviderIndex{
		byPath:  map[string][]string{},
		enabled: map[string]bool{},
	}
	for _, app := range apps {
		if app.AppID == "" {
			continue
		}
		idx.enabled[app.AppID] = app.Enabled
		seen := map[string]bool{}
		for _, path := range app.Paths {
			path = normalizePath(path)
			if path == "" || path == "/" || seen[path] {
				continue
			}
			seen[path] = true
			idx.byPath[path] = append(idx.byPath[path], app.AppID)
		}
	}
	for path, ids := range idx.byPath {
		sort.Strings(ids)
		idx.byPath[path] = ids
	}
	return idx
}

// IsWildcardGrant reports whether path is a wildcard grant (`/*` or ending in `/*`).
func IsWildcardGrant(path string) bool {
	return isWildcardGrant(normalizePath(path))
}

// Providers returns the app IDs that currently provide path.
func (idx *ProviderIndex) Providers(path string) []string {
	if idx == nil {
		return nil
	}
	return append([]string(nil), idx.byPath[normalizePath(path)]...)
}

// HasEnabledProvider reports whether at least one enabled app provides path.
func (idx *ProviderIndex) HasEnabledProvider(path string) bool {
	if idx == nil {
		return false
	}
	for _, id := range idx.byPath[normalizePath(path)] {
		if idx.enabled[id] {
			return true
		}
	}
	return false
}

// Inactive reports whether path is provided only by disabled apps.
func (idx *ProviderIndex) Inactive(path string) bool {
	if idx == nil || IsWildcardGrant(path) {
		return false
	}
	providers := idx.byPath[normalizePath(path)]
	return len(providers) > 0 && !idx.HasEnabledProvider(path)
}

// Orphaned reports whether no installed app provides path.
func (idx *ProviderIndex) Orphaned(path string) bool {
	if idx == nil || IsWildcardGrant(path) {
		return false
	}
	return len(idx.byPath[normalizePath(path)]) == 0
}

// SolelyProvidedBy reports whether appID is the only remaining provider of path.
// Wildcard grants are never tied to an app.
func (idx *ProviderIndex) SolelyProvidedBy(path, appID string) bool {
	if idx == nil || appID == "" || IsWildcardGrant(path) {
		return false
	}
	providers := idx.byPath[normalizePath(path)]
	if len(providers) != 1 {
		return false
	}
	return providers[0] == appID
}

// GrantStatus returns inactive/orphaned markers for a grant path.
func (idx *ProviderIndex) GrantStatus(path string) (status, note string) {
	if idx == nil {
		return "", ""
	}
	if idx.Inactive(path) {
		return GrantStatusInactive, GrantNoteProviderDisabled
	}
	if idx.Orphaned(path) {
		return GrantStatusOrphaned, GrantNoteNoProvider
	}
	return "", ""
}

// FilterInactiveGrants drops grants whose only providers are disabled apps.
func FilterInactiveGrants(grants []store.Grant, idx *ProviderIndex) []store.Grant {
	if idx == nil || len(grants) == 0 {
		return grants
	}
	out := make([]store.Grant, 0, len(grants))
	for _, g := range grants {
		if idx.Inactive(g.Path) {
			continue
		}
		out = append(out, g)
	}
	return out
}

// SoleProvidedGrants returns grants solely provided by appID.
// Grants on roles managed by that app are omitted; those roles are deleted with the app.
func SoleProvidedGrants(grants []store.Grant, principals map[string]store.Principal, idx *ProviderIndex, appID string) []store.Grant {
	if idx == nil || appID == "" {
		return nil
	}
	var out []store.Grant
	for _, g := range grants {
		if !idx.SolelyProvidedBy(g.Path, appID) {
			continue
		}
		if p, ok := principals[g.PrincipalID]; ok && p.ManagedBy == appID {
			continue
		}
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].ID < out[j].ID
	})
	return out
}
