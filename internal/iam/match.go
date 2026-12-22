// Package iam implements GateDock identity and access management.
package iam

import (
	"strings"
)

// MatchPath reports whether a grant path covers a requested path.
// Rules (RFC 01):
//   - paths are case-sensitive, /-separated, no trailing slash
//   - * matches the subtree only as the final segment
//   - /Accounting/* covers /Accounting and everything below it
//   - /* is the root grant (everything)
func MatchPath(grantPath, requestPath string) bool {
	grantPath = normalizePath(grantPath)
	requestPath = normalizePath(requestPath)

	if grantPath == "/*" || grantPath == "*" {
		return true
	}
	if grantPath == requestPath {
		return true
	}
	if strings.HasSuffix(grantPath, "/*") {
		prefix := strings.TrimSuffix(grantPath, "/*")
		if prefix == "" {
			return true
		}
		if requestPath == prefix {
			return true
		}
		return strings.HasPrefix(requestPath, prefix+"/")
	}
	return false
}

// MatchGrant reports whether a grant (app, category, path) covers a check.
func MatchGrant(grantApp, grantCat, grantPath, app, category, path string) bool {
	if grantApp != "" && grantApp != "*" && grantApp != app {
		return false
	}
	if grantCat != "" && grantCat != "*" && !strings.EqualFold(grantCat, category) {
		// Routes category is case-sensitive match preferred; categories are compared as stored.
		if grantCat != category {
			return false
		}
	}
	return MatchPath(grantPath, path)
}

// MatchAnyRoutes reports whether any Routes grant covers requestPath for appID.
func MatchAnyRoutes(grants []EffectiveGrant, appID, requestPath string) bool {
	for _, g := range grants {
		if g.Category != "Routes" && g.Category != "*" {
			continue
		}
		if MatchGrant(g.AppID, g.Category, g.Path, appID, "Routes", requestPath) {
			return true
		}
	}
	return false
}

func normalizePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	// Strip trailing slash except for root, but keep /* intact.
	if len(p) > 1 && strings.HasSuffix(p, "/") && !strings.HasSuffix(p, "/*") {
		p = strings.TrimSuffix(p, "/")
	}
	return p
}

// RoutePatternMatch matches a discovery route pattern against a request path.
// Patterns may end with * for prefix match (e.g. /api/*, /networks*).
func RoutePatternMatch(pattern, path string) bool {
	pattern = normalizePath(pattern)
	path = normalizePath(path)
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(path, prefix) || path == strings.TrimSuffix(prefix, "/")
	}
	return pattern == path
}
