package gateway_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestDownAppKeepsProxyAndDisablesNav(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	var mu sync.Mutex
	fail := false
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		down := fail
		mu.Unlock()
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			if down {
				http.Error(w, "metadata unavailable", http.StatusBadGateway)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name": "Downable",
				"navigation": []map[string]any{
					{"category": "Demo", "label": "Downable Home", "path": "/"},
				},
			})
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("live traffic"))
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"downable","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	nav := doJSON(t, h, http.MethodGet, "/api/console/nav", admin, "")
	if nav.Code != 200 {
		t.Fatalf("nav: %d %s", nav.Code, nav.Body.String())
	}
	if itemDown(t, nav.Body.Bytes(), "downable") {
		t.Fatal("healthy app nav should not be down")
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/downable/", admin, ""); rr.Code != 200 {
		t.Fatalf("proxy while healthy: %d %s", rr.Code, rr.Body.String())
	}

	mu.Lock()
	fail = true
	mu.Unlock()
	refresh := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/downable/refresh", admin, "")
	if refresh.Code != http.StatusBadGateway {
		t.Fatalf("first failed refresh: want 502, got %d %s", refresh.Code, refresh.Body.String())
	}
	nav = doJSON(t, h, http.MethodGet, "/api/console/nav", admin, "")
	if itemDown(t, nav.Body.Bytes(), "downable") {
		t.Fatal("one failed fetch should keep nav enabled")
	}

	refresh = doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/downable/refresh", admin, "")
	if refresh.Code != http.StatusBadGateway {
		t.Fatalf("second failed refresh: want 502, got %d %s", refresh.Code, refresh.Body.String())
	}
	nav = doJSON(t, h, http.MethodGet, "/api/console/nav", admin, "")
	if !itemDown(t, nav.Body.Bytes(), "downable") {
		t.Fatalf("two failed fetches should mark nav down: %s", nav.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/downable/", admin, ""); rr.Code != 200 {
		t.Fatalf("down app should still proxy: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/downable/", admin, ""); rr.Body.String() != "live traffic" {
		t.Fatalf("down app proxy body=%q", rr.Body.String())
	}

	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	if list.Code != 200 {
		t.Fatalf("list: %d %s", list.Code, list.Body.String())
	}
	if containsJSONField(list.Body.Bytes(), "stale") {
		t.Fatalf("inventory API still includes stale: %s", list.Body.String())
	}
}

func itemDown(t *testing.T, raw []byte, appID string) bool {
	t.Helper()
	var items []struct {
		AppID string `json:"app_id"`
		Down  bool   `json:"down"`
		Kind  string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatal(err)
	}
	found := false
	down := false
	for _, it := range items {
		if it.AppID == appID && it.Kind != "menu" {
			found = true
			if it.Down {
				down = true
			}
		}
	}
	if !found {
		t.Fatalf("nav missing %s: %s", appID, raw)
	}
	return down
}

func containsJSONField(raw []byte, field string) bool {
	var rows []map[string]any
	if err := json.Unmarshal(raw, &rows); err != nil {
		return false
	}
	for _, row := range rows {
		if _, ok := row[field]; ok {
			return true
		}
	}
	return false
}
