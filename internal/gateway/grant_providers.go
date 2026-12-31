package gateway

import (
	"context"
	"net/http"
	"sort"
	"strings"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

type soleGrantView struct {
	store.Grant
	PrincipalName string `json:"principal_name,omitempty"`
}

type managedRoleView struct {
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	AssigneeCount int    `json:"assignee_count"`
}

type managedRoleCleanup struct {
	Roles  []store.Principal
	Grants []store.Grant
	Edges  []store.PrincipalEdge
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
	apps, _ := s.Store.ListDockedApps(ctx)
	principals, _ := s.Store.ListPrincipals(ctx)
	byID := make(map[string]store.Principal, len(principals))
	for _, p := range principals {
		byID[p.ID] = p
	}
	for i := range grants {
		annotateGrant(&grants[i], idx)
		if grants[i].Status != "" {
			continue
		}
		if p, ok := byID[grants[i].PrincipalID]; ok {
			grants[i].Status, grants[i].StatusNote = iam.ManagedRoleGrantStatus(p, apps)
		}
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
	roles, err := s.managedRolesForDelete(r.Context(), appID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{
		"app_id":        appID,
		"grants":        grants,
		"managed_roles": roles,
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

func (s *Server) managedRolesForDelete(ctx context.Context, appID string) ([]managedRoleView, error) {
	cleanup, err := s.managedRoleCleanup(ctx, appID)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, e := range cleanup.Edges {
		counts[e.InheritsFromID]++
	}
	out := make([]managedRoleView, 0, len(cleanup.Roles))
	for _, role := range cleanup.Roles {
		out = append(out, managedRoleView{
			ID:            role.ID,
			Slug:          role.Slug,
			Name:          firstAuditName(role.DisplayName, role.Slug, role.ID),
			AssigneeCount: counts[role.ID],
		})
	}
	return out, nil
}

func (s *Server) managedRoleCleanup(ctx context.Context, appID string) (managedRoleCleanup, error) {
	var out managedRoleCleanup
	principals, err := s.Store.ListPrincipals(ctx)
	if err != nil {
		return out, err
	}
	roleIDs := map[string]bool{}
	for _, p := range principals {
		if p.Type == store.PrincipalRole && p.ManagedBy == appID {
			out.Roles = append(out.Roles, p)
			roleIDs[p.ID] = true
		}
	}
	sort.Slice(out.Roles, func(i, j int) bool {
		if out.Roles[i].Slug != out.Roles[j].Slug {
			return out.Roles[i].Slug < out.Roles[j].Slug
		}
		return out.Roles[i].ID < out.Roles[j].ID
	})
	if len(roleIDs) == 0 {
		return out, nil
	}
	grants, err := s.Store.ListAllGrants(ctx)
	if err != nil {
		return out, err
	}
	for _, g := range grants {
		if roleIDs[g.PrincipalID] {
			out.Grants = append(out.Grants, g)
		}
	}
	edges, err := s.Store.ListPrincipalEdges(ctx)
	if err != nil {
		return out, err
	}
	for _, e := range edges {
		if roleIDs[e.InheritsFromID] || roleIDs[e.SubjectID] {
			out.Edges = append(out.Edges, e)
		}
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

func (s *Server) auditManagedRoleCleanup(r *http.Request, cleanup managedRoleCleanup) {
	byID := map[string]store.Principal{}
	for _, role := range cleanup.Roles {
		byID[role.ID] = role
	}
	for _, g := range cleanup.Grants {
		grant := g
		role := byID[grant.PrincipalID]
		note := "revoked " + grant.Path + " from " + quotedAuditRef("role", firstAuditName(role.Slug, role.DisplayName), role.ID)
		s.auditIAM(r, "grant.delete", note, &grant)
	}
	for _, e := range cleanup.Edges {
		role, ok := byID[e.InheritsFromID]
		if !ok {
			role = byID[e.SubjectID]
		}
		roleRef := quotedAuditRef("role", firstAuditName(role.Slug, role.DisplayName), role.ID)
		subject := s.principalAuditRef(r.Context(), "", e.SubjectID)
		if p, err := s.Store.GetPrincipal(r.Context(), e.SubjectID); err == nil && p != nil && p.Type == store.PrincipalRole {
			s.auditIAM(r, "role.uninherit", quotedAuditRef("role", firstAuditName(p.DisplayName, p.Slug), p.ID)+" removed inheritance of "+roleRef, map[string]string{
				"role_id": e.SubjectID, "inherits": e.InheritsFromID,
			})
			continue
		}
		s.auditIAM(r, "role.unassign", "unassigned "+roleRef+" from "+subject, map[string]string{
			"principal_id": e.SubjectID, "role_id": e.InheritsFromID,
		})
	}
	for _, role := range cleanup.Roles {
		s.auditIAM(r, "role.delete", "deleted "+quotedAuditRef("role", firstAuditName(role.Slug, role.DisplayName), role.ID), map[string]string{
			"role": role.Slug, "role_id": role.ID, "managed_by": role.ManagedBy,
		})
	}
}
