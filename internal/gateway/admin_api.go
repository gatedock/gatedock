package gateway

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/navlabel"
	"github.com/gatedock/gatedock/internal/store"
)

func writeIAMError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	var managed store.ImmutableRoleError
	var builtIn store.BuiltInRoleError
	switch {
	case errors.As(err, &builtIn), errors.Is(err, store.ErrBuiltIn):
		http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusForbidden)
	case errors.As(err, &managed), errors.Is(err, store.ErrManaged):
		http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusForbidden)
	case errors.Is(err, store.ErrCycle):
		http.Error(w, `{"error":"this membership would create a cycle in the principal graph"}`, http.StatusBadRequest)
	case errors.Is(err, store.ErrNotFound):
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	case errors.Is(err, store.ErrInvalidPath):
		http.Error(w, `{"error":"invalid permission path"}`, http.StatusBadRequest)
	default:
		http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusBadRequest)
	}
}

func jsonEscape(s string) string {
	b, _ := json.Marshal(s)
	if len(b) >= 2 {
		return string(b[1 : len(b)-1])
	}
	return s
}

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		users, err := s.Store.ListUsers(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		type u struct {
			ID          string `json:"id"`
			Username    string `json:"username"`
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			Enabled     bool   `json:"enabled"`
			IsLocal     bool   `json:"is_local"`
		}
		out := make([]u, 0, len(users))
		for _, x := range users {
			out = append(out, u{x.ID, x.Username, x.Email, x.DisplayName, x.Enabled, x.IsLocal})
		}
		writeJSON(w, out)
	case http.MethodPost:
		if !s.requireIAM(w, r, iam.PermUsersCreate) {
			return
		}
		var body struct {
			Username    string `json:"username"`
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			Password    string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		hash, err := iam.HashPassword(body.Password)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		user := &store.User{
			ID: iam.NewUserID(), Username: body.Username, Email: body.Email,
			DisplayName: body.DisplayName, PasswordHash: hash, IsLocal: true, Enabled: true,
		}
		if err := s.Store.CreateUser(r.Context(), user); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "user.create", "created "+userAuditRef(user), map[string]string{
			"user": user.Username, "user_id": user.ID,
		})
		writeJSON(w, user)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminUser(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	parts := strings.Split(idStr, "/")
	userID := parts[0]
	if len(parts) > 1 {
		switch parts[1] {
		case "password":
			s.handleAdminUserPassword(w, r, userID)
			return
		case "grants":
			if !s.requireDirectoryRead(w, r) {
				return
			}
			grants, err := s.IAM.EffectiveGrants(r.Context(), userID)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			writeJSON(w, grants)
			return
		case "groups":
			if r.Method == http.MethodPost {
				var body struct {
					GroupID string `json:"group_id"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				if !s.requireIAMAny(w, r, s.groupMembersPerms(body.GroupID)...) {
					return
				}
				if !s.requireHandOut(w, r, body.GroupID) {
					return
				}
				if err := s.Store.AddUserToGroup(r.Context(), userID, body.GroupID); err != nil {
					writeIAMError(w, err)
					return
				}
				s.reloadPolicy(r.Context())
				user, _ := s.Store.GetUser(r.Context(), userID)
				group, _ := s.Store.GetGroup(r.Context(), body.GroupID)
				userRef := userAuditRef(user)
				if user == nil {
					userRef = s.principalAuditRef(r.Context(), store.PrincipalUser, userID)
				}
				groupRef := groupAuditRef(group)
				if group == nil {
					groupRef = s.principalAuditRef(r.Context(), store.PrincipalGroup, body.GroupID)
				}
				note := "added " + userRef + " to " + groupRef
				s.auditIAM(r, "member.add", note, map[string]string{
					"user_id": userID, "group_id": body.GroupID,
				})
				writeJSON(w, map[string]string{"status": "ok"})
				return
			}
			if r.Method == http.MethodDelete {
				groupID := strings.TrimSpace(r.URL.Query().Get("group_id"))
				if groupID == "" {
					http.Error(w, `{"error":"group_id required"}`, 400)
					return
				}
				if !s.requireIAMAny(w, r, s.groupMembersPerms(groupID)...) {
					return
				}
				if err := s.Store.RemoveUserFromGroup(r.Context(), userID, groupID); err != nil {
					writeIAMError(w, err)
					return
				}
				if !s.ensureGlobalAdminRemains(w, r, func() {
					_ = s.Store.AddUserToGroup(r.Context(), userID, groupID)
				}) {
					return
				}
				user, _ := s.Store.GetUser(r.Context(), userID)
				group, _ := s.Store.GetGroup(r.Context(), groupID)
				userRef := userAuditRef(user)
				if user == nil {
					userRef = s.principalAuditRef(r.Context(), store.PrincipalUser, userID)
				}
				groupRef := groupAuditRef(group)
				if group == nil {
					groupRef = s.principalAuditRef(r.Context(), store.PrincipalGroup, groupID)
				}
				s.auditIAM(r, "member.remove", "removed "+userRef+" from "+groupRef, map[string]string{
					"user_id": userID, "group_id": groupID,
				})
				writeJSON(w, map[string]string{"status": "ok"})
				return
			}
			if !s.requireDirectoryRead(w, r) {
				return
			}
			groups, err := s.Store.ListUserGroups(r.Context(), userID)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			writeJSON(w, groups)
			return
		case "roles":
			if r.Method == http.MethodPost {
				if !s.requireIAMAny(w, r, iam.PermUsersModifyRoles, iam.PermRolesModifyMembers) {
					return
				}
				var body struct {
					RoleID string `json:"role_id"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				if !s.requireHandOut(w, r, body.RoleID) {
					return
				}
				if err := s.Store.AssignRole(r.Context(), store.PrincipalUser, userID, body.RoleID); err != nil {
					writeIAMError(w, err)
					return
				}
				s.reloadPolicy(r.Context())
				user, _ := s.Store.GetUser(r.Context(), userID)
				role, _ := s.Store.GetRole(r.Context(), body.RoleID)
				userRef := userAuditRef(user)
				if user == nil {
					userRef = s.principalAuditRef(r.Context(), store.PrincipalUser, userID)
				}
				s.auditIAM(r, "role.assign", "assigned "+roleAuditRef(role)+" to "+userRef, map[string]string{
					"user_id": userID, "role_id": body.RoleID,
				})
				writeJSON(w, map[string]string{"status": "ok"})
				return
			}
			if r.Method == http.MethodDelete {
				if !s.requireIAMAny(w, r, iam.PermUsersModifyRoles, iam.PermRolesModifyMembers) {
					return
				}
				roleID := strings.TrimSpace(r.URL.Query().Get("role_id"))
				if roleID == "" {
					http.Error(w, `{"error":"role_id required"}`, 400)
					return
				}
				if err := s.Store.UnassignRole(r.Context(), store.PrincipalUser, userID, roleID); err != nil {
					writeIAMError(w, err)
					return
				}
				if !s.ensureGlobalAdminRemains(w, r, func() {
					_ = s.Store.AssignRole(r.Context(), store.PrincipalUser, userID, roleID)
				}) {
					return
				}
				user, _ := s.Store.GetUser(r.Context(), userID)
				role, _ := s.Store.GetRole(r.Context(), roleID)
				userRef := userAuditRef(user)
				if user == nil {
					userRef = s.principalAuditRef(r.Context(), store.PrincipalUser, userID)
				}
				s.auditIAM(r, "role.unassign", "unassigned "+roleAuditRef(role)+" from "+userRef, map[string]string{
					"user_id": userID, "role_id": roleID,
				})
				writeJSON(w, map[string]string{"status": "ok"})
				return
			}
			if !s.requireDirectoryRead(w, r) {
				return
			}
			roles, err := s.Store.ListPrincipalRoles(r.Context(), store.PrincipalUser, userID)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			writeJSON(w, roles)
			return
		}
	}
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		u, err := s.Store.GetUser(r.Context(), userID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		writeJSON(w, u)
	case http.MethodPatch:
		u, err := s.Store.GetUser(r.Context(), userID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		var body struct {
			Email       *string `json:"email"`
			DisplayName *string `json:"display_name"`
			Enabled     *bool   `json:"enabled"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Email != nil || body.DisplayName != nil {
			if !s.requireIAM(w, r, iam.PermUsersEdit) {
				return
			}
		}
		if body.Enabled != nil && *body.Enabled != u.Enabled {
			if !s.requireIAM(w, r, iam.PermUsersDisable) {
				return
			}
			if !*body.Enabled {
				if s.refuseSelf(w, r, userID, "disable") {
					return
				}
				if s.refuseLastGlobalAdmin(w, r, userID, "disable") {
					return
				}
			}
		}
		if body.Email == nil && body.DisplayName == nil && body.Enabled == nil {
			if !s.requireIAM(w, r, iam.PermUsersEdit) {
				return
			}
		}
		if body.Email != nil {
			u.Email = *body.Email
		}
		if body.DisplayName != nil {
			u.DisplayName = *body.DisplayName
		}
		if body.Enabled != nil {
			u.Enabled = *body.Enabled
			if !u.Enabled {
				_ = s.Store.DeleteUserSessions(r.Context(), u.ID)
				s.Sessions.InvalidateUser(u.ID)
			}
		}
		_ = s.Store.UpdateUser(r.Context(), u)
		s.reloadPolicy(r.Context())
		note := "updated " + userAuditRef(u)
		if body.Enabled != nil {
			if *body.Enabled {
				note = "enabled " + userAuditRef(u)
			} else {
				note = "disabled " + userAuditRef(u)
			}
		}
		s.auditIAM(r, "user.update", note, map[string]string{"user": u.Username, "user_id": u.ID})
		writeJSON(w, u)
	case http.MethodDelete:
		if !s.requireIAM(w, r, iam.PermUsersDelete) {
			return
		}
		if s.refuseSelf(w, r, userID, "delete") {
			return
		}
		if s.refuseLastGlobalAdmin(w, r, userID, "delete") {
			return
		}
		u, err := s.Store.GetUser(r.Context(), userID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if err := s.Store.DeleteUser(r.Context(), userID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.Sessions.InvalidateUser(userID)
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "user.delete", "deleted "+userAuditRef(u), map[string]string{"user": u.Username, "user_id": u.ID})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminUserPassword(w http.ResponseWriter, r *http.Request, userID string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !s.requireIAM(w, r, iam.PermUsersResetPassword) {
		return
	}
	u, err := s.Store.GetUser(r.Context(), userID)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	if !u.IsLocal {
		s.denyIAMGuard(w, r, http.StatusBadRequest, "password reset is limited to local accounts", "reset-password-nonlocal")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Password) == "" {
		http.Error(w, `{"error":"password required"}`, 400)
		return
	}
	hash, err := iam.HashPassword(body.Password)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := s.Store.SetUserPassword(r.Context(), userID, hash); err != nil {
		writeIAMError(w, err)
		return
	}
	_ = s.Store.DeleteUserSessions(r.Context(), userID)
	s.Sessions.InvalidateUser(userID)
	s.auditIAM(r, "user.reset_password", "reset password for "+userAuditRef(u), map[string]string{
		"user": u.Username, "user_id": u.ID,
	})
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleAdminGroups(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		groups, err := s.Store.ListGroups(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, groups)
	case http.MethodPost:
		if !s.requireIAM(w, r, iam.PermGroupsCreate) {
			return
		}
		var body struct {
			Name, Description string
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		g := &store.Group{ID: iam.NewGroupID(), Name: body.Name, Description: body.Description}
		if err := s.Store.CreateGroup(r.Context(), g); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "group.create", "created "+groupAuditRef(g), map[string]string{"group": g.Name, "group_id": g.ID})
		writeJSON(w, g)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminGroup(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/groups/")
	parts := strings.Split(path, "/")
	gid := parts[0]
	if len(parts) > 1 {
		switch parts[1] {
		case "members":
			s.handleGroupMembers(w, r, gid)
			return
		case "roles":
			s.handlePrincipalRoles(w, r, store.PrincipalGroup, gid)
			return
		default:
			http.Error(w, "not found", 404)
			return
		}
	}
	g, err := s.Store.GetGroup(r.Context(), gid)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		writeJSON(w, g)
	case http.MethodPatch:
		if !s.requireIAM(w, r, iam.PermGroupsEdit) {
			return
		}
		var body struct {
			Name        *string `json:"name"`
			Description *string `json:"description"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Name != nil {
			g.Name = strings.TrimSpace(*body.Name)
		}
		if body.Description != nil {
			g.Description = *body.Description
		}
		if err := s.Store.UpdateGroup(r.Context(), g); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "group.update", "updated "+groupAuditRef(g), map[string]string{"group": g.Name, "group_id": g.ID})
		writeJSON(w, g)
	case http.MethodDelete:
		if !s.requireIAM(w, r, iam.PermGroupsDelete) {
			return
		}
		if s.refuseIfGroupHoldsLastAdmin(w, r, gid, "delete") {
			return
		}
		if err := s.Store.DeleteGroup(r.Context(), gid); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "group.delete", "deleted "+groupAuditRef(g), map[string]string{"group_id": gid})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleGroupMembers(w http.ResponseWriter, r *http.Request, gid string) {
	switch r.Method {
	case http.MethodGet:
		if !s.requireIAMAny(w, r, iam.PermDirectoryRead, iam.PermGroupsModifyMembers, iam.GroupModifyMembersPath(gid)) {
			return
		}
		members, err := s.Store.ListGroupMembers(r.Context(), gid)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if members == nil {
			members = []store.User{}
		}
		writeJSON(w, members)
	case http.MethodPost:
		if !s.requireIAMAny(w, r, s.groupMembersPerms(gid)...) {
			return
		}
		var body struct {
			UserID string `json:"user_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.UserID == "" {
			http.Error(w, `{"error":"user_id required"}`, 400)
			return
		}
		if !s.requireHandOut(w, r, gid) {
			return
		}
		if err := s.Store.AddUserToGroup(r.Context(), body.UserID, gid); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		user, _ := s.Store.GetUser(r.Context(), body.UserID)
		group, _ := s.Store.GetGroup(r.Context(), gid)
		userRef := userAuditRef(user)
		if user == nil {
			userRef = s.principalAuditRef(r.Context(), store.PrincipalUser, body.UserID)
		}
		groupRef := groupAuditRef(group)
		if group == nil {
			groupRef = s.principalAuditRef(r.Context(), store.PrincipalGroup, gid)
		}
		s.auditIAM(r, "member.add", "added "+userRef+" to "+groupRef, map[string]string{
			"user_id": body.UserID, "group_id": gid,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	case http.MethodDelete:
		if !s.requireIAMAny(w, r, s.groupMembersPerms(gid)...) {
			return
		}
		userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
		if userID == "" {
			http.Error(w, `{"error":"user_id required"}`, 400)
			return
		}
		if err := s.Store.RemoveUserFromGroup(r.Context(), userID, gid); err != nil {
			writeIAMError(w, err)
			return
		}
		if !s.ensureGlobalAdminRemains(w, r, func() {
			_ = s.Store.AddUserToGroup(r.Context(), userID, gid)
		}) {
			return
		}
		user, _ := s.Store.GetUser(r.Context(), userID)
		group, _ := s.Store.GetGroup(r.Context(), gid)
		userRef := userAuditRef(user)
		if user == nil {
			userRef = s.principalAuditRef(r.Context(), store.PrincipalUser, userID)
		}
		groupRef := groupAuditRef(group)
		if group == nil {
			groupRef = s.principalAuditRef(r.Context(), store.PrincipalGroup, gid)
		}
		s.auditIAM(r, "member.remove", "removed "+userRef+" from "+groupRef, map[string]string{
			"user_id": userID, "group_id": gid,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminRoles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		roles, err := s.Store.ListRoles(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, roles)
	case http.MethodPost:
		if !s.requireIAM(w, r, iam.PermRolesCreate) {
			return
		}
		var body struct {
			Name        string `json:"name"`
			Label       string `json:"label"`
			Description string `json:"description"`
			AppID       string `json:"app_id"`
			ManagedBy   string `json:"managed_by"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.AppID != "" || body.ManagedBy != "" {
			http.Error(w, `{"error":"app-provided roles are created by App Discovery, not the IAM API"}`, http.StatusBadRequest)
			return
		}
		role := &store.Role{ID: iam.NewRoleID(), Name: body.Name, Label: body.Label, Description: body.Description}
		if err := s.Store.CreateRole(r.Context(), role); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "role.create", "created "+roleAuditRef(role), map[string]string{
			"role": role.Name, "role_id": role.ID, "label": role.Label,
		})
		writeJSON(w, role)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminRole(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/roles/")
	parts := strings.Split(path, "/")
	rid := parts[0]
	if len(parts) > 1 && parts[1] == "grants" {
		if !s.requireDirectoryRead(w, r) {
			return
		}
		grants, err := s.Store.ListPrincipalGrants(r.Context(), store.PrincipalRole, rid)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, grants)
		return
	}
	if len(parts) > 1 && parts[1] == "inherits" {
		s.handleRoleInherits(w, r, rid, parts[2:])
		return
	}
	if len(parts) > 1 && parts[1] == "members" {
		s.handleRoleMembers(w, r, rid)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		role, err := s.Store.GetRole(r.Context(), rid)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		writeJSON(w, role)
	case http.MethodPatch:
		if !s.requireIAM(w, r, iam.PermRolesEdit) {
			return
		}
		role, err := s.Store.GetRole(r.Context(), rid)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if iam.IsBuiltInRole(*role) {
			writeIAMError(w, store.BuiltInRoleError{Name: role.Label, Action: "rename or edit"})
			return
		}
		if role.ManagedBy != "" {
			writeIAMError(w, store.ImmutableRoleError{AppID: role.ManagedBy, Action: "edit"})
			return
		}
		var body struct {
			Name        *string `json:"name"`
			Label       *string `json:"label"`
			Description *string `json:"description"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Name != nil {
			role.Name = *body.Name
		}
		if body.Label != nil {
			role.Label = *body.Label
		}
		if body.Description != nil {
			role.Description = *body.Description
		}
		if err := s.Store.UpdateRole(r.Context(), role); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "role.update", "updated "+roleAuditRef(role), map[string]string{
			"role": role.Name, "role_id": role.ID, "label": role.Label,
		})
		writeJSON(w, role)
	case http.MethodDelete:
		if !s.requireIAM(w, r, iam.PermRolesDelete) {
			return
		}
		role, err := s.Store.GetRole(r.Context(), rid)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if err := s.Store.DeleteRole(r.Context(), rid); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "role.delete", "deleted "+roleAuditRef(role), map[string]string{
			"role": role.Name, "role_id": role.ID, "label": role.Label,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleRoleInherits(w http.ResponseWriter, r *http.Request, roleID string, rest []string) {
	role, err := s.Store.GetRole(r.Context(), roleID)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		inherited, err := s.Store.ListPrincipalRoles(r.Context(), store.PrincipalRole, roleID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if inherited == nil {
			inherited = []store.Role{}
		}
		writeJSON(w, inherited)
	case http.MethodPost:
		if !s.requireIAM(w, r, iam.PermRolesModifyMembers) {
			return
		}
		if role.ManagedBy != "" && !iam.IsBuiltInRole(*role) {
			writeIAMError(w, store.ImmutableRoleError{AppID: role.ManagedBy, Action: "edit inheritance of"})
			return
		}
		var body struct {
			RoleID string `json:"role_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.RoleID == "" {
			http.Error(w, `{"error":"role_id required"}`, 400)
			return
		}
		inherited, err := s.Store.GetRole(r.Context(), body.RoleID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if !s.requireHandOut(w, r, body.RoleID) {
			return
		}
		if err := s.Store.AddRoleNesting(r.Context(), roleID, body.RoleID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "role.inherit", roleAuditRef(role)+" inherited "+quotedAuditRef("", roleAuditName(inherited), inherited.ID), map[string]string{
			"role": role.Name, "role_id": role.ID, "inherits": inherited.ID, "inherits_name": roleAuditName(inherited),
		})
		writeJSON(w, map[string]string{"status": "ok"})
	case http.MethodDelete:
		if !s.requireIAM(w, r, iam.PermRolesModifyMembers) {
			return
		}
		if role.ManagedBy != "" && !iam.IsBuiltInRole(*role) {
			writeIAMError(w, store.ImmutableRoleError{AppID: role.ManagedBy, Action: "edit inheritance of"})
			return
		}
		childID := r.URL.Query().Get("role_id")
		if childID == "" && len(rest) > 0 {
			childID = rest[0]
		}
		if childID == "" {
			http.Error(w, `{"error":"role_id required"}`, 400)
			return
		}
		inherited, err := s.Store.GetRole(r.Context(), childID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if err := s.Store.RemoveRoleNesting(r.Context(), roleID, childID); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "role.uninherit", roleAuditRef(role)+" removed inheritance of "+quotedAuditRef("", roleAuditName(inherited), inherited.ID), map[string]string{
			"role": role.Name, "role_id": role.ID, "inherits": inherited.ID, "inherits_name": roleAuditName(inherited),
		})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminGrants(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		principalID := r.URL.Query().Get("principal_id")
		if r.URL.Query().Get("effective") == "1" && principalID != "" {
			grants, err := s.IAM.EffectiveGrants(r.Context(), principalID)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			if grants == nil {
				grants = []iam.EffectiveGrant{}
			}
			writeJSON(w, grants)
			return
		}
		filter := store.GrantFilter{
			AppID: r.URL.Query().Get("app_id"), Category: r.URL.Query().Get("category"),
			PrincipalType: r.URL.Query().Get("principal_type"), PrincipalID: principalID,
		}
		grants, err := s.Store.ListGrants(r.Context(), filter)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, grants)
	case http.MethodPost:
		var body struct {
			PrincipalType string `json:"principal_type"`
			PrincipalID   string `json:"principal_id"`
			AppID         string `json:"app_id"`
			Category      string `json:"category"`
			Path          string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		path := body.Path
		if body.AppID != "" || body.Category != "" {
			path = iam.ComposePath(body.AppID, body.Category, body.Path)
		}
		if err := iam.ValidateResolvedPath(path); err != nil {
			http.Error(w, `{"error":"invalid permission path"}`, 400)
			return
		}
		if !s.requireDelegatePath(w, r, path) {
			return
		}
		g := &store.Grant{
			ID: iam.NewGrantID(), PrincipalType: body.PrincipalType, PrincipalID: body.PrincipalID,
			Path: path,
		}
		if err := s.Store.CreateGrant(r.Context(), g); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "grant.create", s.grantAuditNote(r.Context(), "granted", g), g)
		writeJSON(w, g)
	case http.MethodDelete:
		gid := r.URL.Query().Get("id")
		g, err := s.Store.GetGrant(r.Context(), gid)
		if err != nil {
			writeIAMError(w, err)
			return
		}
		if !s.requireDelegatePath(w, r, g.Path) {
			return
		}
		if err := s.Store.DeleteGrant(r.Context(), gid); err != nil {
			writeIAMError(w, err)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "grant.delete", s.grantAuditNote(r.Context(), "revoked", g), g)
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminTokens(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	switch r.Method {
	case http.MethodGet:
		ownerType := r.URL.Query().Get("owner_type")
		ownerID := r.URL.Query().Get("owner_id")
		if s.iamAllows(id, iam.PermTokensRead) {
			// Full token listing for auditors.
		} else if ownerID == "" || ownerID == id.UserID {
			if ownerID == "" && ownerType == "user" {
				ownerID = id.UserID
			}
			if ownerID != id.UserID {
				if !s.requireIAM(w, r, iam.PermTokensRead) {
					return
				}
			}
		} else if !s.requireIAMAny(w, r, iam.PermTokensRead, iam.PermServiceAccountsManageTokens) {
			return
		}
		tokens, err := s.Store.ListTokens(r.Context(), store.TokenFilter{OwnerType: ownerType, OwnerID: ownerID})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		type t struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			Prefix     string `json:"prefix"`
			OwnerType  string `json:"owner_type"`
			OwnerID    string `json:"owner_id"`
			ExpiresAt  any    `json:"expires_at,omitempty"`
			LastUsedAt any    `json:"last_used_at,omitempty"`
			CreatedAt  any    `json:"created_at"`
		}
		out := []t{}
		for _, x := range tokens {
			out = append(out, t{x.ID, x.Name, x.Prefix, x.OwnerType, x.OwnerID, x.ExpiresAt, x.LastUsedAt, x.CreatedAt})
		}
		writeJSON(w, out)
	case http.MethodPost:
		var body struct {
			Name      string             `json:"name"`
			OwnerType string             `json:"owner_type"`
			OwnerID   string             `json:"owner_id"`
			Scopes    []store.TokenScope `json:"scopes"`
			ExpiresIn int                `json:"expires_in_days"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		if body.OwnerType == "" {
			body.OwnerType = "user"
		}
		if body.OwnerID == "" {
			body.OwnerID = id.UserID
		}
		if iam.NormalizeOwnerType(body.OwnerType) == store.PrincipalService {
			if !s.requireIAM(w, r, iam.PermServiceAccountsManageTokens) {
				return
			}
		} else if !s.requireIAM(w, r, "/IAM/*") {
			return
		}
		raw, hash, prefix, err := iam.MintToken()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		var scopesJSON string
		if len(body.Scopes) > 0 {
			paths := iam.ScopePaths(body.Scopes)
			for _, p := range paths {
				if err := iam.ValidateResolvedPath(p); err != nil {
					http.Error(w, `{"error":"invalid token scope path"}`, 400)
					return
				}
			}
			b, _ := json.Marshal(paths)
			scopesJSON = string(b)
		}
		tok := &store.APIToken{
			ID: iam.NewTokenID(), Name: body.Name, TokenHash: hash, Prefix: prefix,
			OwnerType: iam.NormalizeOwnerType(body.OwnerType), OwnerID: body.OwnerID, PrincipalID: body.OwnerID,
			ScopesJSON: scopesJSON, CreatedAt: time.Now().UTC(), CreatedBy: id.UserID,
		}
		if body.ExpiresIn > 0 {
			exp := time.Now().UTC().Add(time.Duration(body.ExpiresIn) * 24 * time.Hour)
			tok.ExpiresAt = &exp
		} else if body.OwnerType == "user" {
			exp := time.Now().UTC().Add(90 * 24 * time.Hour)
			tok.ExpiresAt = &exp
		}
		if err := s.Store.CreateToken(r.Context(), tok); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "token.create", "created token "+quotedAuditRef("token", tok.Name, tok.ID)+" for "+s.tokenOwnerAuditRef(r.Context(), tok), map[string]string{
			"token_id": tok.ID, "name": tok.Name, "owner_type": tok.OwnerType, "owner_id": tok.OwnerID,
		})
		writeJSON(w, map[string]any{
			"id": tok.ID, "name": tok.Name, "prefix": tok.Prefix, "token": raw,
			"expires_at": tok.ExpiresAt, "warning": "Store this token now; it will not be shown again.",
		})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminToken(w http.ResponseWriter, r *http.Request) {
	tid := strings.TrimPrefix(r.URL.Path, "/api/tokens/")
	if r.Method == http.MethodDelete {
		if !s.requireIAM(w, r, iam.PermTokensRevoke) {
			return
		}
		tok, err := s.Store.GetToken(r.Context(), tid)
		if err != nil || tok == nil {
			http.Error(w, "not found", 404)
			return
		}
		if err := s.Store.RevokeToken(r.Context(), tid); err != nil {
			http.Error(w, "not found", 404)
			return
		}
		s.Sessions.InvalidateToken(tid)
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "token.revoke", "revoked "+quotedAuditRef("token", tok.Name, tok.ID), map[string]string{
			"token_id": tok.ID, "name": tok.Name,
		})
		writeJSON(w, map[string]string{"status": "revoked"})
		return
	}
	http.Error(w, "method not allowed", 405)
}

func (s *Server) handleServiceAccounts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.requireDirectoryRead(w, r) {
			return
		}
		list, err := s.Store.ListServiceAccounts(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, list)
	case http.MethodPost:
		if !s.requireIAM(w, r, iam.PermServiceAccountsCreate) {
			return
		}
		var body struct{ Name, Description string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		sa := &store.ServiceAccount{ID: iam.NewServiceAccountID(), Name: body.Name, Description: body.Description, Enabled: true}
		if err := s.Store.CreateServiceAccount(r.Context(), sa); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "service_account.create", "created "+quotedAuditRef("service account", sa.Name, sa.ID), map[string]string{
			"service_account": sa.Name, "service_account_id": sa.ID,
		})
		writeJSON(w, sa)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminApps(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		apps, err := s.Store.ListDockedApps(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		out := make([]inventoryApp, 0, len(apps))
		for _, app := range apps {
			out = append(out, s.enrichInventoryApp(app))
		}
		writeJSON(w, out)
	case http.MethodPost:
		var body struct {
			ID               string `json:"id"`
			BaseURL          string `json:"base_url"`
			MetadataURL      string `json:"metadata_url"`
			NavLabelOverride string `json:"nav_label_override"`
			CategoryOverride string `json:"category_override"`
			Enabled          *bool  `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == "" || body.BaseURL == "" {
			http.Error(w, "id and base_url required", 400)
			return
		}
		if _, err := discovery.ResolveMetadataURL(body.BaseURL, body.MetadataURL); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		override, err := navlabel.Normalize(body.NavLabelOverride)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		enabled := true
		if body.Enabled != nil {
			enabled = *body.Enabled
		}
		a := &store.DockedApp{
			ID: body.ID, BaseURL: body.BaseURL, MetadataURL: strings.TrimSpace(body.MetadataURL),
			NavLabelOverride: override,
			CategoryOverride: body.CategoryOverride, Enabled: enabled, Healthy: true,
		}
		if err := s.Store.CreateDockedApp(r.Context(), a); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		refreshErr := s.Registry.RefreshOne(r.Context(), a.ID)
		if enabled && refreshErr == nil {
			if msg := s.unmetHardRequireMessage(a.ID); msg != "" {
				_ = s.Store.DeleteDockedApp(r.Context(), a.ID)
				s.Registry.Remove(a.ID)
				s.reloadPolicy(r.Context())
				http.Error(w, `{"error":"`+jsonEscape(msg)+`"}`, http.StatusConflict)
				return
			}
		}
		s.reloadPolicy(r.Context())
		s.auditInventory(r, "app.create", "registered Docked App "+quotedAuditRef("", a.ID, ""), map[string]string{"app": a.ID})
		a2, _ := s.Store.GetDockedApp(r.Context(), a.ID)
		warnings := []discovery.ProviderOverlap{}
		if enabled && a2 != nil {
			provides, _ := providesRequiresFromApp(*a2, s.Registry)
			warnings = s.providerOverlaps(a2.ID, provides)
		}
		writeJSON(w, struct {
			*store.DockedApp
			Warnings []discovery.ProviderOverlap `json:"warnings"`
		}{a2, warnings})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminAppPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID          string `json:"id"`
		BaseURL     string `json:"base_url"`
		MetadataURL string `json:"metadata_url"`
		Enabled     *bool  `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.ID) == "" {
		http.Error(w, "id required", 400)
		return
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	baseURL := strings.TrimSpace(body.BaseURL)
	metadataURL := strings.TrimSpace(body.MetadataURL)
	if baseURL == "" {
		existing, err := s.Store.GetDockedApp(r.Context(), body.ID)
		if err != nil || existing == nil {
			http.Error(w, "base_url required", 400)
			return
		}
		baseURL = existing.BaseURL
		if metadataURL == "" {
			metadataURL = existing.MetadataURL
		}
	}
	if _, err := discovery.ResolveMetadataURL(baseURL, metadataURL); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	provides, warnings, err := s.previewProviderOverlaps(r.Context(), body.ID, baseURL, metadataURL, enabled)
	if err != nil {
		http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{
		"id":       body.ID,
		"provides": provides,
		"warnings": warnings,
	})
}

func (s *Server) handleAdminApp(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/apps/")
	parts := strings.Split(path, "/")
	appID := parts[0]
	if len(parts) > 1 && parts[1] == "refresh" {
		a, err := s.Store.GetDockedApp(r.Context(), appID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if !a.Enabled {
			http.Error(w, "enable this Docked App to refresh", http.StatusConflict)
			return
		}
		if err := s.Registry.RefreshOne(r.Context(), appID); err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditInventory(r, "app.refresh", "refreshed Docked App "+quotedAuditRef("", appID, ""), map[string]string{"app": appID})
		a, _ = s.Store.GetDockedApp(r.Context(), appID)
		if a != nil {
			writeJSON(w, s.enrichInventoryApp(*a))
			return
		}
		writeJSON(w, a)
		return
	}
	if len(parts) > 1 && parts[1] == "metadata" {
		s.handleAdminAppMetadata(w, r, appID)
		return
	}
	if len(parts) > 1 && parts[1] == "delete-preview" {
		s.handleAdminAppDeletePreview(w, r, appID)
		return
	}
	switch r.Method {
	case http.MethodGet:
		a, err := s.Store.GetDockedApp(r.Context(), appID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		writeJSON(w, s.enrichInventoryApp(*a))
	case http.MethodPatch:
		a, err := s.Store.GetDockedApp(r.Context(), appID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		var body struct {
			BaseURL          *string `json:"base_url"`
			MetadataURL      *string `json:"metadata_url"`
			NavLabelOverride *string `json:"nav_label_override"`
			CategoryOverride *string `json:"category_override"`
			Enabled          *bool   `json:"enabled"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		wasEnabled := a.Enabled
		var changed []string
		if body.BaseURL != nil {
			a.BaseURL = *body.BaseURL
			changed = append(changed, "base URL")
		}
		if body.MetadataURL != nil {
			a.MetadataURL = strings.TrimSpace(*body.MetadataURL)
			changed = append(changed, "metadata URL")
		}
		if body.BaseURL != nil || body.MetadataURL != nil {
			if _, err := discovery.ResolveMetadataURL(a.BaseURL, a.MetadataURL); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		}
		if body.NavLabelOverride != nil {
			override, err := navlabel.Normalize(*body.NavLabelOverride)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			a.NavLabelOverride = override
			changed = append(changed, "nav link label override")
		}
		if body.CategoryOverride != nil {
			a.CategoryOverride = *body.CategoryOverride
			changed = append(changed, "category override")
		}
		if body.Enabled != nil {
			a.Enabled = *body.Enabled
		}
		if err := s.Store.UpdateDockedApp(r.Context(), a); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		refreshErr := s.Registry.RefreshOne(r.Context(), a.ID)
		enabling := body.Enabled != nil && *body.Enabled && !wasEnabled
		if enabling && a.Enabled && refreshErr == nil {
			if msg := s.unmetHardRequireMessage(a.ID); msg != "" {
				a.Enabled = false
				_ = s.Store.UpdateDockedApp(r.Context(), a)
				_ = s.Registry.RefreshOne(r.Context(), a.ID)
				s.reloadPolicy(r.Context())
				http.Error(w, `{"error":"`+jsonEscape(msg)+`"}`, http.StatusConflict)
				return
			}
		}
		s.reloadPolicy(r.Context())
		action, note := inventoryPatchAudit(a.ID, body.Enabled, changed)
		s.auditInventory(r, action, note, map[string]string{"app": a.ID})
		warnings := []discovery.ProviderOverlap{}
		if enabling {
			if stored, err := s.Store.GetDockedApp(r.Context(), a.ID); err == nil && stored != nil && stored.Enabled {
				provides, _ := providesRequiresFromApp(*stored, s.Registry)
				warnings = s.providerOverlaps(stored.ID, provides)
			}
		}
		if stored, err := s.Store.GetDockedApp(r.Context(), a.ID); err == nil && stored != nil {
			writeJSON(w, struct {
				inventoryApp
				Warnings []discovery.ProviderOverlap `json:"warnings"`
			}{s.enrichInventoryApp(*stored), warnings})
			return
		}
		writeJSON(w, a)
	case http.MethodDelete:
		a, err := s.Store.GetDockedApp(r.Context(), appID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if a.Core {
			http.Error(w, "cannot delete core Docked App", 400)
			return
		}
		if deleteGrantsRequested(r) {
			if err := s.deleteRoutesGrants(r, appID); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		}
		cleanup, err := s.managedRoleCleanup(r.Context(), appID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if err := s.Store.DeleteDockedApp(r.Context(), appID); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.Registry.Remove(appID)
		s.reloadPolicy(r.Context())
		s.auditManagedRoleCleanup(r, cleanup)
		s.auditInventory(r, "app.delete", "removed Docked App "+quotedAuditRef("", appID, ""), map[string]string{"app": appID})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminAppMetadata(w http.ResponseWriter, r *http.Request, appID string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	a, err := s.Store.GetDockedApp(r.Context(), appID)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	metadataURL := storedMetadataURL(a)
	var document json.RawMessage
	if strings.TrimSpace(a.DiscoveryJSON) != "" && json.Valid([]byte(a.DiscoveryJSON)) {
		document = json.RawMessage(a.DiscoveryJSON)
		var parsed struct {
			ManifestURL string `json:"manifestURL"`
		}
		if json.Unmarshal(document, &parsed) == nil && strings.TrimSpace(parsed.ManifestURL) != "" {
			metadataURL = parsed.ManifestURL
		}
	}
	errText := ""
	if msg := strings.TrimSpace(a.HealthMessage); msg != "" && msg != "ok" {
		errText = a.HealthMessage
	}
	writeJSON(w, map[string]any{
		"id":              a.ID,
		"metadata_url":    metadataURL,
		"last_fetched_at": a.LastDiscoveryAt,
		"etag":            a.MetadataETag,
		"document":        document,
		"error":           errText,
	})
}

func storedMetadataURL(a *store.DockedApp) string {
	if a == nil {
		return ""
	}
	if a.Core {
		return ""
	}
	resolved, err := discovery.ResolveMetadataURL(a.BaseURL, a.MetadataURL)
	if err != nil {
		return strings.TrimSpace(a.MetadataURL)
	}
	return resolved
}

func (s *Server) handleAdminAudit(w http.ResponseWriter, r *http.Request) {
	filter, err := auditFilterFromRequest(r, 200, 500)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	total, capped, err := s.Store.CountAuditCapped(r.Context(), filter, 10000)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	events, err := s.Store.ListAudit(r.Context(), filter)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if events == nil {
		events = []store.AuditEvent{}
	}
	next := ""
	limit := filter.Limit
	if limit <= 0 {
		limit = 200
	}
	if len(events) == limit {
		next = store.EncodeAuditCursor(filter, events[len(events)-1])
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	if capped {
		w.Header().Set("X-Total-Capped", "1")
	}
	writeJSON(w, map[string]any{
		"events":       events,
		"next_cursor":  next,
		"total":        total,
		"total_capped": capped,
	})
}

func (s *Server) handleAdminAuditFacets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	field := strings.TrimSpace(r.URL.Query().Get("field"))
	if field == "" {
		field = "method"
	}
	if _, ok := store.AuditFacetColumn(field); !ok {
		http.Error(w, "unsupported facet field", http.StatusBadRequest)
		return
	}
	filter, err := auditFilterFromRequest(r, 0, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	filter.Cursor = ""
	filter.Limit = 0
	filter.Offset = 0
	filter.Unlimited = false
	// Keep the dropdown populated with every value that still matches the
	// other active filters, including the current time window.
	switch field {
	case "method":
		filter.Method = ""
	case "app_id":
		filter.AppID = ""
	case "outcome":
		filter.Outcome = ""
	case "event_type":
		filter.EventType = ""
	case "channel":
		filter.Channel = ""
	case "console":
		filter.Console = ""
	case "caller_type":
		filter.CallerType = ""
	}
	values, err := s.Store.DistinctAuditValues(r.Context(), field, filter)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if values == nil {
		values = []string{}
	}
	writeJSON(w, map[string]any{
		"field":  field,
		"values": values,
	})
}

func (s *Server) handleAdminAuditCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	filter, err := auditFilterFromRequest(r, 0, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	filter.Unlimited = true
	filter.Limit = 0
	filter.Offset = 0
	filter.Cursor = ""
	columns := parseAuditCSVColumns(r.URL.Query().Get("columns"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="audit-events.csv"`)
	flusher, _ := w.(http.Flusher)
	cw := csv.NewWriter(w)
	if err := cw.Write(auditCSVHeaders(columns)); err != nil {
		return
	}
	cw.Flush()
	if flusher != nil {
		flusher.Flush()
	}
	const batch = 500
	for {
		filter.Unlimited = false
		filter.Limit = batch
		events, err := s.Store.ListAudit(r.Context(), filter)
		if err != nil {
			return
		}
		for _, ev := range events {
			if err := cw.Write(auditCSVSafeRow(ev, columns)); err != nil {
				return
			}
		}
		cw.Flush()
		if flusher != nil {
			flusher.Flush()
		}
		if len(events) < batch {
			break
		}
		filter.Cursor = store.EncodeAuditCursor(filter, events[len(events)-1])
	}
	s.auditControl(r, "audit", "audit.export", "exported audit events as CSV", map[string]any{
		"columns": columns,
	})
}

func auditFilterFromRequest(r *http.Request, defaultLimit, maxLimit int) (store.AuditFilter, error) {
	q := r.URL.Query()
	since, until, err := parseAuditTimeRange(q.Get("since"), q.Get("until"))
	if err != nil {
		return store.AuditFilter{}, err
	}
	filter := store.AuditFilter{
		UserID: q.Get("user_id"), AppID: q.Get("app_id"),
		Outcome: q.Get("outcome"), Path: q.Get("path"),
		AuditNote: q.Get("audit_note"), Since: since, Until: until,
		Limit: defaultLimit, Sort: q.Get("sort"), Cursor: q.Get("cursor"),
		EventType: q.Get("event_type"), Method: q.Get("method"),
		Status: q.Get("status"), StatusClass: q.Get("status_class"),
		Username:   firstNonEmpty(q.Get("actor_username"), q.Get("username"), q.Get("principal")),
		SourceIP:   firstNonEmpty(q.Get("source_ip"), q.Get("ip")),
		CallerType: firstNonEmpty(q.Get("caller_type"), q.Get("principal_type")),
		Channel:    q.Get("channel"),
		Console:    q.Get("console"),
	}
	if filter.StatusClass == "" && isAuditStatusClass(filter.Status) {
		filter.StatusClass = strings.ToLower(filter.Status)
		filter.Status = ""
	}
	if filter.StatusClass != "" && !isAuditStatusClass(filter.StatusClass) {
		return store.AuditFilter{}, errors.New("invalid status_class")
	}
	if order := strings.ToLower(q.Get("order")); order == "asc" {
		filter.Desc = false
	} else {
		filter.Desc = true
	}
	if filter.Cursor != "" {
		if _, err := store.DecodeAuditCursor(filter.Cursor, filter); err != nil {
			return store.AuditFilter{}, err
		}
	}
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return store.AuditFilter{}, errors.New("invalid limit")
		}
		if maxLimit > 0 && n > maxLimit {
			n = maxLimit
		}
		filter.Limit = n
	}
	if raw := q.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return store.AuditFilter{}, errors.New("invalid offset")
		}
		filter.Offset = n
	}
	return filter, nil
}

func isAuditStatusClass(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "2xx", "3xx", "4xx", "5xx":
		return true
	default:
		return false
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

var auditCSVColumnSet = map[string]func(store.AuditEvent) string{
	"timestamp":      func(e store.AuditEvent) string { return e.Timestamp.UTC().Format(time.RFC3339Nano) },
	"event_type":     func(e store.AuditEvent) string { return e.EventType },
	"actor_username": func(e store.AuditEvent) string { return e.ActorUsername },
	"caller_type":    func(e store.AuditEvent) string { return e.CallerType },
	"source_ip":      func(e store.AuditEvent) string { return e.SourceIP },
	"token_id":       func(e store.AuditEvent) string { return e.TokenID },
	"on_behalf_of":   func(e store.AuditEvent) string { return e.OnBehalfOf },
	"app_id":         func(e store.AuditEvent) string { return e.AppID },
	"method":         func(e store.AuditEvent) string { return e.Method },
	"path":           func(e store.AuditEvent) string { return e.Path },
	"status":         func(e store.AuditEvent) string { return strconv.Itoa(e.Status) },
	"outcome":        func(e store.AuditEvent) string { return e.Outcome },
	"audit_note":     func(e store.AuditEvent) string { return e.AuditNote },
	"channel":        func(e store.AuditEvent) string { return e.Channel },
	"console":        func(e store.AuditEvent) string { return e.Console },
}

var auditCSVHeaderNames = map[string]string{
	"timestamp":      "Time",
	"event_type":     "Type",
	"actor_username": "Principal",
	"caller_type":    "Principal type",
	"source_ip":      "IP",
	"token_id":       "Token",
	"on_behalf_of":   "On behalf of",
	"app_id":         "App",
	"method":         "Method",
	"path":           "Path",
	"status":         "Status",
	"outcome":        "Outcome",
	"audit_note":     "Note",
	"channel":        "Channel",
	"console":        "Console",
}

func auditCSVHeaders(columns []string) []string {
	headers := make([]string, len(columns))
	for i, col := range columns {
		if name, ok := auditCSVHeaderNames[col]; ok {
			headers[i] = name
			continue
		}
		headers[i] = col
	}
	return headers
}

func parseAuditCSVColumns(raw string) []string {
	defaults := []string{
		"timestamp", "actor_username", "caller_type", "channel", "console", "source_ip", "app_id", "method", "path",
		"status", "outcome", "audit_note", "event_type", "token_id", "on_behalf_of",
	}
	if strings.TrimSpace(raw) == "" {
		return defaults
	}
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		id := strings.TrimSpace(part)
		if _, ok := auditCSVColumnSet[id]; !ok || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	if len(out) == 0 {
		return defaults
	}
	return out
}

func auditCSVRow(e store.AuditEvent, columns []string) []string {
	row := make([]string, len(columns))
	for i, col := range columns {
		if fn, ok := auditCSVColumnSet[col]; ok {
			row[i] = fn(e)
		}
	}
	return row
}

func auditCSVSafeRow(e store.AuditEvent, columns []string) []string {
	row := auditCSVRow(e, columns)
	for i, cell := range row {
		row[i] = csvSafeCell(cell)
	}
	return row
}

// parseAuditTimeRange parses optional since/until query values as RFC 3339 /
// ISO 8601 timestamps. Empty values leave that bound unset.
func parseAuditTimeRange(sinceRaw, untilRaw string) (time.Time, time.Time, error) {
	since, err := parseAuditQueryTime(sinceRaw, "since")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	until, err := parseAuditQueryTime(untilRaw, "until")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if !since.IsZero() && !until.IsZero() && since.After(until) {
		return time.Time{}, time.Time{}, errors.New("since must be before or equal to until")
	}
	return since, until, nil
}

func parseAuditQueryTime(raw, name string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		t, err = time.Parse(time.RFC3339, raw)
	}
	if err != nil {
		return time.Time{}, errors.New("invalid " + name + ": must be RFC 3339 / ISO 8601")
	}
	return t.UTC(), nil
}

func (s *Server) handlePermissionsCatalog(w http.ResponseWriter, r *http.Request) {
	if !s.requireDirectoryRead(w, r) {
		return
	}
	// /api/permissions/{appID}[/{category}]
	path := strings.TrimPrefix(r.URL.Path, "/api/permissions/")
	parts := strings.Split(path, "/")
	appID := parts[0]
	snap, ok := s.Registry.Get(appID)
	if !ok {
		a, err := s.Store.GetDockedApp(r.Context(), appID)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		cat, err := discovery.ParsePermissionsJSON([]byte(a.PermissionsJSON))
		if err != nil || cat == nil {
			cat = discovery.CatalogFromLeaves(nil)
		}
		writeJSON(w, cat)
		return
	}
	cat := snap.Permissions
	if cat == nil {
		cat = discovery.CatalogFromLeaves(nil)
	}
	writeJSON(w, mergePathDerivedCatalog(snap, cat))
}

func mergePathDerivedCatalog(snap discovery.AppSnapshot, cat *discovery.PermissionsCatalog) *discovery.PermissionsCatalog {
	leaves := []discovery.PermissionLeaf{}
	if cat != nil {
		leaves = append(leaves, cat.Permissions...)
		if len(leaves) == 0 {
			for _, c := range cat.Categories {
				for _, n := range c.Children {
					leaves = append(leaves, discovery.PermissionLeaf{Path: n.Path, ChildrenEndpoint: n.ChildrenEndpoint})
				}
			}
		}
	}
	seen := map[string]bool{}
	for _, leaf := range leaves {
		seen[leaf.Path] = true
	}
	for _, extra := range pathDerivedRouteLeaves(snap) {
		if extra.Path == "" || seen[extra.Path] || strings.Contains(extra.Path, "*") {
			continue
		}
		seen[extra.Path] = true
		leaves = append(leaves, discovery.PermissionLeaf{Path: extra.Path})
	}
	return discovery.CatalogFromLeaves(leaves)
}
