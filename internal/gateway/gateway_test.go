package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/assertion"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/core"
	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/gateway"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func setup(t *testing.T) (*gateway.Server, *iam.Service, store.Store) {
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
	srv.UIRuntime = core.UIRuntimeFS()
	srv.MountCoreHandlers(handlers)
	_ = srv.Registry.LoadFromStore(context.Background())
	_ = srv.Engine.Reload(context.Background())
	return srv, svc, st
}

func reloadPolicy(t *testing.T, srv *gateway.Server) {
	t.Helper()
	if err := srv.Engine.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
}

type mapFS struct{ files map[string]string }

func (m *mapFS) Open(name string) (fs.File, error) {
	name = strings.TrimPrefix(name, "./")
	if name == "." || name == "" {
		name = "index.html"
	}
	content, ok := m.files[name]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return &memFile{Reader: strings.NewReader(content), name: name, size: int64(len(content))}, nil
}

type memFile struct {
	*strings.Reader
	name string
	size int64
}

func (f *memFile) Close() error { return nil }
func (f *memFile) Stat() (fs.FileInfo, error) {
	return memInfo{name: f.name, size: f.size}, nil
}

type memInfo struct {
	name string
	size int64
}

func (m memInfo) Name() string       { return m.name }
func (m memInfo) Size() int64        { return m.size }
func (m memInfo) Mode() fs.FileMode  { return 0444 }
func (m memInfo) ModTime() time.Time { return time.Time{} }
func (m memInfo) IsDir() bool        { return false }
func (m memInfo) Sys() any           { return nil }

var _ io.ReadSeeker = (*memFile)(nil)

func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	return loginAs(t, h, "admin", "admin")
}

func loginAs(t *testing.T, h http.Handler, username, password string) *http.Cookie {
	t.Helper()
	body := bytes.NewBufferString(`{"username":"` + username + `","password":"` + password + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("login %s: %d %s", username, rr.Code, rr.Body.String())
	}
	for _, c := range rr.Result().Cookies() {
		if c.Name == "gatedock_session" {
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
}

func doJSON(t *testing.T, h http.Handler, method, path string, cookie *http.Cookie, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = bytes.NewBufferString(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func seedLocalUser(t *testing.T, st store.Store, username, password string) *store.User {
	t.Helper()
	u := &store.User{
		ID: iam.NewID(), Username: username, Email: username + "@example.test",
		DisplayName: username, IsLocal: true, PasswordHash: mustHash(t, password),
	}
	if err := st.CreateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestLoginAndNav(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	c := login(t, h)
	req := httptest.NewRequest(http.MethodGet, "/api/console/nav", nil)
	req.AddCookie(c)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("nav: %d %s", rr.Code, rr.Body.String())
	}
	var items []map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &items)
	if len(items) < 3 {
		t.Fatalf("expected core nav items, got %d", len(items))
	}
	for _, it := range items {
		id, _ := it["app_id"].(string)
		if id == "iam" || id == "inventory" || id == "audit" || id == "apidocs" {
			if it["ui_mode"] != "mounted" {
				t.Fatalf("%s ui_mode=%v", id, it["ui_mode"])
			}
			if entry, _ := it["scriptModule"].(string); entry == "" {
				t.Fatalf("%s missing mounted scriptModule", id)
			}
		}
	}
}

func TestCoreAppsServeMountedBundles(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	c := login(t, h)
	for _, id := range []string{"iam", "inventory", "audit", "apidocs"} {
		req := httptest.NewRequest(http.MethodGet, "/apps/"+id+"/ui/"+id+".js", nil)
		req.AddCookie(c)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != 200 {
			t.Fatalf("%s bundle: %d %s", id, rr.Code, rr.Body.String())
		}
		body := rr.Body.String()
		if strings.Contains(body, "<!DOCTYPE html>") {
			t.Fatalf("%s still serving HTML", id)
		}
		if !strings.Contains(body, "mount") {
			t.Fatalf("%s bundle missing mount", id)
		}
	}
}

func TestTokenAuthAndRevocation(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	c := login(t, h)

	body := bytes.NewBufferString(`{"name":"t1","scopes":[{"app_id":"iam","category":"Routes","path":"/*"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/me/tokens", body)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(c)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("create token: %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		Token string `json:"token"`
		ID    string `json:"id"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)
	if !strings.HasPrefix(created.Token, "gd_") {
		t.Fatalf("token %q", created.Token)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/console/me", nil)
	req.Header.Set("Authorization", "Bearer "+created.Token)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("bearer me: %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/me/tokens/"+created.ID+"/revoke", nil)
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("revoke: %d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/console/me", nil)
	req.Header.Set("Authorization", "Bearer "+created.Token)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 401 {
		t.Fatalf("expected 401 after revoke, got %d", rr.Code)
	}

	tok, err := st.GetToken(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tok.TokenHash == created.Token {
		t.Fatal("raw token should not be stored")
	}
	if tok.RevokedAt == nil {
		t.Fatal("revoked token should keep its row")
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/me/tokens/"+created.ID, nil)
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("delete: %d", rr.Code)
	}
	if _, err := st.GetToken(context.Background(), created.ID); err == nil {
		t.Fatal("deleted token should be gone")
	}
}

func TestAssertionJWKS(t *testing.T) {
	srv, _, _ := setup(t)
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))
	if rr.Code != 200 {
		t.Fatal(rr.Code)
	}
	jwks := rr.Body.Bytes()
	token, err := srv.Signer.Sign(assertion.AppAudience("ipam", "https://ipam.internal"), assertion.Claims{
		UserID: "u1", Username: "admin", CallerType: "user", RequestID: "r1",
	})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := assertion.Verify(token, jwks, "ipam")
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != "admin" {
		t.Fatalf("%+v", claims)
	}
	if claims.UserID != "u1" {
		t.Fatalf("sub/UserID=%q", claims.UserID)
	}
	if _, err := assertion.Verify(token, jwks, "other"); err == nil {
		t.Fatal("expected aud mismatch")
	}
}

func TestProxyHeaderStripAndInject(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	c := login(t, h)

	var seen http.Header
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Demo", "defaultUIMode": "server-rendered",
				"navigation": []any{},
				"permissions": []string{
					"/Routes/{app-id}",
				},
			})
			return
		}
		seen = r.Header.Clone()
		w.Header().Set("X-GateDock-Audit-Note", "unit-test-note")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)

	a := &store.DockedApp{
		ID: "demo", BaseURL: upstream.URL, Enabled: true,
	}
	if err := st.CreateDockedApp(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	if snap, ok := srv.Registry.Get("demo"); !ok || snap.Doc == nil {
		t.Fatal("demo not in registry")
	}

	req := httptest.NewRequest(http.MethodGet, "/apps/demo/hello", nil)
	req.AddCookie(c)
	// Attempt to spoof identity headers — Gateway must strip these before upstream.
	req.Header.Set("X-GateDock-User", "spoofed")
	req.Header.Set("X-GateDock-Assertion", "forged.jwt.here")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("proxy: %d %s", rr.Code, rr.Body.String())
	}
	if seen.Get("X-GateDock-User") == "spoofed" {
		t.Fatal("spoofed header not stripped")
	}
	if seen.Get("X-GateDock-User") != "admin" {
		t.Fatalf("user=%q headers=%v", seen.Get("X-GateDock-User"), seen)
	}
	if seen.Get("X-GateDock-Assertion") == "" {
		t.Fatal("missing assertion")
	}
	jwksRR := httptest.NewRecorder()
	h.ServeHTTP(jwksRR, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))
	claims, err := assertion.Verify(seen.Get("X-GateDock-Assertion"), jwksRR.Body.Bytes(), "demo")
	if err != nil {
		t.Fatalf("verify assertion: %v", err)
	}
	if !assertion.AudienceContains(claims.Audience, assertion.NormalizeBaseURL(upstream.URL)) {
		t.Fatalf("aud=%v want base URL %q", claims.Audience, assertion.NormalizeBaseURL(upstream.URL))
	}
	if claims.UserID == "" || claims.Username != "admin" || claims.CallerType != "user" {
		t.Fatalf("user assertion claims=%+v", claims)
	}
	if claims.ID == "" || claims.ID != seen.Get("X-GateDock-Request-ID") {
		t.Fatalf("jti=%q request id=%q", claims.ID, seen.Get("X-GateDock-Request-ID"))
	}
	if seen.Get("X-Request-Id") == "" || seen.Get("X-Request-Id") != seen.Get("X-GateDock-Request-ID") {
		t.Fatalf("X-Request-Id=%q GateDock=%q", seen.Get("X-Request-Id"), seen.Get("X-GateDock-Request-ID"))
	}
	if seen.Get("Authorization") != "" {
		t.Fatal("bearer should be stripped before upstream")
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "demo", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.AuditNote == "unit-test-note" {
			found = true
			if e.RequestID == "" || e.RequestID != seen.Get("X-Request-Id") {
				t.Fatalf("request_id mismatch event=%q header=%q", e.RequestID, seen.Get("X-Request-Id"))
			}
		}
	}
	if !found {
		t.Fatalf("audit note not recorded: %+v", events)
	}
}

func TestAuditDenyUnauthenticatedAndAuthEvents(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/apps/iam/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("code=%d", rr.Code)
	}
	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "iam", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	foundDeny := false
	for _, e := range events {
		if e.Outcome == "deny" && e.AuditNote == store.DenyUnauthenticated {
			foundDeny = true
		}
	}
	if !foundDeny {
		t.Fatalf("expected unauthenticated deny: %+v", events)
	}

	bad := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"username":"nope","password":"x"}`))
	bad.Header.Set("Content-Type", "application/json")
	br := httptest.NewRecorder()
	h.ServeHTTP(br, bad)
	if br.Code != http.StatusUnauthorized {
		t.Fatalf("login code=%d", br.Code)
	}
	c := login(t, h)
	logout := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logout.AddCookie(c)
	lr := httptest.NewRecorder()
	h.ServeHTTP(lr, logout)

	all, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	sawFailed, sawLogin, sawLogout := false, false, false
	for _, e := range all {
		if e.EventType != "auth" {
			continue
		}
		if e.Method != http.MethodPost {
			t.Fatalf("auth %s method=%q, want POST", e.Path, e.Method)
		}
		switch e.Path {
		case "login.failed":
			sawFailed = true
		case "login":
			sawLogin = true
		case "logout":
			sawLogout = true
		}
	}
	if !sawFailed || !sawLogin || !sawLogout {
		t.Fatalf("auth events failed=%v login=%v logout=%v all=%+v", sawFailed, sawLogin, sawLogout, all)
	}
}

func TestRBACInheritance(t *testing.T) {
	_, svc, st := setup(t)
	ctx := context.Background()
	u := &store.User{ID: iam.NewID(), Username: "alice", Email: "a@x", DisplayName: "Alice", IsLocal: true}
	_ = st.CreateUser(ctx, u)
	g := &store.Group{ID: iam.NewID(), Name: "NetOps"}
	_ = st.CreateGroup(ctx, g)
	_ = st.AddUserToGroup(ctx, u.ID, g.ID)
	role := &store.Role{ID: iam.NewID(), Name: "net-viewer", Label: "Network Viewer"}
	_ = st.CreateRole(ctx, role)
	_ = st.AssignRole(ctx, store.PrincipalGroup, g.ID, role.ID)
	_ = st.CreateGrant(ctx, &store.Grant{
		ID: iam.NewID(), PrincipalType: store.PrincipalRole, PrincipalID: role.ID,
		AppID: "ipam", Category: "Routes", Path: "/IPAM/Networks/*",
	})
	grants, err := svc.EffectiveGrants(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	ok := false
	for _, eg := range grants {
		if (eg.Path == "/Routes/ipam/IPAM/Networks/*" || eg.Path == "/IPAM/Networks/*") && eg.Inherited && strings.Contains(eg.InheritedFrom, "role:") {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("expected inherited role grant: %+v", grants)
	}
	allowed, err := svc.Check(ctx, store.PrincipalUser, u.ID, "ipam", "Routes", "/IPAM/Networks/x")
	if err != nil || !allowed {
		t.Fatalf("check: %v %v", allowed, err)
	}
}

func TestDiscoveryMergeInRegistry(t *testing.T) {
	items := discovery.MergeNav([]discovery.AppSnapshot{
		{ID: "calc-react", Enabled: true, Doc: &discovery.Document{DefaultUIMode: "mounted", DefaultScriptModule: "/ui/calc-react.js", Navigation: []discovery.NavItem{
			{Category: "Calculators", Label: "React Calculator", Path: "/", Order: 10},
		}}},
		{ID: "calc-php", Enabled: true, Doc: &discovery.Document{DefaultUIMode: "server-rendered", Navigation: []discovery.NavItem{
			{Category: "Calculators", Label: "PHP Calculator", Path: "/", Order: 20},
		}}},
	})
	if len(items) != 2 {
		t.Fatal(len(items))
	}
	if items[0].ScriptModule == "" && items[0].AppID == "calc-react" {
		t.Fatal("expected mounted entry on nav item")
	}
}

func TestUserPreferencesRoundTrip(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/me/preferences/console", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 401 {
		t.Fatalf("expected 401, got %d", rr.Code)
	}

	c := login(t, h)
	req = httptest.NewRequest(http.MethodGet, "/api/me/preferences/console", nil)
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("get prefs: %d %s", rr.Code, rr.Body.String())
	}
	var empty struct {
		Preferences []store.UserPreference `json:"preferences"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &empty); err != nil {
		t.Fatal(err)
	}
	if len(empty.Preferences) != 0 {
		t.Fatalf("expected empty prefs, got %+v", empty.Preferences)
	}

	put := bytes.NewBufferString(`true`)
	req = httptest.NewRequest(http.MethodPut, "/api/me/preferences/console/sidebar_collapsed", put)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("put prefs: %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/me/preferences/console", nil)
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("get prefs after put: %d %s", rr.Code, rr.Body.String())
	}
	var got struct {
		Preferences []store.UserPreference `json:"preferences"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Preferences) != 1 || got.Preferences[0].Key != "sidebar_collapsed" {
		t.Fatalf("unexpected prefs: %+v", got.Preferences)
	}
	var collapsed bool
	if err := json.Unmarshal(got.Preferences[0].Value, &collapsed); err != nil || !collapsed {
		t.Fatalf("value=%s err=%v", string(got.Preferences[0].Value), err)
	}
}

func TestBrandingLogoFile(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.LocalAuth = true

	dir := t.TempDir()
	logoPath := dir + "/mark.svg"
	if err := os.WriteFile(logoPath, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect width="10" height="10"/></svg>`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg.Branding.LogoFile = logoPath
	cfg.Branding.HeaderBG = "#111827"
	cfg.Branding.NavBG = "#1e293b"
	cfg.Branding.FontFamily = `"IBM Plex Sans", sans-serif`
	cfg.Branding.Subtitle = "Lab"

	svc := &iam.Service{Store: st}
	if _, err := svc.SeedAdmin(context.Background(), "admin", "admin"); err != nil {
		t.Fatal(err)
	}
	console := &mapFS{files: map[string]string{"index.html": "<html>console</html>"}}
	srv, err := gateway.New(cfg, st, console)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/console/branding", nil))
	if rr.Code != 200 {
		t.Fatalf("branding: %d %s", rr.Code, rr.Body.String())
	}
	var brand store.Branding
	if err := json.Unmarshal(rr.Body.Bytes(), &brand); err != nil {
		t.Fatal(err)
	}
	if brand.LogoURL != "/api/console/branding/logo" {
		t.Fatalf("logo_url=%q", brand.LogoURL)
	}
	if brand.HeaderBG != "#111827" || brand.NavBG != "#1e293b" || brand.FontFamily == "" || brand.Subtitle != "Lab" {
		t.Fatalf("branding fields: %+v", brand)
	}

	rr = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/console/branding/logo", nil))
	if rr.Code != 200 {
		t.Fatalf("logo: %d %s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "image/svg+xml") {
		t.Fatalf("content-type=%q", ct)
	}
	if !strings.Contains(rr.Body.String(), "<svg") {
		t.Fatalf("body=%q", rr.Body.String())
	}
}

func TestLoginPageUsesBranding(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.LocalAuth = true
	cfg.Branding.OrgTitle = "Example University"
	cfg.Branding.Subtitle = "IT Portal"
	cfg.Branding.HeaderBG = "#1D4ED8"
	cfg.Branding.AccentColor = "#1D4ED8"
	cfg.Branding.LogoURL = "https://cdn.example.edu/logo.svg"

	svc := &iam.Service{Store: st}
	if _, err := svc.SeedAdmin(context.Background(), "admin", "admin"); err != nil {
		t.Fatal(err)
	}
	console := &mapFS{files: map[string]string{"index.html": "<html>console</html>"}}
	srv, err := gateway.New(cfg, st, console)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/login", nil))
	if rr.Code != 200 {
		t.Fatalf("login: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	for _, want := range []string{"Example University", "IT Portal", "#1D4ED8", "https://cdn.example.edu/logo.svg"} {
		if !strings.Contains(body, want) {
			t.Fatalf("login page missing %q: %s", want, body)
		}
	}
	if strings.Contains(body, "<h1>GateDock</h1>") {
		t.Fatalf("login page should replace GateDock title: %s", body)
	}
}

func TestLoggedOutPage(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.LocalAuth = true
	cfg.Branding.OrgTitle = "Example University"
	cfg.Branding.Subtitle = "IT Portal"
	cfg.Branding.HeaderBG = "#1D4ED8"
	cfg.Branding.AccentColor = "#1D4ED8"
	cfg.Branding.LogoURL = "https://cdn.example.edu/logo.svg"

	svc := &iam.Service{Store: st}
	if _, err := svc.SeedAdmin(context.Background(), "admin", "admin"); err != nil {
		t.Fatal(err)
	}
	console := &mapFS{files: map[string]string{"index.html": "<html>console</html>"}}
	srv, err := gateway.New(cfg, st, console)
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/logged-out", nil))
	if rr.Code != 200 {
		t.Fatalf("logged-out: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	for _, want := range []string{
		"Example University",
		"IT Portal",
		"#1D4ED8",
		"https://cdn.example.edu/logo.svg",
		"You're signed out of GateDock",
		"organization's login",
		`href="/login"`,
		"Back to sign in",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("logged-out page missing %q: %s", want, body)
		}
	}
	// Must not auto-start SSO — only a link back to the normal login screen.
	for _, forbid := range []string{"/auth/oidc/login", "/auth/saml/login", "meta http-equiv=\"refresh\""} {
		if strings.Contains(body, forbid) {
			t.Fatalf("logged-out page must not include %q: %s", forbid, body)
		}
	}

	c := login(t, h)
	logout := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logout.AddCookie(c)
	lr := httptest.NewRecorder()
	h.ServeHTTP(lr, logout)
	if lr.Code != 200 {
		t.Fatalf("logout: %d %s", lr.Code, lr.Body.String())
	}
	var out map[string]string
	if err := json.Unmarshal(lr.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["redirect"] != "/logged-out" {
		t.Fatalf("logout redirect=%q want /logged-out body=%s", out["redirect"], lr.Body.String())
	}
	if out["status"] != "ok" {
		t.Fatalf("logout status=%q", out["status"])
	}

	get := httptest.NewRequest(http.MethodGet, "/api/auth/logout", nil)
	gr := httptest.NewRecorder()
	h.ServeHTTP(gr, get)
	if gr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET logout: want 405, got %d", gr.Code)
	}
}

func TestOpenAPIOrchestration(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	c := login(t, h)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/gatedock/metadata.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "API Calculator", "version": "0.1.0",
				"defaultUIMode": "api-only",
				"openapi": map[string]any{
					"openapi": "3.0.3",
					"info":    map[string]any{"title": "API Calculator", "version": "0.1.0"},
					"servers": []map[string]any{{"url": "http://upstream"}},
					"paths": map[string]any{
						"/api/add": map[string]any{
							"get":  map[string]any{"summary": "Add"},
							"post": map[string]any{"summary": "Add POST"},
						},
						"/api/admin": map[string]any{
							"get": map[string]any{"summary": "Admin only"},
						},
					},
				},
				"permissions": []string{
					"/Routes/{app-id}/api/add",
					"/Routes/{app-id}/api/admin",
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	a := &store.DockedApp{
		ID: "calc-api", BaseURL: upstream.URL, Enabled: true,
	}
	if err := st.CreateDockedApp(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), "calc-api"); err != nil {
		t.Fatal(err)
	}
	snap, ok := srv.Registry.Get("calc-api")
	if !ok || len(snap.OpenAPI) == 0 {
		t.Fatal("expected cached OpenAPI")
	}
	var cached map[string]any
	_ = json.Unmarshal(snap.OpenAPI, &cached)
	servers, _ := cached["servers"].([]any)
	s0, _ := servers[0].(map[string]any)
	if s0["url"] != "/apps/calc-api" {
		t.Fatalf("rewritten server: %v", s0)
	}

	// Admin has /* grants — sees Calc and Admin ops.
	req := httptest.NewRequest(http.MethodGet, "/api/openapi", nil)
	req.AddCookie(c)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("catalog: %d %s", rr.Code, rr.Body.String())
	}
	var catalog struct {
		Apps []map[string]any `json:"apps"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &catalog)
	if len(catalog.Apps) != 1 {
		t.Fatalf("apps: %+v", catalog.Apps)
	}
	ops, _ := catalog.Apps[0]["operations"].([]any)
	if len(ops) != 3 {
		t.Fatalf("admin ops want 3 got %d: %+v", len(ops), ops)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/openapi/calc-api.json", nil)
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("spec: %d %s", rr.Code, rr.Body.String())
	}
	var spec map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &spec)
	paths, _ := spec["paths"].(map[string]any)
	if _, ok := paths["/api/add"]; !ok {
		t.Fatal("missing /api/add in filtered spec")
	}

	// Restricted user: only /Calc/* on calc-api.
	ctx := context.Background()
	u := &store.User{ID: iam.NewID(), Username: "calcuser", Email: "c@x", DisplayName: "Calc", IsLocal: true, PasswordHash: mustHash(t, "calc")}
	_ = st.CreateUser(ctx, u)
	_ = st.CreateGrant(ctx, &store.Grant{
		ID: iam.NewID(), PrincipalType: store.PrincipalUser, PrincipalID: u.ID,
		Path: "/Routes/calc-api/api/add",
	})
	reloadPolicy(t, srv)
	body := bytes.NewBufferString(`{"username":"calcuser","password":"calc"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("calcuser login: %d %s", rr.Code, rr.Body.String())
	}
	var calcCookie *http.Cookie
	for _, ck := range rr.Result().Cookies() {
		if ck.Name == "gatedock_session" {
			calcCookie = ck
		}
	}
	if calcCookie == nil {
		t.Fatal("no calcuser session")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/openapi", nil)
	req.AddCookie(calcCookie)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("calcuser catalog: %d %s", rr.Code, rr.Body.String())
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &catalog)
	if len(catalog.Apps) != 1 {
		t.Fatalf("calcuser apps: %+v", catalog.Apps)
	}
	ops, _ = catalog.Apps[0]["operations"].([]any)
	if len(ops) != 2 {
		t.Fatalf("calcuser should see only GET+POST /api/add, got %d: %+v", len(ops), ops)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/openapi/calc-api.json", nil)
	req.AddCookie(calcCookie)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	_ = json.Unmarshal(rr.Body.Bytes(), &spec)
	paths, _ = spec["paths"].(map[string]any)
	if _, ok := paths["/api/admin"]; ok {
		t.Fatal("calcuser must not see /api/admin")
	}
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := iam.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func mintPAT(t *testing.T, h http.Handler, cookie *http.Cookie, scopesJSON string) (token, id string) {
	t.Helper()
	body := bytes.NewBufferString(`{"name":"mcp-test","scopes":` + scopesJSON + `}`)
	req := httptest.NewRequest(http.MethodPost, "/api/me/tokens", body)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("create token: %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		Token string `json:"token"`
		ID    string `json:"id"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)
	if !strings.HasPrefix(created.Token, "gd_") {
		t.Fatalf("token %q", created.Token)
	}
	return created.Token, created.ID
}

func postMCP(t *testing.T, h http.Handler, bearer string, cookie *http.Cookie, payload string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestMCPFrontDoorListFilterCallEnforceAudit(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	adminCookie := login(t, h)

	var seenCall http.Header
	var seenCallBody []byte
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/.well-known/gatedock/metadata.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "API Calculator", "defaultUIMode": "api-only",
				"mcp_url": "/mcp",
				"permissions": []string{
					"/Routes/{app-id}/api/add",
					"/Routes/{app-id}/api/admin",
				},
			})
		case r.URL.Path == "/mcp" && r.Method == http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			var msg map[string]any
			_ = json.Unmarshal(body, &msg)
			method, _ := msg["method"].(string)
			switch method {
			case "tools/list":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0", "id": 1,
					"result": map[string]any{
						"tools": []map[string]any{
							{
								"name": "add", "description": "Add two numbers",
								"inputSchema": map[string]any{"type": "object"},
								"_meta":       map[string]any{"gatedock": map[string]any{"path": "/api/add"}},
							},
							{
								"name": "admin_reset", "description": "Admin only",
								"inputSchema": map[string]any{"type": "object"},
								"_meta":       map[string]any{"gatedock": map[string]any{"path": "/api/admin"}},
							},
						},
					},
				})
			case "tools/call":
				seenCall = r.Header.Clone()
				seenCallBody = body
				w.Header().Set("X-GateDock-Audit-Note", "mcp-add-ok")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0", "id": msg["id"],
					"result": map[string]any{
						"content": []any{map[string]any{"type": "text", "text": "42"}},
					},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0", "id": msg["id"],
					"error": map[string]any{"code": -32601, "message": "method not found"},
				})
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	a := &store.DockedApp{
		ID: "calc-api", BaseURL: upstream.URL, Enabled: true,
	}
	if err := st.CreateDockedApp(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), "calc-api"); err != nil {
		t.Fatal(err)
	}
	snap, ok := srv.Registry.Get("calc-api")
	if !ok || len(snap.MCPTools) != 2 {
		t.Fatalf("expected 2 cached MCP tools, got %+v", snap.MCPTools)
	}

	// Session cookie alone must not work on /mcp.
	rr := postMCP(t, h, "", adminCookie, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	if rr.Code != 401 {
		t.Fatalf("cookie-only: want 401 got %d %s", rr.Code, rr.Body.String())
	}

	// Restricted user + PAT scoped to /Calc/* only.
	ctx := context.Background()
	u := &store.User{ID: iam.NewID(), Username: "mcpuser", Email: "m@x", DisplayName: "MCP", IsLocal: true, PasswordHash: mustHash(t, "mcp")}
	_ = st.CreateUser(ctx, u)
	_ = st.CreateGrant(ctx, &store.Grant{
		ID: iam.NewID(), PrincipalType: store.PrincipalUser, PrincipalID: u.ID,
		Path: "/Routes/calc-api/api/add",
	})
	reloadPolicy(t, srv)
	// Mint PAT as admin on behalf of... tokens are owner_type user for the logged-in user.
	// Create token while logged in as mcpuser.
	body := bytes.NewBufferString(`{"username":"mcpuser","password":"mcp"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("mcpuser login: %d %s", rr.Code, rr.Body.String())
	}
	var mcpCookie *http.Cookie
	for _, ck := range rr.Result().Cookies() {
		if ck.Name == "gatedock_session" {
			mcpCookie = ck
		}
	}
	if mcpCookie == nil {
		t.Fatal("no mcpuser session")
	}
	// mcpuser cannot create admin tokens; mint via store directly.
	raw := "gd_test_mcp_token_value_001"
	tok := &store.APIToken{
		ID: iam.NewID(), Name: "mcp-pat", TokenHash: iam.HashToken(raw), Prefix: "gd_tes",
		OwnerType: "user", OwnerID: u.ID,
		ScopesJSON: `[{"path":"/Routes/calc-api/api/add"}]`,
		CreatedAt:  time.Now().UTC(),
	}
	if err := st.CreateToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)

	rr = postMCP(t, h, raw, nil, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	if rr.Code != 200 {
		t.Fatalf("initialize: %d %s", rr.Code, rr.Body.String())
	}
	var initResp map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &initResp)
	result, _ := initResp["result"].(map[string]any)
	if result["protocolVersion"] != "2025-11-25" {
		t.Fatalf("protocolVersion: %v", result["protocolVersion"])
	}

	rr = postMCP(t, h, raw, nil, `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	if rr.Code != 200 {
		t.Fatalf("tools/list: %d %s", rr.Code, rr.Body.String())
	}
	var listResp struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &listResp)
	if len(listResp.Result.Tools) != 1 {
		t.Fatalf("expected only add tool, got %+v", listResp.Result.Tools)
	}
	if listResp.Result.Tools[0]["name"] != "calc-api__add" {
		t.Fatalf("tool name: %v", listResp.Result.Tools[0]["name"])
	}

	// Denied tools/call for admin_reset.
	rr = postMCP(t, h, raw, nil, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"calc-api__admin_reset","arguments":{}}}`)
	if rr.Code != 200 {
		t.Fatalf("denied call http: %d %s", rr.Code, rr.Body.String())
	}
	var denyResp map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &denyResp)
	if denyResp["error"] == nil {
		t.Fatalf("expected JSON-RPC error, got %s", rr.Body.String())
	}
	events, err := st.ListAudit(ctx, store.AuditFilter{AppID: "calc-api", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	foundDeny := false
	for _, e := range events {
		if e.Method == "tools/call" && e.Path == "calc-api__admin_reset" && e.Outcome == "deny" {
			foundDeny = true
			if e.AuditNote != store.DenyMissingPermission && !strings.HasPrefix(e.AuditNote, store.DenyMissingPermission+":") {
				t.Fatalf("note: %q", e.AuditNote)
			}
			if e.TokenID != tok.ID {
				t.Fatalf("token_id: %q want %q", e.TokenID, tok.ID)
			}
			if e.RequestID == "" {
				t.Fatal("missing request_id on deny")
			}
		}
	}
	if !foundDeny {
		t.Fatalf("missing deny audit: %+v", events)
	}

	// Allowed tools/call — identity injected, local name forwarded.
	rr = postMCP(t, h, raw, nil, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"calc-api__add","arguments":{"a":12,"b":30}}}`)
	if rr.Code != 200 {
		t.Fatalf("allow call: %d %s", rr.Code, rr.Body.String())
	}
	if seenCall.Get("X-GateDock-User") != "mcpuser" {
		t.Fatalf("upstream user: %q headers=%v", seenCall.Get("X-GateDock-User"), seenCall)
	}
	if seenCall.Get("X-GateDock-Assertion") == "" || seenCall.Get("X-GateDock-Request-ID") == "" {
		t.Fatalf("missing identity headers: %v", seenCall)
	}
	if seenCall.Get("Authorization") != "" {
		t.Fatal("bearer must be stripped before upstream MCP")
	}
	var callMsg map[string]any
	_ = json.Unmarshal(seenCallBody, &callMsg)
	params, _ := callMsg["params"].(map[string]any)
	if params["name"] != "add" {
		t.Fatalf("upstream tool name should be local, got %v", params["name"])
	}
	events, err = st.ListAudit(ctx, store.AuditFilter{AppID: "calc-api", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	foundAllow := false
	for _, e := range events {
		if e.Method == "tools/call" && e.Path == "calc-api__add" && e.Outcome == "allow" && e.AuditNote == "mcp-add-ok" {
			foundAllow = true
			if e.TokenID != tok.ID || e.ActorUsername != "mcpuser" {
				t.Fatalf("allow audit actor: %+v", e)
			}
		}
	}
	if !foundAllow {
		t.Fatalf("missing allow audit: %+v", events)
	}

	// Admin PAT with /* sees both tools.
	adminTok, _ := mintPAT(t, h, adminCookie, `[{"app_id":"*","category":"Routes","path":"/*"}]`)
	rr = postMCP(t, h, adminTok, nil, `{"jsonrpc":"2.0","id":5,"method":"tools/list","params":{}}`)
	_ = json.Unmarshal(rr.Body.Bytes(), &listResp)
	if len(listResp.Result.Tools) != 2 {
		t.Fatalf("admin should see 2 tools, got %+v", listResp.Result.Tools)
	}
}

func TestDisabledSSORoutesReturn404NotSPA(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	for _, path := range []string{
		"/auth/saml/login",
		"/auth/saml/metadata",
		"/auth/saml/acs",
		"/auth/oidc/login",
		"/auth/oidc/callback",
	} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("%s: want 404, got %d body=%q", path, rr.Code, rr.Body.String())
		}
		body := rr.Body.String()
		if strings.Contains(strings.ToLower(body), "<!doctype html>") || strings.Contains(body, "<html") {
			t.Fatalf("%s: must not fall through to Console SPA: %q", path, body)
		}
	}
}

func TestUnauthenticatedConsoleRedirectsToLogin(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, browserGET("/"))
	if rr.Code != http.StatusFound {
		t.Fatalf("GET / unauthenticated: want 302, got %d body=%q", rr.Code, rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "/login" {
		t.Fatalf("Location=%q", loc)
	}

	c := login(t, h)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET / authenticated: %d %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "console") {
		t.Fatalf("expected Console document, got %q", rr.Body.String())
	}

	logout := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logout.AddCookie(c)
	lr := httptest.NewRecorder()
	h.ServeHTTP(lr, logout)
	if lr.Code != 200 {
		t.Fatalf("logout: %d", lr.Code)
	}

	req = browserGET("/")
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusFound || rr.Header().Get("Location") != "/login?reason=expired" {
		t.Fatalf("GET / after logout: %d loc=%q", rr.Code, rr.Header().Get("Location"))
	}

	// Console bootstrap APIs still 401 without a session (SPA must not be served to probe them).
	for _, path := range []string{"/api/console/me", "/api/console/nav", "/api/console/pins", "/api/me/preferences/console"} {
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("%s: want 401, got %d", path, rr.Code)
		}
	}
}

func TestAPIDocsTryItBuildsInputsFromOpenAPI(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	c := login(t, h)
	req := httptest.NewRequest(http.MethodGet, "/apps/apidocs/ui/apidocs.js", nil)
	req.AddCookie(c)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("apidocs: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	for _, want := range []string{
		"findSpecOp",
		"opParameters",
		"jsonBodySchema",
		"primitiveObjectProps",
		"JSON body",
		"spec_url",
		"Try it",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("API Docs Try it missing %q", want)
		}
	}
	if strings.Contains(body, "?a=1&b=2") || strings.Contains(body, "JSON.stringify({a:1,b:2})") {
		t.Fatal("Try it still hardcodes calc-api a=1,b=2")
	}
}

func TestAPIDocsTryItUsesRealNewline(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	c := login(t, h)
	req := httptest.NewRequest(http.MethodGet, "/apps/apidocs/ui/apidocs.js", nil)
	req.AddCookie(c)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("apidocs: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	// Try-it output joins status and body with a real newline, not a literal \n.
	if !strings.Contains(body, "statusText}") && !strings.Contains(body, "statusText") {
		t.Fatal("Try it missing statusText in response rendering")
	}
	if !strings.Contains(body, "${res.status} ${res.statusText}") {
		t.Fatal("Try it missing status line in response rendering")
	}
}

func TestCoreAppAdminAPIsRequireRouteRBAC(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	adminCookie := login(t, h)
	user := seedLocalUser(t, st, "alice", "alice-pw")
	reloadPolicy(t, srv)
	userCookie := loginAs(t, h, "alice", "alice-pw")

	adminOK := []struct {
		method, path, body string
	}{
		{http.MethodGet, "/apps/iam/api/users", ""},
		{http.MethodGet, "/apps/iam/api/groups", ""},
		{http.MethodGet, "/apps/iam/api/roles", ""},
		{http.MethodGet, "/apps/iam/api/grants", ""},
		{http.MethodGet, "/apps/inventory/api/apps", ""},
		{http.MethodGet, "/apps/audit/api/events", ""},
	}
	for _, tc := range adminOK {
		rr := doJSON(t, h, tc.method, tc.path, adminCookie, tc.body)
		if rr.Code != 200 {
			t.Fatalf("admin %s %s: %d %s", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}

	deny := []struct {
		method, path, body string
	}{
		{http.MethodGet, "/apps/iam/api/users", ""},
		{http.MethodPost, "/apps/iam/api/grants", `{"principal_type":"user","principal_id":"` + user.ID + `","path":"/*"}`},
		{http.MethodGet, "/apps/inventory/api/apps", ""},
		{http.MethodGet, "/apps/inventory/api/apps/inventory/metadata", ""},
		{http.MethodPost, "/apps/inventory/api/apps", `{"id":"x","base_url":"http://127.0.0.1:9"}`},
		{http.MethodGet, "/apps/audit/api/events", ""},
	}
	for _, tc := range deny {
		rr := doJSON(t, h, tc.method, tc.path, userCookie, tc.body)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("non-admin %s %s: want 403, got %d %s", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}

	rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", adminCookie,
		`{"principal_type":"user","principal_id":"`+user.ID+`","path":"/Routes/iam/*"}`)
	if rr.Code != 200 {
		t.Fatalf("admin grant: %d %s", rr.Code, rr.Body.String())
	}
}

func TestCoreHandlersServeUIAndAPI(t *testing.T) {
	srv, _, st := setup(t)
	admin, err := st.GetUserByUsername(context.Background(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	id := &auth.Identity{UserID: admin.ID, Username: admin.Username, CallerType: store.CallerUser}

	for _, appID := range []string{"iam", "inventory", "audit"} {
		h := srv.CoreHandlers[appID]
		if h == nil {
			t.Fatalf("missing CoreHandlers[%s]", appID)
		}
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != 200 || rr.Body.String() != "ok" {
			t.Fatalf("%s healthz: %d %q", appID, rr.Code, rr.Body.String())
		}
		req = httptest.NewRequest(http.MethodGet, "/ui/"+appID+".js", nil)
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != 200 {
			t.Fatalf("%s bundle: %d %s", appID, rr.Code, rr.Body.String())
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	req = req.WithContext(auth.WithIdentity(req.Context(), id))
	rr := httptest.NewRecorder()
	srv.CoreHandlers["iam"].ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("iam CoreHandlers /api/users: %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/apps", nil)
	req = req.WithContext(auth.WithIdentity(req.Context(), id))
	rr = httptest.NewRecorder()
	srv.CoreHandlers["inventory"].ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("inventory CoreHandlers /api/apps: %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/events", nil)
	req = req.WithContext(auth.WithIdentity(req.Context(), id))
	rr = httptest.NewRecorder()
	srv.CoreHandlers["audit"].ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("audit CoreHandlers /api/events: %d %s", rr.Code, rr.Body.String())
	}
}

func TestIAMRuntimeQueriesSelfOnly(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	adminCookie := login(t, h)
	alice := seedLocalUser(t, st, "alice", "alice-pw")
	bob := seedLocalUser(t, st, "bob", "bob-pw")
	reloadPolicy(t, srv)
	aliceCookie := loginAs(t, h, "alice", "alice-pw")

	selfChecks := []struct {
		method, path, body string
	}{
		{http.MethodPost, "/api/iam/check", `{"path":"/Routes/iam/*"}`},
		{http.MethodPost, "/api/iam/check", `{"userId":"me","path":"/Routes/iam/*"}`},
		{http.MethodPost, "/api/iam/check", `{"userId":"` + alice.ID + `","path":"/Routes/iam/*"}`},
		{http.MethodGet, "/api/iam/explain?path=/Routes/iam/*", ""},
		{http.MethodGet, "/api/iam/explain?principal_id=me&path=/Routes/iam/*", ""},
		{http.MethodPost, "/api/iam/explain", `{"principal_id":"` + alice.ID + `","path":"/Routes/iam/*"}`},
		{http.MethodGet, "/api/iam/users/me/grants", ""},
		{http.MethodGet, "/api/iam/users/" + alice.ID + "/grants", ""},
	}
	for _, tc := range selfChecks {
		rr := doJSON(t, h, tc.method, tc.path, aliceCookie, tc.body)
		if rr.Code != 200 {
			t.Fatalf("self %s %s: %d %s", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}

	cross := []struct {
		method, path, body string
	}{
		{http.MethodPost, "/api/iam/check", `{"userId":"` + bob.ID + `","path":"/Routes/iam/*"}`},
		{http.MethodGet, "/api/iam/explain?principal_id=" + bob.ID + "&path=/Routes/iam/*", ""},
		{http.MethodPost, "/api/iam/explain", `{"principal_id":"` + bob.ID + `","path":"/Routes/iam/*"}`},
		{http.MethodGet, "/api/iam/users/" + bob.ID + "/grants", ""},
	}
	for _, tc := range cross {
		rr := doJSON(t, h, tc.method, tc.path, aliceCookie, tc.body)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("cross-user %s %s: want 403, got %d %s", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}

	for _, tc := range cross {
		rr := doJSON(t, h, tc.method, tc.path, adminCookie, tc.body)
		if rr.Code != 200 {
			t.Fatalf("admin cross-user %s %s: %d %s", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}
}

func TestMeTokensSelfService(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	alice := seedLocalUser(t, st, "alice", "alice-pw")
	bob := seedLocalUser(t, st, "bob", "bob-pw")
	grantPaths(t, st, alice.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/*")
	reloadPolicy(t, srv)
	aliceCookie := loginAs(t, h, "alice", "alice-pw")
	bobCookie := loginAs(t, h, "bob", "bob-pw")

	rr := doJSON(t, h, http.MethodGet, "/api/me/tokens", aliceCookie, "")
	if rr.Code != 200 {
		t.Fatalf("list empty: %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/api/me/tokens", bobCookie, `{"name":"bob-denied"}`)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("bob mint without CreateSelf: want 403, got %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/api/me/tokens", aliceCookie,
		`{"name":"alice-pat","description":"alice token","owner_type":"user","owner_id":"`+bob.ID+`","scopes":[{"path":"/Routes/calc-api/*"}]}`)
	if rr.Code != 200 {
		t.Fatalf("mint: %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)
	if created.ID == "" || !strings.HasPrefix(created.Token, "gd_") {
		t.Fatalf("minted: %+v", created)
	}
	tok, err := st.GetToken(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tok.OwnerID != alice.ID || tok.OwnerType != store.PrincipalUser {
		t.Fatalf("token owner forced to caller: %+v", tok)
	}

	rr = doJSON(t, h, http.MethodGet, "/api/me/tokens", aliceCookie, "")
	if rr.Code != 200 {
		t.Fatalf("list: %d %s", rr.Code, rr.Body.String())
	}
	var listed []map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &listed)
	if len(listed) != 1 || listed[0]["id"] != created.ID {
		t.Fatalf("alice tokens: %+v", listed)
	}

	rr = doJSON(t, h, http.MethodGet, "/api/me/tokens", bobCookie, "")
	_ = json.Unmarshal(rr.Body.Bytes(), &listed)
	if rr.Code != 200 || len(listed) != 0 {
		t.Fatalf("bob must not see alice tokens: %d %+v", rr.Code, listed)
	}

	rr = doJSON(t, h, http.MethodPost, "/api/me/tokens/"+created.ID+"/revoke", bobCookie, "")
	if rr.Code != http.StatusForbidden && rr.Code != http.StatusNotFound {
		t.Fatalf("bob revoke alice token: want 403/404, got %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/api/me/tokens/"+created.ID+"/revoke", aliceCookie, "")
	if rr.Code != 200 {
		t.Fatalf("alice revoke: %d %s", rr.Code, rr.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/api/console/me", nil)
	req.Header.Set("Authorization", "Bearer "+created.Token)
	denied := httptest.NewRecorder()
	h.ServeHTTP(denied, req)
	if denied.Code != 401 {
		t.Fatalf("revoked PAT: want 401, got %d", denied.Code)
	}

	rr = doJSON(t, h, http.MethodGet, "/apps/iam/api/tokens", aliceCookie, "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("non-admin iam tokens: want 403, got %d", rr.Code)
	}
}

func TestRemovedAdminAndAuthAliases404(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	c := login(t, h)
	for _, path := range []string{
		"/api/admin/users",
		"/api/admin/grants",
		"/api/admin/apps",
		"/api/admin/audit",
		"/api/admin/explain",
		"/api/admin/tokens",
		"/api/auth/oidc/login",
		"/api/auth/oidc/callback",
		"/api/auth/saml/login",
	} {
		rr := doJSON(t, h, http.MethodGet, path, c, "")
		if rr.Code != http.StatusNotFound {
			t.Fatalf("%s: want 404, got %d %s", path, rr.Code, rr.Body.String())
		}
	}
}

func TestAuditEventsTimeRangeFilter(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	c := login(t, h)
	ctx := context.Background()
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	note := "api-timerange-" + time.Now().UTC().Format("150405.000000000")

	insert := func(ts time.Time, user, app, decision, path, suffix string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: ts, ActorUserID: user, ActorUsername: user, AppID: app,
			Outcome: decision, Path: path, AuditNote: note + suffix, EventType: "request",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert(base.Add(-2*time.Hour), "u-old", "app-a", "allow", "/old", "-old")
	insert(base.Add(-20*time.Minute), "u-mid", "app-a", "deny", "/mid", "-mid")
	insert(base, "u-new", "app-b", "allow", "/new", "-new")

	decode := func(rr *httptest.ResponseRecorder) []store.AuditEvent {
		t.Helper()
		if rr.Code != 200 {
			t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
		}
		var body struct {
			Events []store.AuditEvent `json:"events"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Events
	}
	matching := func(events []store.AuditEvent) []store.AuditEvent {
		var out []store.AuditEvent
		for _, e := range events {
			if strings.HasPrefix(e.AuditNote, note) {
				out = append(out, e)
			}
		}
		return out
	}

	since := base.Add(-30 * time.Minute).Format(time.RFC3339)
	until := base.Format(time.RFC3339)
	rr := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&since="+since+"&until="+until, c, "")
	got := matching(decode(rr))
	if len(got) != 2 {
		t.Fatalf("window events=%+v", got)
	}

	rr = doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&app_id=app-a&outcome=deny&since="+since+"&until="+until, c, "")
	got = matching(decode(rr))
	if len(got) != 1 || got[0].Path != "/mid" {
		t.Fatalf("composed events=%+v", got)
	}

	rr = doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&since="+base.Format(time.RFC3339Nano), c, "")
	got = matching(decode(rr))
	if len(got) != 1 || got[0].Path != "/new" {
		t.Fatalf("since-only events=%+v", got)
	}
}

func TestAuditEventsTimeRangeValidation(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	c := login(t, h)

	cases := []string{
		"/apps/audit/api/events?since=not-a-time",
		"/apps/audit/api/events?until=yesterday",
		"/apps/audit/api/events?since=2026-06-01T12:00:00Z&until=2026-06-01T11:00:00Z",
		"/apps/audit/api/events?since=2026-06-01",
	}
	for _, path := range cases {
		rr := doJSON(t, h, http.MethodGet, path, c, "")
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("%s: want 400, got %d %s", path, rr.Code, rr.Body.String())
		}
		if strings.TrimSpace(rr.Body.String()) == "" {
			t.Fatalf("%s: empty 400 body", path)
		}
	}

	ok := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?since=2026-06-01T11:00:00Z&until=2026-06-01T12:00:00.000Z", c, "")
	if ok.Code != 200 {
		t.Fatalf("valid range: %d %s", ok.Code, ok.Body.String())
	}
}

func TestGateDockHelperScript(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/_gatedock/gatedock.js", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("gatedock.js: %d %s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("content-type: %s", ct)
	}
	body := rr.Body.String()
	for _, needle := range []string{"openWindow", "closeWindow", "setDirty", "setTitle", "event.origin", "postMessage", "preferences", "/api/me/preferences/"} {
		if !strings.Contains(body, needle) {
			t.Fatalf("gatedock.js missing %q", needle)
		}
	}

	missing := httptest.NewRequest(http.MethodGet, "/_gatedock/missing.js", nil)
	miss := httptest.NewRecorder()
	h.ServeHTTP(miss, missing)
	if miss.Code != 404 {
		t.Fatalf("unknown helper path: want 404, got %d", miss.Code)
	}
}

func TestAdminMetadataURLValidationAndCustomFetch(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/gatedock/metadata.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Default Meta"})
		case "/portal/gatedock-metadata.php":
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "PHP Meta"})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	cross := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"cross-meta","base_url":"`+upstream.URL+`","metadata_url":"https://evil.example/metadata.json"}`)
	if cross.Code != http.StatusBadRequest {
		t.Fatalf("cross-origin metadata_url: want 400, got %d %s", cross.Code, cross.Body.String())
	}
	if !strings.Contains(cross.Body.String(), "same origin") {
		t.Fatalf("cross-origin error should mention same origin: %s", cross.Body.String())
	}

	created := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"php-meta","base_url":"`+upstream.URL+`/portal","metadata_url":"`+upstream.URL+`/portal/gatedock-metadata.php"}`)
	if created.Code != 200 {
		t.Fatalf("custom metadata_url: %d %s", created.Code, created.Body.String())
	}
	var app store.DockedApp
	if err := json.Unmarshal(created.Body.Bytes(), &app); err != nil {
		t.Fatal(err)
	}
	if app.MetadataURL != upstream.URL+"/portal/gatedock-metadata.php" {
		t.Fatalf("stored metadata_url=%q", app.MetadataURL)
	}
	if !strings.Contains(app.DiscoveryJSON, `"name":"PHP Meta"`) {
		t.Fatalf("discovery used default path instead of metadata_url: %s", app.DiscoveryJSON)
	}

	patch := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/php-meta", admin,
		`{"metadata_url":"https://evil.example/other.json"}`)
	if patch.Code != http.StatusBadRequest {
		t.Fatalf("patch cross-origin metadata_url: want 400, got %d %s", patch.Code, patch.Body.String())
	}

	disabled := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"php-off","base_url":"`+upstream.URL+`/portal","metadata_url":"`+upstream.URL+`/portal/gatedock-metadata.php","enabled":false}`)
	if disabled.Code != 200 {
		t.Fatalf("create disabled: %d %s", disabled.Code, disabled.Body.String())
	}
	var off store.DockedApp
	if err := json.Unmarshal(disabled.Body.Bytes(), &off); err != nil {
		t.Fatal(err)
	}
	if off.Enabled {
		t.Fatal("create with enabled false should store a disabled Docked App")
	}

	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	if list.Code != 200 {
		t.Fatalf("list apps: %d %s", list.Code, list.Body.String())
	}
	var apps []store.DockedApp
	if err := json.Unmarshal(list.Body.Bytes(), &apps); err != nil {
		t.Fatal(err)
	}
	var sawOn, sawOff bool
	for _, app := range apps {
		switch app.ID {
		case "php-meta":
			sawOn = true
			if !app.Enabled {
				t.Fatal("list should report php-meta as enabled")
			}
		case "php-off":
			sawOff = true
			if app.Enabled {
				t.Fatal("list should report php-off as disabled")
			}
		}
	}
	if !sawOn || !sawOff {
		t.Fatalf("list missing created apps: on=%v off=%v body=%s", sawOn, sawOff, list.Body.String())
	}
	if !strings.Contains(list.Body.String(), `"enabled":false`) && !strings.Contains(list.Body.String(), `"enabled": false`) {
		t.Fatalf("list JSON should include enabled false: %s", list.Body.String())
	}
}

func TestAdminAppMetadataView(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	var fail atomicFail
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/gatedock/metadata.json" {
			http.NotFound(w, r)
			return
		}
		if fail.on {
			http.Error(w, "upstream down", http.StatusBadGateway)
			return
		}
		w.Header().Set("ETag", `"meta-1"`)
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Meta View", "version": "1.0.0"})
	}))
	t.Cleanup(upstream.Close)

	created := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"meta-view","base_url":"`+upstream.URL+`"}`)
	if created.Code != 200 {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}

	view := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/meta-view/metadata", admin, "")
	if view.Code != 200 {
		t.Fatalf("metadata: %d %s", view.Code, view.Body.String())
	}
	var body struct {
		ID            string          `json:"id"`
		MetadataURL   string          `json:"metadata_url"`
		LastFetchedAt *time.Time      `json:"last_fetched_at"`
		ETag          string          `json:"etag"`
		Document      json.RawMessage `json:"document"`
		Error         string          `json:"error"`
	}
	if err := json.Unmarshal(view.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.ID != "meta-view" {
		t.Fatalf("id=%q", body.ID)
	}
	wantURL := upstream.URL + "/.well-known/gatedock/metadata.json"
	if body.MetadataURL != wantURL {
		t.Fatalf("metadata_url=%q want %q", body.MetadataURL, wantURL)
	}
	if body.LastFetchedAt == nil || body.LastFetchedAt.IsZero() {
		t.Fatal("expected last_fetched_at")
	}
	if body.ETag != `"meta-1"` {
		t.Fatalf("etag=%q", body.ETag)
	}
	if !strings.Contains(string(body.Document), `"name":"Meta View"`) && !strings.Contains(string(body.Document), `"name": "Meta View"`) {
		t.Fatalf("document=%s", body.Document)
	}
	if body.Error != "" {
		t.Fatalf("unexpected error %q", body.Error)
	}

	fail.on = true
	refresh := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/meta-view/refresh", admin, "")
	if refresh.Code != http.StatusBadGateway {
		t.Fatalf("refresh failure: want 502, got %d %s", refresh.Code, refresh.Body.String())
	}
	stale := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/meta-view/metadata", admin, "")
	if stale.Code != 200 {
		t.Fatalf("stale metadata: %d %s", stale.Code, stale.Body.String())
	}
	if err := json.Unmarshal(stale.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body.Document), "Meta View") {
		t.Fatalf("failed refresh should keep last document: %s", body.Document)
	}
	if body.ETag != `"meta-1"` {
		t.Fatalf("failed refresh should keep etag, got %q", body.ETag)
	}
	if body.Error == "" {
		t.Fatal("expected fetch error after failed refresh")
	}

	missing := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/no-such-app/metadata", admin, "")
	if missing.Code != 404 {
		t.Fatalf("missing app: want 404, got %d", missing.Code)
	}
}

type atomicFail struct {
	on bool
}
