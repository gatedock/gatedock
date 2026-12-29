package gateway

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"
)

// CanonicalAppsPath is the Gateway security boundary for /apps/<id>/… requests.
//
// Rules (case-sensitive; IAM MatchPath is also case-sensitive):
//   - Inspect the raw escaped path, not the already-decoded URL.Path.
//   - Reject encoded slashes (%2F), encoded backslashes (%5C), encoded dots (%2E),
//     encoded NUL (%00), double-encoded forms of those (%252F, %255C, %252E, %2500),
//     invalid percent-encoding, decoded backslash, decoded NUL, and leftover
//     percent signs that would decode to those bytes.
//   - Decode the remaining percent-encoding once.
//   - Collapse //, resolve . and .., and strip a trailing slash except for root.
//   - Reject a path whose .. segments escape /apps/<id>.
//
// The returned rest path is exactly what the Gateway authorizes as
// /Routes/<id><rest> and forwards to the Docked App.
type CanonicalAppsPath struct {
	AppID     string
	Rest      string
	Full      string
	GrantPath string
}

// CanonicalizeAppsRequest canonicalizes r's /apps/… path.
func CanonicalizeAppsRequest(r *http.Request) (CanonicalAppsPath, error) {
	escaped := ""
	if r != nil && r.URL != nil {
		escaped = r.URL.EscapedPath()
		if escaped == "" {
			escaped = r.URL.Path
		}
	}
	if r != nil && r.RequestURI != "" {
		raw := r.RequestURI
		if i := strings.IndexByte(raw, '?'); i >= 0 {
			raw = raw[:i]
		}
		if strings.HasPrefix(raw, "/") {
			escaped = raw
		}
	}
	return CanonicalizeAppsPath(escaped)
}

// CanonicalizeAppsPath canonicalizes an escaped /apps/<id>/… path.
func CanonicalizeAppsPath(escaped string) (CanonicalAppsPath, error) {
	var zero CanonicalAppsPath
	if escaped == "" {
		return zero, fmt.Errorf("empty path")
	}
	if !strings.HasPrefix(escaped, "/") {
		escaped = "/" + escaped
	}
	if strings.Contains(escaped, "\\") {
		return zero, fmt.Errorf("backslash in path")
	}
	if err := rejectAmbiguousEncoding(escaped); err != nil {
		return zero, err
	}
	decoded, err := url.PathUnescape(escaped)
	if err != nil {
		return zero, fmt.Errorf("invalid percent-encoding")
	}
	if !utf8.ValidString(decoded) {
		return zero, fmt.Errorf("invalid path encoding")
	}
	if strings.Contains(decoded, "\\") || strings.ContainsRune(decoded, 0) {
		return zero, fmt.Errorf("ambiguous path encoding")
	}
	if err := rejectAmbiguousEncoding(decoded); err != nil {
		return zero, err
	}
	if !strings.HasPrefix(decoded, "/apps/") {
		return zero, fmt.Errorf("not an apps path")
	}
	restPath := strings.TrimPrefix(decoded, "/apps/")
	appID, rest, ok := splitAppRest(restPath)
	if !ok {
		return zero, fmt.Errorf("missing app id")
	}
	if appID == "." || appID == ".." || strings.Contains(appID, "/") {
		return zero, fmt.Errorf("invalid app id")
	}

	joined := "/apps/" + appID + rest
	cleaned := path.Clean(joined)
	prefix := "/apps/" + appID
	if cleaned != prefix && !strings.HasPrefix(cleaned, prefix+"/") {
		return zero, fmt.Errorf("path escapes app mount")
	}
	canonRest := strings.TrimPrefix(cleaned, prefix)
	if canonRest == "" {
		canonRest = "/"
	}
	full := cleaned
	if canonRest == "/" {
		full = prefix + "/"
	}
	return CanonicalAppsPath{
		AppID:     appID,
		Rest:      canonRest,
		Full:      full,
		GrantPath: routeGrantPath(appID, canonRest),
	}, nil
}

func splitAppRest(pathAfterApps string) (appID, rest string, ok bool) {
	if pathAfterApps == "" {
		return "", "", false
	}
	appID, remainder, found := strings.Cut(pathAfterApps, "/")
	if appID == "" {
		return "", "", false
	}
	if !found || remainder == "" {
		return appID, "/", true
	}
	return appID, "/" + remainder, true
}

func routeGrantPath(appID, rest string) string {
	if rest == "" || rest == "/" {
		return "/Routes/" + appID
	}
	if !strings.HasPrefix(rest, "/") {
		rest = "/" + rest
	}
	return "/Routes/" + appID + rest
}

func rejectAmbiguousEncoding(s string) error {
	lower := strings.ToLower(s)
	for _, needle := range []string{
		"%2f", "%5c", "%2e", "%00",
		"%252f", "%255c", "%252e", "%2500",
	} {
		if strings.Contains(lower, needle) {
			return fmt.Errorf("ambiguous path encoding")
		}
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		if i+2 >= len(s) || !isHex(s[i+1]) || !isHex(s[i+2]) {
			return fmt.Errorf("invalid percent-encoding")
		}
	}
	return nil
}

func isHex(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}
