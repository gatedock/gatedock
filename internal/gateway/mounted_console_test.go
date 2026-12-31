package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/gateway"
	"github.com/gatedock/gatedock/internal/store"
)

func registerModeApp(t *testing.T, srv *gateway.Server, st store.Store, id, mode string, pages []map[string]any) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/.well-known/") {
			doc := map[string]any{
				"name":          id,
				"defaultUIMode": mode,
				"navigation":    pages,
				"permissions":   []map[string]string{{"path": "/Routes/{app-id}", "label": "Use"}},
			}
			if mode == "mounted" {
				doc["defaultScriptModule"] = "/ui/" + id + ".js"
			}
			_ = json.NewEncoder(w).Encode(doc)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)
	if err := st.CreateDockedApp(context.Background(), &store.DockedApp{
		ID: id, BaseURL: upstream.URL, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), id); err != nil {
		t.Fatal(err)
	}
}

func serveApp(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func assertConsoleHTML(t *testing.T, rr *httptest.ResponseRecorder, label string) {
	t.Helper()
	if rr.Code != 200 {
		t.Fatalf("%s: %d %s", label, rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "console") || !strings.Contains(body, "window.gatedock") {
		t.Fatalf("%s: expected Console HTML, got %q", label, body)
	}
	if strings.Contains(body, "ok") && !strings.Contains(body, "window.gatedock") {
		t.Fatalf("%s: proxied the app: %q", label, body)
	}
}

func assertProxied(t *testing.T, rr *httptest.ResponseRecorder, label string) {
	t.Helper()
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "ok") {
		t.Fatalf("%s: want proxied app, got %d %s", label, rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "window.gatedock") {
		t.Fatalf("%s: served Console instead of proxy: %s", label, rr.Body.String())
	}
}

func TestMountedPageNavigationBootsConsole(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	registerModeApp(t, srv, st, "calc", "mounted", []map[string]any{
		{"category": "Tools", "label": "Calculator", "path": "/"},
		{"category": "Tools", "label": "History", "path": "/history"},
	})
	reloadPolicy(t, srv)

	page := browserGET("/apps/calc/history")
	page.AddCookie(cookie)
	assertConsoleHTML(t, serveApp(t, h, page), "mounted page")

	root := browserGET("/apps/calc/")
	root.AddCookie(cookie)
	assertConsoleHTML(t, serveApp(t, h, root), "app root")

	bare := browserGET("/apps/calc")
	bare.AddCookie(cookie)
	assertConsoleHTML(t, serveApp(t, h, bare), "bare app root")

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "calc", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Path == "/apps/calc/history" && e.Outcome == "allow" && e.Status == 200 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("console boot was not audited: %+v", events)
	}
}

func TestMountedConsoleKeepsProxyingNonDocumentRequests(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	registerModeApp(t, srv, st, "calc", "mounted", []map[string]any{
		{"category": "Tools", "label": "Calculator", "path": "/"},
	})
	registerModeApp(t, srv, st, "ssr", "server-rendered", []map[string]any{
		{"category": "Tools", "label": "SSR", "path": "/"},
	})
	registerModeApp(t, srv, st, "apiapp", "api-only", []map[string]any{})
	reloadPolicy(t, srv)

	ssr := browserGET("/apps/ssr/")
	ssr.AddCookie(cookie)
	assertProxied(t, serveApp(t, h, ssr), "server-rendered page")

	iframe := browserGET("/apps/calc/")
	iframe.Header.Set("Sec-Fetch-Dest", "iframe")
	iframe.AddCookie(cookie)
	assertProxied(t, serveApp(t, h, iframe), "iframe dest")

	embedded := browserGET("/apps/calc/?embedded=1")
	embedded.AddCookie(cookie)
	assertProxied(t, serveApp(t, h, embedded), "embedded=1")

	fetch := httptest.NewRequest(http.MethodGet, "/apps/calc/", nil)
	fetch.Header.Set("Accept", "text/html")
	fetch.Header.Set("Sec-Fetch-Mode", "cors")
	fetch.Header.Set("Sec-Fetch-Dest", "empty")
	fetch.AddCookie(cookie)
	assertProxied(t, serveApp(t, h, fetch), "fetch")

	asset := httptest.NewRequest(http.MethodGet, "/apps/calc/ui/calc.js", nil)
	asset.Header.Set("Accept", "*/*")
	asset.Header.Set("Sec-Fetch-Mode", "cors")
	asset.Header.Set("Sec-Fetch-Dest", "script")
	asset.AddCookie(cookie)
	assertProxied(t, serveApp(t, h, asset), "asset")

	apiOnly := browserGET("/apps/apiapp/")
	apiOnly.AddCookie(cookie)
	assertProxied(t, serveApp(t, h, apiOnly), "api-only")

	token, _ := mintPAT(t, h, cookie, `[{"path":"/Routes/calc/*"}]`)
	bearer := browserGET("/apps/calc/")
	bearer.Header.Set("Authorization", "Bearer "+token)
	assertProxied(t, serveApp(t, h, bearer), "bearer")
}

func TestPrefixedMountedAppDocumentStillBootsConsole(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	registerModeApp(t, srv, st, "calc", "mounted", []map[string]any{
		{"category": "Tools", "label": "Calculator", "path": "/", "tags": []string{"ops"}},
	})
	reloadPolicy(t, srv)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"ops","display_name":"Ops Console","prefix":"/ops"}`)
	if create.Code != 200 {
		t.Fatalf("create console: %d %s", create.Code, create.Body.String())
	}

	req := browserGET("/ops/apps/calc/")
	req.AddCookie(cookie)
	rr := serveApp(t, h, req)
	if rr.Code != 200 {
		t.Fatalf("GET /ops/apps/calc/: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, `"console":"ops"`) || !strings.Contains(body, `"prefix":"/ops"`) {
		t.Fatalf("prefixed document missing ops boot: %s", body)
	}
	if strings.Contains(body, "ok") && !strings.Contains(body, "window.gatedock") {
		t.Fatalf("prefixed document proxied the app: %s", body)
	}
}
