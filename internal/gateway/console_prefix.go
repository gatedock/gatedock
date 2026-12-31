package gateway

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// reservedConsolePrefixes are Gateway-owned path prefixes that Web Consoles
// cannot claim. Matching is exact or as a parent of the reserved path.
var reservedConsolePrefixes = []string{
	"/_gatedock",
	"/auth",
	"/api",
	"/apps",
	"/.well-known",
	"/healthz",
	"/login",
	"/logged-out",
	"/mcp",
	"/console",
	"/vendor",
	"/assets",
	"/favicon.svg",
	"/gatedock-mark-light.svg",
	"/gatedock-mark-dark.svg",
}

var consoleIDPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
var consoleSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// NormalizeConsolePrefix trims space and a trailing slash, keeping "/" intact.
func NormalizeConsolePrefix(raw string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if p != "/" {
		p = strings.TrimRight(p, "/")
	}
	return p
}

// ValidateConsoleID reports whether id is a usable Web Console id.
func ValidateConsoleID(id string) error {
	if !consoleIDPattern.MatchString(id) {
		return fmt.Errorf("Console ID must match %s", consoleIDPattern.String())
	}
	return nil
}

// ValidateConsolePrefix checks a Web Console mount prefix.
func ValidateConsolePrefix(prefix string) error {
	p := NormalizeConsolePrefix(prefix)
	if p == "" {
		return fmt.Errorf("prefix required")
	}
	if p == "/" {
		return nil
	}
	if strings.Contains(p, "//") || strings.Contains(p, "..") || strings.ContainsAny(p, "?#\\") {
		return fmt.Errorf("invalid prefix")
	}
	for _, r := range p {
		if r > unicode.MaxASCII || unicode.IsSpace(r) {
			return fmt.Errorf("invalid prefix")
		}
	}
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	if len(parts) == 0 {
		return fmt.Errorf("invalid prefix")
	}
	for _, part := range parts {
		if !consoleSegmentPattern.MatchString(part) {
			return fmt.Errorf("invalid prefix")
		}
	}
	for _, reserved := range reservedConsolePrefixes {
		if p == reserved || strings.HasPrefix(p, reserved+"/") {
			return fmt.Errorf("prefix %s is reserved", reserved)
		}
	}
	return nil
}

// ConsolePrefixesOverlap reports whether two prefixes claim any of the same URLs.
// "/" is the root Web Console and does not overlap a more specific prefix such as /ops.
func ConsolePrefixesOverlap(a, b string) bool {
	a = NormalizeConsolePrefix(a)
	b = NormalizeConsolePrefix(b)
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	if a == "/" || b == "/" {
		return false
	}
	return strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

// ConsolePrefixMatches reports whether path is served by the Web Console at prefix.
func ConsolePrefixMatches(prefix, path string) bool {
	prefix = NormalizeConsolePrefix(prefix)
	if prefix == "" {
		return false
	}
	if path == "" {
		path = "/"
	}
	if prefix == "/" {
		return true
	}
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// ValidateConsoleAssetPath requires a path served by GateDock, such as /apps/my-console/console.js.
// An empty value is allowed when optional is true.
func ValidateConsoleAssetPath(raw string, optional bool) error {
	p := strings.TrimSpace(raw)
	if p == "" {
		if optional {
			return nil
		}
		return fmt.Errorf("path required")
	}
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return fmt.Errorf("must be a path served by GateDock, like /apps/my-console/console.js")
	}
	if strings.Contains(p, "://") || strings.Contains(p, "\\") || strings.Contains(p, "..") {
		return fmt.Errorf("must be a path served by GateDock, like /apps/my-console/console.js")
	}
	u, err := url.Parse(p)
	if err != nil || u.IsAbs() || u.Host != "" || u.Scheme != "" || u.User != nil {
		return fmt.Errorf("must be a path served by GateDock, like /apps/my-console/console.js")
	}
	if u.Path == "" || !strings.HasPrefix(u.Path, "/") {
		return fmt.Errorf("must be a path served by GateDock, like /apps/my-console/console.js")
	}
	return nil
}
