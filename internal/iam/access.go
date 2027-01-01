package iam

import (
	"strings"

	"github.com/gatedock/gatedock/internal/store"
)

// Built-in IAM Admin permission paths. /IAM/* and /* cover every verb.
const (
	PermDirectoryRead = "/IAM/Directory/Read"

	PermUsersCreate           = "/IAM/Users/Create"
	PermUsersEdit             = "/IAM/Users/Edit"
	PermUsersDisable          = "/IAM/Users/Disable"
	PermUsersDelete           = "/IAM/Users/Delete"
	PermUsersModifyGroups     = "/IAM/Users/ModifyGroups"
	PermUsersModifyRoles      = "/IAM/Users/ModifyRoles"
	PermUsersResetPassword    = "/IAM/Users/ResetPassword"
	PermUsersTokensView       = "/IAM/Users/Tokens/View"
	PermUsersTokensRevoke     = "/IAM/Users/Tokens/Revoke"
	PermUsersTokensEditScopes = "/IAM/Users/Tokens/EditScopes"
	PermUsersTokensDelete     = "/IAM/Users/Tokens/Delete"

	PermGroupsCreate        = "/IAM/Groups/Create"
	PermGroupsEdit          = "/IAM/Groups/Edit"
	PermGroupsDelete        = "/IAM/Groups/Delete"
	PermGroupsModifyMembers = "/IAM/Groups/ModifyMembers"
	PermGroupsModifyRoles   = "/IAM/Groups/ModifyRoles"

	PermRolesCreate        = "/IAM/Roles/Create"
	PermRolesEdit          = "/IAM/Roles/Edit"
	PermRolesDelete        = "/IAM/Roles/Delete"
	PermRolesModifyMembers = "/IAM/Roles/ModifyMembers"

	PermGrantsPrefix = "/IAM/Grants"

	PermServiceAccountsCreate       = "/IAM/ServiceAccounts/Create"
	PermServiceAccountsEdit         = "/IAM/ServiceAccounts/Edit"
	PermServiceAccountsDelete       = "/IAM/ServiceAccounts/Delete"
	PermServiceAccountsManageTokens = "/IAM/ServiceAccounts/ManageTokens"

	PermTokensRead       = "/IAM/Tokens/Read"
	PermTokensRevoke     = "/IAM/Tokens/Revoke"
	PermTokensCreateSelf = "/IAM/Tokens/CreateSelf"
	PermTokensCreate     = "/IAM/Tokens/Create"

	PermSigningKeysManage = "/IAM/SigningKeys/Manage"
	PermAuditRead         = "/IAM/Audit/Read"
)

// BuiltInIAMPermissions is the concrete catalog IAM Admin registers.
func BuiltInIAMPermissions() []string {
	return []string{
		PermDirectoryRead,
		PermUsersCreate, PermUsersEdit, PermUsersDisable, PermUsersDelete,
		PermUsersModifyGroups, PermUsersModifyRoles, PermUsersResetPassword,
		PermUsersTokensView, PermUsersTokensRevoke, PermUsersTokensEditScopes, PermUsersTokensDelete,
		PermGroupsCreate, PermGroupsEdit, PermGroupsDelete,
		PermGroupsModifyMembers, PermGroupsModifyRoles,
		PermRolesCreate, PermRolesEdit, PermRolesDelete, PermRolesModifyMembers,
		PermGrantsPrefix,
		PermServiceAccountsCreate, PermServiceAccountsEdit, PermServiceAccountsDelete,
		PermServiceAccountsManageTokens,
		PermTokensRead, PermTokensRevoke, PermTokensCreateSelf, PermTokensCreate,
		PermSigningKeysManage, PermAuditRead,
	}
}

// GroupModifyMembersPath is the per-group owner permission.
func GroupModifyMembersPath(groupID string) string {
	return "/IAM/Groups/" + groupID + "/ModifyMembers"
}

// GrantAdminPath is the delegated-grant permission for one grant path.
// /Accounting/* becomes /IAM/Grants/Accounting/*; /* becomes /IAM/Grants/*.
func GrantAdminPath(grantPath string) string {
	grantPath = normalizePath(grantPath)
	if grantPath == "/*" || grantPath == "/" {
		return PermGrantsPrefix + "/*"
	}
	if !strings.HasPrefix(grantPath, "/") {
		grantPath = "/" + grantPath
	}
	return PermGrantsPrefix + grantPath
}

// CanDelegate reports whether actor may hand out grantPath: they already hold
// it, or it falls under their /IAM/Grants/<path> scope.
func CanDelegate(snap *PolicySnapshot, actorID, grantPath string) bool {
	if snap == nil || actorID == "" {
		return false
	}
	grantPath = normalizePath(grantPath)
	if snap.Allows(actorID, grantPath) {
		return true
	}
	return snap.Allows(actorID, GrantAdminPath(grantPath))
}

// CanHandOutPrincipal reports whether actor may assign membership or a role
// that would confer targetID's effective grants.
func CanHandOutPrincipal(snap *PolicySnapshot, actorID, targetID string) bool {
	if snap == nil {
		return false
	}
	for _, g := range snap.EffectiveGrants(targetID) {
		if !CanDelegate(snap, actorID, g.Path) {
			return false
		}
	}
	return true
}

// HoldsGlobalAdmin reports whether principalID is assigned, or inherits,
// the built-in Global Administrator role.
func HoldsGlobalAdmin(snap *PolicySnapshot, principalID string) bool {
	if snap == nil || principalID == "" {
		return false
	}
	roleID := snap.GlobalAdminRoleID()
	if roleID == "" {
		roleID = BuiltInGlobalAdminID
	}
	if principalID == roleID {
		return true
	}
	return snapshotWalksTo(snap, principalID, roleID)
}

// ActiveGlobalAdmins returns enabled users and service accounts that hold
// Global Administrator.
func ActiveGlobalAdmins(snap *PolicySnapshot) []string {
	if snap == nil {
		return nil
	}
	var out []string
	for _, p := range snap.Principals {
		if !p.Enabled {
			continue
		}
		if p.Type != store.PrincipalUser && p.Type != store.PrincipalService {
			continue
		}
		if HoldsGlobalAdmin(snap, p.ID) {
			out = append(out, p.ID)
		}
	}
	return out
}

// IsLastActiveGlobalAdmin reports whether principalID is the only remaining
// enabled Global Administrator.
func IsLastActiveGlobalAdmin(snap *PolicySnapshot, principalID string) bool {
	admins := ActiveGlobalAdmins(snap)
	if len(admins) != 1 {
		return false
	}
	return admins[0] == principalID
}

func snapshotWalksTo(snap *PolicySnapshot, fromID, targetID string) bool {
	seen := map[string]bool{}
	var walk func(id string, depth int) bool
	walk = func(id string, depth int) bool {
		if id == targetID {
			return true
		}
		if depth > maxWalkDepth || seen[id] {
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
