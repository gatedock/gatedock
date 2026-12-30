package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

const metadataSuffix = "/.well-known/gatedock/metadata.json"

// Resolved is a fully ingested App Discovery result.
type Resolved struct {
	Doc         *Document
	Raw         []byte
	Permissions *PermissionsCatalog
	OpenAPI     []byte
	ManifestURL string
	BaseURL     string
	HealthURL   string
}

// SplitRegisteredURL returns the registered base URL and an optional direct manifest URL.
// If the admin registered a URL ending in /.well-known/gatedock/metadata.json,
// the base URL is the prefix before that suffix.
func SplitRegisteredURL(registered string) (baseURL, directManifest string) {
	registered = strings.TrimSpace(registered)
	trimmed := strings.TrimRight(registered, "/")
	if strings.HasSuffix(trimmed, metadataSuffix) {
		base := strings.TrimSuffix(trimmed, metadataSuffix)
		if base == "" {
			base = trimmed
		}
		return strings.TrimRight(base, "/"), trimmed
	}
	return trimmed, ""
}

// IsAutoDiscoveryPath reports whether discovery_path should use v0.5 auto-discovery.
func IsAutoDiscoveryPath(path string) bool {
	path = strings.TrimSpace(path)
	return path == "" || path == LegacyDiscoveryPath || path == WellKnownMetadataPath
}

// ResolveDiscoveryURL resolves a hybrid path string against the manifest and registered base.
// Relative paths resolve against the directory that holds metadata.json.
// Leading "/" paths resolve against the registered app base URL.
// Cross-origin and non-HTTP URLs are rejected.
func ResolveDiscoveryURL(manifestURL, baseURL, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", errInvalid("empty discovery path")
	}
	if strings.Contains(ref, "\\") {
		return "", errInvalidf("discovery path %q is not allowed", ref)
	}
	if i := strings.Index(ref, ":"); i > 0 && !strings.HasPrefix(ref, "/") {
		scheme := strings.ToLower(ref[:i])
		if scheme != "http" && scheme != "https" {
			return "", errInvalidf("discovery URL %q must be http or https", ref)
		}
	}
	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return "", errInvalidf("invalid registered base URL %q", baseURL)
	}
	manifest, err := url.Parse(strings.TrimSpace(manifestURL))
	if err != nil || manifest.Scheme == "" || manifest.Host == "" {
		return "", errInvalidf("invalid manifest URL %q", manifestURL)
	}

	var resolved *url.URL
	switch {
	case strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "//"):
		resolved, err = url.Parse(ref)
		if err != nil {
			return "", errInvalidf("invalid discovery URL %q", ref)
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
		dir := manifestDir(manifest)
		resolved = dir.ResolveReference(&url.URL{Path: ref})
	}
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", errInvalidf("discovery URL %q must be http or https", resolved.String())
	}
	if !sameOrigin(base, resolved) {
		return "", errInvalidf("discovery URL %q is outside the Docked App origin", resolved.String())
	}
	return resolved.String(), nil
}

func cloneURL(u *url.URL) *url.URL {
	c := *u
	return &c
}

func manifestDir(manifest *url.URL) *url.URL {
	dir := cloneURL(manifest)
	path := dir.Path
	if path == "" {
		path = "/"
	}
	if !strings.HasSuffix(path, "/") {
		if i := strings.LastIndex(path, "/"); i >= 0 {
			path = path[:i+1]
		} else {
			path = "/"
		}
	}
	dir.Path = path
	dir.RawQuery = ""
	dir.Fragment = ""
	return dir
}

func joinURLPath(basePath, ref string) string {
	basePath = strings.TrimRight(basePath, "/")
	if basePath == "" {
		return ref
	}
	return basePath + ref
}

func sameOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

// Discover locates metadata.json, resolves hybrid keys, applies defaults, and expands {app-id}.
func (c *Client) Discover(ctx context.Context, registeredURL, discoveryPath, appID string) (*Resolved, error) {
	baseURL, direct := SplitRegisteredURL(registeredURL)
	manifestURL, raw, err := c.locateManifest(ctx, registeredURL, baseURL, direct, discoveryPath, appID)
	if err != nil {
		return nil, err
	}
	meta, err := ParseMetadata(raw)
	if err != nil {
		return nil, err
	}

	doc := meta.Document
	doc.ManifestURL = manifestURL
	doc.RegisteredBase = baseURL

	if meta.NavigationPath != "" {
		navURL, err := ResolveDiscoveryURL(manifestURL, baseURL, meta.NavigationPath)
		if err != nil {
			return nil, err
		}
		body, err := c.getJSON(ctx, navURL, appID, baseURL)
		if err != nil {
			return nil, wrapFetchError("navigation", navURL, err)
		}
		pages, err := decodeNavigation(body)
		if err != nil {
			return nil, err
		}
		doc.Navigation = pages
	}
	if meta.PermissionsPath != "" {
		permURL, err := ResolveDiscoveryURL(manifestURL, baseURL, meta.PermissionsPath)
		if err != nil {
			return nil, err
		}
		body, err := c.getJSON(ctx, permURL, appID, baseURL)
		if err != nil {
			return nil, wrapFetchError("permissions", permURL, err)
		}
		leaves, err := decodePermissions(body)
		if err != nil {
			return nil, err
		}
		doc.Permissions = leaves
	}
	if meta.RolesPath != "" {
		rolesURL, err := ResolveDiscoveryURL(manifestURL, baseURL, meta.RolesPath)
		if err != nil {
			return nil, err
		}
		body, err := c.getJSON(ctx, rolesURL, appID, baseURL)
		if err != nil {
			return nil, wrapFetchError("roles", rolesURL, err)
		}
		roles, err := decodeRoles(body)
		if err != nil {
			return nil, err
		}
		doc.Roles = roles
	}
	if meta.OpenAPIPath != "" {
		oaURL, err := ResolveDiscoveryURL(manifestURL, baseURL, meta.OpenAPIPath)
		if err != nil {
			return nil, err
		}
		body, err := c.getJSONLimit(ctx, oaURL, appID, baseURL, 4<<20)
		if err != nil {
			return nil, wrapFetchError("openapi", oaURL, err)
		}
		if !json.Valid(body) || len(bytesTrim(body)) == 0 || bytesTrim(body)[0] != '{' {
			return nil, errInvalidf("openapi %s: not an OpenAPI 3 JSON object", oaURL)
		}
		doc.OpenAPI = body
	}

	synthesizedPerms := meta.PermissionsPath == "" && len(bytesTrim(meta.rawPermissions)) == 0
	if err := applyInlineDefaults(&doc, appID); err != nil {
		return nil, err
	}
	if err := validateAdvertisedLeaves(doc.Permissions, synthesizedPerms); err != nil {
		return nil, err
	}

	healthURL := manifestURL
	if meta.HealthPath != "" {
		resolved, err := ResolveDiscoveryURL(manifestURL, baseURL, meta.HealthPath)
		if err != nil {
			return nil, err
		}
		healthURL = resolved
		doc.Health = meta.HealthPath
	} else {
		doc.Health = ""
	}
	doc.HealthURL = healthURL

	if doc.MCPURL != "" {
		resolved, err := ResolveDiscoveryURL(manifestURL, baseURL, doc.MCPURL)
		if err != nil {
			return nil, err
		}
		doc.MCPURL = resolved
	}

	if err := expandDocument(&doc, appID); err != nil {
		return nil, err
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
		BaseURL:     baseURL,
		HealthURL:   healthURL,
	}, nil
}

func (c *Client) locateManifest(ctx context.Context, registeredURL, baseURL, direct, discoveryPath, appID string) (string, []byte, error) {
	try := func(u string) (string, []byte, bool, error) {
		body, status, err := c.getRaw(ctx, u, appID, baseURL, 1<<20)
		if err != nil {
			return "", nil, false, err
		}
		if status == 200 && looksLikeManifest(body) {
			return u, body, true, nil
		}
		return "", body, false, nil
	}

	if direct != "" {
		u, body, ok, err := try(direct)
		if err != nil {
			return "", nil, err
		}
		if ok {
			return u, body, nil
		}
		return "", nil, fmt.Errorf("discovery %s: not a JSON manifest", direct)
	}

	if !IsAutoDiscoveryPath(discoveryPath) {
		custom := strings.TrimRight(baseURL, "/") + ensureLeadingSlash(discoveryPath)
		u, body, ok, err := try(custom)
		if err != nil {
			return "", nil, err
		}
		if ok {
			return u, body, nil
		}
		// Fall through to well-known metadata.json when the custom path is not a manifest.
	}

	registered := strings.TrimSpace(registeredURL)
	if registered != "" {
		u, body, ok, err := try(registered)
		if err == nil && ok {
			return u, body, nil
		}
		// A non-manifest response (HTML, 404, or connection error) falls through
		// to <app-base-url>/.well-known/gatedock/metadata.json.
	}

	wellKnown := strings.TrimRight(baseURL, "/") + WellKnownMetadataPath
	u, body, ok, err := try(wellKnown)
	if err != nil {
		return "", nil, err
	}
	if ok {
		return u, body, nil
	}
	if len(body) > 0 {
		return "", nil, fmt.Errorf("discovery %s: not a JSON manifest", wellKnown)
	}
	return "", nil, fmt.Errorf("discovery %s: metadata.json not found", wellKnown)
}

func looksLikeManifest(body []byte) bool {
	body = bytesTrim(body)
	if len(body) == 0 || body[0] != '{' || !json.Valid(body) {
		return false
	}
	var probe struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return false
	}
	return strings.TrimSpace(probe.Name) != ""
}

func ensureLeadingSlash(p string) string {
	if p == "" {
		return p
	}
	if strings.HasPrefix(p, "/") {
		return p
	}
	return "/" + p
}
