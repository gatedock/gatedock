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

// MatchGrant reports whether a grant covers a check.
// grantPath is a resolved single-string path. app/category/path may be a legacy
// triple; they are composed before matching.
func MatchGrant(grantApp, grantCat, grantPath, app, category, path string) bool {
	resolvedGrant := grantPath
	if grantCat != "" || grantApp != "" {
		if composed := ComposePath(grantApp, grantCat, grantPath); composed != "" {
			resolvedGrant = composed
		}
	}
	need := path
	if category != "" || app != "" {
		if composed := ComposePath(app, category, path); composed != "" {
			need = composed
		}
	}
	return MatchPath(resolvedGrant, need)
}

// MatchAnyRoutes reports whether any grant covers the app request path.
func MatchAnyRoutes(grants []EffectiveGrant, appID, requestPath string) bool {
	need := RoutePermissionPath(appID, requestPath)
	for _, g := range grants {
		if MatchPath(g.Path, need) {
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
