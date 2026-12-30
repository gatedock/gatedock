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
		`{"id":"bad","display_name":"Bad","prefix":"/api","entrypoint":"/apps/inventory/ui/inventory.js"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("reserved prefix: %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", c,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","entrypoint":"https://evil.example/x.js"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("absolute entrypoint: %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", c,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","entrypoint":"/apps/inventory/ui/inventory.js"}`)
	if rr.Code != 200 {
		t.Fatalf("create ops: %d %s", rr.Code, rr.Body.String())
	}

	rr = doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", c,
		`{"id":"ops2","display_name":"Ops 2","prefix":"/ops/night","entrypoint":"/apps/inventory/ui/inventory.js"}`)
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
		`{"id":"ops","display_name":"Ops Console","prefix":"/ops","entrypoint":"/apps/demo/ui/ops.js","css":"/apps/demo/ui/ops.css","nav_app_ids":["demo"]}`)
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
		t.Fatalf("bootstrap missing css: %s", body)
	}
	if !strings.Contains(body, `"id":"ops"`) || !strings.Contains(body, `"prefix":"/ops"`) {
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
	sawDemo, sawIAM := false, false
	for _, it := range nav {
		if it["app_id"] == "demo" {
			sawDemo = true
		}
		if it["app_id"] == "iam" {
			sawIAM = true
		}
	}
	if !sawDemo {
		t.Fatalf("scoped nav missing demo: %+v", nav)
	}
	if sawIAM {
		t.Fatalf("scoped nav leaked iam: %+v", nav)
	}

	rootNav := doJSON(t, h, http.MethodGet, "/api/console/nav?console=default", cookie, "")
	_ = json.Unmarshal(rootNav.Body.Bytes(), &nav)
	sawIAM = false
	for _, it := range nav {
		if it["app_id"] == "iam" {
			sawIAM = true
		}
	}
	if !sawIAM {
		t.Fatalf("default console nav missing iam: %+v", nav)
	}
}

func TestWebConsoleAnonymousPerConsole(t *testing.T) {
	srv, st := setupConsole(t, false)
	h := srv.Handler()
	cookie := login(t, h)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","entrypoint":"/apps/inventory/ui/inventory.js","allow_anonymous":true}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, browserGET("/"))
	if rr.Code != http.StatusFound {
		t.Fatalf("default console still requires sign-in: %d %s", rr.Code, rr.Body.String())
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
		t.Fatalf("built-in console missing: %+v", consoles)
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
