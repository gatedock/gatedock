package gateway_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestWebConsolePrefixValidationAPI(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	c := login(t, h)

	rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", c,
		`{"id":"bad","display_name":"Bad","prefix":"/api","script_module":"/apps/inventory/ui/inventory.js"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("reserved prefix: %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", c,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","script_module":"https://evil.example/x.js"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("absolute script_module: %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", c,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","script_module":"/apps/inventory/ui/inventory.js"}`)
	if rr.Code != 200 {
		t.Fatalf("create ops: %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", c,
		`{"id":"ops2","display_name":"Ops 2","prefix":"/ops/night","script_module":"/apps/inventory/ui/inventory.js"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("overlapping prefix: %d %s", rr.Code, rr.Body.String())
	}
}

func TestWebConsoleBootstrapAndNavScope(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	registerDemoApp(t, srv, st)
	reloadPolicy(t, srv)

	rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"ops","display_name":"Ops Console","prefix":"/ops","script_module":"/apps/demo/ui/ops.js","stylesheet":"/apps/demo/ui/ops.css","nav_tags_include":["ops"]}`)
	if rr.Code != 200 {
		t.Fatalf("create: %d %s", rr.Code, rr.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/ops", nil)
	req.AddCookie(cookie)
	req.Header.Set("Accept", "text/html")
	boot := httptest.NewRecorder()
	h.ServeHTTP(boot, req)
	if boot.Code != 200 {
		t.Fatalf("GET /ops: %d %s", boot.Code, boot.Body.String())
	}
	body := boot.Body.String()
	if !strings.Contains(body, `src="/apps/demo/ui/ops.js"`) {
		t.Fatalf("bootstrap missing module: %s", body)
	}
	if !strings.Contains(body, `href="/apps/demo/ui/ops.css"`) {
		t.Fatalf("bootstrap missing stylesheet: %s", body)
	}
	if !strings.Contains(body, "window.gatedock=") || !strings.Contains(body, `"console":"ops"`) || !strings.Contains(body, `"prefix":"/ops"`) {
		t.Fatalf("bootstrap missing console boot: %s", body)
	}
	if !strings.Contains(body, "<title>Ops Console</title>") {
		t.Fatalf("bootstrap title: %s", body)
	}

	navRR := doJSON(t, h, http.MethodGet, "/api/console/nav?console=ops", cookie, "")
	if navRR.Code != 200 {
		t.Fatalf("nav: %d %s", navRR.Code, navRR.Body.String())
	}
	var nav []map[string]any
	_ = json.Unmarshal(navRR.Body.Bytes(), &nav)
	sawDemo, sawHome, sawIAM := false, false, false
	for _, it := range nav {
		if it["label"] == "Demo" {
			sawDemo = true
		}
		if it["label"] == "Demo Home" {
			sawHome = true
		}
		if it["app_id"] == "iam" {
			sawIAM = true
		}
	}
	if !sawDemo {
		t.Fatalf("scoped nav missing tagged demo: %+v", nav)
	}
	if sawHome {
		t.Fatalf("scoped nav showed untagged entry: %+v", nav)
	}
	if sawIAM {
		t.Fatalf("scoped nav leaked iam: %+v", nav)
	}

	rootNav := doJSON(t, h, http.MethodGet, "/api/console/nav?console=default", cookie, "")
	_ = json.Unmarshal(rootNav.Body.Bytes(), &nav)
	sawIAM = false
	sawHome = false
	for _, it := range nav {
		if it["app_id"] == "iam" {
			sawIAM = true
		}
		if it["label"] == "Demo Home" {
			sawHome = true
		}
	}
	if !sawIAM {
		t.Fatalf("default Web Console nav missing iam: %+v", nav)
	}
	if !sawHome {
		t.Fatalf("default Web Console hid untagged entry: %+v", nav)
	}

	missing := doJSON(t, h, http.MethodGet, "/api/console/nav", cookie, "")
	if missing.Code != 200 {
		t.Fatalf("missing console query: %d %s", missing.Code, missing.Body.String())
	}
	_ = json.Unmarshal(missing.Body.Bytes(), &nav)
	sawIAM = false
	for _, it := range nav {
		if it["app_id"] == "iam" {
			sawIAM = true
		}
	}
	if !sawIAM {
		t.Fatalf("missing console= did not use default: %+v", nav)
	}

	unknown := doJSON(t, h, http.MethodGet, "/api/console/nav?console=no-such", cookie, "")
	if unknown.Code != http.StatusBadRequest || !strings.Contains(unknown.Body.String(), "unknown console") {
		t.Fatalf("unknown console: %d %s", unknown.Code, unknown.Body.String())
	}

	headerOnly := httptest.NewRequest(http.MethodGet, "/api/console/nav", nil)
	headerOnly.AddCookie(cookie)
	headerOnly.Header.Set("X-GateDock-Console", "ops")
	headerOnly.Header.Set("Referer", "http://example.com/ops")
	headerRR := httptest.NewRecorder()
	h.ServeHTTP(headerRR, headerOnly)
	if headerRR.Code != 200 {
		t.Fatalf("header/referer nav: %d %s", headerRR.Code, headerRR.Body.String())
	}
	_ = json.Unmarshal(headerRR.Body.Bytes(), &nav)
	sawIAM = false
	for _, it := range nav {
		if it["app_id"] == "iam" {
			sawIAM = true
		}
	}
	if !sawIAM {
		t.Fatalf("header or Referer changed console identification: %+v", nav)
	}

	tagsRR := doJSON(t, h, http.MethodGet, "/apps/inventory/api/nav-tags", cookie, "")
	if tagsRR.Code != 200 || !strings.Contains(tagsRR.Body.String(), `"ops"`) {
		t.Fatalf("nav tags: %d %s", tagsRR.Code, tagsRR.Body.String())
	}
}

func TestWebConsoleAnonymousPerConsole(t *testing.T) {
	srv, st := setupConsole(t, false)
	h := srv.Handler()
	cookie := login(t, h)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","script_module":"/apps/inventory/ui/inventory.js","allow_anonymous":true}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, browserGET("/"))
	if rr.Code != http.StatusFound {
		t.Fatalf("default Web Console still requires sign-in: %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, browserGET("/ops"))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "inventory.js") {
		t.Fatalf("anonymous /ops: %d %s", rr.Code, rr.Body.String())
	}

	me := httptest.NewRecorder()
	h.ServeHTTP(me, httptest.NewRequest(http.MethodGet, "/api/console/me?console=ops", nil))
	if me.Code != 200 {
		t.Fatalf("anonymous me on ops: %d %s", me.Code, me.Body.String())
	}

	me = httptest.NewRecorder()
	h.ServeHTTP(me, httptest.NewRequest(http.MethodGet, "/api/console/me?console=default", nil))
	if me.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous me on default: %d %s", me.Code, me.Body.String())
	}

	off := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/consoles/ops", cookie, `{"allow_anonymous":false}`)
	if off.Code != 200 {
		t.Fatalf("disable anon: %d %s", off.Code, off.Body.String())
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, browserGET("/ops"))
	if rr.Code != http.StatusFound {
		t.Fatalf("ops anonymous off: %d %s", rr.Code, rr.Body.String())
	}

	_ = st
}

func TestWebConsoleAdminAuthAndBuiltinGuards(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	user := seedLocalUser(t, st, "viewer", "viewer")
	_ = user
	viewer := loginAs(t, h, "viewer", "viewer")

	denied := doJSON(t, h, http.MethodGet, "/apps/inventory/api/consoles", viewer, "")
	if denied.Code != http.StatusForbidden {
		t.Fatalf("non-admin list: %d %s", denied.Code, denied.Body.String())
	}

	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/consoles", admin, "")
	if list.Code != 200 {
		t.Fatalf("admin list: %d %s", list.Code, list.Body.String())
	}
	var consoles []store.WebConsole
	if err := json.Unmarshal(list.Body.Bytes(), &consoles); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range consoles {
		if c.ID == store.DefaultWebConsoleID && c.Builtin && c.Prefix == "/" {
			found = true
		}
	}
	if !found {
		t.Fatalf("built-in Web Console missing: %+v", consoles)
	}

	del := doJSON(t, h, http.MethodDelete, "/apps/inventory/api/consoles/default", admin, "")
	if del.Code != http.StatusBadRequest {
		t.Fatalf("delete builtin: %d %s", del.Code, del.Body.String())
	}

	patch := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/consoles/default", admin,
		`{"display_name":"Main Console","allow_anonymous":false}`)
	if patch.Code != 200 {
		t.Fatalf("edit builtin: %d %s", patch.Code, patch.Body.String())
	}
}

func TestDefaultConsoleMountedAtPrefix(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	cookie := login(t, h)

	move := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/consoles/default", cookie, `{"prefix":"/home"}`)
	if move.Code != 200 {
		t.Fatalf("move default: %d %s", move.Code, move.Body.String())
	}
	req := httptest.NewRequest(http.MethodGet, "/home", nil)
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "console") {
		t.Fatalf("GET /home: %d %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"prefix":"/home"`) {
		t.Fatalf("prefix-aware boot missing: %s", rr.Body.String())
	}
}

func TestPrefixedConsoleAppDocumentRoutes(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	registerDemoApp(t, srv, st)
	reloadPolicy(t, srv)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"ops","display_name":"Ops Console","prefix":"/ops","script_module":"/apps/demo/ui/ops.js"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	req := browserGET("/ops/apps/demo/")
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /ops/apps/demo/: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, `"console":"ops"`) || !strings.Contains(body, `"prefix":"/ops"`) {
		t.Fatalf("prefixed document missing ops boot: %s", body)
	}
	if strings.Contains(body, "ok") && !strings.Contains(body, "window.gatedock") {
		t.Fatalf("prefixed document proxied the app: %s", body)
	}

	appReq := browserGET("/apps/demo/")
	appReq.AddCookie(cookie)
	appRR := httptest.NewRecorder()
	h.ServeHTTP(appRR, appReq)
	if appRR.Code != 200 || !strings.Contains(appRR.Body.String(), "ok") {
		t.Fatalf("canonical app document: %d %s", appRR.Code, appRR.Body.String())
	}

	anon := browserGET("/ops/apps/demo/")
	anonRR := httptest.NewRecorder()
	h.ServeHTTP(anonRR, anon)
	if anonRR.Code != http.StatusFound {
		t.Fatalf("anonymous prefixed document: %d %s", anonRR.Code, anonRR.Body.String())
	}
	if loc := anonRR.Header().Get("Location"); loc != "/login?return=%2Fops%2Fapps%2Fdemo%2F" {
		t.Fatalf("login return=%q", loc)
	}
}

func TestWebConsoleNavTagOverlapRejected(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"overlap","display_name":"Overlap","prefix":"/overlap","nav_tags_include":["ops"],"nav_tags_exclude":["ops"]}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "both") {
		t.Fatalf("overlap create: %d %s", rr.Code, rr.Body.String())
	}
	ok := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"overlap","display_name":"Overlap","prefix":"/overlap","nav_tags_include":["ops"]}`)
	if ok.Code != 200 {
		t.Fatalf("create: %d %s", ok.Code, ok.Body.String())
	}
	patch := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/consoles/overlap", cookie,
		`{"nav_tags_exclude":["ops"]}`)
	if patch.Code != http.StatusBadRequest || !strings.Contains(patch.Body.String(), "both") {
		t.Fatalf("overlap patch: %d %s", patch.Code, patch.Body.String())
	}
	excludeOnly := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/consoles/overlap", cookie,
		`{"nav_tags_include":[],"nav_tags_exclude":["self-serv"]}`)
	if excludeOnly.Code != 200 {
		t.Fatalf("exclude only: %d %s", excludeOnly.Code, excludeOnly.Body.String())
	}
	var c store.WebConsole
	if err := json.Unmarshal(excludeOnly.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	if len(c.NavTagsInclude) != 0 || len(c.NavTagsExclude) != 1 || c.NavTagsExclude[0] != "self-serv" {
		t.Fatalf("console tags include=%v exclude=%v", c.NavTagsInclude, c.NavTagsExclude)
	}
}
