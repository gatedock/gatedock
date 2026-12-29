package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

// Registry caches App Discovery for all Docked Apps and refreshes periodically.
type Registry struct {
	Store  store.Store
	Client *Client
	// AfterRefresh is called after a successful discovery refresh and role sync.
	AfterRefresh func()
	mu           sync.RWMutex
	cache        map[string]AppSnapshot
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

// Remove drops a Docked App from the in-memory discovery cache.
func (r *Registry) Remove(id string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	delete(r.cache, id)
	r.mu.Unlock()
}

func (r *Registry) putCache(snap AppSnapshot) {
	r.mu.Lock()
	r.cache[snap.ID] = snap
	r.mu.Unlock()
}

func snapshotFromApp(a store.DockedApp) AppSnapshot {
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
		if cat, err := ParsePermissionsJSON([]byte(a.PermissionsJSON)); err == nil {
			snap.Permissions = cat
		}
	}
	if a.OpenAPIJSON != "" {
		snap.OpenAPI = []byte(a.OpenAPIJSON)
	}
	return snap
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
		r.cache[a.ID] = snapshotFromApp(a)
	}
	return nil
}

// RefreshAll refreshes every enabled Docked App and drops cache entries for
// apps that were removed from inventory.
func (r *Registry) RefreshAll(ctx context.Context) {
	apps, err := r.Store.ListDockedApps(ctx)
	if err != nil {
		log.Printf("discovery: list apps: %v", err)
		return
	}
	seen := make(map[string]struct{}, len(apps))
	for _, a := range apps {
		seen[a.ID] = struct{}{}
		if !a.Enabled {
			r.putCache(snapshotFromApp(a))
			continue
		}
		if err := r.RefreshOne(ctx, a.ID); err != nil {
			log.Printf("discovery: refresh %s: %v", a.ID, err)
		}
	}
	r.mu.Lock()
	for id := range r.cache {
		if _, ok := seen[id]; !ok {
			delete(r.cache, id)
		}
	}
	r.mu.Unlock()
}

func applyResolvedInventory(a *store.DockedApp, doc *Document, healthURL string) {
	a.AppVersion = doc.Version
	a.DefaultUIMode = doc.EffectiveUIMode()
	a.HealthURL = healthURL
	if b, err := json.Marshal(doc.Provides); err == nil {
		if doc.Provides == nil {
			a.ProvidesJSON = "[]"
		} else {
			a.ProvidesJSON = string(b)
		}
	}
	if b, err := json.Marshal(doc.Requires); err == nil {
		if doc.Requires == nil {
			a.RequiresJSON = "[]"
		} else {
			a.RequiresJSON = string(b)
		}
	}
	if b, err := json.Marshal(doc.Packages); err == nil {
		if doc.Packages == nil {
			a.PackagesJSON = "[]"
		} else {
			a.PackagesJSON = string(b)
		}
	}
}

// RefreshOne refreshes a single Docked App.
func (r *Registry) RefreshOne(ctx context.Context, id string) error {
	a, err := r.Store.GetDockedApp(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			r.Remove(id)
		}
		return err
	}
	if !a.Enabled {
		// Keep the last discovery document so a later enable can restore nav
		// immediately, but mark the cache entry disabled so nav and proxy stop.
		snap := snapshotFromApp(*a)
		if prev, ok := r.Get(id); ok {
			if snap.Doc == nil {
				snap.Doc = prev.Doc
			}
			if snap.Permissions == nil {
				snap.Permissions = prev.Permissions
			}
			if len(snap.OpenAPI) == 0 {
				snap.OpenAPI = prev.OpenAPI
			}
			if len(snap.MCPTools) == 0 {
				snap.MCPTools = prev.MCPTools
			}
		}
		snap.Enabled = false
		r.putCache(snap)
		return nil
	}
	if a.Core {
		// Core apps are served in-process; discovery JSON is already set.
		r.mu.Lock()
		snap := snapshotFromApp(*a)
		snap.Healthy = true
		snap.Stale = false
		r.cache[id] = snap
		r.mu.Unlock()
		a.Healthy = true
		a.Stale = false
		now := time.Now().UTC()
		a.LastDiscoveryAt = &now
		if snap.Doc != nil {
			applyResolvedInventory(a, snap.Doc, snap.Doc.HealthURL)
		}
		if err := r.Store.UpdateDockedApp(ctx, a); err != nil {
			return err
		}
		return r.syncAppRoles(ctx, id, snap.Doc)
	}

	resolved, err := r.Client.Discover(ctx, a.BaseURL, a.DiscoveryPath, a.DiscoveryKey, a.ID)
	if err != nil {
		a.Stale = true
		a.Healthy = false
		a.HealthMessage = err.Error()
		_ = r.Store.UpdateDockedApp(ctx, a)
		return err
	}
	doc := resolved.Doc
	a.DiscoveryJSON = string(resolved.Raw)
	a.Stale = false
	now := time.Now().UTC()
	a.LastDiscoveryAt = &now
	applyResolvedInventory(a, doc, resolved.HealthURL)

	perms := resolved.Permissions
	if perms != nil {
		if b, err := json.Marshal(doc.Permissions); err == nil {
			a.PermissionsJSON = string(b)
		}
	}

	var openAPI []byte
	if len(resolved.OpenAPI) > 0 {
		if rewritten, err := RewriteOpenAPIForGateway(resolved.OpenAPI, a.ID); err == nil {
			a.OpenAPIJSON = string(rewritten)
			openAPI = rewritten
		} else {
			a.Stale = true
			a.HealthMessage = err.Error()
			_ = r.Store.UpdateDockedApp(ctx, a)
			return err
		}
	} else {
		a.OpenAPIJSON = ""
	}

	var mcpTools []MCPTool
	r.mu.RLock()
	prev, hadPrev := r.cache[id]
	r.mu.RUnlock()
	if doc.MCPURL != "" {
		if tools, err := r.Client.FetchMCPTools(ctx, resolved.BaseURL, doc.MCPURL, a.DiscoveryKey); err == nil {
			mcpTools = expandMCPTools(tools, a.ID)
		} else {
			log.Printf("discovery: fetch mcp tools %s: %v", a.ID, err)
			// Keep last good MCP catalog on transient fetch failure.
			if hadPrev {
				mcpTools = prev.MCPTools
			}
		}
	}

	ok, msg := true, "ok"
	if doc.Health != "" {
		ok, msg = r.Client.CheckHealth(ctx, resolved.HealthURL)
	}
	a.Healthy = ok
	a.HealthMessage = msg
	a.HealthURL = resolved.HealthURL

	r.mu.Lock()
	r.cache[id] = AppSnapshot{
		ID: a.ID, Enabled: a.Enabled, NavPrefix: a.NavPrefix,
		CategoryOverride: a.CategoryOverride, Doc: doc, Permissions: perms,
		OpenAPI: openAPI, MCPTools: mcpTools, Healthy: ok, Stale: false,
	}
	r.mu.Unlock()

	if err := r.Store.UpdateDockedApp(ctx, a); err != nil {
		return err
	}
	return r.syncAppRoles(ctx, id, doc)
}

func rolesFromDoc(doc *Document) []store.AppProvidedRole {
	if doc == nil || len(doc.Roles) == 0 {
		return nil
	}
	out := make([]store.AppProvidedRole, 0, len(doc.Roles))
	for _, r := range doc.Roles {
		out = append(out, store.AppProvidedRole{
			Slug: r.Slug, Name: r.Name, Description: r.Description,
			Permissions: append([]string(nil), r.Permissions...),
		})
	}
	return out
}

func (r *Registry) syncAppRoles(ctx context.Context, appID string, doc *Document) error {
	if r.Store == nil {
		return nil
	}
	if _, err := r.Store.SyncAppRoles(ctx, appID, rolesFromDoc(doc)); err != nil {
		return err
	}
	if r.AfterRefresh != nil {
		r.AfterRefresh()
	}
	return nil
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

func expandMCPTools(tools []MCPTool, appID string) []MCPTool {
	for i := range tools {
		g := gatedockMeta(tools[i].Meta)
		if g == nil {
			continue
		}
		if req, ok := g["requires"].(string); ok && req != "" {
			if exp, err := ExpandAppID(req, appID); err == nil {
				g["requires"] = exp
			}
		}
	}
	return tools
}

// FindRoute finds the matching discovery route for a request path/method.
func FindRoute(doc *Document, path, method string) *Route {
	if doc == nil {
		return nil
	}
	routes := doc.Routes
	if len(routes) == 0 {
		routes = []Route{{Path: "/*"}}
	}
	for i := range routes {
		rt := &routes[i]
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
