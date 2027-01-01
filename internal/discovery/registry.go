package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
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
	// ExclusiveTypes are capability types that allow only one enabled provider.
	// The Gateway sets this list; Docked Apps cannot opt into it.
	ExclusiveTypes map[string]bool
	mu             sync.RWMutex
	cache          map[string]AppSnapshot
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
	r.recomputeDegraded()
}

func (r *Registry) putCache(snap AppSnapshot) {
	r.mu.Lock()
	r.cache[snap.ID] = snap
	r.mu.Unlock()
	r.recomputeDegraded()
}

func snapshotProvidesRequires(a store.DockedApp, doc *Document) ([]Capability, []Requirement) {
	if doc != nil {
		return doc.Provides, doc.Requires
	}
	var provides []Capability
	var requires []Requirement
	if strings.TrimSpace(a.ProvidesJSON) != "" {
		_ = json.Unmarshal([]byte(a.ProvidesJSON), &provides)
	}
	if strings.TrimSpace(a.RequiresJSON) != "" {
		_ = json.Unmarshal([]byte(a.RequiresJSON), &requires)
	}
	return provides, requires
}

// CapabilityStates returns the current inventory view used for providers and dependents.
func (r *Registry) CapabilityStates() []AppCapabilityState {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]AppCapabilityState, 0, len(r.cache))
	for _, snap := range r.cache {
		provides, requires := snapshotProvidesRequires(store.DockedApp{}, snap.Doc)
		out = append(out, AppCapabilityState{
			ID: snap.ID, Enabled: snap.Enabled, Healthy: snap.Healthy,
			Provides: provides, Requires: requires,
		})
	}
	return out
}

func (r *Registry) recomputeDegraded() {
	if r == nil {
		return
	}
	states := r.CapabilityStates()
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, snap := range r.cache {
		degraded, _ := DegradedStatus(states, id)
		snap.Degraded = degraded
		r.cache[id] = snap
	}
}

func (r *Registry) providerConflict(appID string, provides []Capability) error {
	return EnabledProviderConflict(r.CapabilityStates(), appID, provides, r.ExclusiveTypes)
}

func snapshotFromApp(a store.DockedApp) AppSnapshot {
	snap := AppSnapshot{
		ID: a.ID, Enabled: a.Enabled, NavLabelOverride: a.NavLabelOverride,
		CategoryOverride: a.CategoryOverride, Healthy: a.Healthy,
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
	r.cache = map[string]AppSnapshot{}
	for _, a := range apps {
		r.cache[a.ID] = snapshotFromApp(a)
	}
	r.mu.Unlock()
	r.recomputeDegraded()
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
	byID := make(map[string]store.DockedApp, len(apps))
	states := make([]AppCapabilityState, 0, len(apps))
	for _, a := range apps {
		seen[a.ID] = struct{}{}
		byID[a.ID] = a
		var doc *Document
		if a.DiscoveryJSON != "" {
			doc, _ = ParseDocument([]byte(a.DiscoveryJSON))
		}
		provides, requires := snapshotProvidesRequires(a, doc)
		states = append(states, AppCapabilityState{
			ID: a.ID, Enabled: a.Enabled, Healthy: a.Healthy,
			Provides: provides, Requires: requires,
		})
	}
	for _, id := range RefreshOrder(states) {
		a := byID[id]
		if !a.Enabled {
			// Disabled Docked Apps stay in cache from the last stored document.
			// Skip metadata and MCP fetches until the app is enabled again.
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

func applyResolvedInventory(a *store.DockedApp, doc *Document) {
	a.AppVersion = doc.Version
	a.DefaultUIMode = doc.EffectiveUIMode()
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
		snap := snapshotFromApp(*a)
		snap.Healthy = true
		if snap.Doc != nil {
			if err := r.providerConflict(id, snap.Doc.Provides); err != nil {
				return err
			}
		}
		r.putCache(snap)
		a.Healthy = true
		a.HealthFailures = 0
		a.HealthMessage = "ok"
		now := time.Now().UTC()
		a.LastDiscoveryAt = &now
		if snap.Doc != nil {
			applyResolvedInventory(a, snap.Doc)
		}
		if err := r.Store.UpdateDockedApp(ctx, a); err != nil {
			return err
		}
		return r.syncAppRoles(ctx, id, snap.Doc)
	}

	resolved, err := r.Client.Discover(ctx, a.BaseURL, a.MetadataURL, a.ID, a.MetadataETag)
	if err != nil {
		return r.recordFetchFailure(ctx, a, err)
	}

	var doc *Document
	var perms *PermissionsCatalog
	var openAPI []byte
	if resolved.NotModified {
		if strings.TrimSpace(a.DiscoveryJSON) == "" {
			return r.recordFetchFailure(ctx, a, fmt.Errorf("discovery %s: 304 without cached metadata", resolved.ManifestURL))
		}
		snap := snapshotFromApp(*a)
		if snap.Doc == nil {
			return r.recordFetchFailure(ctx, a, fmt.Errorf("discovery %s: cached metadata is unreadable", resolved.ManifestURL))
		}
		doc = snap.Doc
		perms = snap.Permissions
		openAPI = snap.OpenAPI
		if resolved.ETag != "" {
			a.MetadataETag = resolved.ETag
		}
	} else {
		doc = resolved.Doc
		a.DiscoveryJSON = string(resolved.Raw)
		a.MetadataETag = resolved.ETag
		applyResolvedInventory(a, doc)

		perms = resolved.Permissions
		if perms != nil {
			if b, err := json.Marshal(doc.Permissions); err == nil {
				a.PermissionsJSON = string(b)
			}
		}

		if len(resolved.OpenAPI) > 0 {
			rewritten, err := RewriteOpenAPIForGateway(resolved.OpenAPI, a.ID)
			if err != nil {
				return r.recordFetchFailure(ctx, a, err)
			}
			a.OpenAPIJSON = string(rewritten)
			openAPI = rewritten
		} else {
			a.OpenAPIJSON = ""
		}
	}

	var conflict error
	if doc != nil {
		conflict = r.providerConflict(id, doc.Provides)
	}

	now := time.Now().UTC()
	a.LastDiscoveryAt = &now
	a.Healthy = true
	a.HealthFailures = 0
	a.HealthMessage = "ok"

	var mcpTools []MCPTool
	r.mu.RLock()
	prev, hadPrev := r.cache[id]
	r.mu.RUnlock()
	baseURL := resolved.BaseURL
	if baseURL == "" {
		baseURL = strings.TrimRight(a.BaseURL, "/")
	}
	if doc.MCPURL != "" {
		if tools, err := r.Client.FetchMCPTools(ctx, baseURL, doc.MCPURL, a.ID); err == nil {
			mcpTools = expandMCPTools(tools, a.ID)
		} else {
			log.Printf("discovery: fetch mcp tools %s: %v", a.ID, err)
			// Keep last good MCP catalog on transient fetch failure.
			if hadPrev {
				mcpTools = prev.MCPTools
			}
		}
	}

	r.putCache(AppSnapshot{
		ID: a.ID, Enabled: a.Enabled, NavLabelOverride: a.NavLabelOverride,
		CategoryOverride: a.CategoryOverride, Doc: doc, Permissions: perms,
		OpenAPI: openAPI, MCPTools: mcpTools, Healthy: true,
	})

	if err := r.Store.UpdateDockedApp(ctx, a); err != nil {
		return err
	}
	if err := r.syncAppRoles(ctx, id, doc); err != nil {
		return err
	}
	return conflict
}

// HealthDownAfterFailures is the consecutive metadata-fetch failures required
// before a Docked App is marked down. Recovery happens on the first success.
const HealthDownAfterFailures = 2

func (r *Registry) recordFetchFailure(ctx context.Context, a *store.DockedApp, fetchErr error) error {
	a.HealthFailures++
	a.HealthMessage = fetchErr.Error()
	if a.HealthFailures >= HealthDownAfterFailures {
		a.Healthy = false
	} else {
		a.Healthy = true
	}
	_ = r.Store.UpdateDockedApp(ctx, a)

	snap := snapshotFromApp(*a)
	if prev, ok := r.Get(a.ID); ok {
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
	snap.Healthy = a.Healthy
	r.putCache(snap)
	return fetchErr
}

func rolesFromDoc(doc *Document) []store.AppProvidedRole {
	if doc == nil || len(doc.Roles) == 0 {
		return nil
	}
	out := make([]store.AppProvidedRole, 0, len(doc.Roles))
	for _, r := range doc.Roles {
		out = append(out, store.AppProvidedRole{
			Slug: r.RoleID, Name: r.Name, Description: r.Description,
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
