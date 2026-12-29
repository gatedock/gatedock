package iam

import (
	"sort"
	"strings"
)

// AssignablePermission is one catalog row IAM Admin can grant or explore.
type AssignablePermission struct {
	Path     string   `json:"path"`
	Label    string   `json:"label"`
	Category string   `json:"category"`
	Wildcard bool     `json:"wildcard"`
	Apps     []string `json:"apps,omitempty"`
}

// PermissionLeafInput is one concrete catalog leaf plus the apps that registered it.
type PermissionLeafInput struct {
	Path  string
	Label string
	AppID string
}

// AssignableCatalog builds the Explore Permissions list: concrete leaves plus
// auto-generated /* wildcards at every branch, grouped later by category.
func AssignableCatalog(leaves []PermissionLeafInput) []AssignablePermission {
	type acc struct {
		label    string
		wildcard bool
		apps     map[string]struct{}
	}
	byPath := map[string]*acc{}
	add := func(path, label string, wildcard bool, appID string) {
		path = normalizePath(path)
		if path == "" {
			return
		}
		cur, ok := byPath[path]
		if !ok {
			cur = &acc{label: label, wildcard: wildcard, apps: map[string]struct{}{}}
			byPath[path] = cur
		}
		if cur.label == "" && label != "" {
			cur.label = label
		}
		if appID != "" {
			cur.apps[appID] = struct{}{}
		}
	}

	add("/*", "All permissions", true, "")
	for _, leaf := range leaves {
		path := normalizePath(leaf.Path)
		if path == "" || path == "/" {
			continue
		}
		label := leaf.Label
		if label == "" {
			label = path
		}
		add(path, label, isWildcardGrant(path), leaf.AppID)
		for _, wild := range branchWildcards(path) {
			add(wild, wild, true, leaf.AppID)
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
		label := cur.label
		if label == "" {
			label = path
		}
		out = append(out, AssignablePermission{
			Path: path, Label: label, Category: cat, Wildcard: cur.wildcard, Apps: apps,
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
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Label < out[j].Label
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
