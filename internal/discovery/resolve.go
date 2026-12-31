package discovery

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Resolved is a fully ingested App Discovery result.
type Resolved struct {
	Doc         *Document
	Raw         []byte
	Permissions *PermissionsCatalog
	OpenAPI     []byte
	ManifestURL string
	BaseURL     string
	ETag        string
	NotModified bool
}

// DefaultMetadataURL is the metadata document URL used when Metadata URL is empty.
func DefaultMetadataURL(baseURL string) (string, error) {
	base, err := parseHTTPURL(baseURL, "base URL")
	if err != nil {
		return "", err
	}
	out := cloneURL(base)
	out.Path = joinURLPath(strings.TrimRight(base.Path, "/"), WellKnownMetadataPath)
	out.RawQuery = ""
	out.Fragment = ""
	return out.String(), nil
}

// ResolveMetadataURL returns the single discovery fetch URL for a registration.
// An empty metadataURL defaults to <base URL>/.well-known/gatedock/metadata.json.
// A set metadataURL may use any path or extension, but must share the Base URL
// origin (scheme, host, and port).
func ResolveMetadataURL(baseURL, metadataURL string) (string, error) {
	base, err := parseHTTPURL(baseURL, "base URL")
	if err != nil {
		return "", err
	}
	metadataURL = strings.TrimSpace(metadataURL)
	if metadataURL == "" {
		return DefaultMetadataURL(base.String())
	}
	meta, err := parseHTTPURL(metadataURL, "metadata URL")
	if err != nil {
		return "", err
	}
	if !sameOrigin(base, meta) {
		return "", errInvalidf("metadata URL %q must be on the same origin as the Base URL (same scheme, host, and port)", metadataURL)
	}
	return meta.String(), nil
}

// ResolveAppURL resolves a Docked App path or URL against the registered Base URL.
// Relative paths join the Base URL path. Absolute URLs must stay same-origin.
func ResolveAppURL(baseURL, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", errInvalid("empty Docked App URL")
	}
	if strings.Contains(ref, "\\") {
		return "", errInvalidf("Docked App URL %q is not allowed", ref)
	}
	base, err := parseHTTPURL(baseURL, "base URL")
	if err != nil {
		return "", err
	}
	var resolved *url.URL
	switch {
	case strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "//"):
		resolved, err = url.Parse(ref)
		if err != nil {
			return "", errInvalidf("invalid Docked App URL %q", ref)
		}
		if resolved.Scheme == "" {
			resolved.Scheme = base.Scheme
		}
	case strings.HasPrefix(ref, "/"):
		resolved = cloneURL(base)
		resolved.Path = joinURLPath(base.Path, ref)
		resolved.RawQuery = ""
		resolved.Fragment = ""
	default:
		resolved = cloneURL(base)
		resolved.Path = joinURLPath(base.Path, "/"+ref)
		resolved.RawQuery = ""
		resolved.Fragment = ""
	}
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", errInvalidf("Docked App URL %q must be http or https", resolved.String())
	}
	if resolved.Host == "" {
		return "", errInvalidf("invalid Docked App URL %q", ref)
	}
	if !sameOrigin(base, resolved) {
		return "", errInvalidf("Docked App URL %q is outside the Docked App origin", resolved.String())
	}
	return resolved.String(), nil
}

func parseHTTPURL(raw, kind string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errInvalidf("%s is required", kind)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, errInvalidf("invalid %s %q", kind, raw)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, errInvalidf("%s %q must be http or https", kind, raw)
	}
	u.Scheme = scheme
	return u, nil
}

func cloneURL(u *url.URL) *url.URL {
	c := *u
	return &c
}

func joinURLPath(basePath, ref string) string {
	basePath = strings.TrimRight(basePath, "/")
	if basePath == "" {
		return ref
	}
	if !strings.HasPrefix(ref, "/") {
		ref = "/" + ref
	}
	return basePath + ref
}

func originKey(u *url.URL) string {
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return scheme + "://" + net.JoinHostPort(host, port)
}

func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return originKey(a) == originKey(b)
}

// Discover fetches the single metadata document, applies defaults, and expands {app-id}.
// ifNoneMatch, when set, is sent as If-None-Match. A 304 response returns NotModified.
func (c *Client) Discover(ctx context.Context, baseURL, metadataURL, appID, ifNoneMatch string) (*Resolved, error) {
	baseURL = strings.TrimSpace(baseURL)
	manifestURL, err := ResolveMetadataURL(baseURL, metadataURL)
	if err != nil {
		return nil, err
	}
	raw, status, etag, err := c.getRaw(ctx, manifestURL, appID, baseURL, ifNoneMatch, 1<<20)
	if err != nil {
		return nil, err
	}
	if status == 304 {
		return &Resolved{
			ManifestURL: manifestURL,
			BaseURL:     strings.TrimRight(baseURL, "/"),
			ETag:        etag,
			NotModified: true,
		}, nil
	}
	if !metadataFetchOK(status) {
		return nil, fmt.Errorf("discovery %s: %s", manifestURL, statusText(status))
	}
	raw = ExpandAppIDRaw(raw, appID)
	meta, err := ParseMetadata(raw)
	if err != nil {
		return nil, err
	}

	doc := meta.Document
	doc.ManifestURL = manifestURL
	doc.RegisteredBase = strings.TrimRight(baseURL, "/")

	synthesizedPerms := len(bytesTrim(meta.rawPermissions)) == 0
	if err := applyInlineDefaults(&doc, appID); err != nil {
		return nil, err
	}
	if err := validateAdvertisedLeaves(doc.Permissions, synthesizedPerms); err != nil {
		return nil, err
	}

	if doc.MCPURL != "" {
		resolved, err := ResolveAppURL(baseURL, doc.MCPURL)
		if err != nil {
			return nil, err
		}
		doc.MCPURL = resolved
	}

	if appID != "" {
		if err := validateResolvedPaths(&doc); err != nil {
			return nil, err
		}
	}

	resolvedRaw, err := marshalResolved(&doc)
	if err != nil {
		return nil, err
	}
	return &Resolved{
		Doc:         &doc,
		Raw:         resolvedRaw,
		Permissions: CatalogFromLeaves(doc.Permissions),
		OpenAPI:     append([]byte(nil), doc.OpenAPI...),
		ManifestURL: manifestURL,
		BaseURL:     strings.TrimRight(baseURL, "/"),
		ETag:        etag,
	}, nil
}

func statusText(status int) string {
	if status == 0 {
		return "no response"
	}
	return fmt.Sprintf("%d", status)
}
