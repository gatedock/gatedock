package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

type pathCapture struct {
	mu    sync.Mutex
	path  string
	query string
}

func (c *pathCapture) last() (string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.path, c.query
}

func startBasePathUpstream(t *testing.T, cap *pathCapture, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/selfserv/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          "Legacy",
				"defaultUIMode": "server-rendered",
				"permissions":   []map[string]string{{"path": "/Routes/{app-id}", "label": "Use"}},
			})
			return
		}
		if cap != nil {
			cap.mu.Lock()
			cap.path = r.URL.Path
			cap.query = r.URL.RawQuery
			cap.mu.Unlock()
		}
		if handler != nil {
			handler(w, r)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok:" + r.URL.Path))
	}))
	t.Cleanup(upstream.Close)
	return upstream
}

func TestAppsProxyJoinsBasePath(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	cap := &pathCapture{}
	upstream := startBasePathUpstream(t, cap, nil)
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", cookie,
		`{"id":"my_app","base_url":"`+upstream.URL+`/selfserv"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/apps/my_app/foo/bar.jpg?x=1", nil)
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("proxy: %d %s", rr.Code, rr.Body.String())
	}
	path, query := cap.last()
	if path != "/selfserv/foo/bar.jpg" {
		t.Fatalf("upstream path=%q", path)
	}
	if query != "x=1" {
		t.Fatalf("upstream query=%q", query)
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "my_app", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Path == "/apps/my_app/foo/bar.jpg" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("audit path missing Gateway rest: %+v", events)
	}
}

func TestAppsProxyRewritesLocationAndCookie(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	upstream := startBasePathUpstream(t, nil, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/abs"):
			http.Redirect(w, r, "http://"+r.Host+"/selfserv/done", http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/rel"):
			w.Header().Set("Location", "/selfserv/done")
			w.WriteHeader(http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/next"):
			w.Header().Set("Location", "done")
			w.WriteHeader(http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/ext"):
			w.Header().Set("Location", "https://other.example/out")
			w.WriteHeader(http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/cookie"):
			w.Header().Add("Set-Cookie", "sid=1; Path=/selfserv; Domain="+strings.Split(r.Host, ":")[0])
			w.Header().Add("Set-Cookie", "root=1; Path=/")
			w.WriteHeader(200)
		default:
			w.WriteHeader(200)
		}
	})
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", cookie,
		`{"id":"my_app","base_url":"`+upstream.URL+`/selfserv/"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(cookie)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr
	}

	if loc := get("/apps/my_app/abs").Header().Get("Location"); loc != "/apps/my_app/done" {
		t.Fatalf("absolute Location=%q", loc)
	}
	if loc := get("/apps/my_app/rel").Header().Get("Location"); loc != "/apps/my_app/done" {
		t.Fatalf("relative-root Location=%q", loc)
	}
	if loc := get("/apps/my_app/dir/next").Header().Get("Location"); loc != "/apps/my_app/dir/done" {
		t.Fatalf("relative Location=%q", loc)
	}
	if loc := get("/apps/my_app/ext").Header().Get("Location"); loc != "https://other.example/out" {
		t.Fatalf("other-host Location=%q", loc)
	}
	cookies := get("/apps/my_app/cookie").Result().Header.Values("Set-Cookie")
	if len(cookies) != 2 {
		t.Fatalf("cookies=%v", cookies)
	}
	if !strings.Contains(cookies[0], "Path=/apps/my_app/") || strings.Contains(strings.ToLower(cookies[0]), "domain=") {
		t.Fatalf("base cookie=%q", cookies[0])
	}
	if !strings.Contains(cookies[1], "Path=/apps/my_app/") {
		t.Fatalf("root cookie=%q", cookies[1])
	}

	user := seedLocalUser(t, st, "path-user", "pw")
	if err := st.CreateGrant(context.Background(), &store.Grant{
		ID: "g-base", PrincipalType: store.PrincipalUser, PrincipalID: user.ID, Path: "/Routes/my_app/foo",
	}); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	userCookie := loginAs(t, h, "path-user", "pw")
	ok := httptest.NewRequest(http.MethodGet, "/apps/my_app/foo", nil)
	ok.AddCookie(userCookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, ok)
	if rr.Code != 200 {
		t.Fatalf("grant on Gateway rest: %d %s", rr.Code, rr.Body.String())
	}
	denied := httptest.NewRequest(http.MethodGet, "/apps/my_app/secret", nil)
	denied.AddCookie(userCookie)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, denied)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("ungranted: %d", rr.Code)
	}
}

func TestDefaultAppProxyJoinsBasePath(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	cap := &pathCapture{}
	upstream := startBasePathUpstream(t, cap, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/abs"):
			http.Redirect(w, r, "http://"+r.Host+"/selfserv/desk/done", http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/rel"):
			w.Header().Set("Location", "/selfserv/desk/done")
			w.WriteHeader(http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/next"):
			w.Header().Set("Location", "done")
			w.WriteHeader(http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/ext"):
			w.Header().Set("Location", "https://other.example/out")
			w.WriteHeader(http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/cookie"):
			w.Header().Add("Set-Cookie", "sid=1; Path=/selfserv/desk; Domain="+strings.Split(r.Host, ":")[0])
			w.Header().Add("Set-Cookie", "root=1; Path=/")
			w.WriteHeader(200)
		default:
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("legacy:" + r.URL.Path))
		}
	})
	if err := st.CreateDockedApp(context.Background(), &store.DockedApp{
		ID: "legacy", BaseURL: upstream.URL + "/selfserv", Enabled: true, DiscoveryPath: "/.well-known/gatedock/metadata.json",
	}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), "legacy"); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"desk","display_name":"Desk Console","prefix":"/desk","default_app":"legacy","direct_paths":["/download/*"]}`)
	if create.Code != 200 {
		t.Fatalf("create Web Console: %d %s", create.Code, create.Body.String())
	}

	req := defaultAppGET("/desk/other.php?x=1", "iframe")
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 || rr.Body.String() != "legacy:/selfserv/desk/other.php" {
		t.Fatalf("default app: %d %s", rr.Code, rr.Body.String())
	}
	path, query := cap.last()
	if path != "/selfserv/desk/other.php" {
		t.Fatalf("upstream path=%q", path)
	}
	if query != "x=1" {
		t.Fatalf("query=%q", query)
	}

	get := func(path string) *httptest.ResponseRecorder {
		req := defaultAppGET(path, "iframe")
		req.AddCookie(cookie)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr
	}
	if loc := get("/desk/abs").Header().Get("Location"); loc != "/desk/done" {
		t.Fatalf("absolute Location=%q", loc)
	}
	if loc := get("/desk/rel").Header().Get("Location"); loc != "/desk/done" {
		t.Fatalf("relative-root Location=%q", loc)
	}
	if loc := get("/desk/dir/next").Header().Get("Location"); loc != "/desk/dir/done" {
		t.Fatalf("relative Location=%q", loc)
	}
	if loc := get("/desk/ext").Header().Get("Location"); loc != "https://other.example/out" {
		t.Fatalf("other-host Location=%q", loc)
	}
	cookies := get("/desk/cookie").Result().Header.Values("Set-Cookie")
	if len(cookies) != 2 {
		t.Fatalf("cookies=%v", cookies)
	}
	if !strings.Contains(cookies[0], "Path=/desk") || strings.Contains(strings.ToLower(cookies[0]), "domain=") {
		t.Fatalf("base cookie=%q", cookies[0])
	}
	if !strings.Contains(cookies[1], "Path=/desk/") {
		t.Fatalf("root cookie=%q", cookies[1])
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "legacy", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Path == "/desk/other.php" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("default app audit path should stay Gateway-visible: %+v", events)
	}

	user := seedLocalUser(t, st, "desk-base", "pw")
	if err := st.CreateGrant(context.Background(), &store.Grant{
		ID: "g-desk", PrincipalType: store.PrincipalUser, PrincipalID: user.ID, Path: "/Routes/legacy/other.php",
	}); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	userCookie := loginAs(t, h, "desk-base", "pw")
	ok := defaultAppGET("/desk/other.php", "iframe")
	ok.AddCookie(userCookie)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, ok)
	if rr.Code != 200 {
		t.Fatalf("default app grant: %d %s", rr.Code, rr.Body.String())
	}
}
