package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gatedock/gatedock/internal/gateway"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

type defaultAppUpstream struct {
	mu   sync.Mutex
	path string
	meth string
}

func (u *defaultAppUpstream) last() (string, string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.path, u.meth
}

func setupDefaultAppConsole(t *testing.T) (*gateway.Server, http.Handler, *http.Cookie, *defaultAppUpstream, store.Store) {
	t.Helper()
	srv, _, st := setup(t)
	up := &defaultAppUpstream{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/.well-known/") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          "Legacy",
				"defaultUIMode": "server-rendered",
				"permissions":   []map[string]string{{"path": "/Routes/{app-id}", "label": "Use"}},
			})
			return
		}
		up.mu.Lock()
		up.path = r.URL.Path
		up.meth = r.Method
		up.mu.Unlock()
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("legacy:" + r.URL.Path))
	}))
	t.Cleanup(upstream.Close)
	if err := st.CreateDockedApp(context.Background(), &store.DockedApp{
		ID: "legacy", BaseURL: upstream.URL, Enabled: true, DiscoveryPath: "/.well-known/gatedock/metadata.json",
	}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), "legacy"); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	h := srv.Handler()
	cookie := login(t, h)
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"desk","display_name":"Desk Console","prefix":"/desk","default_app":"legacy","direct_paths":["/download/*"]}`)
	if create.Code != 200 {
		t.Fatalf("create console: %d %s", create.Code, create.Body.String())
	}
	return srv, h, cookie, up, st
}

func defaultAppGET(path, dest string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Accept", "text/html")
	if dest != "" {
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Dest", dest)
	}
	return req
}

func TestDefaultAppConsoleAPIRoundTrip(t *testing.T) {
	_, h, cookie, _, _ := setupDefaultAppConsole(t)
	rr := doJSON(t, h, http.MethodGet, "/apps/inventory/api/consoles/desk", cookie, "")
	if rr.Code != 200 {
		t.Fatalf("get: %d %s", rr.Code, rr.Body.String())
	}
	var c store.WebConsole
	if err := json.Unmarshal(rr.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	if c.DefaultApp != "legacy" || len(c.DirectPaths) != 1 || c.DirectPaths[0] != "/download/*" {
		t.Fatalf("console=%+v", c)
	}
	patch := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/consoles/desk", cookie,
		`{"default_app":"legacy","direct_paths":["/files/*","*.csv"]}`)
	if patch.Code != 200 {
		t.Fatalf("patch: %d %s", patch.Code, patch.Body.String())
	}
}

func TestDefaultAppDispatchRules(t *testing.T) {
	_, h, cookie, up, _ := setupDefaultAppConsole(t)

	serve := func(req *http.Request) *httptest.ResponseRecorder {
		req.AddCookie(cookie)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr
	}

	chrome := serve(defaultAppGET("/desk/other.php", "document"))
	if chrome.Code != 200 || !strings.Contains(chrome.Body.String(), `"console":"desk"`) {
		t.Fatalf("document GET chrome: %d %s", chrome.Code, chrome.Body.String())
	}
	if strings.Contains(chrome.Body.String(), "legacy:") {
		t.Fatalf("document GET proxied raw: %s", chrome.Body.String())
	}

	for _, dest := range []string{"iframe", "frame", "image", "style", "script", "empty"} {
		req := defaultAppGET("/desk/other.php", dest)
		if dest == "empty" {
			req.Header.Set("Sec-Fetch-Dest", "")
			req.Header.Set("Sec-Fetch-Mode", "cors")
		}
		rr := serve(req)
		if rr.Code != 200 || rr.Body.String() != "legacy:/desk/other.php" {
			t.Fatalf("dest %s: %d %s", dest, rr.Code, rr.Body.String())
		}
		path, _ := up.last()
		if path != "/desk/other.php" {
			t.Fatalf("dest %s upstream path=%q", dest, path)
		}
	}

	missing := httptest.NewRequest(http.MethodGet, "/desk/other.php", nil)
	missing.Header.Set("Accept", "text/html")
	rr := serve(missing)
	if rr.Code != 200 || rr.Body.String() != "legacy:/desk/other.php" {
		t.Fatalf("missing dest: %d %s", rr.Code, rr.Body.String())
	}

	post := httptest.NewRequest(http.MethodPost, "/desk/other.php", strings.NewReader("x=1"))
	post.Header.Set("Sec-Fetch-Mode", "navigate")
	post.Header.Set("Sec-Fetch-Dest", "document")
	rr = serve(post)
	if rr.Code != 200 || rr.Body.String() != "legacy:/desk/other.php" {
		t.Fatalf("POST document: %d %s", rr.Code, rr.Body.String())
	}
	_, meth := up.last()
	if meth != http.MethodPost {
		t.Fatalf("POST method=%s", meth)
	}

	for _, ext := range []string{".pdf", ".csv", ".zip", ".xlsx", ".docx", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".css", ".js", ".json", ".xml", ".txt"} {
		req := defaultAppGET("/desk/file"+ext, "document")
		rr = serve(req)
		if rr.Code != 200 || rr.Body.String() != "legacy:/desk/file"+ext {
			t.Fatalf("ext %s: %d %s", ext, rr.Code, rr.Body.String())
		}
	}

	rawPath := serve(defaultAppGET("/desk/download/report", "document"))
	if rawPath.Code != 200 || rawPath.Body.String() != "legacy:/desk/download/report" {
		t.Fatalf("direct_paths: %d %s", rawPath.Code, rawPath.Body.String())
	}

	boot := serve(defaultAppGET("/desk", "document"))
	if boot.Code != 200 || !strings.Contains(boot.Body.String(), `"console":"desk"`) {
		t.Fatalf("bootstrap: %d %s", boot.Code, boot.Body.String())
	}

	apps := serve(defaultAppGET("/desk/apps/legacy/", "document"))
	if apps.Code != 200 || !strings.Contains(apps.Body.String(), `"console":"desk"`) {
		t.Fatalf("prefixed apps page: %d %s", apps.Code, apps.Body.String())
	}
}

func TestDefaultAppAuthorizationPathMapping(t *testing.T) {
	srv, h, _, up, st := setupDefaultAppConsole(t)
	user := seedLocalUser(t, st, "deskuser", "deskuser")
	if err := st.CreateGrant(context.Background(), &store.Grant{
		ID: iam.NewGrantID(), PrincipalType: store.PrincipalUser, PrincipalID: user.ID, Path: "/Routes/legacy/other.php",
	}); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "deskuser", "deskuser")

	ok := defaultAppGET("/desk/other.php", "iframe")
	ok.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, ok)
	if rr.Code != 200 || rr.Body.String() != "legacy:/desk/other.php" {
		t.Fatalf("granted relative path: %d %s", rr.Code, rr.Body.String())
	}
	path, _ := up.last()
	if path != "/desk/other.php" {
		t.Fatalf("upstream path=%q", path)
	}

	denied := defaultAppGET("/desk/secret.php", "iframe")
	denied.AddCookie(cookie)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, denied)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("ungranted relative path: %d %s", rr.Code, rr.Body.String())
	}
}

func TestDefaultAppUnsetKeepsConsole(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	registerDemoApp(t, srv, st)
	reloadPolicy(t, srv)
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"desk","display_name":"Desk Console","prefix":"/desk"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	req := defaultAppGET("/desk/other.php", "document")
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"console":"desk"`) {
		t.Fatalf("no default app: %d %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "ok") && !strings.Contains(rr.Body.String(), "window.gatedock") {
		t.Fatalf("no default app proxied: %s", rr.Body.String())
	}
}

func TestDefaultAppAnonymousGrant(t *testing.T) {
	srv, h, cookie, _, st := setupDefaultAppConsole(t)
	on := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/consoles/desk", cookie, `{"allow_anonymous":true}`)
	if on.Code != 200 {
		t.Fatalf("allow anonymous: %d %s", on.Code, on.Body.String())
	}
	grantAnonymous(t, st, "/Routes/legacy/other.php")
	reloadPolicy(t, srv)

	chrome := defaultAppGET("/desk/other.php", "document")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, chrome)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"console":"desk"`) {
		t.Fatalf("anonymous chrome: %d %s", rr.Code, rr.Body.String())
	}

	raw := defaultAppGET("/desk/other.php", "iframe")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, raw)
	if rr.Code != 200 || rr.Body.String() != "legacy:/desk/other.php" {
		t.Fatalf("anonymous raw granted: %d %s", rr.Code, rr.Body.String())
	}

	denied := defaultAppGET("/desk/secret.php", "iframe")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, denied)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous raw denied: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if strings.Contains(body, "Sign in</button>") || strings.Contains(strings.ToLower(body), "<form") {
		t.Fatalf("framed deny rendered the login form: %s", body)
	}
	if !strings.Contains(body, `/_gatedock/frame-login.js`) || !strings.Contains(body, `data-login="/login?return=%2Fdesk%2Fsecret.php"`) {
		t.Fatalf("framed deny missing top-level sign-in: %s", body)
	}

	deniedDoc := defaultAppGET("/desk/secret.php", "document")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, deniedDoc)
	if rr.Code != http.StatusFound {
		t.Fatalf("anonymous document denied path: %d %s", rr.Code, rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "/login?return=%2Fdesk%2Fsecret.php" {
		t.Fatalf("anonymous document login return=%q", loc)
	}
}

func TestDefaultAppSignedOutLoginAndFrame(t *testing.T) {
	srv, h, _, _, st := setupDefaultAppConsole(t)

	doc := defaultAppGET("/desk/other.php", "document")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, doc)
	if rr.Code != http.StatusFound {
		t.Fatalf("signed-out document: %d %s", rr.Code, rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "/login?return=%2Fdesk%2Fother.php" {
		t.Fatalf("signed-out document return=%q", loc)
	}

	iframe := defaultAppGET("/desk/other.php", "iframe")
	iframe.Header.Set("Referer", "http://example.com/desk/other.php")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, iframe)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("signed-out iframe: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if strings.Contains(strings.ToLower(body), "<form") || strings.Contains(body, "<script>") {
		t.Fatalf("iframe rendered login or inline script: %s", body)
	}
	if !strings.Contains(body, `src="/_gatedock/frame-login.js"`) || !strings.Contains(body, `data-login="/login?return=%2Fdesk%2Fother.php"`) {
		t.Fatalf("iframe bounce: %s", body)
	}
	if csp := rr.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe-inline") {
		t.Fatalf("iframe CSP=%q", csp)
	}

	framedApp := browserGET("/apps/legacy/other.php?embedded=1")
	framedApp.Header.Set("Sec-Fetch-Dest", "iframe")
	framedApp.Header.Set("Referer", "http://example.com/desk/apps/legacy/other.php")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, framedApp)
	if rr.Code != http.StatusUnauthorized || !strings.Contains(rr.Body.String(), `data-login="/login?return=%2Fdesk%2Fapps%2Flegacy%2Fother.php"`) {
		t.Fatalf("framed app return: %d %s", rr.Code, rr.Body.String())
	}

	stale := defaultAppGET("/desk/other.php", "iframe")
	stale.AddCookie(&http.Cookie{Name: "gatedock_session", Value: "stale-session-id"})
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, stale)
	if rr.Code != http.StatusUnauthorized || !strings.Contains(rr.Body.String(), "reason=expired") {
		t.Fatalf("stale iframe: %d %s", rr.Code, rr.Body.String())
	}

	api := httptest.NewRequest(http.MethodGet, "/desk/other.php", nil)
	api.Header.Set("Accept", "application/json")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, api)
	if rr.Code != http.StatusUnauthorized || strings.Contains(rr.Body.String(), "frame-login") {
		t.Fatalf("api signed-out: %d %s", rr.Code, rr.Body.String())
	}

	user := seedLocalUser(t, st, "deskuser", "deskuser")
	if err := st.CreateGrant(context.Background(), &store.Grant{
		ID: iam.NewGrantID(), PrincipalType: store.PrincipalUser, PrincipalID: user.ID, Path: "/Routes/legacy/other.php",
	}); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	denied := defaultAppGET("/desk/secret.php", "iframe")
	denied.AddCookie(loginAs(t, h, "deskuser", "deskuser"))
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, denied)
	if rr.Code != http.StatusForbidden || rr.Body.String() != "forbidden\n" {
		t.Fatalf("signed-in denied iframe: %d %s", rr.Code, rr.Body.String())
	}
}
