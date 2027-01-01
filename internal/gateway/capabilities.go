package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/slug"
	"github.com/gatedock/gatedock/internal/store"
)

// PermMetadataRead lets a caller scan enabled Docked App metadata.
const PermMetadataRead = "/Gateway/Metadata/Read"

type inventoryApp struct {
	store.DockedApp
	Provides               []discovery.Capability  `json:"provides"`
	Requires               []discovery.Requirement `json:"requires"`
	Dependents             []string                `json:"dependents"`
	LastProviderDependents []string                `json:"last_provider_dependents"`
	Degraded               bool                    `json:"degraded"`
	DegradedReason         string                  `json:"degraded_reason,omitempty"`
}

type metadataScanApp struct {
	ID             string                  `json:"id"`
	Name           string                  `json:"name"`
	Version        string                  `json:"version,omitempty"`
	Healthy        bool                    `json:"healthy"`
	Degraded       bool                    `json:"degraded"`
	DegradedReason string                  `json:"degraded_reason,omitempty"`
	Provides       []discovery.Capability  `json:"provides"`
	Requires       []discovery.Requirement `json:"requires"`
}

func (s *Server) capabilityStates() []discovery.AppCapabilityState {
	if s.Registry == nil {
		return nil
	}
	return s.Registry.CapabilityStates()
}

func (s *Server) degradedFor(appID string) (bool, string) {
	return discovery.DegradedStatus(s.capabilityStates(), appID)
}

func (s *Server) enrichInventoryApp(a store.DockedApp) inventoryApp {
	states := s.capabilityStates()
	provides, requires := providesRequiresFromApp(a, s.Registry)
	degraded, reason := discovery.DegradedStatus(states, a.ID)
	deps := discovery.DependentsOf(states, a.ID)
	if deps == nil {
		deps = []string{}
	}
	last := discovery.LastProviderDependents(states, a.ID)
	if last == nil {
		last = []string{}
	}
	if provides == nil {
		provides = []discovery.Capability{}
	}
	if requires == nil {
		requires = []discovery.Requirement{}
	}
	return inventoryApp{
		DockedApp:              a,
		Provides:               provides,
		Requires:               requires,
		Dependents:             deps,
		LastProviderDependents: last,
		Degraded:               degraded,
		DegradedReason:         reason,
	}
}

func providesRequiresFromApp(a store.DockedApp, reg *discovery.Registry) ([]discovery.Capability, []discovery.Requirement) {
	if reg != nil {
		if snap, ok := reg.Get(a.ID); ok && snap.Doc != nil {
			return snap.Doc.Provides, snap.Doc.Requires
		}
	}
	var provides []discovery.Capability
	var requires []discovery.Requirement
	if strings.TrimSpace(a.ProvidesJSON) != "" {
		_ = json.Unmarshal([]byte(a.ProvidesJSON), &provides)
	}
	if strings.TrimSpace(a.RequiresJSON) != "" {
		_ = json.Unmarshal([]byte(a.RequiresJSON), &requires)
	}
	return provides, requires
}

func (s *Server) handleCapabilityLookup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	typ := strings.TrimPrefix(r.URL.Path, "/api/capabilities/")
	typ = strings.Trim(typ, "/")
	if typ == "" || strings.Contains(typ, "/") {
		http.Error(w, `{"error":"capability type required"}`, http.StatusBadRequest)
		return
	}
	if err := slug.Validate(typ); err != nil {
		http.Error(w, `{"error":"capability type `+jsonEscape(typ)+` `+jsonEscape(err.Error())+`"}`, http.StatusBadRequest)
		return
	}
	matches := discovery.LookupProviders(s.capabilityStates(), typ)
	providers := make([]map[string]any, 0, len(matches))
	for _, match := range matches {
		name := match.App.ID
		if s.Registry != nil {
			if snap, found := s.Registry.Get(match.App.ID); found && snap.Doc != nil && snap.Doc.Name != "" {
				name = snap.Doc.Name
			}
		}
		providers = append(providers, map[string]any{
			"id":       match.App.ID,
			"name":     name,
			"healthy":  match.App.Healthy,
			"metadata": jsonRawOrNil(match.Cap.Metadata),
		})
	}
	writeJSON(w, map[string]any{
		"type":      typ,
		"providers": providers,
	})
}

func jsonRawOrNil(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	return raw
}

func (s *Server) handleMetadataScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := auth.FromContext(r.Context())
	if !s.identityAllows(id, PermMetadataRead) {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	filter := strings.TrimSpace(r.URL.Query().Get("type"))
	states := s.capabilityStates()
	out := make([]metadataScanApp, 0, len(states))
	for _, st := range states {
		if !st.Enabled {
			continue
		}
		if filter != "" && !appHasCapability(st, filter) {
			continue
		}
		degraded, reason := discovery.DegradedStatus(states, st.ID)
		name := st.ID
		version := ""
		if s.Registry != nil {
			if snap, ok := s.Registry.Get(st.ID); ok && snap.Doc != nil {
				if snap.Doc.Name != "" {
					name = snap.Doc.Name
				}
				version = snap.Doc.Version
			}
		}
		provides := st.Provides
		requires := st.Requires
		if provides == nil {
			provides = []discovery.Capability{}
		}
		if requires == nil {
			requires = []discovery.Requirement{}
		}
		out = append(out, metadataScanApp{
			ID: st.ID, Name: name, Version: version, Healthy: st.Healthy,
			Degraded: degraded, DegradedReason: reason,
			Provides: provides, Requires: requires,
		})
	}
	writeJSON(w, map[string]any{"apps": out})
}

func appHasCapability(st discovery.AppCapabilityState, typ string) bool {
	for _, c := range st.Provides {
		if c.Type == typ {
			return true
		}
	}
	for _, req := range st.Requires {
		if req.Capability == typ {
			return true
		}
	}
	return false
}

func (s *Server) providerOverlaps(appID string, provides []discovery.Capability) []discovery.ProviderOverlap {
	overlaps := discovery.ProviderOverlaps(s.capabilityStates(), appID, provides)
	if overlaps == nil {
		return []discovery.ProviderOverlap{}
	}
	return overlaps
}

func (s *Server) previewProviderOverlaps(ctx context.Context, appID, baseURL, metadataURL string, enabled bool) ([]discovery.Capability, []discovery.ProviderOverlap, error) {
	if !enabled {
		return []discovery.Capability{}, []discovery.ProviderOverlap{}, nil
	}
	if s.Registry == nil || s.Registry.Client == nil {
		return nil, nil, fmt.Errorf("discovery client unavailable")
	}
	resolved, err := s.Registry.Client.Discover(ctx, baseURL, metadataURL, appID, "")
	if err != nil {
		return nil, nil, err
	}
	provides := []discovery.Capability{}
	if resolved != nil && resolved.Doc != nil {
		provides = resolved.Doc.Provides
		if provides == nil {
			provides = []discovery.Capability{}
		}
	}
	return provides, s.providerOverlaps(appID, provides), nil
}

// unmetHardRequireMessage is the dock/enable error when a hard require is unmet.
func (s *Server) unmetHardRequireMessage(appID string) string {
	degraded, reason := s.degradedFor(appID)
	if !degraded {
		return ""
	}
	if strings.TrimSpace(reason) == "" {
		reason = "a hard dependency is missing, disabled, or unhealthy"
	}
	return "cannot dock " + appID + ": " + reason
}
