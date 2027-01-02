package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/assertion"
	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/core"
	"github.com/gatedock/gatedock/internal/gateway"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func setupConsole(t *testing.T, allowAnonymous bool) (*gateway.Server, store.Store) {
	t.Helper()
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.LocalAuth = true
	svc := &iam.Service{Store: st}
	if _, err := svc.SeedAdmin(context.Background(), "admin", "admin"); err != nil {
		t.Fatal(err)
	}
	t.Setenv(core.CoreAppsDevURLEnv, "")
	handlers, err := core.Register(context.Background(), st)
	if err != nil {
		t.Fatal(err)
	}
	console := &mapFS{files: map[string]string{"index.html": "<html>console</html>"}}
	srv, err := gateway.New(cfg, st, console)
	if err != nil {
		t.Fatal(err)
	}
	srv.MountCoreHandlers(handlers)
	_ = srv.Registry.LoadFromStore(context.Background())
	_ = srv.Engine.Reload(context.Background())
	if allowAnonymous {
		c, err := st.GetWebConsole(context.Background(), store.DefaultWebConsoleID)
		if err != nil {
			t.Fatal(err)
		}
		c.AllowAnonymous = true
		if err := st.UpdateWebConsole(context.Background(), c); err != nil {
			t.Fatal(err)
		}
	}
	return srv, st
}

func registerDemoApp(t *testing.T, srv *gateway.Server, st store.Store) *http.Header {
	t.Helper()
	seen := &http.Header{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/.well-known/") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          "Demo",
				"defaultUIMode": "server-rendered",
				"tags":          []string{"ops"},
				"navigation": []map[string]any{
					{"category": "Demo", "label": "Demo", "path": "/", "tags": []string{"ops"}},
					{"category": "Demo", "label": "Demo Home", "path": "/home", "tags": []string{}},
				},
				"permissions": []string{"/Routes/{app-id}"},
			})
			return
		}
		*seen = r.Header.Clone()
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)
	if err := st.CreateDockedApp(context.Background(), &store.DockedApp{
		ID: "demo", BaseURL: upstream.URL, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	return seen
}

func grantAnonymous(t *testing.T, st store.Store, path string) {
	t.Helper()
	if err := st.CreateGrant(context.Background(), &store.Grant{
		ID: iam.NewGrantID(), PrincipalType: store.PrincipalRole, PrincipalID: iam.BuiltInAnonymousID, Path: path,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAnonymousConsoleRequiresSignInByDefault(t *testing.T) {
	srv, _ := setupConsole(t, false)
	h := srv.Handler()

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, browserGET("/"))
	if rr.Code != http.StatusFound || rr.Header().Get("Location") != "/login" {
		t.Fatalf("GET /: %d loc=%q", rr.Code, rr.Header().Get("Location"))
	}
	for _, path := range []string{"/api/console/me", "/api/console/nav"} {
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("%s: %d", path, rr.Code)
		}
	}
}

func TestAnonymousConsoleAllowAnonymous(t *testing.T) {
	srv, st := setupConsole(t, true)
	h := srv.Handler()
	registerDemoApp(t, srv, st)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "console") {
		t.Fatalf("GET / anonymous: %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/console/me", nil))
	if rr.Code != 200 {
		t.Fatalf("me: %d %s", rr.Code, rr.Body.String())
	}
	var me map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &me)
	if me["authenticated"] != false || me["caller_type"] != store.CallerAnonymous {
		t.Fatalf("me=%v", me)
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/me/preferences/console", nil))
	if rr.Code != 200 {
		t.Fatalf("anonymous prefs: %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/console/nav", nil))
	if rr.Code != 200 {
		t.Fatalf("nav: %d %s", rr.Code, rr.Body.String())
	}
	var nav []map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &nav)
	if len(nav) != 0 {
		t.Fatalf("empty anonymous nav, got %+v", nav)
	}

	grantAnonymous(t, st, "/Routes/demo/*")
	reloadPolicy(t, srv)

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/console/nav", nil))
	_ = json.Unmarshal(rr.Body.Bytes(), &nav)
	found := false
	for _, it := range nav {
		if it["app_id"] == "demo" {
			found = true
		}
		if it["app_id"] == "iam" {
			t.Fatalf("anonymous nav leaked IAM: %+v", nav)
		}
	}
	if !found {
		t.Fatalf("anonymous nav missing demo: %+v", nav)
	}

	req := httptest.NewRequest(http.MethodGet, "/apps/iam/", nil)
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Dest", "document")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("deep link: %d %s", rr.Code, rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "/login?return=%2Fapps%2Fiam%2F" {
		t.Fatalf("deep link Location=%q", loc)
	}
}

func TestAnonymousDockedAppIndependentOfConsoleSetting(t *testing.T) {
	for _, allow := range []bool{false, true} {
		srv, st := setupConsole(t, allow)
		h := srv.Handler()
		seen := registerDemoApp(t, srv, st)

		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/apps/demo/", nil))
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("allow=%v ungranted: %d", allow, rr.Code)
		}

		grantAnonymous(t, st, "/Routes/demo/*")
		reloadPolicy(t, srv)
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/apps/demo/", nil))
		if rr.Code != 200 {
			t.Fatalf("allow=%v granted: %d %s", allow, rr.Code, rr.Body.String())
		}
		if seen.Get("X-GateDock-Caller-Type") != store.CallerAnonymous {
			t.Fatalf("caller=%q", seen.Get("X-GateDock-Caller-Type"))
		}
		if seen.Get("X-GateDock-Authenticated") != "false" {
			t.Fatalf("authenticated=%q", seen.Get("X-GateDock-Authenticated"))
		}
		if seen.Get("X-GateDock-User") != "anonymous" || seen.Get("X-GateDock-User-ID") != "anonymous" {
			t.Fatalf("identity headers=%v", *seen)
		}
		jwksRR := httptest.NewRecorder()
		h.ServeHTTP(jwksRR, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))
		claims, err := assertion.Verify(seen.Get("X-GateDock-Assertion"), jwksRR.Body.Bytes(), "demo")
		if err != nil {
			t.Fatalf("anonymous assertion: %v", err)
		}
		if claims.UserID != "" {
			t.Fatalf("anonymous assertion sub=%q", claims.UserID)
		}
		if claims.CallerType != store.CallerAnonymous || claims.Authenticated {
			t.Fatalf("anonymous assertion claims=%+v", claims)
		}
	}
}

func TestSignedInUserInheritsAnonymousGrant(t *testing.T) {
	srv, st := setupConsole(t, false)
	h := srv.Handler()
	registerDemoApp(t, srv, st)
	user := seedLocalUser(t, st, "viewer", "viewer")
	grantAnonymous(t, st, "/Routes/demo/*")
	reloadPolicy(t, srv)

	c := loginAs(t, h, "viewer", "viewer")
	req := httptest.NewRequest(http.MethodGet, "/apps/demo/", nil)
	req.AddCookie(c)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("signed-in inherit anonymous: %d %s user=%s", rr.Code, rr.Body.String(), user.ID)
	}

	ex := srv.IAM.Explain(context.Background(), user.ID, "/Routes/demo/*")
	if !ex.Allowed {
		t.Fatalf("explain: %+v", ex)
	}
}

func TestLoginReturnPathRejectsOpenRedirect(t *testing.T) {
	srv, _ := setupConsole(t, false)
	h := srv.Handler()

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/login?return=https://evil.example", nil))
	if rr.Code != 200 {
		t.Fatalf("login page: %d", rr.Code)
	}

	body := strings.NewReader(`{"username":"admin","password":"admin","return":"https://evil.example"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("login: %d %s", rr.Code, rr.Body.String())
	}
	var out map[string]string
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	if out["redirect"] != "/" {
		t.Fatalf("redirect=%q", out["redirect"])
	}

	body = strings.NewReader(`{"username":"admin","password":"admin","return":"/apps/demo/"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	if out["redirect"] != "/apps/demo/" {
		t.Fatalf("safe redirect=%q", out["redirect"])
	}
}

func TestBuiltInRoleAPIGuards(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)

	rolesRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/roles", cookie, "")
	if rolesRR.Code != 200 {
		t.Fatalf("list roles: %d %s", rolesRR.Code, rolesRR.Body.String())
	}
	var roles []store.Role
	if err := json.Unmarshal(rolesRR.Body.Bytes(), &roles); err != nil {
		t.Fatal(err)
	}
	var anon store.Role
	for _, r := range roles {
		if r.Slug == iam.BuiltInAnonymousSlug {
			anon = r
		}
	}
	if anon.ID == "" || !anon.BuiltIn {
		t.Fatalf("anonymous role missing: %+v", roles)
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/roles/"+anon.ID, cookie, `{"label":"Nope"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("rename built-in: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+anon.ID, cookie, ""); rr.Code != http.StatusForbidden {
		t.Fatalf("delete built-in: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", cookie,
		`{"principal_type":"role","principal_id":"`+anon.ID+`","path":"/Routes/demo/*"}`); rr.Code != 200 {
		t.Fatalf("grant built-in: %d %s", rr.Code, rr.Body.String())
	}

	user := seedLocalUser(t, st, "assignee", "pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/roles", cookie,
		`{"role_id":"`+anon.ID+`"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("assign built-in: %d %s", rr.Code, rr.Body.String())
	}

	createRole := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"public-helpdesk","label":"Public Helpdesk"}`)
	if createRole.Code != 200 {
		t.Fatalf("create role: %d %s", createRole.Code, createRole.Body.String())
	}
	var custom store.Role
	if err := json.Unmarshal(createRole.Body.Bytes(), &custom); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+anon.ID+"/inherits", cookie,
		`{"role_id":"`+custom.ID+`"}`); rr.Code != 200 {
		t.Fatalf("anonymous inherit custom: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+custom.ID+"/inherits", cookie,
		`{"role_id":"`+anon.ID+`"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("custom inherit anonymous: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+anon.ID+"/inherits?role_id="+custom.ID, cookie, ""); rr.Code != 200 {
		t.Fatalf("anonymous uninherit: %d %s", rr.Code, rr.Body.String())
	}
}

func TestAuthenticatedInheritGrantsSignedInUser(t *testing.T) {
	srv, st := setupConsole(t, false)
	h := srv.Handler()
	registerDemoApp(t, srv, st)
	user := seedLocalUser(t, st, "viewer", "viewer")
	cookie := login(t, h)

	denied := httptest.NewRequest(http.MethodGet, "/apps/demo/", nil)
	denied.AddCookie(loginAs(t, h, "viewer", "viewer"))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, denied)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("before inherit: %d", rr.Code)
	}

	createRole := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"demo-users","label":"Demo Users"}`)
	if createRole.Code != 200 {
		t.Fatalf("create role: %d %s", createRole.Code, createRole.Body.String())
	}
	var custom store.Role
	if err := json.Unmarshal(createRole.Body.Bytes(), &custom); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", cookie,
		`{"principal_type":"role","principal_id":"`+custom.ID+`","path":"/Routes/demo/*"}`); rr.Code != 200 {
		t.Fatalf("grant custom: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+iam.BuiltInAuthenticatedID+"/inherits", cookie,
		`{"role_id":"`+custom.ID+`"}`); rr.Code != 200 {
		t.Fatalf("authenticated inherit: %d %s", rr.Code, rr.Body.String())
	}

	allowed := httptest.NewRequest(http.MethodGet, "/apps/demo/", nil)
	allowed.AddCookie(loginAs(t, h, "viewer", "viewer"))
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, allowed)
	if rr.Code != 200 {
		t.Fatalf("after inherit: %d %s", rr.Code, rr.Body.String())
	}

	ex := srv.IAM.Explain(context.Background(), user.ID, "/Routes/demo/*")
	if !ex.Allowed {
		t.Fatalf("explain: %+v", ex)
	}
	found := false
	for _, chain := range ex.Chains {
		var hops []string
		for _, hop := range chain {
			hops = append(hops, hop.DisplayName+"/"+hop.Slug)
		}
		joined := strings.Join(hops, ">")
		if strings.Contains(joined, "Authenticated") && strings.Contains(joined, "Demo Users") {
			found = true
		}
	}
	if !found {
		t.Fatalf("explain chain missing Authenticated -> Demo Users: %+v", ex.Chains)
	}

	holders, err := srv.IAM.PrincipalsWithPermission(context.Background(), "/Routes/demo/*")
	if err != nil {
		t.Fatal(err)
	}
	summaryOK := false
	for _, holder := range holders {
		if holder.PrincipalID != user.ID {
			continue
		}
		for _, reason := range holder.Reasons {
			if strings.Contains(reason.Summary, "via built-in role Authenticated") && strings.Contains(reason.Summary, "Demo Users") {
				summaryOK = true
			}
		}
	}
	if !summaryOK {
		t.Fatalf("explain summary missing built-in chain: %+v", holders)
	}
}

func TestAnonymousInheritGrantsLoggedOutAccess(t *testing.T) {
	srv, st := setupConsole(t, true)
	h := srv.Handler()
	registerDemoApp(t, srv, st)
	cookie := login(t, h)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/apps/demo/", nil))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("before inherit: %d", rr.Code)
	}

	createRole := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"public-demo","label":"Public Demo"}`)
	if createRole.Code != 200 {
		t.Fatalf("create role: %d %s", createRole.Code, createRole.Body.String())
	}
	var custom store.Role
	if err := json.Unmarshal(createRole.Body.Bytes(), &custom); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", cookie,
		`{"principal_type":"role","principal_id":"`+custom.ID+`","path":"/Routes/demo/*"}`); rr.Code != 200 {
		t.Fatalf("grant custom: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+iam.BuiltInAnonymousID+"/inherits", cookie,
		`{"role_id":"`+custom.ID+`"}`); rr.Code != 200 {
		t.Fatalf("anonymous inherit: %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/apps/demo/", nil))
	if rr.Code != 200 {
		t.Fatalf("logged out after inherit: %d %s", rr.Code, rr.Body.String())
	}

	ex := srv.IAM.Explain(context.Background(), iam.BuiltInAnonymousID, "/Routes/demo/*")
	if !ex.Allowed {
		t.Fatalf("anonymous explain: %+v", ex)
	}
}
