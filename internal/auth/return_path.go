package auth

import (
	"net/url"
	"strings"
	"unicode"
)

// SafeReturnPath accepts only a same-origin relative path. It rejects open
// redirects such as absolute URLs, protocol-relative URLs, and backslash tricks,
// plus login, API, auth, well-known, and static asset targets.
func SafeReturnPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "/"
	}
	if decoded, err := url.QueryUnescape(raw); err == nil && decoded != raw {
		if unsafeDecodedReturn(decoded) {
			return "/"
		}
	}
	if unsafeDecodedReturn(raw) {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || u.Scheme != "" || u.User != nil {
		return "/"
	}
	if u.Path == "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return "/"
	}
	if isUnsafeReturnTarget(u.Path) {
		return "/"
	}
	out := u.EscapedPath()
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	if out == "" {
		return "/"
	}
	return out
}

func unsafeDecodedReturn(raw string) bool {
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return true
	}
	for _, c := range raw {
		if c < 0x20 || c == 0x7f || c == '\\' || unicode.IsSpace(c) {
			return true
		}
	}
	return false
}

func isUnsafeReturnTarget(path string) bool {
	if path == "" {
		return true
	}
	clean := path
	if clean != "/" {
		clean = strings.TrimRight(clean, "/")
		if clean == "" {
			clean = "/"
		}
	}
	switch {
	case clean == "/login" || strings.HasPrefix(clean, "/login/"):
		return true
	case clean == "/logged-out" || strings.HasPrefix(clean, "/logged-out/"):
		return true
	case clean == "/logout" || strings.HasPrefix(clean, "/logout/"):
		return true
	case clean == "/.well-known" || strings.HasPrefix(clean, "/.well-known/"):
		return true
	case clean == "/api" || strings.HasPrefix(clean, "/api/"):
		return true
	case clean == "/auth" || strings.HasPrefix(clean, "/auth/"):
		return true
	case isStaticAssetPath(clean):
		return true
	}
	return false
}

func isStaticAssetPath(path string) bool {
	if path == "/favicon.svg" || path == "/favicon.ico" || path == "/gatedock-mark-light.svg" {
		return true
	}
	if path == "/console/ui" || strings.HasPrefix(path, "/console/ui/") {
		return true
	}
	if path == "/_gatedock" || strings.HasPrefix(path, "/_gatedock/") {
		return true
	}
	lower := strings.ToLower(path)
	for _, ext := range []string{
		".js", ".mjs", ".css", ".map", ".svg", ".png", ".jpg", ".jpeg", ".gif",
		".webp", ".ico", ".woff", ".woff2", ".ttf", ".otf", ".eot", ".wasm", ".tgz",
	} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}
