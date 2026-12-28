package iam

import (
	"fmt"
	"strings"

	"github.com/gatedock/gatedock/internal/store"
)

// ValidateResolvedPath rejects empty paths and literal braces.
func ValidateResolvedPath(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return store.ErrInvalidPath
	}
	if strings.ContainsAny(path, "{}") {
		return fmt.Errorf("%w: literal braces are forbidden", store.ErrInvalidPath)
	}
	return nil
}

// ComposePath builds a resolved single-string grant path from legacy triple
// fields or a path that is already fully qualified.
func ComposePath(appID, category, path string) string {
	path = strings.TrimSpace(path)
	category = strings.TrimSpace(category)
	appID = strings.TrimSpace(appID)
	if path == "" && category == "" && appID == "" {
		return ""
	}
	if category == "" && appID == "" && strings.HasPrefix(path, "/") {
		return normalizePath(path)
	}
	if category == "*" || category == "" {
		if path == "" || path == "/*" || path == "*" {
			if appID == "" || appID == "*" {
				return "/*"
			}
			return "/Routes/" + appID + "/*"
		}
		return normalizePath(path)
	}
	if category == "Routes" {
		if appID == "" || appID == "*" {
			if path == "" || path == "/*" || path == "*" {
				return "/Routes/*"
			}
			p := normalizePath(path)
			if strings.HasPrefix(p, "/Routes/") || p == "/Routes" {
				return p
			}
			return "/Routes" + p
		}
		if path == "" || path == "/*" || path == "*" {
			return "/Routes/" + appID + "/*"
		}
		p := normalizePath(path)
		if strings.HasPrefix(p, "/Routes/"+appID+"/") || p == "/Routes/"+appID {
			return p
		}
		return "/Routes/" + appID + p
	}
	if path == "" || path == "/*" || path == "*" {
		return "/" + category + "/*"
	}
	p := normalizePath(path)
	if strings.HasPrefix(p, "/"+category+"/") || p == "/"+category {
		return p
	}
	return "/" + category + p
}

// SplitPath derives category, app id, and remainder from a resolved path.
func SplitPath(path string) (category, appID, rest string) {
	path = normalizePath(path)
	if path == "/*" || path == "*" {
		return "*", "*", path
	}
	segs := splitSegs(path)
	if len(segs) == 0 {
		return "", "", path
	}
	category = segs[0]
	if category == "Routes" && len(segs) >= 2 {
		appID = segs[1]
		if len(segs) == 2 {
			rest = "/"
		} else {
			rest = "/" + strings.Join(segs[2:], "/")
		}
		return category, appID, rest
	}
	if len(segs) == 1 {
		rest = "/"
	} else {
		rest = "/" + strings.Join(segs[1:], "/")
	}
	return category, "", rest
}

// RoutePermissionPath is the Gateway-enforced path for an app request.
func RoutePermissionPath(appID, requestPath string) string {
	requestPath = normalizePath(requestPath)
	if strings.HasPrefix(requestPath, "/Routes/") {
		return requestPath
	}
	if requestPath == "/" {
		return "/Routes/" + appID
	}
	return "/Routes/" + appID + requestPath
}

func firstSegment(path string) string {
	segs := splitSegs(path)
	if len(segs) == 0 {
		return ""
	}
	return segs[0]
}

func splitSegs(path string) []string {
	path = strings.Trim(normalizePath(path), "/")
	if path == "" || path == "*" {
		return nil
	}
	return strings.Split(path, "/")
}
