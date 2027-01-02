package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestAppAdministratorDockAndGrantAccess(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	alice := seedLocalUser(t, st, "alice", "alice-pw")
	if err := st.AssignRole(context.Background(), store.PrincipalUser, alice.ID, iam.BuiltInAppAdminID); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	aliceCookie := loginAs(t, h, "alice", "alice-pw")

	if rr := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", aliceCookie, ""); rr.Code != 200 {
		t.Fatalf("inventory list: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/principals", aliceCookie, ""); rr.Code != 200 {
		t.Fatalf("iam directory: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/permissions", aliceCookie, ""); rr.Code != 200 {
		t.Fatalf("iam catalog: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/access", aliceCookie, ""); rr.Code != 200 {
		t.Fatalf("iam access: %d %s", rr.Code, rr.Body.String())
	}
	var access struct {
		Full        bool            `json:"full"`
		Permissions map[string]bool `json:"permissions"`
	}
	if err := json.Unmarshal(doJSON(t, h, http.MethodGet, "/apps/iam/api/access", aliceCookie, "").Body.Bytes(), &access); err != nil {
		t.Fatal(err)
	}
	if access.Full || !access.Permissions["directory_read"] || !access.Permissions["groups_create"] ||
		access.Permissions["roles_create"] || access.Permissions["users_create"] || access.Permissions["signing_keys_manage"] {
		t.Fatalf("app admin access=%+v", access)
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          "App Admin Calc",
				"defaultUIMode": "server-rendered",
				"navigation": []map[string]any{
					{"category": "Demo", "label": "App Admin Calc", "path": "/"},
				},
				"permissions": []string{"/Routes/{app-id}"},
				"roles": []map[string]any{{
					"roleId": "user", "name": "Calc User",
					"permissions": []string{"/Routes/{app-id}"},
				}},
			})
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("calc-ok"))
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", aliceCookie,
		`{"id":"app-admin-calc","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("dock app: %d %s", create.Code, create.Body.String())
	}

	denied := doJSON(t, h, http.MethodGet, "/apps/app-admin-calc/", aliceCookie, "")
	if denied.Code != http.StatusForbidden {
		t.Fatalf("alice should be denied the docked app: %d %s", denied.Code, denied.Body.String())
	}
	if navHasLabel(t, h, aliceCookie, "App Admin Calc") {
		t.Fatal("docked app must stay hidden until alice grants herself access")
	}
	if !navHasLabel(t, h, aliceCookie, "Docked Apps") || !navHasLabel(t, h, aliceCookie, "Users & Permissions") {
		t.Fatal("app admin nav should include Inventory and IAM Admin")
	}

	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", aliceCookie, `{"name":"calc-users"}`)
	if groupRR.Code != 200 {
		t.Fatalf("create group: %d %s", groupRR.Code, groupRR.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}

	rolesRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/roles", aliceCookie, "")
	if rolesRR.Code != 200 {
		t.Fatalf("list roles: %d %s", rolesRR.Code, rolesRR.Body.String())
	}
	var roles []store.Role
	if err := json.Unmarshal(rolesRR.Body.Bytes(), &roles); err != nil {
		t.Fatal(err)
	}
	var appRole store.Role
	for _, role := range roles {
		if role.Slug == "app-admin-calc:user" {
			appRole = role
		}
	}
	if appRole.ID == "" {
		t.Fatalf("app role missing: %+v", roles)
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups/"+group.ID+"/roles", aliceCookie,
		`{"role_id":"`+appRole.ID+`"}`); rr.Code != 200 {
		t.Fatalf("attach app role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups/"+group.ID+"/members", aliceCookie,
		`{"user_id":"`+alice.ID+`"}`); rr.Code != 200 {
		t.Fatalf("add alice: %d %s", rr.Code, rr.Body.String())
	}

	allowed := doJSON(t, h, http.MethodGet, "/apps/app-admin-calc/", aliceCookie, "")
	if allowed.Code != 200 {
		t.Fatalf("alice should reach the app after the group grant: %d %s", allowed.Code, allowed.Body.String())
	}
	if !navHasLabel(t, h, aliceCookie, "App Admin Calc") {
		t.Fatal("docked app should appear in nav after the group grant")
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", aliceCookie,
		`{"principal_type":"user","principal_id":"`+alice.ID+`","path":"/IAM/*"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("grant /IAM/*: %d %s", rr.Code, rr.Body.String())
	}
	target := seedLocalUser(t, st, "bob", "bob-pw")
	reloadPolicy(t, srv)
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+target.ID+"/roles", aliceCookie,
		`{"role_id":"`+iam.BuiltInGlobalAdminID+`"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("assign global-admin: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", aliceCookie,
		`{"name":"sneaky-role","label":"Sneaky Role"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("create role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", aliceCookie,
		`{"username":"eve","password":"eve-pw"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("create user: %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+alice.ID+"/roles", admin,
		`{"role_id":"`+iam.BuiltInAppAdminID+`"}`); rr.Code == http.StatusForbidden {
		t.Fatalf("admin should assign App Administrator: %d %s", rr.Code, rr.Body.String())
	}
}
