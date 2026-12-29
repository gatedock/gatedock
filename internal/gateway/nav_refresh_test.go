package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestRemoveDockedAppDropsNavProxyAndAudits(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := startNavFixture(t, "Calc", "Calculator", "/Routes/{app-id}/Calc")

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"calc-nav","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create app: %d %s", create.Code, create.Body.String())
	}
	if !navHasApp(t, h, admin, "calc-nav") {
		t.Fatal("expected calc-nav in nav after add")
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/calc-nav/", admin, ""); rr.Code != 200 {
		t.Fatalf("proxy before delete: %d %s", rr.Code, rr.Body.String())
	}

	del := doJSON(t, h, http.MethodDelete, "/apps/inventory/api/apps/calc-nav", admin, "")
	if del.Code != 200 {
		t.Fatalf("delete app: %d %s", del.Code, del.Body.String())
	}
	if _, err := st.GetDockedApp(context.Background(), "calc-nav"); err != store.ErrNotFound {
		t.Fatalf("app still in store: %v", err)
	}
	if navHasApp(t, h, admin, "calc-nav") {
		t.Fatal("removed app still present in nav")
	}
	if _, ok := srv.Registry.Get("calc-nav"); ok {
		t.Fatal("removed app still in discovery registry")
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/calc-nav/", admin, ""); rr.Code != 404 {
		t.Fatalf("proxy after delete: want 404, got %d %s", rr.Code, rr.Body.String())
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "inventory", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Path == "app.delete" && strings.Contains(e.AuditNote, "calc-nav") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing app.delete audit event: %+v", events)
	}
}

func TestDisableDockedAppDropsNavAndProxy(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := startNavFixture(t, "Calc", "Calculator", "/Routes/{app-id}/Calc")

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"calc-disable","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create app: %d %s", create.Code, create.Body.String())
	}
	if !navHasApp(t, h, admin, "calc-disable") {
		t.Fatal("expected calc-disable in nav")
	}

	patch := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/calc-disable", admin, `{"enabled":false}`)
	if patch.Code != 200 {
		t.Fatalf("disable: %d %s", patch.Code, patch.Body.String())
	}
	if navHasApp(t, h, admin, "calc-disable") {
		t.Fatal("disabled app still present in nav")
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/calc-disable/", admin, ""); rr.Code != 404 {
		t.Fatalf("proxy after disable: want 404, got %d %s", rr.Code, rr.Body.String())
	}

	enable := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/calc-disable", admin, `{"enabled":true}`)
	if enable.Code != 200 {
		t.Fatalf("enable: %d %s", enable.Code, enable.Body.String())
	}
	if !navHasApp(t, h, admin, "calc-disable") {
		t.Fatal("re-enabled app missing from nav")
	}
}

func TestRefreshDockedAppUpdatesNav(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	label := "Calculator"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.5", "name": "Calc", "defaultUIMode": "server-rendered",
				"navigation": []map[string]any{{
					"category": "Calculators", "label": label, "path": "/",
					"requiredPermission": "/Routes/{app-id}/Calc",
				}},
				"permissions": []map[string]string{{"path": "/Routes/{app-id}/Calc", "label": "Calc"}},
				"routes":      []map[string]any{{"path": "/*", "methods": []string{"GET"}, "requires": "/Routes/{app-id}/Calc"}},
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"calc-refresh","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create app: %d %s", create.Code, create.Body.String())
	}
	if !navHasLabel(t, h, admin, "Calculator") {
		t.Fatal("expected original nav label")
	}

	label = "Renamed Calculator"
	refresh := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/calc-refresh/refresh", admin, "")
	if refresh.Code != 200 {
		t.Fatalf("refresh: %d %s", refresh.Code, refresh.Body.String())
	}
	if !navHasLabel(t, h, admin, "Renamed Calculator") {
		t.Fatal("nav did not pick up rediscovered label")
	}
	if navHasLabel(t, h, admin, "Calculator") {
		t.Fatal("stale nav label still present")
	}
}

func TestGrantChangeUpdatesNavOnNextRequest(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := startNavFixture(t, "Calc", "Calculator", "/Routes/{app-id}/Calc")

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"calc-grant","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create app: %d %s", create.Code, create.Body.String())
	}

	userRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", admin,
		`{"username":"nav-grant","email":"nav-grant@example.com","display_name":"Nav Grant","password":"pw"}`)
	if userRR.Code != 200 {
		t.Fatalf("create user: %d %s", userRR.Code, userRR.Body.String())
	}
	var user store.User
	if err := json.Unmarshal(userRR.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	userCookie := loginAs(t, h, "nav-grant", "pw")
	if navHasApp(t, h, userCookie, "calc-grant") {
		t.Fatal("user without grant should not see app nav")
	}

	grantRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"user","principal_id":"`+user.ID+`","path":"/Routes/calc-grant/Calc"}`)
	if grantRR.Code != 200 {
		t.Fatalf("grant: %d %s", grantRR.Code, grantRR.Body.String())
	}
	var grant store.Grant
	if err := json.Unmarshal(grantRR.Body.Bytes(), &grant); err != nil {
		t.Fatal(err)
	}
	if !navHasApp(t, h, userCookie, "calc-grant") {
		t.Fatal("nav missing app after grant")
	}

	revoke := doJSON(t, h, http.MethodDelete, "/apps/iam/api/grants?id="+grant.ID, admin, "")
	if revoke.Code != 200 {
		t.Fatalf("revoke: %d %s", revoke.Code, revoke.Body.String())
	}
	if navHasApp(t, h, userCookie, "calc-grant") {
		t.Fatal("nav still shows app after grant revoke")
	}
}

func TestGroupAndRoleMembershipUpdateNav(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := startNavFixture(t, "Calc", "Calculator", "/Routes/{app-id}/Calc")

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"calc-member","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create app: %d %s", create.Code, create.Body.String())
	}

	userRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", admin,
		`{"username":"nav-member","email":"nav-member@example.com","display_name":"Nav Member","password":"pw"}`)
	if userRR.Code != 200 {
		t.Fatalf("create user: %d %s", userRR.Code, userRR.Body.String())
	}
	var user store.User
	if err := json.Unmarshal(userRR.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	userCookie := loginAs(t, h, "nav-member", "pw")

	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"nav-ops"}`)
	if groupRR.Code != 200 {
		t.Fatalf("create group: %d %s", groupRR.Code, groupRR.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"group","principal_id":"`+group.ID+`","path":"/Routes/calc-member/Calc"}`); rr.Code != 200 {
		t.Fatalf("group grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/groups", admin,
		`{"group_id":"`+group.ID+`"}`); rr.Code != 200 {
		t.Fatalf("add member: %d %s", rr.Code, rr.Body.String())
	}
	if !navHasApp(t, h, userCookie, "calc-member") {
		t.Fatal("nav missing app after group membership")
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/users/"+user.ID+"/groups?group_id="+group.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("remove member: %d %s", rr.Code, rr.Body.String())
	}
	if navHasApp(t, h, userCookie, "calc-member") {
		t.Fatal("nav still shows app after leaving group")
	}

	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"nav-role","label":"Nav Role"}`)
	if roleRR.Code != 200 {
		t.Fatalf("create role: %d %s", roleRR.Code, roleRR.Body.String())
	}
	var role store.Role
	if err := json.Unmarshal(roleRR.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"role","principal_id":"`+role.ID+`","path":"/Routes/calc-member/Calc"}`); rr.Code != 200 {
		t.Fatalf("role grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/roles", admin,
		`{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("assign role: %d %s", rr.Code, rr.Body.String())
	}
	if !navHasApp(t, h, userCookie, "calc-member") {
		t.Fatal("nav missing app after role assignment")
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/users/"+user.ID+"/roles?role_id="+role.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("unassign role: %d %s", rr.Code, rr.Body.String())
	}
	if navHasApp(t, h, userCookie, "calc-member") {
		t.Fatal("nav still shows app after role unassign")
	}

	parentRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"nav-parent","label":"Nav Parent"}`)
	if parentRR.Code != 200 {
		t.Fatalf("create parent role: %d %s", parentRR.Code, parentRR.Body.String())
	}
	var parent store.Role
	if err := json.Unmarshal(parentRR.Body.Bytes(), &parent); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/roles", admin,
		`{"role_id":"`+parent.ID+`"}`); rr.Code != 200 {
		t.Fatalf("assign parent: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+parent.ID+"/inherits", admin,
		`{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("inherit: %d %s", rr.Code, rr.Body.String())
	}
	if !navHasApp(t, h, userCookie, "calc-member") {
		t.Fatal("nav missing app after role inheritance")
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+parent.ID+"/inherits?role_id="+role.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("uninherit: %d %s", rr.Code, rr.Body.String())
	}
	if navHasApp(t, h, userCookie, "calc-member") {
		t.Fatal("nav still shows app after removing inheritance")
	}
}

func TestConsoleNavIsNotHTTPCached(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	rr := doJSON(t, h, http.MethodGet, "/api/console/nav", admin, "")
	if rr.Code != 200 {
		t.Fatalf("nav: %d %s", rr.Code, rr.Body.String())
	}
	if got := rr.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("Cache-Control=%q", got)
	}
}

func startNavFixture(t *testing.T, name, label, required string) *httptest.Server {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.5", "name": name, "defaultUIMode": "server-rendered",
				"navigation": []map[string]any{{
					"category": "Calculators", "label": label, "path": "/",
					"requiredPermission": required,
				}},
				"permissions": []map[string]string{{"path": required, "label": label}},
				"routes":      []map[string]any{{"path": "/*", "methods": []string{"GET"}, "requires": required}},
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)
	return upstream
}

func navHasApp(t *testing.T, h http.Handler, cookie *http.Cookie, appID string) bool {
	t.Helper()
	for _, it := range fetchNav(t, h, cookie) {
		if id, _ := it["app_id"].(string); id == appID {
			return true
		}
	}
	return false
}

func navHasLabel(t *testing.T, h http.Handler, cookie *http.Cookie, label string) bool {
	t.Helper()
	for _, it := range fetchNav(t, h, cookie) {
		if got, _ := it["label"].(string); got == label {
			return true
		}
	}
	return false
}

func fetchNav(t *testing.T, h http.Handler, cookie *http.Cookie) []map[string]any {
	t.Helper()
	rr := doJSON(t, h, http.MethodGet, "/api/console/nav", cookie, "")
	if rr.Code != 200 {
		t.Fatalf("nav: %d %s", rr.Code, rr.Body.String())
	}
	var items []map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	return items
}
