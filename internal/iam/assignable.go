package iam

import (
	"sort"
	"strings"
)

// AssignablePermission is one catalog row IAM Admin can grant or explore.
type AssignablePermission struct {
	Path     string   `json:"path"`
	Category string   `json:"category"`
	Wildcard bool     `json:"wildcard"`
	Apps     []string `json:"apps,omitempty"`
}

// PermissionLeafInput is one concrete catalog leaf plus the apps that registered it.
type PermissionLeafInput struct {
	Path  string
	AppID string
}

// AssignableCatalog builds the Explore Permissions list: concrete leaves plus
// auto-generated /* wildcards at every branch, grouped later by category.
func AssignableCatalog(leaves []PermissionLeafInput) []AssignablePermission {
	type acc struct {
		wildcard bool
		apps     map[string]struct{}
	}
	byPath := map[string]*acc{}
	add := func(path string, wildcard bool, appID string) {
		path = normalizePath(path)
		if path == "" {
			return
		}
		cur, ok := byPath[path]
		if !ok {
			cur = &acc{wildcard: wildcard, apps: map[string]struct{}{}}
			byPath[path] = cur
		}
		if appID != "" {
			cur.apps[appID] = struct{}{}
		}
	}

	add("/*", true, "")
	for _, leaf := range leaves {
		path := normalizePath(leaf.Path)
		if path == "" || path == "/" {
			continue
		}
		add(path, isWildcardGrant(path), leaf.AppID)
		for _, wild := range branchWildcards(path) {
			add(wild, true, leaf.AppID)
		}
	}

	out := make([]AssignablePermission, 0, len(byPath))
	for path, cur := range byPath {
		apps := make([]string, 0, len(cur.apps))
		for id := range cur.apps {
			apps = append(apps, id)
		}
		sort.Strings(apps)
		cat, _, _ := SplitPath(path)
		if path == "/*" {
			cat = "*"
		}
		out = append(out, AssignablePermission{
			Path: path, Category: cat, Wildcard: cur.wildcard, Apps: apps,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			if out[i].Category == "*" {
				return true
			}
			if out[j].Category == "*" {
				return false
			}
			return out[i].Category < out[j].Category
		}
		return out[i].Path < out[j].Path
	})
	return out
}

func branchWildcards(path string) []string {
	path = normalizePath(path)
	if path == "/*" {
		return nil
	}
	segs := splitSegs(path)
	if len(segs) == 0 {
		return []string{"/*"}
	}
	var out []string
	// Every prefix shorter than the leaf is a branch: /A/B/C -> /A/*, /A/B/*.
	for i := 1; i < len(segs); i++ {
		out = append(out, "/"+strings.Join(segs[:i], "/")+"/*")
	}
	return out
}
