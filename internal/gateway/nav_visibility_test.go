package gateway_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNavVisibilityRequiresPathGrantAndOptionalPermission(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.5",
				"name":             "Nav App",
				"defaultUIMode":    "server-rendered",
				"navigation": []map[string]any{
					{"category": "Demo", "label": "Home", "path": "/"},
					{"category": "Demo", "label": "Reports", "path": "/reports", "requiredPermission": "/Accounting"},
					{"category": "Demo", "label": "Extensions", "path": "/ext", "requiredPermission": "/Extensions/{app-id}/*"},
				},
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"nav-vis","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create app: %d %s", create.Code, create.Body.String())
	}

	user := seedLocalUser(t, st, "nav-vis-user", "pw")
	cookie := loginAs(t, h, "nav-vis-user", "pw")

	if navHasLabel(t, h, cookie, "Home") || navHasLabel(t, h, cookie, "Reports") {
		t.Fatal("pages must stay hidden without the path grant")
	}

	grant := func(path string) {
		t.Helper()
		rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
			`{"principal_type":"user","principal_id":"`+user.ID+`","path":"`+path+`"}`)
		if rr.Code != 200 {
			t.Fatalf("grant %s: %d %s", path, rr.Code, rr.Body.String())
		}
	}

	grant("/Routes/nav-vis")
	if !navHasLabel(t, h, cookie, "Home") {
		t.Fatal("Home should appear with the page path grant")
	}
	if navHasLabel(t, h, cookie, "Reports") {
		t.Fatal("Reports needs both the page path grant and requiredPermission")
	}

	grant("/Routes/nav-vis/reports")
	if navHasLabel(t, h, cookie, "Reports") {
		t.Fatal("Reports must stay hidden with only the path grant")
	}

	grant("/Accounting")
	if !navHasLabel(t, h, cookie, "Reports") {
		t.Fatal("Reports should appear with path grant and requiredPermission")
	}

	grant("/Routes/nav-vis/ext")
	if navHasLabel(t, h, cookie, "Extensions") {
		t.Fatal("Extensions must stay hidden without /Extensions/nav-vis/*")
	}
	grant("/Extensions/nav-vis/*")
	if !navHasLabel(t, h, cookie, "Extensions") {
		t.Fatal("Extensions should appear with path grant and expanded requiredPermission")
	}

	home := doJSON(t, h, http.MethodGet, "/apps/nav-vis/", cookie, "")
	if home.Code != 200 {
		t.Fatalf("page URL is enforced by the path grant: %d %s", home.Code, home.Body.String())
	}
	reports := doJSON(t, h, http.MethodGet, "/apps/nav-vis/reports", cookie, "")
	if reports.Code != 200 {
		t.Fatalf("requiredPermission does not gate the Page URL: %d %s", reports.Code, reports.Body.String())
	}
}

func TestNavRequiredPermissionRejectsForeignRoutes(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name": "Bad Nav",
				"navigation": []map[string]any{{
					"category": "Demo", "label": "Stolen", "path": "/",
					"requiredPermission": "/Routes/other/Admin",
				}},
			})
			return
		}
		w.WriteHeader(200)
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"nav-bad","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	var app struct {
		Healthy       bool   `json:"healthy"`
		HealthMessage string `json:"health_message"`
		DiscoveryJSON string `json:"discovery_json"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &app); err != nil {
		t.Fatal(err)
	}
	if !app.Healthy || app.DiscoveryJSON != "" || !strings.Contains(app.HealthMessage, "/Routes/nav-bad/") {
		t.Fatalf("foreign /Routes requiredPermission should fail discovery: %+v", app)
	}
	if strings.Contains(create.Body.String(), `"stale"`) {
		t.Fatalf("inventory API should not include stale: %s", create.Body.String())
	}
}

func TestPathGrantDoesNotAuthorizeNamedLegacyGrant(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := startNavFixture(t, "Calc", "Calculator", "")
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"legacy-grant","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	user := seedLocalUser(t, st, "legacy-user", "pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"user","principal_id":"`+user.ID+`","path":"/Routes/legacy-grant/Calc"}`); rr.Code != 200 {
		t.Fatalf("grant: %d %s", rr.Code, rr.Body.String())
	}
	cookie := loginAs(t, h, "legacy-user", "pw")
	if navHasApp(t, h, cookie, "legacy-grant") {
		t.Fatal("named /Calc grant must not show the / page")
	}
	rr := doJSON(t, h, http.MethodGet, "/apps/legacy-grant/", cookie, "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("named grant must not authorize /apps/legacy-grant/: %d", rr.Code)
	}
}
