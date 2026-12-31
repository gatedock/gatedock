package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func grantPaths(t *testing.T, st store.Store, userID string, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if err := st.CreateGrant(context.Background(), &store.Grant{
			ID: iam.NewGrantID(), PrincipalType: store.PrincipalUser, PrincipalID: userID, Path: path,
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIAMAccessEndpointReportsVerbs(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/access", admin, "")
	if rr.Code != 200 {
		t.Fatalf("admin access: %d %s", rr.Code, rr.Body.String())
	}
	var access struct {
		Full        bool            `json:"full"`
		Permissions map[string]bool `json:"permissions"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &access); err != nil {
		t.Fatal(err)
	}
	if !access.Full || !access.Permissions["users_create"] || !access.Permissions["signing_keys_manage"] {
		t.Fatalf("admin access=%+v", access)
	}

	limited := seedLocalUser(t, st, "dir-only", "dir-only-pw")
	grantPaths(t, st, limited.ID, "/Routes/iam/*", iam.PermDirectoryRead)
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "dir-only", "dir-only-pw")
	rr = doJSON(t, h, http.MethodGet, "/apps/iam/api/access", cookie, "")
	if rr.Code != 200 {
		t.Fatalf("limited access: %d %s", rr.Code, rr.Body.String())
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &access); err != nil {
		t.Fatal(err)
	}
	if access.Full || !access.Permissions["directory_read"] || access.Permissions["users_create"] {
		t.Fatalf("limited access=%+v", access)
	}
}

func TestIAMEndpointPermissionChecks(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	user := seedLocalUser(t, st, "target-user", "target-pw")
	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"perm-group"}`)
	if groupRR.Code != 200 {
		t.Fatalf("group: %d %s", groupRR.Code, groupRR.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}
	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"perm-role","label":"Perm Role"}`)
	if roleRR.Code != 200 {
		t.Fatalf("role: %d %s", roleRR.Code, roleRR.Body.String())
	}
	var role store.Role
	if err := json.Unmarshal(roleRR.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}
	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"perm-bot"}`)
	if saRR.Code != 200 {
		t.Fatalf("sa: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}

	type check struct {
		name, method, path, body string
		allow                    []string
	}
	cases := []check{
		{"directory users", http.MethodGet, "/apps/iam/api/users", "", []string{iam.PermDirectoryRead}},
		{"directory groups", http.MethodGet, "/apps/iam/api/groups", "", []string{iam.PermDirectoryRead}},
		{"directory roles", http.MethodGet, "/apps/iam/api/roles", "", []string{iam.PermDirectoryRead}},
		{"directory principals", http.MethodGet, "/apps/iam/api/principals", "", []string{iam.PermDirectoryRead}},
		{"directory grants", http.MethodGet, "/apps/iam/api/grants", "", []string{iam.PermDirectoryRead}},
		{"directory catalog", http.MethodGet, "/apps/iam/api/permissions", "", []string{iam.PermDirectoryRead}},
		{"users create", http.MethodPost, "/apps/iam/api/users", `{"username":"created-by-perm","password":"created-pw"}`, []string{iam.PermUsersCreate}},
		{"users edit", http.MethodPatch, "/apps/iam/api/users/" + user.ID, `{"display_name":"Edited"}`, []string{iam.PermUsersEdit}},
		{"users disable", http.MethodPatch, "/apps/iam/api/users/" + user.ID, `{"enabled":false}`, []string{iam.PermUsersDisable}},
		{"users reset", http.MethodPost, "/apps/iam/api/users/" + user.ID + "/password", `{"password":"reset-pw"}`, []string{iam.PermUsersResetPassword}},
		{"groups create", http.MethodPost, "/apps/iam/api/groups", `{"name":"created-group"}`, []string{iam.PermGroupsCreate}},
		{"groups edit", http.MethodPatch, "/apps/iam/api/groups/" + group.ID, `{"description":"edited"}`, []string{iam.PermGroupsEdit}},
		{"groups members", http.MethodPost, "/apps/iam/api/groups/" + group.ID + "/members", `{"user_id":"` + user.ID + `"}`, []string{iam.PermGroupsModifyMembers}},
		{"groups roles", http.MethodPost, "/apps/iam/api/groups/" + group.ID + "/roles", `{"role_id":"` + role.ID + `"}`, []string{iam.PermGroupsModifyRoles}},
		{"roles create", http.MethodPost, "/apps/iam/api/roles", `{"name":"created-role","label":"Created Role"}`, []string{iam.PermRolesCreate}},
		{"roles edit", http.MethodPatch, "/apps/iam/api/roles/" + role.ID, `{"description":"edited"}`, []string{iam.PermRolesEdit}},
		{"roles members", http.MethodPost, "/apps/iam/api/roles/" + role.ID + "/members", `{"principal_type":"user","principal_id":"` + user.ID + `"}`, []string{iam.PermRolesModifyMembers}},
		{"sa create", http.MethodPost, "/apps/iam/api/service-accounts", `{"name":"created-bot"}`, []string{iam.PermServiceAccountsCreate}},
		{"sa edit", http.MethodPatch, "/apps/iam/api/service-accounts/" + sa.ID, `{"description":"edited"}`, []string{iam.PermServiceAccountsEdit}},
		{"tokens read", http.MethodGet, "/apps/iam/api/tokens", "", []string{iam.PermTokensRead}},
		{"signing keys", http.MethodGet, "/apps/iam/api/assertion-keys", "", []string{iam.PermSigningKeysManage}},
		{"audit read", http.MethodGet, "/apps/audit/api/events", "", []string{iam.PermAuditRead}},
	}

	deniedUser := seedLocalUser(t, st, "no-iam-verbs", "no-iam-verbs-pw")
	grantPaths(t, st, deniedUser.ID, "/Routes/iam/*", "/Routes/audit/*")
	reloadPolicy(t, srv)
	deniedCookie := loginAs(t, h, "no-iam-verbs", "no-iam-verbs-pw")

	for _, tc := range cases {
		allowUser := seedLocalUser(t, st, "allow-"+strings.ReplaceAll(tc.name, " ", "-"), "allow-pw")
		paths := append([]string{"/Routes/iam/*", "/Routes/audit/*"}, tc.allow...)
		if tc.name == "groups roles" || tc.name == "roles members" {
			paths = append(paths, "/Accounting/*")
		}
		grantPaths(t, st, allowUser.ID, paths...)
		reloadPolicy(t, srv)
		allowCookie := loginAs(t, h, allowUser.Username, "allow-pw")

		denied := doJSON(t, h, tc.method, tc.path, deniedCookie, tc.body)
		if denied.Code != http.StatusForbidden {
			t.Fatalf("%s deny: want 403, got %d %s", tc.name, denied.Code, denied.Body.String())
		}
		allowed := doJSON(t, h, tc.method, tc.path, allowCookie, tc.body)
		if allowed.Code != 200 {
			t.Fatalf("%s allow: want 200, got %d %s", tc.name, allowed.Code, allowed.Body.String())
		}
		if tc.name == "users disable" {
			if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/users/"+user.ID, admin, `{"enabled":true}`); rr.Code != 200 {
				t.Fatalf("reenable: %d %s", rr.Code, rr.Body.String())
			}
		}
	}

	wildcard := seedLocalUser(t, st, "users-wildcard", "users-wildcard-pw")
	grantPaths(t, st, wildcard.ID, "/Routes/iam/*", "/IAM/Users/*")
	reloadPolicy(t, srv)
	wildCookie := loginAs(t, h, "users-wildcard", "users-wildcard-pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", wildCookie, `{"username":"wild-created","password":"wild-pw"}`); rr.Code != 200 {
		t.Fatalf("/IAM/Users/* create: %d %s", rr.Code, rr.Body.String())
	}

	iamStar := seedLocalUser(t, st, "iam-star", "iam-star-pw")
	grantPaths(t, st, iamStar.ID, "/Routes/iam/*", "/IAM/*")
	reloadPolicy(t, srv)
	starCookie := loginAs(t, h, "iam-star", "iam-star-pw")
	if rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/users", starCookie, ""); rr.Code != 200 {
		t.Fatalf("/IAM/* directory: %d %s", rr.Code, rr.Body.String())
	}
}

func TestIAMDeleteAndTokenRevokePermissions(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	userRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", admin, `{"username":"delete-me","password":"delete-pw"}`)
	if userRR.Code != 200 {
		t.Fatalf("user: %d %s", userRR.Code, userRR.Body.String())
	}
	var user store.User
	if err := json.Unmarshal(userRR.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"delete-group"}`)
	var group store.Group
	_ = json.Unmarshal(groupRR.Body.Bytes(), &group)
	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"delete-role","label":"Delete Role"}`)
	var role store.Role
	_ = json.Unmarshal(roleRR.Body.Bytes(), &role)
	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"delete-bot"}`)
	var sa store.ServiceAccount
	_ = json.Unmarshal(saRR.Body.Bytes(), &sa)
	tokRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin, `{"name":"revoke-me"}`)
	var tok struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(tokRR.Body.Bytes(), &tok)

	denied := seedLocalUser(t, st, "no-delete", "no-delete-pw")
	grantPaths(t, st, denied.ID, "/Routes/iam/*", iam.PermDirectoryRead)
	reloadPolicy(t, srv)
	deniedCookie := loginAs(t, h, "no-delete", "no-delete-pw")
	for _, tc := range []struct{ method, path string }{
		{http.MethodDelete, "/apps/iam/api/users/" + user.ID},
		{http.MethodDelete, "/apps/iam/api/groups/" + group.ID},
		{http.MethodDelete, "/apps/iam/api/roles/" + role.ID},
		{http.MethodDelete, "/apps/iam/api/service-accounts/" + sa.ID},
		{http.MethodDelete, "/apps/iam/api/tokens/" + tok.ID},
	} {
		rr := doJSON(t, h, tc.method, tc.path, deniedCookie, "")
		if rr.Code != http.StatusForbidden {
			t.Fatalf("deny %s: %d %s", tc.path, rr.Code, rr.Body.String())
		}
	}

	allow := seedLocalUser(t, st, "can-delete", "can-delete-pw")
	grantPaths(t, st, allow.ID, "/Routes/iam/*", iam.PermUsersDelete, iam.PermGroupsDelete, iam.PermRolesDelete, iam.PermServiceAccountsDelete, iam.PermTokensRevoke)
	reloadPolicy(t, srv)
	allowCookie := loginAs(t, h, "can-delete", "can-delete-pw")
	for _, path := range []string{
		"/apps/iam/api/users/" + user.ID,
		"/apps/iam/api/groups/" + group.ID,
		"/apps/iam/api/roles/" + role.ID,
		"/apps/iam/api/service-accounts/" + sa.ID,
		"/apps/iam/api/tokens/" + tok.ID,
	} {
		rr := doJSON(t, h, http.MethodDelete, path, allowCookie, "")
		if rr.Code != 200 {
			t.Fatalf("allow delete %s: %d %s", path, rr.Code, rr.Body.String())
		}
	}
}

func TestIAMGrantAndGroupOwnerPermissions(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	user := seedLocalUser(t, st, "grant-target", "grant-target-pw")
	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"owned-group"}`)
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}
	otherRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"other-group"}`)
	var other store.Group
	_ = json.Unmarshal(otherRR.Body.Bytes(), &other)

	scoped := seedLocalUser(t, st, "grant-scope", "grant-scope-pw")
	grantPaths(t, st, scoped.ID, "/Routes/iam/*", "/IAM/Grants/Accounting/*")
	reloadPolicy(t, srv)
	scopedCookie := loginAs(t, h, "grant-scope", "grant-scope-pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", scopedCookie,
		`{"principal_type":"user","principal_id":"`+user.ID+`","path":"/Accounting/800101"}`); rr.Code != 200 {
		t.Fatalf("scoped grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", scopedCookie,
		`{"principal_type":"user","principal_id":"`+user.ID+`","path":"/IAM/Users/Create"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("escalation grant: %d %s", rr.Code, rr.Body.String())
	}

	owner := seedLocalUser(t, st, "group-owner", "group-owner-pw")
	grantPaths(t, st, owner.ID, "/Routes/iam/*", iam.GroupModifyMembersPath(group.ID), iam.PermDirectoryRead)
	reloadPolicy(t, srv)
	ownerCookie := loginAs(t, h, "group-owner", "group-owner-pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups/"+group.ID+"/members", ownerCookie, `{"user_id":"`+user.ID+`"}`); rr.Code != 200 {
		t.Fatalf("owned group members: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups/"+other.ID+"/members", ownerCookie, `{"user_id":"`+user.ID+`"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("other group members: %d %s", rr.Code, rr.Body.String())
	}
}

func TestIAMGuardrails(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	adminCookie := login(t, h)
	admin, err := st.GetUserByUsername(context.Background(), "admin")
	if err != nil {
		t.Fatal(err)
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/users/"+admin.ID, adminCookie, `{"enabled":false}`); rr.Code != http.StatusForbidden {
		t.Fatalf("self disable: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/users/"+admin.ID, adminCookie, ""); rr.Code != http.StatusForbidden {
		t.Fatalf("self delete: %d %s", rr.Code, rr.Body.String())
	}

	helper := seedLocalUser(t, st, "second-admin", "second-admin-pw")
	if err := st.AssignRole(context.Background(), store.PrincipalUser, helper.ID, iam.BuiltInGlobalAdminID); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	helperCookie := loginAs(t, h, "second-admin", "second-admin-pw")

	if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/users/"+admin.ID, helperCookie, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable non-last admin: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/users/"+helper.ID, helperCookie, `{"enabled":false}`); rr.Code != http.StatusForbidden {
		t.Fatalf("disable last admin: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/users/"+admin.ID+"/roles?role_id="+iam.BuiltInGlobalAdminID, helperCookie, ""); rr.Code != 200 {
		t.Fatalf("unassign GA from disabled admin: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/users/"+helper.ID+"/roles?role_id="+iam.BuiltInGlobalAdminID, helperCookie, ""); rr.Code != http.StatusForbidden {
		t.Fatalf("unassign last GA: %d %s", rr.Code, rr.Body.String())
	}

	limited := seedLocalUser(t, st, "role-assigner", "role-assigner-pw")
	grantPaths(t, st, limited.ID, "/Routes/iam/*", iam.PermUsersModifyRoles, iam.PermDirectoryRead)
	reloadPolicy(t, srv)
	limitedCookie := loginAs(t, h, "role-assigner", "role-assigner-pw")
	target := seedLocalUser(t, st, "role-target", "role-target-pw")
	reloadPolicy(t, srv)
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+target.ID+"/roles", limitedCookie, `{"role_id":"`+iam.BuiltInGlobalAdminID+`"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("escalate GA: %d %s", rr.Code, rr.Body.String())
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 500, Path: "iam.denied"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Path == "iam.denied" && e.Outcome == store.OutcomeDeny {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected iam.denied audit event for a denied IAM write")
	}
}

func TestPermissionCatalogIncludesIAMLeaves(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/permissions", admin, "")
	if rr.Code != 200 {
		t.Fatalf("catalog: %d %s", rr.Code, rr.Body.String())
	}
	var catalog struct {
		Permissions []iam.AssignablePermission `json:"permissions"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, p := range catalog.Permissions {
		have[p.Path] = true
	}
	for _, path := range []string{iam.PermDirectoryRead, iam.PermUsersCreate, "/IAM/Grants/Routes/iam", iam.PermAuditRead} {
		if !have[path] {
			t.Fatalf("catalog missing %s", path)
		}
	}
}
