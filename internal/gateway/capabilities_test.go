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
)

func TestCapabilityLookupAndMetadataScanPermission(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	store := metadataServer(t, map[string]any{
		"name":     "Object Store",
		"provides": []any{map[string]any{"type": "object-store", "metadata": map[string]any{"region": "east"}}},
	})
	files := metadataServer(t, map[string]any{
		"name":     "Files",
		"requires": []string{"object-store"},
	})

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store","base_url":"`+store.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create store: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create files: %d %s", rr.Code, rr.Body.String())
	}

	lookup := doJSON(t, h, http.MethodGet, "/api/capabilities/object-store", admin, "")
	if lookup.Code != 200 {
		t.Fatalf("lookup: %d %s", lookup.Code, lookup.Body.String())
	}
	var found struct {
		Type      string `json:"type"`
		Providers []struct {
			ID       string         `json:"id"`
			Healthy  bool           `json:"healthy"`
			Metadata map[string]any `json:"metadata"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(lookup.Body.Bytes(), &found); err != nil {
		t.Fatal(err)
	}
	if len(found.Providers) != 1 || found.Providers[0].ID != "store" || !found.Providers[0].Healthy || found.Providers[0].Metadata["region"] != "east" {
		t.Fatalf("lookup body=%s", lookup.Body.String())
	}

	deniedUser := seedLocalUser(t, st, "scanner-no", "scanner-no-pw")
	grantPaths(t, st, deniedUser.ID, "/Routes/inventory/*")
	reloadPolicy(t, srv)
	denied := loginAs(t, h, "scanner-no", "scanner-no-pw")
	scanDenied := doJSON(t, h, http.MethodGet, "/api/metadata", denied, "")
	if scanDenied.Code != http.StatusForbidden {
		t.Fatalf("scan without permission: %d %s", scanDenied.Code, scanDenied.Body.String())
	}

	reader := seedLocalUser(t, st, "scanner-yes", "scanner-yes-pw")
	grantPaths(t, st, reader.ID, gateway.PermMetadataRead)
	reloadPolicy(t, srv)
	okCookie := loginAs(t, h, "scanner-yes", "scanner-yes-pw")
	scan := doJSON(t, h, http.MethodGet, "/api/metadata?type=object-store", okCookie, "")
	if scan.Code != 200 {
		t.Fatalf("scan: %d %s", scan.Code, scan.Body.String())
	}
	var payload struct {
		Apps []struct {
			ID       string `json:"id"`
			Provides []any  `json:"provides"`
			Requires []any  `json:"requires"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(scan.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, app := range payload.Apps {
		ids[app.ID] = true
	}
	if !ids["store"] || !ids["files"] {
		t.Fatalf("filtered scan=%s", scan.Body.String())
	}

	catalog := doJSON(t, h, http.MethodGet, "/apps/iam/api/permissions", admin, "")
	if catalog.Code != 200 {
		t.Fatalf("catalog: %d %s", catalog.Code, catalog.Body.String())
	}
	if !containsJSONPath(catalog.Body.Bytes(), gateway.PermMetadataRead) {
		t.Fatalf("permission picker missing %s: %s", gateway.PermMetadataRead, catalog.Body.String())
	}
}

func TestMultipleProvidersLookupAndDependents(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	a := metadataServer(t, map[string]any{"name": "Store A", "provides": []any{map[string]any{"type": "object-store", "metadata": map[string]any{"region": "east"}}}})
	b := metadataServer(t, map[string]any{"name": "Store B", "provides": []any{map[string]any{"type": "object-store", "metadata": map[string]any{"region": "west"}}}})
	files := metadataServer(t, map[string]any{"name": "Files", "requires": []string{"object-store"}})
	ctxA := metadataServer(t, map[string]any{"name": "Context A", "provides": []string{"user-context"}})
	ctxB := metadataServer(t, map[string]any{"name": "Context B", "provides": []string{"user-context"}})

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store-a","base_url":"`+a.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create a: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create files: %d %s", rr.Code, rr.Body.String())
	}
	second := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store-b","base_url":"`+b.URL+`"}`)
	if second.Code != 200 {
		t.Fatalf("second shared provider: %d %s", second.Code, second.Body.String())
	}
	var created struct {
		ID       string `json:"id"`
		Warnings []struct {
			Type      string   `json:"type"`
			Providers []string `json:"providers"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "store-b" || len(created.Warnings) != 1 || created.Warnings[0].Type != "object-store" || len(created.Warnings[0].Providers) != 1 || created.Warnings[0].Providers[0] != "store-a" {
		t.Fatalf("second provider warnings=%s", second.Body.String())
	}

	lookup := doJSON(t, h, http.MethodGet, "/api/capabilities/object-store", admin, "")
	if lookup.Code != 200 {
		t.Fatalf("lookup: %d %s", lookup.Code, lookup.Body.String())
	}
	var found struct {
		Providers []struct {
			ID       string         `json:"id"`
			Healthy  bool           `json:"healthy"`
			Metadata map[string]any `json:"metadata"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(lookup.Body.Bytes(), &found); err != nil {
		t.Fatal(err)
	}
	if len(found.Providers) != 2 || found.Providers[0].ID != "store-a" || found.Providers[1].ID != "store-b" {
		t.Fatalf("lookup body=%s", lookup.Body.String())
	}
	if found.Providers[0].Metadata["region"] != "east" || found.Providers[1].Metadata["region"] != "west" || !found.Providers[0].Healthy || !found.Providers[1].Healthy {
		t.Fatalf("lookup metadata=%s", lookup.Body.String())
	}

	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	if list.Code != 200 {
		t.Fatalf("list: %d %s", list.Code, list.Body.String())
	}
	var apps []struct {
		ID                     string   `json:"id"`
		Dependents             []string `json:"dependents"`
		LastProviderDependents []string `json:"last_provider_dependents"`
		Enabled                bool     `json:"enabled"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &apps); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, app := range apps {
		if app.ID == "store-a" || app.ID == "store-b" {
			seen[app.ID] = true
			if len(app.Dependents) != 1 || app.Dependents[0] != "files" {
				t.Fatalf("%s dependents=%v", app.ID, app.Dependents)
			}
			if len(app.LastProviderDependents) != 0 {
				t.Fatalf("%s should not be the last healthy provider: %v", app.ID, app.LastProviderDependents)
			}
		}
	}
	if !seen["store-a"] || !seen["store-b"] {
		t.Fatal("both providers missing from inventory")
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"context-a","base_url":"`+ctxA.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create context a: %d %s", rr.Code, rr.Body.String())
	}
	secondContext := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"context-b","base_url":"`+ctxB.URL+`"}`)
	if secondContext.Code != 200 {
		t.Fatalf("second user-context provider: %d %s", secondContext.Code, secondContext.Body.String())
	}
	lookup = doJSON(t, h, http.MethodGet, "/api/capabilities/user-context", admin, "")
	if lookup.Code != 200 {
		t.Fatalf("user-context lookup: %d %s", lookup.Code, lookup.Body.String())
	}
	if err := json.Unmarshal(lookup.Body.Bytes(), &found); err != nil {
		t.Fatal(err)
	}
	if len(found.Providers) != 2 || found.Providers[0].ID != "context-a" || found.Providers[1].ID != "context-b" {
		t.Fatalf("user-context lookup body=%s", lookup.Body.String())
	}
}

func TestEnableReturnsOverlapWarnings(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	a := metadataServer(t, map[string]any{"name": "Store A", "provides": []string{"object-store"}})
	b := metadataServer(t, map[string]any{"name": "Store B", "provides": []string{"object-store"}})
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store-a","base_url":"`+a.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create a: %d %s", rr.Code, rr.Body.String())
	}
	createdOff := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store-b","base_url":"`+b.URL+`","enabled":false}`)
	if createdOff.Code != 200 {
		t.Fatalf("create disabled b: %d %s", createdOff.Code, createdOff.Body.String())
	}
	var disabled struct {
		Warnings []any `json:"warnings"`
	}
	if err := json.Unmarshal(createdOff.Body.Bytes(), &disabled); err != nil {
		t.Fatal(err)
	}
	if len(disabled.Warnings) != 0 {
		t.Fatalf("disabled dock should not warn: %s", createdOff.Body.String())
	}

	preview := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps/preview", admin, `{"id":"store-b","enabled":true}`)
	if preview.Code != 200 {
		t.Fatalf("preview: %d %s", preview.Code, preview.Body.String())
	}
	var previewBody struct {
		Warnings []struct {
			Type      string   `json:"type"`
			Providers []string `json:"providers"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &previewBody); err != nil {
		t.Fatal(err)
	}
	if len(previewBody.Warnings) != 1 || previewBody.Warnings[0].Type != "object-store" || previewBody.Warnings[0].Providers[0] != "store-a" {
		t.Fatalf("preview warnings=%s", preview.Body.String())
	}
	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/store-b", admin, "")
	var still struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &still); err != nil {
		t.Fatal(err)
	}
	if still.Enabled {
		t.Fatal("preview enabled the app")
	}

	enable := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/store-b", admin, `{"enabled":true}`)
	if enable.Code != 200 {
		t.Fatalf("enable: %d %s", enable.Code, enable.Body.String())
	}
	var enabled struct {
		Enabled  bool `json:"enabled"`
		Warnings []struct {
			Type      string   `json:"type"`
			Providers []string `json:"providers"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal(enable.Body.Bytes(), &enabled); err != nil {
		t.Fatal(err)
	}
	if !enabled.Enabled || len(enabled.Warnings) != 1 || enabled.Warnings[0].Type != "object-store" || enabled.Warnings[0].Providers[0] != "store-a" {
		t.Fatalf("enable warnings=%s", enable.Body.String())
	}
}

func TestDockAndEnableBlockedWhenHardRequireUnmet(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	files := metadataServer(t, map[string]any{"name": "Files", "requires": []string{"object-store"}})
	blocked := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`"}`)
	if blocked.Code != http.StatusConflict {
		t.Fatalf("dock without provider: %d %s", blocked.Code, blocked.Body.String())
	}
	if !strings.Contains(blocked.Body.String(), "object-store") {
		t.Fatalf("dock error=%s", blocked.Body.String())
	}
	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	if strings.Contains(list.Body.String(), `"id":"files"`) {
		t.Fatalf("blocked dock stayed registered: %s", list.Body.String())
	}

	createdOff := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`","enabled":false}`)
	if createdOff.Code != 200 {
		t.Fatalf("create disabled: %d %s", createdOff.Code, createdOff.Body.String())
	}
	enable := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/files", admin, `{"enabled":true}`)
	if enable.Code != http.StatusConflict {
		t.Fatalf("enable without provider: %d %s", enable.Code, enable.Body.String())
	}
	got := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/files", admin, "")
	var app struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(got.Body.Bytes(), &app); err != nil {
		t.Fatal(err)
	}
	if app.Enabled {
		t.Fatal("enable with unmet hard require left the app enabled")
	}

	store := metadataServer(t, map[string]any{"name": "Object Store", "provides": []string{"object-store"}})
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store","base_url":"`+store.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create store: %d %s", rr.Code, rr.Body.String())
	}
	enableOK := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/files", admin, `{"enabled":true}`)
	if enableOK.Code != 200 {
		t.Fatalf("enable after provider: %d %s", enableOK.Code, enableOK.Body.String())
	}
}

func TestDockAndEnableBlockedWhenProviderDisabledOrUnhealthy(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	var mu sync.Mutex
	storeDown := false
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		down := storeDown
		mu.Unlock()
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			if down {
				http.Error(w, "down", http.StatusBadGateway)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Object Store", "provides": []string{"object-store"}})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(store.Close)
	files := metadataServer(t, map[string]any{"name": "Files", "requires": []string{"object-store"}})

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store","base_url":"`+store.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create store: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/store", admin, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable store: %d %s", rr.Code, rr.Body.String())
	}

	blockedDisabled := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`"}`)
	if blockedDisabled.Code != http.StatusConflict {
		t.Fatalf("dock with disabled provider: %d %s", blockedDisabled.Code, blockedDisabled.Body.String())
	}
	if !strings.Contains(blockedDisabled.Body.String(), "no enabled provider") {
		t.Fatalf("disabled dock error=%s", blockedDisabled.Body.String())
	}
	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	if strings.Contains(list.Body.String(), `"id":"files"`) {
		t.Fatalf("blocked dock stayed registered: %s", list.Body.String())
	}

	createdOff := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`","enabled":false}`)
	if createdOff.Code != 200 {
		t.Fatalf("create disabled files: %d %s", createdOff.Code, createdOff.Body.String())
	}
	enableDisabled := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/files", admin, `{"enabled":true}`)
	if enableDisabled.Code != http.StatusConflict {
		t.Fatalf("enable with disabled provider: %d %s", enableDisabled.Code, enableDisabled.Body.String())
	}
	got := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/files", admin, "")
	var filesApp struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(got.Body.Bytes(), &filesApp); err != nil {
		t.Fatal(err)
	}
	if filesApp.Enabled {
		t.Fatal("enable with disabled provider left files enabled")
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/inventory/api/apps/files", admin, ""); rr.Code != 200 {
		t.Fatalf("delete files: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/store", admin, `{"enabled":true}`); rr.Code != 200 {
		t.Fatalf("re-enable store: %d %s", rr.Code, rr.Body.String())
	}
	mu.Lock()
	storeDown = true
	mu.Unlock()
	_ = srv.Registry.RefreshOne(context.Background(), "store")
	_ = srv.Registry.RefreshOne(context.Background(), "store")

	blockedDown := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`"}`)
	if blockedDown.Code != http.StatusConflict {
		t.Fatalf("dock with unhealthy provider: %d %s", blockedDown.Code, blockedDown.Body.String())
	}
	if !strings.Contains(blockedDown.Body.String(), "no healthy provider") {
		t.Fatalf("unhealthy dock error=%s", blockedDown.Body.String())
	}
	list = doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	if strings.Contains(list.Body.String(), `"id":"files"`) {
		t.Fatalf("blocked unhealthy dock stayed registered: %s", list.Body.String())
	}
}

func TestDependentStaysUpWhileAnotherHealthyProviderRemains(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	var mu sync.Mutex
	aDown, bDown := false, false
	store := func(name string, down *bool) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			isDown := *down
			mu.Unlock()
			if r.URL.Path == "/.well-known/gatedock/metadata.json" {
				if isDown {
					http.Error(w, "down", http.StatusBadGateway)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"name": name, "provides": []string{"object-store"}})
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
	}
	a := store("Store A", &aDown)
	b := store("Store B", &bDown)
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	files := metadataServer(t, map[string]any{
		"name":          "Files",
		"defaultUIMode": "api-only",
		"requires":      []string{"object-store"},
		"permissions":   []string{"/Routes/{app-id}"},
	})

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store-a","base_url":"`+a.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create a: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store-b","base_url":"`+b.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create b: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create files: %d %s", rr.Code, rr.Body.String())
	}

	user := seedLocalUser(t, st, "files-multi", "files-multi-pw")
	grantPaths(t, st, user.ID, "/Routes/files/*")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "files-multi", "files-multi-pw")

	mu.Lock()
	aDown = true
	mu.Unlock()
	_ = srv.Registry.RefreshOne(context.Background(), "store-a")
	_ = srv.Registry.RefreshOne(context.Background(), "store-a")
	stillUp := doJSON(t, h, http.MethodGet, "/apps/files/", cookie, "")
	if stillUp.Code != 200 {
		t.Fatalf("files while store-b remains: %d %s", stillUp.Code, stillUp.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/store-b", admin, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable store-b: %d %s", rr.Code, rr.Body.String())
	}
	degraded := doJSON(t, h, http.MethodGet, "/apps/files/", cookie, "")
	if degraded.Code != http.StatusServiceUnavailable {
		t.Fatalf("files after last provider gone: %d %s", degraded.Code, degraded.Body.String())
	}

	mu.Lock()
	aDown = false
	mu.Unlock()
	if err := srv.Registry.RefreshOne(context.Background(), "store-a"); err != nil {
		t.Fatal(err)
	}
	recovered := doJSON(t, h, http.MethodGet, "/apps/files/", cookie, "")
	if recovered.Code != 200 {
		t.Fatalf("files after store-a recovered: %d %s", recovered.Code, recovered.Body.String())
	}

	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	var apps []struct {
		ID                     string   `json:"id"`
		LastProviderDependents []string `json:"last_provider_dependents"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &apps); err != nil {
		t.Fatal(err)
	}
	for _, app := range apps {
		if app.ID == "store-a" && (len(app.LastProviderDependents) != 1 || app.LastProviderDependents[0] != "files") {
			t.Fatalf("store-a last provider dependents=%v", app.LastProviderDependents)
		}
	}
}

func TestDegradedRoutesReturn503AndRecover(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	var mu sync.Mutex
	storeDown := false
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		down := storeDown
		mu.Unlock()
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			if down {
				http.Error(w, "down", http.StatusBadGateway)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Object Store", "provides": []string{"object-store"}})
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("store"))
	}))
	t.Cleanup(store.Close)
	files := metadataServer(t, map[string]any{
		"name":          "Files",
		"defaultUIMode": "api-only",
		"requires":      []string{"object-store"},
		"permissions":   []string{"/Routes/{app-id}"},
	})

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"store","base_url":"`+store.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create store: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"files","base_url":"`+files.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create files: %d %s", rr.Code, rr.Body.String())
	}

	user := seedLocalUser(t, st, "files-user", "files-user-pw")
	grantPaths(t, st, user.ID, "/Routes/files/*")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "files-user", "files-user-pw")

	ok := doJSON(t, h, http.MethodGet, "/apps/files/", cookie, "")
	if ok.Code != 200 {
		t.Fatalf("healthy files: %d %s", ok.Code, ok.Body.String())
	}

	mu.Lock()
	storeDown = true
	mu.Unlock()
	_ = srv.Registry.RefreshOne(context.Background(), "store")
	_ = srv.Registry.RefreshOne(context.Background(), "store")

	degraded := doJSON(t, h, http.MethodGet, "/apps/files/", cookie, "")
	if degraded.Code != http.StatusServiceUnavailable {
		t.Fatalf("degraded files: %d %s", degraded.Code, degraded.Body.String())
	}

	list := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	var apps []struct {
		ID             string `json:"id"`
		Degraded       bool   `json:"degraded"`
		DegradedReason string `json:"degraded_reason"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &apps); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, app := range apps {
		if app.ID == "files" {
			found = true
			if !app.Degraded || app.DegradedReason == "" {
				t.Fatalf("files inventory=%+v", app)
			}
		}
	}
	if !found {
		t.Fatal("files missing")
	}

	mu.Lock()
	storeDown = false
	mu.Unlock()
	if err := srv.Registry.RefreshOne(context.Background(), "store"); err != nil {
		t.Fatal(err)
	}
	recovered := doJSON(t, h, http.MethodGet, "/apps/files/", cookie, "")
	if recovered.Code != 200 {
		t.Fatalf("recovered files: %d %s", recovered.Code, recovered.Body.String())
	}

	stayEnabled := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/files", admin, `{"enabled":true}`)
	if stayEnabled.Code != 200 {
		t.Fatalf("already enabled files: %d %s", stayEnabled.Code, stayEnabled.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/store", admin, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable store: %d %s", rr.Code, rr.Body.String())
	}
	disabledProvider := doJSON(t, h, http.MethodGet, "/apps/files/", cookie, "")
	if disabledProvider.Code != http.StatusServiceUnavailable {
		t.Fatalf("files after provider disable: %d %s", disabledProvider.Code, disabledProvider.Body.String())
	}
	list = doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps", admin, "")
	if err := json.Unmarshal(list.Body.Bytes(), &apps); err != nil {
		t.Fatal(err)
	}
	found = false
	for _, app := range apps {
		if app.ID == "files" {
			found = true
			if !app.Degraded || app.DegradedReason == "" {
				t.Fatalf("files after disable inventory=%+v", app)
			}
		}
	}
	if !found {
		t.Fatal("already-docked files missing after provider disable")
	}
}

func metadataServer(t *testing.T, doc map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(doc)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func containsJSONPath(raw []byte, path string) bool {
	var catalog struct {
		Permissions []iam.AssignablePermission `json:"permissions"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		return false
	}
	for _, p := range catalog.Permissions {
		if p.Path == path {
			return true
		}
	}
	return false
}
