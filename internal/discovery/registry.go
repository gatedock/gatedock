package discovery

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

// Registry caches App Discovery for all Docked Apps and refreshes periodically.
type Registry struct {
	Store  store.Store
	Client *Client
	mu     sync.RWMutex
	cache  map[string]AppSnapshot
}

// NewRegistry creates an empty registry.
func NewRegistry(st store.Store) *Registry {
	return &Registry{
		Store:  st,
		Client: &Client{},
		cache:  map[string]AppSnapshot{},
	}
}

// Snapshot returns a copy of cached apps.
func (r *Registry) Snapshot() []AppSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]AppSnapshot, 0, len(r.cache))
	for _, a := range r.cache {
		out = append(out, a)
	}
	return out
}

// Get returns one cached app.
func (r *Registry) Get(id string) (AppSnapshot, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.cache[id]
	return a, ok
}

// LoadFromStore hydrates cache from DB without network calls.
func (r *Registry) LoadFromStore(ctx context.Context) error {
	apps, err := r.Store.ListDockedApps(ctx)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cache = map[string]AppSnapshot{}
	for _, a := range apps {
		snap := AppSnapshot{
			ID: a.ID, Enabled: a.Enabled, NavPrefix: a.NavPrefix,
			CategoryOverride: a.CategoryOverride, Healthy: a.Healthy, Stale: a.Stale,
		}
		if a.DiscoveryJSON != "" {
			if doc, err := ParseDocument([]byte(a.DiscoveryJSON)); err == nil {
				snap.Doc = doc
			}
		}
		if a.PermissionsJSON != "" {
			var cat PermissionsCatalog
			if json.Unmarshal([]byte(a.PermissionsJSON), &cat) == nil {
				snap.Permissions = &cat
			}
		}
		if a.OpenAPIJSON != "" {
			snap.OpenAPI = []byte(a.OpenAPIJSON)
		}
		r.cache[a.ID] = snap
	}
	return nil
}

// RefreshAll refreshes every enabled Docked App.
func (r *Registry) RefreshAll(ctx context.Context) {
	apps, err := r.Store.ListDockedApps(ctx)
	if err != nil {
		log.Printf("discovery: list apps: %v", err)
		return
	}
	for _, a := range apps {
		if !a.Enabled {
			continue
		}
		if err := r.RefreshOne(ctx, a.ID); err != nil {
			log.Printf("discovery: refresh %s: %v", a.ID, err)
		}
	}
}

// RefreshOne refreshes a single Docked App.
func (r *Registry) RefreshOne(ctx context.Context, id string) error {
	a, err := r.Store.GetDockedApp(ctx, id)
	if err != nil {
		return err
	}
	if a.Core {
		// Core apps are served in-process; discovery JSON is already set.
		r.mu.Lock()
		snap := AppSnapshot{
			ID: a.ID, Enabled: a.Enabled, NavPrefix: a.NavPrefix,
			CategoryOverride: a.CategoryOverride, Healthy: true, Stale: false,
		}
		if a.DiscoveryJSON != "" {
			if doc, err := ParseDocument([]byte(a.DiscoveryJSON)); err == nil {
				snap.Doc = doc
			}
		}
		if a.PermissionsJSON != "" {
			var cat PermissionsCatalog
			if json.Unmarshal([]byte(a.PermissionsJSON), &cat) == nil {
				snap.Permissions = &cat
			}
		}
		if a.OpenAPIJSON != "" {
			snap.OpenAPI = []byte(a.OpenAPIJSON)
		}
		r.cache[id] = snap
		r.mu.Unlock()
		a.Healthy = true
		a.Stale = false
		now := time.Now().UTC()
		a.LastDiscoveryAt = &now
		return r.Store.UpdateDockedApp(ctx, a)
	}

	doc, raw, err := r.Client.FetchDiscovery(ctx, a.BaseURL, a.DiscoveryPath, a.DiscoveryKey)
	if err != nil {
		a.Stale = true
		a.Healthy = false
		a.HealthMessage = err.Error()
		_ = r.Store.UpdateDockedApp(ctx, a)
		return err
	}
	a.DiscoveryJSON = string(raw)
	a.Stale = false
	now := time.Now().UTC()
	a.LastDiscoveryAt = &now

	var perms *PermissionsCatalog
	if doc.PermissionsEndpoint != "" {
		if cat, praw, err := r.Client.FetchPermissions(ctx, a.BaseURL, doc.PermissionsEndpoint, a.DiscoveryKey); err == nil {
			a.PermissionsJSON = string(praw)
			perms = cat
		}
	}

	var openAPI []byte
	if doc.OpenAPIURL != "" {
		if body, err := r.Client.FetchOpenAPI(ctx, a.BaseURL, doc.OpenAPIURL, a.DiscoveryKey); err == nil {
			if rewritten, err := RewriteOpenAPIForGateway(body, a.ID); err == nil {
				a.OpenAPIJSON = string(rewritten)
				openAPI = rewritten
			} else {
				log.Printf("discovery: rewrite openapi %s: %v", a.ID, err)
			}
		} else {
			log.Printf("discovery: fetch openapi %s: %v", a.ID, err)
			// Keep last good OpenAPI on transient fetch failure.
			if a.OpenAPIJSON != "" {
				openAPI = []byte(a.OpenAPIJSON)
			}
		}
	} else {
		a.OpenAPIJSON = ""
	}

	var mcpTools []MCPTool
	r.mu.RLock()
	prev, hadPrev := r.cache[id]
	r.mu.RUnlock()
	if doc.MCPURL != "" {
		if tools, err := r.Client.FetchMCPTools(ctx, a.BaseURL, doc.MCPURL, a.DiscoveryKey); err == nil {
			mcpTools = tools
		} else {
			log.Printf("discovery: fetch mcp tools %s: %v", a.ID, err)
			// Keep last good MCP catalog on transient fetch failure.
			if hadPrev {
				mcpTools = prev.MCPTools
			}
		}
	}

	healthPath := ""
	if doc.Health != nil {
		healthPath = doc.Health.Path
	}
	ok, msg := r.Client.CheckHealth(ctx, a.BaseURL, healthPath)
	a.Healthy = ok
	a.HealthMessage = msg

	r.mu.Lock()
	r.cache[id] = AppSnapshot{
		ID: a.ID, Enabled: a.Enabled, NavPrefix: a.NavPrefix,
		CategoryOverride: a.CategoryOverride, Doc: doc, Permissions: perms,
		OpenAPI: openAPI, MCPTools: mcpTools, Healthy: ok, Stale: false,
	}
	r.mu.Unlock()

	return r.Store.UpdateDockedApp(ctx, a)
}

// StartPoller runs periodic refresh.
func (r *Registry) StartPoller(ctx context.Context, every time.Duration) {
	if every <= 0 {
		every = 5 * time.Minute
	}
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				r.RefreshAll(ctx)
			}
		}
	}()
}

// FindRoute finds the matching discovery route for a request path/method.
func FindRoute(doc *Document, path, method string) *Route {
	if doc == nil {
		return nil
	}
	for i := range doc.Routes {
		rt := &doc.Routes[i]
		if !RoutePatternMatch(rt.Path, path) {
			continue
		}
		if len(rt.Methods) > 0 {
			ok := false
			for _, m := range rt.Methods {
				if equalFold(m, method) {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		return rt
	}
	return nil
}

// RoutePatternMatch is re-exported via iam; local copy to avoid cycle.
func RoutePatternMatch(pattern, path string) bool {
	pattern = normalize(pattern)
	path = normalize(path)
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(path) >= len(prefix) && path[:len(prefix)] == prefix
	}
	return pattern == path
}

func normalize(p string) string {
	if p == "" {
		return "/"
	}
	if p[0] != '/' {
		p = "/" + p
	}
	return p
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
