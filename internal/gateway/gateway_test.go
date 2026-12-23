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
	handlers, err := core.Register(context.Background(), st)
	if err != nil {
		t.Fatal(err)
	}
	console := &mapFS{files: map[string]string{"index.html": "<html>console</html>"}}
	srv, err := gateway.New(cfg, st, console)
	if err != nil {
		t.Fatal(err)
	}
	for id, h := range handlers {
		srv.CoreHandlers[id] = h
	}
	_ = srv.Registry.LoadFromStore(context.Background())
	return srv, svc, st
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
	body := bytes.NewBufferString(`{"username":"admin","password":"admin"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("login: %d %s", rr.Code, rr.Body.String())
	}
	for _, c := range rr.Result().Cookies() {
		if c.Name == "gatedock_session" {
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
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
}

func TestTokenAuthAndRevocation(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	c := login(t, h)

	body := bytes.NewBufferString(`{"name":"t1","owner_type":"user","scopes":[{"app_id":"iam","category":"Routes","path":"/*"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/tokens", body)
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

	req = httptest.NewRequest(http.MethodDelete, "/api/admin/tokens/"+created.ID, nil)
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
}

func TestAssertionJWKS(t *testing.T) {
	srv, _, _ := setup(t)
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))
	if rr.Code != 200 {
		t.Fatal(rr.Code)
	}
	jwks := rr.Body.Bytes()
	token, err := srv.Signer.Sign("ipam", assertion.Claims{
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
		if r.URL.Path == "/.well-known/gatedock" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.1", "name": "Demo", "uiMode": "server-rendered",
				"routes": []map[string]any{{"path": "/*", "methods": []string{"GET"}, "requires": "/*"}},
				"nav":    []any{},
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
		ID: "demo", BaseURL: upstream.URL, Enabled: true, DiscoveryKey: "",
		DiscoveryPath: "/.well-known/gatedock",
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
		if e.Decision == "deny" && e.DenyReason == store.DenyUnauthenticated {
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
	role := &store.Role{ID: iam.NewID(), Name: "Net_Viewer", Label: "Network Viewer"}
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
		if eg.Path == "/IPAM/Networks/*" && eg.Inherited && strings.Contains(eg.InheritedFrom, "role:") {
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
		{ID: "calc-react", Enabled: true, Doc: &discovery.Document{UIMode: "federated", Entry: "/ui/calc-react.js", Nav: []discovery.NavItem{
			{Category: "Calculators", Label: "React Calculator", Path: "/", Order: 10},
		}}},
		{ID: "calc-php", Enabled: true, Doc: &discovery.Document{UIMode: "server-rendered", Nav: []discovery.NavItem{
			{Category: "Calculators", Label: "PHP Calculator", Path: "/", Order: 20},
		}}},
	})
	if len(items) != 2 {
		t.Fatal(len(items))
	}
	if items[0].Entry == "" && items[0].AppID == "calc-react" {
		t.Fatal("expected federated entry on nav item")
	}
}

func TestUserPreferencesRoundTrip(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/me/preferences", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 401 {
		t.Fatalf("expected 401, got %d", rr.Code)
	}

	c := login(t, h)
	req = httptest.NewRequest(http.MethodGet, "/api/me/preferences?namespace=console", nil)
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

	patch := bytes.NewBufferString(`{"namespace":"console","preferences":{"sidebar_collapsed":true}}`)
	req = httptest.NewRequest(http.MethodPatch, "/api/me/preferences", patch)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("patch prefs: %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/me/preferences?namespace=console", nil)
	req.AddCookie(c)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("get prefs after patch: %d %s", rr.Code, rr.Body.String())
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
	cfg.Branding.OrgTitle = "Temple"
	cfg.Branding.Subtitle = "ITS - Self Serv"
	cfg.Branding.HeaderBG = "#9D2235"
	cfg.Branding.AccentColor = "#9D2235"
	cfg.Branding.LogoURL = "https://upload.wikimedia.org/wikipedia/commons/1/17/Temple_T_logo.svg"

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
	for _, want := range []string{"Temple", "ITS - Self Serv", "#9D2235", "https://upload.wikimedia.org/wikipedia/commons/1/17/Temple_T_logo.svg"} {
		if !strings.Contains(body, want) {
			t.Fatalf("login page missing %q: %s", want, body)
		}
	}
	if strings.Contains(body, "<h1>GateDock</h1>") {
		t.Fatalf("login page should replace GateDock title: %s", body)
	}
}

func TestOpenAPIOrchestration(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	c := login(t, h)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/gatedock":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.1", "name": "API Calculator", "version": "0.1.0",
				"uiMode": "api-only",
				"openapi_url": "/openapi.json",
				"routes": []map[string]any{
					{"path": "/api/add", "methods": []string{"GET", "POST"}, "requires": "/Calc/*", "scripts": true},
					{"path": "/api/admin", "methods": []string{"GET"}, "requires": "/Admin/*"},
				},
			})
		case "/openapi.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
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
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	a := &store.DockedApp{
		ID: "calc-api", BaseURL: upstream.URL, Enabled: true,
		DiscoveryPath: "/.well-known/gatedock",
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
		AppID: "calc-api", Category: "Routes", Path: "/Calc/*",
	})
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
