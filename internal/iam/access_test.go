package iam

import (
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestCanDelegateHoldsPathOrGrantScope(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "holder", Type: store.PrincipalUser, Slug: "holder", Enabled: true},
			{ID: "scoped", Type: store.PrincipalUser, Slug: "scoped", Enabled: true},
			{ID: "none", Type: store.PrincipalUser, Slug: "none", Enabled: true},
		},
		nil,
		[]store.Grant{
			{ID: "g1", PrincipalID: "holder", Path: "/Accounting/*"},
			{ID: "g2", PrincipalID: "scoped", Path: "/IAM/Grants/Accounting/*"},
		},
		nil, nil, now,
	)
	if !CanDelegate(snap, "holder", "/Accounting/800101") {
		t.Fatal("holder of /Accounting/* should delegate /Accounting/800101")
	}
	if !CanDelegate(snap, "scoped", "/Accounting/800101") {
		t.Fatal("Grants scope should delegate /Accounting/800101")
	}
	if CanDelegate(snap, "none", "/Accounting/800101") {
		t.Fatal("actor without the path or Grants scope must not delegate")
	}
	if CanDelegate(snap, "scoped", "/IAM/Users/Create") {
		t.Fatal("Accounting Grants scope must not delegate /IAM/Users/Create")
	}
}

func TestCanHandOutPrincipalRequiresEveryGrant(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "actor", Type: store.PrincipalUser, Slug: "actor", Enabled: true},
			{ID: "role", Type: store.PrincipalRole, Slug: "books", Enabled: true},
			{ID: BuiltInGlobalAdminID, Type: store.PrincipalRole, Slug: BuiltInGlobalAdminSlug, DisplayName: BuiltInGlobalAdminLabel, Enabled: true, ManagedBy: ManagedBySystem},
		},
		nil,
		[]store.Grant{
			{ID: "g1", PrincipalID: "actor", Path: "/Accounting/*"},
			{ID: "g2", PrincipalID: "role", Path: "/Accounting/800101"},
			{ID: "g3", PrincipalID: BuiltInGlobalAdminID, Path: "/*"},
		},
		nil, nil, now,
	)
	if !CanHandOutPrincipal(snap, "actor", "role") {
		t.Fatal("actor holding /Accounting/* should hand out the books role")
	}
	if CanHandOutPrincipal(snap, "actor", BuiltInGlobalAdminID) {
		t.Fatal("actor must not hand out Global Administrator")
	}
}

func TestLastActiveGlobalAdmin(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "admin", Type: store.PrincipalUser, Slug: "admin", Enabled: true},
			{ID: "other", Type: store.PrincipalUser, Slug: "other", Enabled: true},
			{ID: "disabled", Type: store.PrincipalUser, Slug: "disabled", Enabled: false},
			{ID: BuiltInGlobalAdminID, Type: store.PrincipalRole, Slug: BuiltInGlobalAdminSlug, Enabled: true, ManagedBy: ManagedBySystem},
		},
		[]store.PrincipalEdge{
			{ID: "e1", SubjectID: "admin", InheritsFromID: BuiltInGlobalAdminID, Source: store.EdgeSourceManual},
			{ID: "e2", SubjectID: "disabled", InheritsFromID: BuiltInGlobalAdminID, Source: store.EdgeSourceManual},
		},
		[]store.Grant{{ID: "g", PrincipalID: BuiltInGlobalAdminID, Path: "/*"}},
		nil, nil, now,
	)
	if !HoldsGlobalAdmin(snap, "admin") {
		t.Fatal("admin should hold Global Administrator")
	}
	if HoldsGlobalAdmin(snap, "other") {
		t.Fatal("other must not hold Global Administrator")
	}
	if !IsLastActiveGlobalAdmin(snap, "admin") {
		t.Fatal("admin should be the last active Global Administrator")
	}
	if IsLastActiveGlobalAdmin(snap, "disabled") {
		t.Fatal("disabled Global Administrator is not active")
	}
}

func TestGrantAdminPathAndGroupModifyMembersPath(t *testing.T) {
	if got := GrantAdminPath("/Accounting/*"); got != "/IAM/Grants/Accounting/*" {
		t.Fatalf("grant admin path=%s", got)
	}
	if got := GrantAdminPath("/*"); got != "/IAM/Grants/*" {
		t.Fatalf("root grant admin path=%s", got)
	}
	if got := GroupModifyMembersPath("grp_ops"); got != "/IAM/Groups/grp_ops/ModifyMembers" {
		t.Fatalf("group members path=%s", got)
	}
}

func TestBuiltInIAMPermissionsCoverIssueList(t *testing.T) {
	want := []string{
		PermDirectoryRead, PermUsersCreate, PermUsersEdit, PermUsersDisable, PermUsersDelete,
		PermUsersModifyGroups, PermUsersModifyRoles, PermUsersResetPassword,
		PermUsersTokensView, PermUsersTokensRevoke, PermUsersTokensEditScopes, PermUsersTokensDelete,
		PermGroupsCreate, PermGroupsEdit, PermGroupsDelete, PermGroupsModifyMembers, PermGroupsModifyRoles,
		PermRolesCreate, PermRolesEdit, PermRolesDelete, PermRolesModifyMembers, PermGrantsPrefix,
		PermServiceAccountsCreate, PermServiceAccountsEdit, PermServiceAccountsDelete, PermServiceAccountsManageTokens,
		PermTokensRead, PermTokensRevoke, PermTokensCreateSelf, PermTokensCreate, PermSigningKeysManage, PermAuditRead,
	}
	have := map[string]bool{}
	for _, p := range BuiltInIAMPermissions() {
		have[p] = true
	}
	for _, p := range want {
		if !have[p] {
			t.Fatalf("missing built-in IAM permission %s", p)
		}
	}
}
