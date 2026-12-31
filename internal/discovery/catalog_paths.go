package discovery

import (
	"strings"

	"github.com/gatedock/gatedock/internal/store"
)

// StoredCatalogPaths returns the permission paths a Docked App currently
// provides, derived from its stored catalog, navigation, and OpenAPI document.
func StoredCatalogPaths(a store.DockedApp) []string {
	seen := map[string]bool{}
	var out []string
	add := func(path string) {
		path = strings.TrimSpace(path)
		if path == "" {
			return
		}
		if exp, err := ExpandAppID(path, a.ID); err == nil {
			path = exp
		}
		if seen[path] {
			return
		}
		seen[path] = true
		out = append(out, path)
	}

	if cat, err := ParsePermissionsJSON([]byte(a.PermissionsJSON)); err == nil && cat != nil {
		if len(cat.Permissions) > 0 {
			for _, leaf := range cat.Permissions {
				add(leaf.Path)
			}
		} else {
			for _, c := range cat.Categories {
				for _, n := range c.Children {
					add(n.Path)
				}
			}
		}
	}
	if strings.TrimSpace(a.DiscoveryJSON) != "" {
		if doc, err := ParseDocument([]byte(a.DiscoveryJSON)); err == nil && doc != nil {
			for _, page := range doc.Pages() {
				add(RouteGrantPath(a.ID, page.Path))
			}
		}
	}
	for _, p := range OpenAPIPaths([]byte(a.OpenAPIJSON)) {
		add(RouteGrantPath(a.ID, p))
	}
	add("/Routes/" + a.ID + "/*")
	return out
}
