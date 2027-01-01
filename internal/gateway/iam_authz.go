package gateway

import (
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func (s *Server) iamAllows(id *auth.Identity, path string) bool {
	return s.identityAllows(id, path)
}

func (s *Server) iamAllowsAny(id *auth.Identity, paths ...string) bool {
	for _, path := range paths {
		if s.iamAllows(id, path) {
			return true
		}
	}
	return false
}

func iamWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
		return true
	default:
		return false
	}
}

// requireIAM checks one permission. Denied writes are audited.
func (s *Server) requireIAM(w http.ResponseWriter, r *http.Request, perm string) bool {
	return s.requireIAMAny(w, r, perm)
}

func (s *Server) requireIAMAny(w http.ResponseWriter, r *http.Request, perms ...string) bool {
	id := auth.FromContext(r.Context())
	if s.iamAllowsAny(id, perms...) {
		return true
	}
	s.denyIAM(w, r, "missing "+strings.Join(perms, " or "))
	return false
}

func (s *Server) denyIAM(w http.ResponseWriter, r *http.Request, reason string) {
	if iamWriteMethod(r.Method) {
		s.auditIAMDenied(r, reason)
	}
	http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
}

func (s *Server) denyIAMGuard(w http.ResponseWriter, r *http.Request, status int, msg, reason string) {
	if iamWriteMethod(r.Method) {
		s.auditIAMDenied(r, reason)
	}
	if status == 0 {
		status = http.StatusForbidden
	}
	http.Error(w, `{"error":"`+jsonEscape(msg)+`"}`, status)
}

func (s *Server) auditIAMDenied(r *http.Request, reason string) {
	if s.Audit == nil {
		return
	}
	ev := audit.ControlEvent{
		AppID: audit.AppIAM, Method: r.Method, Action: "iam.denied",
		Note: "denied IAM write: " + reason, ClientIP: auth.ClientIP(r),
		EventType: "iam", Status: http.StatusForbidden, Outcome: store.OutcomeDeny,
		Detail: map[string]string{"path": r.URL.Path, "method": r.Method, "reason": reason},
	}
	if id := auth.FromContext(r.Context()); id != nil {
		ev.ActorUserID, ev.ActorUsername = id.UserID, id.Username
		ev.CallerType = id.CallerType
		ev.TokenID = id.TokenID
	}
	if flag, ok := r.Context().Value(mutationAuditKey{}).(*mutationAuditFlag); ok && flag != nil {
		ev.RequestID = flag.requestID
		flag.emitted = true
	}
	channel := s.auditChannel(r, auth.FromContext(r.Context()))
	ev.Channel = channel
	ev.Console = s.auditConsoleID(r, channel)
	s.Audit.Control(r.Context(), ev)
}

func (s *Server) actorID(r *http.Request) string {
	id := auth.FromContext(r.Context())
	if id == nil {
		return ""
	}
	return id.UserID
}

func (s *Server) requireDelegatePath(w http.ResponseWriter, r *http.Request, grantPath string) bool {
	snap := s.snapshot()
	if iam.CanDelegate(snap, s.actorID(r), grantPath) {
		return true
	}
	s.denyIAMGuard(w, r, http.StatusForbidden, "cannot grant or revoke a permission you do not hold", "escalation:"+grantPath)
	return false
}

func (s *Server) requireHandOut(w http.ResponseWriter, r *http.Request, targetID string) bool {
	snap := s.snapshot()
	if iam.CanHandOutPrincipal(snap, s.actorID(r), targetID) {
		return true
	}
	s.denyIAMGuard(w, r, http.StatusForbidden, "cannot assign permissions you do not hold", "escalation:"+targetID)
	return false
}

func (s *Server) refuseSelf(w http.ResponseWriter, r *http.Request, targetID, action string) bool {
	if targetID != "" && targetID == s.actorID(r) {
		s.denyIAMGuard(w, r, http.StatusForbidden, "cannot "+action+" yourself", "self:"+action)
		return true
	}
	return false
}

func (s *Server) refuseLastGlobalAdmin(w http.ResponseWriter, r *http.Request, principalID, action string) bool {
	if iam.IsLastActiveGlobalAdmin(s.snapshot(), principalID) {
		s.denyIAMGuard(w, r, http.StatusForbidden, "cannot "+action+" the last active Global Administrator", "last-global-admin:"+action)
		return true
	}
	return false
}

// refuseLastGlobalAdminAfterChange reloads policy and restores if the write
// removed the last active Global Administrator.
func (s *Server) lastGlobalAdminRemains() bool {
	return len(iam.ActiveGlobalAdmins(s.snapshot())) > 0
}

func (s *Server) ensureGlobalAdminRemains(w http.ResponseWriter, r *http.Request, undo func()) bool {
	s.reloadPolicy(r.Context())
	if s.lastGlobalAdminRemains() {
		return true
	}
	if undo != nil {
		undo()
		s.reloadPolicy(r.Context())
	}
	s.denyIAMGuard(w, r, http.StatusForbidden, "cannot remove, disable, or delete the last active Global Administrator", "last-global-admin")
	return false
}

func (s *Server) groupMembersPerms(groupID string) []string {
	return []string{iam.PermGroupsModifyMembers, iam.GroupModifyMembersPath(groupID), iam.PermUsersModifyGroups}
}

func (s *Server) requireDirectoryRead(w http.ResponseWriter, r *http.Request) bool {
	return s.requireIAM(w, r, iam.PermDirectoryRead)
}

func (s *Server) roleModifyPerms(principalType string) []string {
	switch principalType {
	case store.PrincipalUser:
		return []string{iam.PermUsersModifyRoles, iam.PermRolesModifyMembers}
	case store.PrincipalGroup:
		return []string{iam.PermGroupsModifyRoles, iam.PermRolesModifyMembers}
	default:
		return []string{iam.PermRolesModifyMembers}
	}
}

func (s *Server) principalIsActiveGlobalAdmin(principalID string) bool {
	return iam.HoldsGlobalAdmin(s.snapshot(), principalID)
}

func groupWouldDropLastAdmin(s *Server, groupID string) bool {
	snap := s.snapshot()
	if snap == nil {
		return false
	}
	admins := iam.ActiveGlobalAdmins(snap)
	if len(admins) == 0 {
		return false
	}
	remain := 0
	for _, id := range admins {
		if !iam.HoldsGlobalAdmin(snap, id) {
			continue
		}
		if !principalDependsOnGroup(snap, id, groupID) {
			remain++
			continue
		}
		if holdsGlobalAdminWithoutGroup(snap, id, groupID) {
			remain++
		}
	}
	return remain == 0
}

func principalDependsOnGroup(snap *iam.PolicySnapshot, principalID, groupID string) bool {
	return snapshotReaches(snap, principalID, groupID)
}

func holdsGlobalAdminWithoutGroup(snap *iam.PolicySnapshot, principalID, groupID string) bool {
	roleID := snap.GlobalAdminRoleID()
	return snapshotReachesSkipping(snap, principalID, roleID, groupID)
}

func snapshotReaches(snap *iam.PolicySnapshot, fromID, targetID string) bool {
	return snapshotReachesSkipping(snap, fromID, targetID, "")
}

func snapshotReachesSkipping(snap *iam.PolicySnapshot, fromID, targetID, skipID string) bool {
	if snap == nil {
		return false
	}
	seen := map[string]bool{}
	var walk func(id string, depth int) bool
	walk = func(id string, depth int) bool {
		if skipID != "" && id == skipID {
			return false
		}
		if id == targetID {
			return true
		}
		if depth > 32 || seen[id] {
			return false
		}
		seen[id] = true
		for _, e := range snap.Edges[id] {
			if walk(e.InheritsFromID, depth+1) {
				return true
			}
		}
		return false
	}
	return walk(fromID, 0)
}

func (s *Server) refuseIfGroupHoldsLastAdmin(w http.ResponseWriter, r *http.Request, groupID, action string) bool {
	if groupWouldDropLastAdmin(s, groupID) {
		s.denyIAMGuard(w, r, http.StatusForbidden, "cannot "+action+" the last active Global Administrator", "last-global-admin:"+action)
		return true
	}
	return false
}

func (s *Server) canManageGroupMembers(r *http.Request, groupID string) bool {
	return s.iamAllowsAny(auth.FromContext(r.Context()), s.groupMembersPerms(groupID)...)
}

func (s *Server) handleIAMAccess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := auth.FromContext(r.Context())
	if id == nil {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	has := func(path string) bool { return s.identityAllows(id, path) }
	effective := []string{}
	if snap := s.snapshot(); snap != nil {
		for _, g := range snap.EffectiveGrants(s.authzPrincipalID(id)) {
			if g.Path != "" {
				effective = append(effective, g.Path)
			}
		}
	}
	writeJSON(w, map[string]any{
		"user_id":   id.UserID,
		"full":      has("/IAM/*") || has("/*"),
		"effective": effective,
		"permissions": map[string]bool{
			"directory_read":                 has(iam.PermDirectoryRead),
			"users_create":                   has(iam.PermUsersCreate),
			"users_edit":                     has(iam.PermUsersEdit),
			"users_disable":                  has(iam.PermUsersDisable),
			"users_delete":                   has(iam.PermUsersDelete),
			"users_modify_groups":            has(iam.PermUsersModifyGroups),
			"users_modify_roles":             has(iam.PermUsersModifyRoles),
			"users_reset_password":           has(iam.PermUsersResetPassword),
			"users_tokens_view":              has(iam.PermUsersTokensView),
			"users_tokens_revoke":            has(iam.PermUsersTokensRevoke),
			"users_tokens_edit_scopes":       has(iam.PermUsersTokensEditScopes),
			"users_tokens_delete":            has(iam.PermUsersTokensDelete),
			"groups_create":                  has(iam.PermGroupsCreate),
			"groups_edit":                    has(iam.PermGroupsEdit),
			"groups_delete":                  has(iam.PermGroupsDelete),
			"groups_modify_members":          has(iam.PermGroupsModifyMembers),
			"groups_modify_roles":            has(iam.PermGroupsModifyRoles),
			"roles_create":                   has(iam.PermRolesCreate),
			"roles_edit":                     has(iam.PermRolesEdit),
			"roles_delete":                   has(iam.PermRolesDelete),
			"roles_modify_members":           has(iam.PermRolesModifyMembers),
			"grants":                         has("/IAM/Grants/*") || has("/IAM/*") || has("/*"),
			"service_accounts_create":        has(iam.PermServiceAccountsCreate),
			"service_accounts_edit":          has(iam.PermServiceAccountsEdit),
			"service_accounts_delete":        has(iam.PermServiceAccountsDelete),
			"service_accounts_manage_tokens": has(iam.PermServiceAccountsManageTokens),
			"tokens_read":                    has(iam.PermTokensRead),
			"tokens_revoke":                  has(iam.PermTokensRevoke),
			"tokens_create":                  has(iam.PermTokensCreate),
			"tokens_create_self":             has(iam.PermTokensCreateSelf),
			"signing_keys_manage":            has(iam.PermSigningKeysManage),
			"audit_read":                     has(iam.PermAuditRead),
		},
	})
}
