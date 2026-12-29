package gateway

import (
	"net/http"
	"sort"
	"strings"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/discovery"
)

// handleOpenAPI serves GET /api/openapi (catalog) and GET /api/openapi/<id>.json (filtered spec).
func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := auth.FromContext(r.Context())
	if id == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/openapi")
	rest = strings.TrimPrefix(rest, "/")
	if rest == "" {
		s.serveOpenAPICatalog(w, id)
		return
	}
	appID := strings.TrimSuffix(rest, ".json")
	if appID == "" || strings.Contains(appID, "/") {
		http.NotFound(w, r)
		return
	}
	s.serveOpenAPISpec(w, r, id, appID)
}

func (s *Server) openAPIAllow(id *auth.Identity) func(appID, grantPath string) bool {
	return func(appID, grantPath string) bool {
		_ = appID
		return s.identityAllows(id, grantPath)
	}
}

func (s *Server) serveOpenAPICatalog(w http.ResponseWriter, id *auth.Identity) {
	allow := s.openAPIAllow(id)
	snaps := s.Registry.Snapshot()
	sort.Slice(snaps, func(i, j int) bool { return snaps[i].ID < snaps[j].ID })
	apps := make([]discovery.CatalogApp, 0)
	for _, snap := range snaps {
		if !snap.Enabled || snap.Doc == nil || len(snap.OpenAPI) == 0 {
			continue
		}
		entry, err := discovery.BuildCatalogEntry(snap.ID, snap.Doc.Name, snap.Doc.Version, snap.OpenAPI, allow)
		if err != nil || entry == nil {
			continue
		}
		apps = append(apps, *entry)
	}
	writeJSON(w, map[string]any{"apps": apps})
}

func (s *Server) serveOpenAPISpec(w http.ResponseWriter, r *http.Request, id *auth.Identity, appID string) {
	snap, ok := s.Registry.Get(appID)
	if !ok || !snap.Enabled || snap.Doc == nil || len(snap.OpenAPI) == 0 {
		http.NotFound(w, r)
		return
	}
	allow := s.openAPIAllow(id)
	filtered, err := discovery.FilterOpenAPI(snap.OpenAPI, appID, allow)
	if err != nil {
		http.Error(w, `{"error":"invalid openapi cache"}`, http.StatusInternalServerError)
		return
	}
	// Hide the whole spec when the user has no allowed operations (default deny).
	entry, err := discovery.BuildCatalogEntry(appID, snap.Doc.Name, snap.Doc.Version, snap.OpenAPI, allow)
	if err != nil || entry == nil {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(filtered)
	_, _ = w.Write([]byte("\n"))
}

// userSeesOpenAPIDocs reports whether the API Docs nav item should appear.
func userSeesOpenAPIDocs(id *auth.Identity, s *Server) bool {
	allow := s.openAPIAllow(id)
	for _, snap := range s.Registry.Snapshot() {
		if !snap.Enabled || snap.Doc == nil || len(snap.OpenAPI) == 0 {
			continue
		}
		entry, err := discovery.BuildCatalogEntry(snap.ID, snap.Doc.Name, snap.Doc.Version, snap.OpenAPI, allow)
		if err == nil && entry != nil {
			return true
		}
	}
	return false
}
