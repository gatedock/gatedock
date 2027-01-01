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

// mutatingAdminRoute is one state-changing Gateway or Core Docked App endpoint.
// New mutating routes must be added here so they cannot skip audit coverage.
type mutatingAdminRoute struct {
	Name   string
	Method string
	Path   string
	Body   string
	AppID  string
	Action string
}

func TestMutatingRoutesEmitAuditNotes(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	ctx := context.Background()
	upstream := startNavFixture(t, "AuditCalc", "Audit Calc", "")

	userRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", cookie,
		`{"username":"audit-cover","email":"audit-cover@example.com","display_name":"Audit Cover","password":"cover-secret-pw"}`)
	if userRR.Code != 200 {
		t.Fatalf("seed user: %d %s", userRR.Code, userRR.Body.String())
	}
	var user store.User
	if err := json.Unmarshal(userRR.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}

	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", cookie, `{"Name":"audit-cover-group","Description":"coverage"}`)
	if groupRR.Code != 200 {
		t.Fatalf("seed group: %d %s", groupRR.Code, groupRR.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}

	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"audit-cover-role","label":"Audit Cover Role"}`)
	if roleRR.Code != 200 {
		t.Fatalf("seed role: %d %s", roleRR.Code, roleRR.Body.String())
	}
	var role store.Role
	if err := json.Unmarshal(roleRR.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}

	childRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"audit-cover-child","label":"Audit Cover Child"}`)
	if childRR.Code != 200 {
		t.Fatalf("seed child role: %d %s", childRR.Code, childRR.Body.String())
	}
	var child store.Role
	if err := json.Unmarshal(childRR.Body.Bytes(), &child); err != nil {
		t.Fatal(err)
	}

	grantRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", cookie,
		`{"principal_type":"role","principal_id":"`+role.ID+`","path":"/Routes/fixture-mounted/*"}`)
	if grantRR.Code != 200 {
		t.Fatalf("seed grant: %d %s", grantRR.Code, grantRR.Body.String())
	}
	var grant store.Grant
	if err := json.Unmarshal(grantRR.Body.Bytes(), &grant); err != nil {
		t.Fatal(err)
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/groups", cookie, `{"group_id":"`+group.ID+`"}`); rr.Code != 200 {
		t.Fatalf("seed member: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/roles", cookie, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("seed assign: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+role.ID+"/inherits", cookie, `{"role_id":"`+child.ID+`"}`); rr.Code != 200 {
		t.Fatalf("seed inherit: %d %s", rr.Code, rr.Body.String())
	}

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", cookie, `{"Name":"audit-cover-sa","Description":"coverage"}`)
	if saRR.Code != 200 {
		t.Fatalf("seed service account: %d %s", saRR.Code, saRR.Body.String())
	}

	delUserRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", cookie,
		`{"username":"audit-cover-del","email":"audit-cover-del@example.com","display_name":"Audit Cover Del","password":"cover-del-pw"}`)
	if delUserRR.Code != 200 {
		t.Fatalf("seed delete user: %d %s", delUserRR.Code, delUserRR.Body.String())
	}
	var delUser store.User
	if err := json.Unmarshal(delUserRR.Body.Bytes(), &delUser); err != nil {
		t.Fatal(err)
	}
	delSARR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", cookie, `{"Name":"audit-cover-del-sa","Description":"coverage"}`)
	if delSARR.Code != 200 {
		t.Fatalf("seed delete service account: %d %s", delSARR.Code, delSARR.Body.String())
	}
	var delSA store.ServiceAccount
	if err := json.Unmarshal(delSARR.Body.Bytes(), &delSA); err != nil {
		t.Fatal(err)
	}

	adminTokRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", cookie, `{"name":"audit-cover-admin-tok"}`)
	if adminTokRR.Code != 200 {
		t.Fatalf("seed admin token: %d %s", adminTokRR.Code, adminTokRR.Body.String())
	}
	var adminTok struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(adminTokRR.Body.Bytes(), &adminTok); err != nil {
		t.Fatal(err)
	}

	meTokRR := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"audit-cover-me-tok"}`)
	if meTokRR.Code != 200 {
		t.Fatalf("seed me token: %d %s", meTokRR.Code, meTokRR.Body.String())
	}
	var meTok struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(meTokRR.Body.Bytes(), &meTok); err != nil {
		t.Fatal(err)
	}
	meDelRR := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"audit-cover-me-del"}`)
	if meDelRR.Code != 200 {
		t.Fatalf("seed me delete token: %d %s", meDelRR.Code, meDelRR.Body.String())
	}
	var meDelTok struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(meDelRR.Body.Bytes(), &meDelTok); err != nil {
		t.Fatal(err)
	}

	appRR := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", cookie,
		`{"id":"audit-cover-app","base_url":"`+upstream.URL+`"}`)
	if appRR.Code != 200 {
		t.Fatalf("seed app: %d %s", appRR.Code, appRR.Body.String())
	}

	consoleRR := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"audit-ops","display_name":"Audit Ops","prefix":"/audit-ops","script_module":"/apps/inventory/ui/inventory.js"}`)
	if consoleRR.Code != 200 {
		t.Fatalf("seed console: %d %s", consoleRR.Code, consoleRR.Body.String())
	}

	routes := []mutatingAdminRoute{
		{Name: "user.update", Method: http.MethodPatch, Path: "/apps/iam/api/users/" + user.ID, Body: `{"display_name":"Audit Cover 2"}`, AppID: "iam", Action: "user.update"},
		{Name: "user.disable", Method: http.MethodPatch, Path: "/apps/iam/api/users/" + user.ID, Body: `{"enabled":false}`, AppID: "iam", Action: "user.update"},
		{Name: "user.enable", Method: http.MethodPatch, Path: "/apps/iam/api/users/" + user.ID, Body: `{"enabled":true}`, AppID: "iam", Action: "user.update"},
		{Name: "member.remove", Method: http.MethodDelete, Path: "/apps/iam/api/users/" + user.ID + "/groups?group_id=" + group.ID, AppID: "iam", Action: "member.remove"},
		{Name: "member.add", Method: http.MethodPost, Path: "/apps/iam/api/users/" + user.ID + "/groups", Body: `{"group_id":"` + group.ID + `"}`, AppID: "iam", Action: "member.add"},
		{Name: "role.unassign", Method: http.MethodDelete, Path: "/apps/iam/api/users/" + user.ID + "/roles?role_id=" + role.ID, AppID: "iam", Action: "role.unassign"},
		{Name: "role.assign", Method: http.MethodPost, Path: "/apps/iam/api/users/" + user.ID + "/roles", Body: `{"role_id":"` + role.ID + `"}`, AppID: "iam", Action: "role.assign"},
		{Name: "role.update", Method: http.MethodPatch, Path: "/apps/iam/api/roles/" + role.ID, Body: `{"description":"coverage"}`, AppID: "iam", Action: "role.update"},
		{Name: "role.uninherit", Method: http.MethodDelete, Path: "/apps/iam/api/roles/" + role.ID + "/inherits?role_id=" + child.ID, AppID: "iam", Action: "role.uninherit"},
		{Name: "role.inherit", Method: http.MethodPost, Path: "/apps/iam/api/roles/" + role.ID + "/inherits", Body: `{"role_id":"` + child.ID + `"}`, AppID: "iam", Action: "role.inherit"},
		{Name: "grant.delete", Method: http.MethodDelete, Path: "/apps/iam/api/grants?id=" + grant.ID, AppID: "iam", Action: "grant.delete"},
		{Name: "grant.create", Method: http.MethodPost, Path: "/apps/iam/api/grants", Body: `{"principal_type":"user","principal_id":"` + user.ID + `","path":"/Routes/iam/*"}`, AppID: "iam", Action: "grant.create"},
		{Name: "token.revoke.admin", Method: http.MethodDelete, Path: "/apps/iam/api/tokens/" + adminTok.ID, AppID: "iam", Action: "token.revoke"},
		{Name: "token.delete.admin", Method: http.MethodDelete, Path: "/apps/iam/api/tokens/" + adminTok.ID + "/delete", AppID: "iam", Action: "token.delete"},
		{Name: "token.revoke.me", Method: http.MethodPost, Path: "/api/me/tokens/" + meTok.ID + "/revoke", AppID: "iam", Action: "token.revoke"},
		{Name: "token.delete.me", Method: http.MethodDelete, Path: "/api/me/tokens/" + meDelTok.ID, AppID: "iam", Action: "token.delete"},
		{Name: "group.update", Method: http.MethodPatch, Path: "/apps/iam/api/groups/" + group.ID, Body: `{"description":"coverage-updated"}`, AppID: "iam", Action: "group.update"},
		{Name: "group.delete", Method: http.MethodDelete, Path: "/apps/iam/api/groups/" + group.ID, AppID: "iam", Action: "group.delete"},
		{Name: "role.uninherit.before_delete", Method: http.MethodDelete, Path: "/apps/iam/api/roles/" + role.ID + "/inherits?role_id=" + child.ID, AppID: "iam", Action: "role.uninherit"},
		{Name: "role.delete.child", Method: http.MethodDelete, Path: "/apps/iam/api/roles/" + child.ID, AppID: "iam", Action: "role.delete"},
		{Name: "app.refresh", Method: http.MethodPost, Path: "/apps/inventory/api/apps/audit-cover-app/refresh", AppID: "inventory", Action: "app.refresh"},
		{Name: "app.disable", Method: http.MethodPatch, Path: "/apps/inventory/api/apps/audit-cover-app", Body: `{"enabled":false}`, AppID: "inventory", Action: "app.disable"},
		{Name: "app.enable", Method: http.MethodPatch, Path: "/apps/inventory/api/apps/audit-cover-app", Body: `{"enabled":true}`, AppID: "inventory", Action: "app.enable"},
		{Name: "app.update", Method: http.MethodPatch, Path: "/apps/inventory/api/apps/audit-cover-app", Body: `{"nav_label_override":"{label} Calc"}`, AppID: "inventory", Action: "app.update"},
		{Name: "app.delete", Method: http.MethodDelete, Path: "/apps/inventory/api/apps/audit-cover-app", AppID: "inventory", Action: "app.delete"},
		{Name: "console.update", Method: http.MethodPatch, Path: "/apps/inventory/api/consoles/audit-ops", Body: `{"display_name":"Audit Ops 2"}`, AppID: "inventory", Action: "console.update"},
		{Name: "console.delete", Method: http.MethodDelete, Path: "/apps/inventory/api/consoles/audit-ops", AppID: "inventory", Action: "console.delete"},
		{Name: "pins.update", Method: http.MethodPut, Path: "/api/console/pins", Body: `[{"app_id":"iam","path":"/","label":"IAM"}]`, AppID: "console", Action: "pins.update"},
		{Name: "preferences.update", Method: http.MethodPut, Path: "/api/me/preferences/console/sidebar_collapsed", Body: `true`, AppID: "console", Action: "preferences.update"},
		{Name: "assertion.rotate", Method: http.MethodPost, Path: "/apps/iam/api/assertion-keys/rotate", AppID: "iam", Action: "assertion.rotate"},
		{Name: "user.reset_password", Method: http.MethodPost, Path: "/apps/iam/api/users/" + user.ID + "/password", Body: `{"password":"cover-reset-pw"}`, AppID: "iam", Action: "user.reset_password"},
		{Name: "user.delete", Method: http.MethodDelete, Path: "/apps/iam/api/users/" + delUser.ID, AppID: "iam", Action: "user.delete"},
		{Name: "service_account.delete", Method: http.MethodDelete, Path: "/apps/iam/api/service-accounts/" + delSA.ID, AppID: "iam", Action: "service_account.delete"},
	}

	// Seed calls above already exercised create routes; assert those first.
	seeded := []mutatingAdminRoute{
		{Name: "user.create", AppID: "iam", Action: "user.create"},
		{Name: "group.create", AppID: "iam", Action: "group.create"},
		{Name: "role.create", AppID: "iam", Action: "role.create"},
		{Name: "grant.create.seed", AppID: "iam", Action: "grant.create"},
		{Name: "member.add.seed", AppID: "iam", Action: "member.add"},
		{Name: "role.assign.seed", AppID: "iam", Action: "role.assign"},
		{Name: "role.inherit.seed", AppID: "iam", Action: "role.inherit"},
		{Name: "service_account.create", AppID: "iam", Action: "service_account.create"},
		{Name: "token.create.admin", AppID: "iam", Action: "token.create"},
		{Name: "token.create.me", AppID: "iam", Action: "token.create"},
		{Name: "app.create", AppID: "inventory", Action: "app.create"},
		{Name: "console.create", AppID: "inventory", Action: "console.create"},
	}

	before, err := st.ListAudit(ctx, store.AuditFilter{Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
	for _, e := range before {
		seen[e.ID] = true
	}

	for _, rt := range routes {
		rr := doJSON(t, h, rt.Method, rt.Path, cookie, rt.Body)
		if rr.Code != 200 {
			t.Fatalf("%s %s %s: %d %s", rt.Name, rt.Method, rt.Path, rr.Code, rr.Body.String())
		}
		events, err := st.ListAudit(ctx, store.AuditFilter{Limit: 1000})
		if err != nil {
			t.Fatal(err)
		}
		var match *store.AuditEvent
		for i := range events {
			e := events[i]
			if seen[e.ID] {
				continue
			}
			seen[e.ID] = true
			if e.EventType == "iam" && e.Path == rt.Action {
				cp := e
				match = &cp
			}
		}
		if match == nil {
			t.Fatalf("%s: no new iam audit event with action %s", rt.Name, rt.Action)
		}
		if strings.TrimSpace(match.AuditNote) == "" || match.AuditNote == match.Path {
			t.Fatalf("%s: empty or non-readable audit_note %q", rt.Name, match.AuditNote)
		}
		if match.AppID != rt.AppID {
			t.Fatalf("%s: app_id=%q want %q", rt.Name, match.AppID, rt.AppID)
		}
	}

	all, err := st.ListAudit(ctx, store.AuditFilter{Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range seeded {
		found := false
		for _, e := range all {
			if e.EventType == "iam" && e.Path == want.Action && e.AppID == want.AppID && e.AuditNote != "" && e.AuditNote != e.Path {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("seeded route %s missing readable audit event action=%s app_id=%s", want.Name, want.Action, want.AppID)
		}
	}

	blob, _ := json.Marshal(all)
	for _, leak := range []string{"cover-secret-pw", "cover-del-pw", "cover-reset-pw", "inventory-secret-key", "rotated-secret-key", adminTok.Token, meTok.Token} {
		if leak != "" && strings.Contains(string(blob), leak) {
			t.Fatalf("audit log leaked secret %q", leak)
		}
	}
}

func TestAuditAppIDFiltering(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	upstream := startNavFixture(t, "FilterCalc", "Filter Calc", "")

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"filter-role","label":"Filter Role"}`); rr.Code != 200 {
		t.Fatalf("role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", cookie,
		`{"id":"filter-app","base_url":"`+upstream.URL+`"}`); rr.Code != 200 {
		t.Fatalf("app: %d %s", rr.Code, rr.Body.String())
	}

	iamEvents, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "iam", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	invEvents, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "inventory", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if !hasAction(iamEvents, "role.create") {
		t.Fatalf("iam filter missing role.create: %+v", iamEvents)
	}
	if hasAction(iamEvents, "app.create") {
		t.Fatalf("iam filter should hide inventory mutations: %+v", iamEvents)
	}
	if !hasAction(invEvents, "app.create") {
		t.Fatalf("inventory filter missing app.create: %+v", invEvents)
	}
	if hasAction(invEvents, "role.create") {
		t.Fatalf("inventory filter should hide IAM mutations: %+v", invEvents)
	}

	apiIAM := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?app_id=iam", cookie, "")
	if apiIAM.Code != 200 {
		t.Fatalf("audit api: %d %s", apiIAM.Code, apiIAM.Body.String())
	}
	var listedBody struct {
		Events []store.AuditEvent `json:"events"`
	}
	if err := json.Unmarshal(apiIAM.Body.Bytes(), &listedBody); err != nil {
		t.Fatal(err)
	}
	listed := listedBody.Events
	if !hasAction(listed, "role.create") {
		t.Fatalf("viewer iam filter missing role.create")
	}
}

func TestAuthLifecycleAuditEvents(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	bad := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"admin","password":"wrong-password"}`))
	bad.Header.Set("Content-Type", "application/json")
	br := httptest.NewRecorder()
	h.ServeHTTP(br, bad)
	if br.Code != http.StatusUnauthorized {
		t.Fatalf("failed login: %d", br.Code)
	}

	cookie := login(t, h)
	logout := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logout.AddCookie(cookie)
	lr := httptest.NewRecorder()
	h.ServeHTTP(lr, logout)

	denied := httptest.NewRequest(http.MethodGet, "/api/console/me", nil)
	denied.Header.Set("Authorization", "Bearer gd_thisisnotavalidtokenvalue")
	dr := httptest.NewRecorder()
	h.ServeHTTP(dr, denied)
	if dr.Code != http.StatusUnauthorized {
		t.Fatalf("pat deny: %d", dr.Code)
	}

	sessionDenied := httptest.NewRequest(http.MethodGet, "/api/me/tokens", nil)
	sr := httptest.NewRecorder()
	h.ServeHTTP(sr, sessionDenied)
	if sr.Code != http.StatusUnauthorized {
		t.Fatalf("session deny: %d", sr.Code)
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "auth", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"login.failed": "local login failed",
		"login":        "signed in",
		"logout":       "signed out",
		"auth.denied":  "authentication denied",
	}
	wantMethod := map[string]string{
		"login.failed": http.MethodPost,
		"login":        http.MethodPost,
		"logout":       http.MethodPost,
		"auth.denied":  http.MethodGet,
	}
	found := map[string]bool{}
	blob, _ := json.Marshal(events)
	if strings.Contains(string(blob), "wrong-password") || strings.Contains(string(blob), "gd_thisisnotavalidtokenvalue") {
		t.Fatalf("auth audit leaked a secret: %s", blob)
	}
	for _, e := range events {
		if e.EventType != "auth" {
			continue
		}
		if e.AppID != "auth" {
			t.Fatalf("auth event app_id=%q", e.AppID)
		}
		if e.Method == "AUTH" || e.Method == "IAM" {
			t.Fatalf("auth event wrote a non-HTTP method %q: %+v", e.Method, e)
		}
		if needle, ok := want[e.Path]; ok && strings.Contains(e.AuditNote, needle) {
			found[e.Path] = true
			if method, ok := wantMethod[e.Path]; ok && e.Method != method {
				t.Fatalf("%s method=%q, want %s", e.Path, e.Method, method)
			}
		}
	}
	for action := range want {
		if !found[action] {
			t.Fatalf("missing readable %s event: %+v", action, events)
		}
	}
}

func TestCoreMutationDoesNotDuplicateRequestAudit(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	before, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", cookie, `{"Name":"once-group"}`); rr.Code != 200 {
		t.Fatalf("create group: %d %s", rr.Code, rr.Body.String())
	}
	after, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	newCount := len(after) - len(before)
	if newCount != 1 {
		t.Fatalf("expected exactly one audit row for group.create, got %d (before=%d after=%d)", newCount, len(before), len(after))
	}
	if after[0].Path != "group.create" || after[0].AppID != "iam" || after[0].AuditNote == "" {
		t.Fatalf("unexpected mutation event: %+v", after[0])
	}
}

func hasAction(events []store.AuditEvent, action string) bool {
	for _, e := range events {
		if e.Path == action {
			return true
		}
	}
	return false
}
