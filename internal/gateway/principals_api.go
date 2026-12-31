package gateway

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

type principalRow struct {
	Type        string `json:"type"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email,omitempty"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled"`
	StatusNote  string `json:"status_note,omitempty"`
	ManagedBy   string `json:"managed_by,omitempty"`
	BuiltIn     bool   `json:"built_in,omitempty"`
	Slug        string `json:"slug,omitempty"`
	Label       string `json:"label,omitempty"`
}

type memberRow struct {
	PrincipalType string `json:"principal_type"`
	PrincipalID   string `json:"principal_id"`
	Name          string `json:"name"`
	DisplayName   string `json:"display_name"`
}

func (s *Server) handleAdminPrincipals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	out := make([]principalRow, 0)

	users, err := s.Store.ListUsers(ctx)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	for _, u := range users {
		out = append(out, principalRow{
			Type: store.PrincipalUser, ID: u.ID, Name: u.Username,
			DisplayName: firstNonEmpty(u.DisplayName, u.Username), Email: u.Email, Enabled: u.Enabled,
		})
	}

	groups, err := s.Store.ListGroups(ctx)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	for _, g := range groups {
		enabled := true
		if p, err := s.Store.GetPrincipal(ctx, g.ID); err == nil && p != nil {
			enabled = p.Enabled
		}
		out = append(out, principalRow{
			Type: store.PrincipalGroup, ID: g.ID, Name: g.Name, DisplayName: g.Name,
			Description: g.Description, Enabled: enabled,
		})
	}

	roles, err := s.Store.ListRoles(ctx)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	apps, err := s.Store.ListDockedApps(ctx)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	for _, role := range roles {
		name := role.Slug
		if name == "" {
			name = role.Name
		}
		enabled := true
		if p, err := s.Store.GetPrincipal(ctx, role.ID); err == nil && p != nil {
			enabled = p.Enabled
		}
		statusNote := ""
		if !role.BuiltIn && iam.AppDisabled(apps, role.ManagedBy) {
			enabled = false
			statusNote = iam.RoleNoteAppDisabled
		}
		out = append(out, principalRow{
			Type: store.PrincipalRole, ID: role.ID, Name: name,
			DisplayName: firstNonEmpty(role.Label, role.Name, name),
			Description: role.Description, Enabled: enabled, StatusNote: statusNote,
			ManagedBy: role.ManagedBy, BuiltIn: role.BuiltIn, Slug: role.Slug, Label: role.Label,
		})
	}

	accounts, err := s.Store.ListServiceAccounts(ctx)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	for _, sa := range accounts {
		out = append(out, principalRow{
			Type: store.PrincipalService, ID: sa.ID, Name: sa.Name, DisplayName: sa.Name,
			Description: sa.Description, Enabled: sa.Enabled,
		})
	}

	for _, app := range apps {
		principalEnabled := true
		if p, err := s.Store.GetPrincipal(ctx, app.ID); err == nil && p != nil {
			principalEnabled = p.Enabled
		}
		enabled := principalEnabled && app.Enabled
		statusNote := ""
		if !app.Enabled {
			statusNote = iam.RoleNoteAppDisabled
		}
		out = append(out, principalRow{
			Type: store.PrincipalApp, ID: app.ID, Name: app.ID, DisplayName: app.ID,
			Description: app.BaseURL, Enabled: enabled, StatusNote: statusNote,
		})
	}

	writeJSON(w, out)
}

func (s *Server) handleServiceAccount(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/service-accounts/")
	parts := strings.Split(path, "/")
	id := parts[0]
	if id == "" {
		http.Error(w, "not found", 404)
		return
	}
	if len(parts) > 1 {
		switch parts[1] {
		case "roles":
			s.handlePrincipalRoles(w, r, store.PrincipalService, id)
			return
		case "groups":
			s.handlePrincipalGroups(w, r, store.PrincipalService, id)
			return
		default:
			http.Error(w, "not found", 404)
			return
		}
	}
	sa, err := s.Store.GetServiceAccount(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, sa)
	case http.MethodPatch:
		var body struct {
			Name        *string `json:"name"`
			Description *string `json:"description"`
			Enabled     *bool   `json:"enabled"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Name != nil {
			sa.Name = strings.TrimSpace(*body.Name)
		}
		if body.Description != nil {
			sa.Description = *body.Description
		}
		if body.Enabled != nil {
			sa.Enabled = *body.Enabled
		}
		if err := s.Store.UpdateServiceAccount(r.Context(), sa); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		note := "updated " + quotedAuditRef("service account", sa.Name, sa.ID)
		if body.Enabled != nil {
			if *body.Enabled {
				note = "enabled " + quotedAuditRef("service account", sa.Name, sa.ID)
			} else {
				note = "disabled " + quotedAuditRef("service account", sa.Name, sa.ID)
			}
		}
		s.auditIAM(r, "service_account.update", note, map[string]string{
			"service_account": sa.Name, "service_account_id": sa.ID,
		})
		writeJSON(w, sa)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handlePrincipalRoles(w http.ResponseWriter, r *http.Request, principalType, principalID string) {
	switch r.Method {
	case http.MethodGet:
		roles, err := s.Store.ListPrincipalRoles(r.Context(), principalType, principalID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if roles == nil {
			roles = []store.Role{}
		}
		writeJSON(w, roles)
	case http.MethodPost:
		var body struct {
			RoleID string `json:"role_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.RoleID == "" {
			http.Error(w, `{"error":"role_id required"}`, 400)
			return
		}
		if err := s.Store.AssignRole(r.Context(), principalType, principalID, body.RoleID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		role, _ := s.Store.GetRole(r.Context(), body.RoleID)
		s.auditIAM(r, "role.assign", "assigned "+roleAuditRef(role)+" to "+s.principalAuditRef(r.Context(), principalType, principalID), map[string]string{
			"principal_type": principalType, "principal_id": principalID, "role_id": body.RoleID,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	case http.MethodDelete:
		roleID := strings.TrimSpace(r.URL.Query().Get("role_id"))
		if roleID == "" {
			http.Error(w, `{"error":"role_id required"}`, 400)
			return
		}
		if err := s.Store.UnassignRole(r.Context(), principalType, principalID, roleID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		role, _ := s.Store.GetRole(r.Context(), roleID)
		s.auditIAM(r, "role.unassign", "unassigned "+roleAuditRef(role)+" from "+s.principalAuditRef(r.Context(), principalType, principalID), map[string]string{
			"principal_type": principalType, "principal_id": principalID, "role_id": roleID,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleIAMApp(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/apps/")
	parts := strings.Split(path, "/")
	id := parts[0]
	if id == "" {
		http.Error(w, "not found", 404)
		return
	}
	if _, err := s.Store.GetDockedApp(r.Context(), id); err != nil {
		http.Error(w, "not found", 404)
		return
	}
	if len(parts) > 1 {
		switch parts[1] {
		case "roles":
			s.handlePrincipalRoles(w, r, store.PrincipalApp, id)
			return
		case "groups":
			s.handlePrincipalGroups(w, r, store.PrincipalApp, id)
			return
		default:
			http.Error(w, "not found", 404)
			return
		}
	}
	http.Error(w, "not found", 404)
}

func (s *Server) handlePrincipalGroups(w http.ResponseWriter, r *http.Request, principalType, principalID string) {
	switch r.Method {
	case http.MethodGet:
		groups, err := s.Store.ListUserGroups(r.Context(), principalID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if groups == nil {
			groups = []store.Group{}
		}
		writeJSON(w, groups)
	case http.MethodPost:
		var body struct {
			GroupID string `json:"group_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.GroupID == "" {
			http.Error(w, `{"error":"group_id required"}`, 400)
			return
		}
		if err := s.Store.AddUserToGroup(r.Context(), principalID, body.GroupID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		details := map[string]string{
			"principal_type": principalType, "principal_id": principalID, "group_id": body.GroupID,
		}
		if principalType == store.PrincipalService {
			details["service_account_id"] = principalID
		}
		if principalType == store.PrincipalApp {
			details["app_id"] = principalID
		}
		s.auditIAM(r, "member.add", "added "+s.principalAuditRef(r.Context(), principalType, principalID)+" to "+s.principalAuditRef(r.Context(), store.PrincipalGroup, body.GroupID), details)
		writeJSON(w, map[string]string{"status": "ok"})
	case http.MethodDelete:
		groupID := strings.TrimSpace(r.URL.Query().Get("group_id"))
		if groupID == "" {
			http.Error(w, `{"error":"group_id required"}`, 400)
			return
		}
		if err := s.Store.RemoveUserFromGroup(r.Context(), principalID, groupID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		details := map[string]string{
			"principal_type": principalType, "principal_id": principalID, "group_id": groupID,
		}
		if principalType == store.PrincipalService {
			details["service_account_id"] = principalID
		}
		if principalType == store.PrincipalApp {
			details["app_id"] = principalID
		}
		s.auditIAM(r, "member.remove", "removed "+s.principalAuditRef(r.Context(), principalType, principalID)+" from "+s.principalAuditRef(r.Context(), store.PrincipalGroup, groupID), details)
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleRoleMembers(w http.ResponseWriter, r *http.Request, roleID string) {
	role, err := s.Store.GetRole(r.Context(), roleID)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	switch r.Method {
	case http.MethodGet:
		assignees, err := s.Store.ListRoleAssignees(r.Context(), roleID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		out := make([]memberRow, 0, len(assignees))
		for _, a := range assignees {
			row := memberRow{PrincipalType: a.PrincipalType, PrincipalID: a.PrincipalID, Name: a.PrincipalID, DisplayName: a.PrincipalID}
			if p, err := s.Store.GetPrincipal(r.Context(), a.PrincipalID); err == nil && p != nil {
				row.PrincipalType = p.Type
				row.Name = p.Slug
				row.DisplayName = firstNonEmpty(p.DisplayName, p.Slug)
			}
			out = append(out, row)
		}
		writeJSON(w, out)
	case http.MethodPost:
		if role.BuiltIn {
			writeIAMError(w, store.BuiltInRoleError{Name: role.Label, Action: "assign"})
			return
		}
		var body struct {
			PrincipalType string `json:"principal_type"`
			PrincipalID   string `json:"principal_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.PrincipalID == "" {
			http.Error(w, `{"error":"principal_id required"}`, 400)
			return
		}
		if err := s.Store.AssignRole(r.Context(), body.PrincipalType, body.PrincipalID, roleID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "role.assign", "assigned "+roleAuditRef(role)+" to "+s.principalAuditRef(r.Context(), body.PrincipalType, body.PrincipalID), map[string]string{
			"principal_type": body.PrincipalType, "principal_id": body.PrincipalID, "role_id": roleID,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	case http.MethodDelete:
		principalID := strings.TrimSpace(r.URL.Query().Get("principal_id"))
		if principalID == "" {
			http.Error(w, `{"error":"principal_id required"}`, 400)
			return
		}
		if err := s.Store.UnassignRole(r.Context(), "", principalID, roleID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "role.unassign", "unassigned "+roleAuditRef(role)+" from "+s.principalAuditRef(r.Context(), "", principalID), map[string]string{
			"principal_id": principalID, "role_id": roleID,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}
