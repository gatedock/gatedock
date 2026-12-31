package gateway_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestDisabledDockedAppIsNotContacted(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	var mu sync.Mutex
	hits := map[string]int{}
	name := "Disabled Probe"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		current := name
		mu.Unlock()
		switch r.URL.Path {
		case "/.well-known/gatedock/metadata.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":    current,
				"mcp_url": "/mcp",
			})
		case "/mcp":
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), `"method":"tools/list"`) {
				t.Errorf("mcp body=%s", body)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  map[string]any{"tools": []any{}},
			})
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("base"))
		}
	}))
	t.Cleanup(upstream.Close)

	count := func(path string) int {
		mu.Lock()
		defer mu.Unlock()
		return hits[path]
	}
	reset := func() {
		mu.Lock()
		hits = map[string]int{}
		mu.Unlock()
	}
	assertNoHits := func(when string) {
		t.Helper()
		for _, path := range []string{"/", "/.well-known/gatedock/metadata.json", "/mcp"} {
			if n := count(path); n != 0 {
				t.Fatalf("%s: %s got %d requests", when, path, n)
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if len(hits) != 0 {
			t.Fatalf("%s: unexpected requests %v", when, hits)
		}
	}

	createdOff := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"probe-off","base_url":"`+upstream.URL+`","enabled":false}`)
	if createdOff.Code != 200 {
		t.Fatalf("create disabled: %d %s", createdOff.Code, createdOff.Body.String())
	}
	assertNoHits("create disabled")

	created := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"probe-on","base_url":"`+upstream.URL+`"}`)
	if created.Code != 200 {
		t.Fatalf("create enabled: %d %s", created.Code, created.Body.String())
	}
	if count("/.well-known/gatedock/metadata.json") == 0 || count("/mcp") == 0 {
		t.Fatalf("enabled create should fetch metadata and MCP: %v", hits)
	}
	if count("/healthz") != 0 {
		t.Fatalf("enabled create should not probe a health URL: %v", hits)
	}

	disable := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/probe-on", admin, `{"enabled":false}`)
	if disable.Code != 200 {
		t.Fatalf("disable: %d %s", disable.Code, disable.Body.String())
	}
	reset()

	srv.Registry.RefreshAll(context.Background())
	assertNoHits("background RefreshAll")

	refresh := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/probe-on/refresh", admin, "")
	if refresh.Code != http.StatusConflict {
		t.Fatalf("refresh disabled: want 409, got %d %s", refresh.Code, refresh.Body.String())
	}
	if !strings.Contains(refresh.Body.String(), "enable this Docked App to refresh") {
		t.Fatalf("refresh disabled body=%q", refresh.Body.String())
	}
	assertNoHits("manual refresh")

	refreshOff := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/probe-off/refresh", admin, "")
	if refreshOff.Code != http.StatusConflict {
		t.Fatalf("refresh never-enabled: want 409, got %d %s", refreshOff.Code, refreshOff.Body.String())
	}
	assertNoHits("refresh never-enabled")

	view := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/probe-on/metadata", admin, "")
	if view.Code != 200 {
		t.Fatalf("metadata view: %d %s", view.Code, view.Body.String())
	}
	var meta struct {
		Document json.RawMessage `json:"document"`
	}
	if err := json.Unmarshal(view.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(meta.Document), "Disabled Probe") {
		t.Fatalf("disabled view should keep last document: %s", meta.Document)
	}
	assertNoHits("view metadata")

	mu.Lock()
	name = "Reenabled Probe"
	mu.Unlock()
	enable := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/probe-on", admin, `{"enabled":true}`)
	if enable.Code != 200 {
		t.Fatalf("enable: %d %s", enable.Code, enable.Body.String())
	}
	if count("/.well-known/gatedock/metadata.json") == 0 || count("/mcp") == 0 {
		t.Fatalf("re-enable should refresh immediately: %v", hits)
	}
	if count("/healthz") != 0 {
		t.Fatalf("re-enable should not probe a health URL: %v", hits)
	}
	got, err := srv.Store.GetDockedApp(context.Background(), "probe-on")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.DiscoveryJSON, "Reenabled Probe") {
		t.Fatalf("re-enable did not store fresh metadata: %s", got.DiscoveryJSON)
	}
	if !got.Enabled {
		t.Fatal("app should be enabled after PATCH")
	}
}

func TestRefreshMissingAppStill404(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	missing := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/no-such-app/refresh", admin, "")
	if missing.Code != 404 {
		t.Fatalf("missing refresh: want 404, got %d %s", missing.Code, missing.Body.String())
	}
}

func TestDisabledRefreshDoesNotAudit(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := startNavFixture(t, "Calc", "Calculator", "")
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"calc-off-refresh","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/calc-off-refresh", admin, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable: %d %s", rr.Code, rr.Body.String())
	}
	refresh := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/calc-off-refresh/refresh", admin, "")
	if refresh.Code != http.StatusConflict {
		t.Fatalf("refresh: want 409, got %d %s", refresh.Code, refresh.Body.String())
	}
	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "inventory", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.Path == "app.refresh" && strings.Contains(e.AuditNote, "calc-off-refresh") {
			t.Fatalf("disabled refresh should not audit: %+v", e)
		}
	}
}
