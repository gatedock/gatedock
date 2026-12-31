package gateway

import (
	"context"
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

type soleGrantView struct {
	store.Grant
	PrincipalName string `json:"principal_name,omitempty"`
}

func (s *Server) providerIndex(ctx context.Context) *iam.ProviderIndex {
	apps, err := s.Store.ListDockedApps(ctx)
	if err != nil {
		return iam.NewProviderIndex(nil)
	}
	return iam.ProvidersFromApps(apps)
}

func annotateGrant(g *store.Grant, idx *iam.ProviderIndex) {
	if g == nil {
		return
	}
	g.Status, g.StatusNote = idx.GrantStatus(g.Path)
}

func (s *Server) annotateGrants(ctx context.Context, grants []store.Grant) []store.Grant {
	idx := s.providerIndex(ctx)
	for i := range grants {
		annotateGrant(&grants[i], idx)
	}
	return grants
}

func (s *Server) handleAdminAppSoleGrants(w http.ResponseWriter, r *http.Request, appID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	if _, err := s.Store.GetDockedApp(r.Context(), appID); err != nil {
		http.Error(w, "not found", 404)
		return
	}
	grants, err := s.soleProvidedGrants(r.Context(), appID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{
		"app_id": appID,
		"grants": grants,
	})
}

func (s *Server) soleProvidedGrants(ctx context.Context, appID string) ([]soleGrantView, error) {
	idx := s.providerIndex(ctx)
	all, err := s.Store.ListAllGrants(ctx)
	if err != nil {
		return nil, err
	}
	principals, err := s.Store.ListPrincipals(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]store.Principal, len(principals))
	for _, p := range principals {
		byID[p.ID] = p
	}
	sole := iam.SoleProvidedGrants(all, byID, idx, appID)
	out := make([]soleGrantView, 0, len(sole))
	for _, g := range sole {
		view := soleGrantView{Grant: g}
		if p, ok := byID[g.PrincipalID]; ok {
			view.PrincipalType = p.Type
			view.PrincipalName = firstAuditName(p.DisplayName, p.Slug, p.ID)
		}
		out = append(out, view)
	}
	return out, nil
}

func deleteGrantsRequested(r *http.Request) bool {
	v := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("delete_grants")))
	return v == "1" || v == "true"
}

func (s *Server) deleteSoleProvidedGrants(r *http.Request, appID string) error {
	grants, err := s.soleProvidedGrants(r.Context(), appID)
	if err != nil {
		return err
	}
	for _, g := range grants {
		grant := g.Grant
		if err := s.Store.DeleteGrant(r.Context(), grant.ID); err != nil {
			return err
		}
		s.auditIAM(r, "grant.delete", s.grantAuditNote(r.Context(), "revoked", &grant), &grant)
	}
	return nil
}
