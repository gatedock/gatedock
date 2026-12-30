package gateway

import (
	"net/http"
	"net/url"
	"strings"
)

// proxyMapApps rewrites upstream Locations and cookie Paths onto /apps/<id>.
const proxyMapApps = "apps"

// proxyMapDefaultApp rewrites upstream Locations and cookie Paths onto a Web Console prefix.
const proxyMapDefaultApp = "default_app"

// upstreamBasePath is the path prefix of a Docked App base URL, without a trailing slash.
// Empty and "/" mean the app is mounted at the upstream root.
func upstreamBasePath(target *url.URL) string {
	if target == nil {
		return ""
	}
	path := strings.TrimRight(target.Path, "/")
	if path == "/" {
		return ""
	}
	return path
}

// joinUpstreamPath appends rest to the Docked App base path.
// rest is the Gateway-visible path forwarded upstream: /apps rest, or the
// Default Docked App request path with the Console prefix kept intact.
func joinUpstreamPath(target *url.URL, rest string) (path, rawPath string) {
	if rest == "" {
		rest = "/"
	}
	if !strings.HasPrefix(rest, "/") {
		rest = "/" + rest
	}
	base := ""
	if target != nil {
		base = strings.TrimRight(target.Path, "/")
	}
	if base == "" || base == "/" {
		path = rest
	} else {
		path = base + rest
	}
	escaped := (&url.URL{Path: path}).EscapedPath()
	if escaped != path {
		return path, escaped
	}
	return path, ""
}

func setJoinedUpstreamPath(req *http.Request, target *url.URL, rest string) {
	path, raw := joinUpstreamPath(target, rest)
	req.URL.Path = path
	req.URL.RawPath = raw
}

// rewriteProxyResponse maps same-host Location and Set-Cookie Path values from
// the Docked App's base path onto the Gateway-visible prefix.
func rewriteProxyResponse(resp *http.Response, target *url.URL, gatewayPrefix, mode string) {
	if resp == nil {
		return
	}
	basePath := upstreamBasePath(target)
	upstreamPath := ""
	if resp.Request != nil && resp.Request.URL != nil {
		upstreamPath = resp.Request.URL.EscapedPath()
		if upstreamPath == "" {
			upstreamPath = resp.Request.URL.Path
		}
	}
	if loc := resp.Header.Get("Location"); loc != "" {
		if rewritten, ok := rewriteProxyLocation(loc, target, basePath, gatewayPrefix, mode, upstreamPath); ok {
			resp.Header.Set("Location", rewritten)
		}
	}
	if cookies := resp.Header.Values("Set-Cookie"); len(cookies) > 0 {
		out := make([]string, 0, len(cookies))
		for _, cookie := range cookies {
			out = append(out, rewriteProxySetCookie(cookie, target, basePath, gatewayPrefix, mode))
		}
		resp.Header.Del("Set-Cookie")
		for _, cookie := range out {
			resp.Header.Add("Set-Cookie", cookie)
		}
	}
}

func rewriteProxyLocation(loc string, target *url.URL, basePath, gatewayPrefix, mode, upstreamPath string) (string, bool) {
	u, err := url.Parse(loc)
	if err != nil {
		return loc, false
	}
	if u.Host != "" && (target == nil || !strings.EqualFold(u.Host, target.Host)) {
		return loc, false
	}
	resolved := u
	if respURL := locationResolveBase(target, upstreamPath); respURL != nil {
		resolved = respURL.ResolveReference(u)
	} else if u.Path != "" && !strings.HasPrefix(u.Path, "/") {
		// No request URL to resolve against: keep a rooted path rather than a
		// relative Location the browser would apply to the Gateway URL.
		u.Path = "/" + u.Path
		resolved = u
	}
	path := resolved.Path
	if path == "" {
		path = "/"
	}
	mapped := mapUpstreamPathToGateway(path, basePath, gatewayPrefix, mode)
	out := &url.URL{Path: mapped, RawQuery: resolved.RawQuery, Fragment: resolved.Fragment}
	if escaped := resolved.EscapedPath(); escaped != "" && escaped != resolved.Path {
		mappedEscaped := mapUpstreamPathToGateway(escaped, escapedBasePath(basePath), gatewayPrefix, mode)
		if mappedEscaped != mapped {
			out.RawPath = mappedEscaped
		}
	}
	return out.String(), true
}

func locationResolveBase(target *url.URL, upstreamPath string) *url.URL {
	if target == nil {
		return nil
	}
	base := *target
	if upstreamPath == "" {
		if base.Path == "" {
			base.Path = "/"
		}
		return &base
	}
	if decoded, err := url.PathUnescape(upstreamPath); err == nil {
		base.Path = decoded
	} else {
		base.Path = upstreamPath
	}
	if upstreamPath != base.Path {
		base.RawPath = upstreamPath
	} else {
		base.RawPath = ""
	}
	base.RawQuery = ""
	base.Fragment = ""
	return &base
}

func escapedBasePath(basePath string) string {
	if basePath == "" {
		return ""
	}
	if decoded, err := url.PathUnescape(basePath); err == nil {
		escaped := (&url.URL{Path: decoded}).EscapedPath()
		if escaped != "" {
			return escaped
		}
	}
	return basePath
}

// mapUpstreamPathToGateway strips the Docked App base path, then maps the
// remainder onto the Gateway-visible prefix.
//
// A same-host Location outside the base path keeps the previous Gateway
// mapping, using the upstream path as-is: /apps/<id> is prefixed for /apps
// proxying, and Default Docked App proxying keeps the path unchanged. That avoids emitting a
// broken or empty path when the app redirects outside its mount.
func mapUpstreamPathToGateway(upstreamPath, basePath, gatewayPrefix, mode string) string {
	path := upstreamPath
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if remainder, ok := stripUpstreamBasePath(path, basePath); ok {
		return joinGatewayPrefix(gatewayPrefix, remainder, mode)
	}
	if mode == proxyMapDefaultApp {
		return path
	}
	prefix := gatewayPrefix
	if prefix == "" {
		prefix = "/"
	}
	if path == prefix || strings.HasPrefix(path, prefix+"/") {
		return path
	}
	if path == "/" {
		if strings.HasSuffix(prefix, "/") {
			return prefix
		}
		return prefix + "/"
	}
	return strings.TrimRight(prefix, "/") + path
}

func stripUpstreamBasePath(path, basePath string) (string, bool) {
	basePath = strings.TrimRight(basePath, "/")
	if basePath == "" || basePath == "/" {
		return path, true
	}
	if path == basePath {
		return "/", true
	}
	if strings.HasPrefix(path, basePath+"/") {
		rest := strings.TrimPrefix(path, basePath)
		if rest == "" {
			rest = "/"
		}
		return rest, true
	}
	return path, false
}

func joinGatewayPrefix(prefix, rest, mode string) string {
	if rest == "" {
		rest = "/"
	}
	if !strings.HasPrefix(rest, "/") {
		rest = "/" + rest
	}
	prefix = strings.TrimRight(prefix, "/")
	if prefix == "" || prefix == "/" {
		return rest
	}
	if mode == proxyMapDefaultApp && (rest == prefix || strings.HasPrefix(rest, prefix+"/")) {
		return rest
	}
	if rest == "/" {
		return prefix + "/"
	}
	return prefix + rest
}

func rewriteProxySetCookie(raw string, target *url.URL, basePath, gatewayPrefix, mode string) string {
	parts := strings.Split(raw, ";")
	if len(parts) == 0 {
		return raw
	}
	out := make([]string, 0, len(parts))
	out = append(out, strings.TrimSpace(parts[0]))
	for _, part := range parts[1:] {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		name, value, hasValue := strings.Cut(trimmed, "=")
		key := strings.ToLower(strings.TrimSpace(name))
		switch key {
		case "path":
			path := strings.TrimSpace(value)
			if !hasValue || path == "" {
				out = append(out, trimmed)
				continue
			}
			out = append(out, "Path="+mapCookiePath(path, basePath, gatewayPrefix, mode))
		case "domain":
			if cookieDomainNamesHost(value, target) {
				continue
			}
			out = append(out, trimmed)
		default:
			out = append(out, trimmed)
		}
	}
	return strings.Join(out, "; ")
}

func mapCookiePath(path, basePath, gatewayPrefix, mode string) string {
	if path == "/" && basePath != "" && basePath != "/" {
		return cookieRootPath(gatewayPrefix)
	}
	if remainder, ok := stripUpstreamBasePath(path, basePath); ok && basePath != "" && basePath != "/" {
		return joinGatewayPrefix(gatewayPrefix, remainder, mode)
	}
	return path
}

func cookieRootPath(gatewayPrefix string) string {
	prefix := strings.TrimRight(gatewayPrefix, "/")
	if prefix == "" || prefix == "/" {
		return "/"
	}
	return prefix + "/"
}

func cookieDomainNamesHost(domain string, target *url.URL) bool {
	if target == nil {
		return false
	}
	domain = strings.TrimSpace(domain)
	domain = strings.TrimPrefix(domain, ".")
	if domain == "" {
		return false
	}
	host := target.Hostname()
	if host == "" {
		host = target.Host
	}
	return strings.EqualFold(domain, host) || strings.EqualFold(domain, target.Host)
}
