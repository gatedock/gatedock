package discovery_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func TestMetadataFetchIsHealthCheckWithAntiFlapAndETag(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	var mu sync.Mutex
	fail := false
	hits := 0
	var lastIfNoneMatch string
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		down := fail
		lastIfNoneMatch = r.Header.Get("If-None-Match")
		mu.Unlock()
		if down {
			http.Error(w, "metadata unavailable", http.StatusBadGateway)
			return
		}
		if r.Header.Get("If-None-Match") == `"meta-1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"meta-1"`)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name": "Health App",
			"navigation": []map[string]any{
				{"category": "Demo", "label": "Home", "path": "/"},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	ctx := context.Background()
	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "health-app", BaseURL: srv.URL, Enabled: true, Healthy: true}); err != nil {
		t.Fatal(err)
	}
	reg := discovery.NewRegistry(st)
	if err := reg.RefreshOne(ctx, "health-app"); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetDockedApp(ctx, "health-app")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Healthy || got.HealthFailures != 0 {
		t.Fatalf("initial fetch: healthy=%v failures=%d", got.Healthy, got.HealthFailures)
	}
	if got.MetadataETag != `"meta-1"` {
		t.Fatalf("etag=%q", got.MetadataETag)
	}

	mu.Lock()
	fail = true
	mu.Unlock()
	if err := reg.RefreshOne(ctx, "health-app"); err == nil {
		t.Fatal("expected first failed fetch")
	}
	got, err = st.GetDockedApp(ctx, "health-app")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Healthy || got.HealthFailures != 1 {
		t.Fatalf("one failure should stay healthy: healthy=%v failures=%d", got.Healthy, got.HealthFailures)
	}
	if got.DiscoveryJSON == "" || !containsName(got.DiscoveryJSON, "Health App") {
		t.Fatalf("failed fetch should keep cached metadata: %s", got.DiscoveryJSON)
	}
	snap, ok := reg.Get("health-app")
	if !ok || !snap.Healthy || snap.Doc == nil || snap.Doc.Name != "Health App" {
		t.Fatalf("cache after one failure: %+v", snap)
	}

	if err := reg.RefreshOne(ctx, "health-app"); err == nil {
		t.Fatal("expected second failed fetch")
	}
	got, err = st.GetDockedApp(ctx, "health-app")
	if err != nil {
		t.Fatal(err)
	}
	if got.Healthy || got.HealthFailures != 2 {
		t.Fatalf("two consecutive failures should mark down: healthy=%v failures=%d", got.Healthy, got.HealthFailures)
	}
	snap, ok = reg.Get("health-app")
	if !ok || snap.Healthy || snap.Doc == nil || snap.Doc.Name != "Health App" {
		t.Fatalf("down cache should keep last-good metadata: %+v", snap)
	}

	mu.Lock()
	fail = false
	mu.Unlock()
	if err := reg.RefreshOne(ctx, "health-app"); err != nil {
		t.Fatal(err)
	}
	got, err = st.GetDockedApp(ctx, "health-app")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Healthy || got.HealthFailures != 0 {
		t.Fatalf("success should recover immediately: healthy=%v failures=%d", got.Healthy, got.HealthFailures)
	}

	mu.Lock()
	before := hits
	lastIfNoneMatch = ""
	mu.Unlock()
	if err := reg.RefreshOne(ctx, "health-app"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	inm := lastIfNoneMatch
	after := hits
	mu.Unlock()
	if inm != `"meta-1"` {
		t.Fatalf("If-None-Match=%q", inm)
	}
	if after != before+1 {
		t.Fatalf("expected one metadata poll, hits %d -> %d", before, after)
	}
	got, err = st.GetDockedApp(ctx, "health-app")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Healthy {
		t.Fatal("304 should count as healthy")
	}
	if !containsName(got.DiscoveryJSON, "Health App") {
		t.Fatalf("304 should reuse cached metadata: %s", got.DiscoveryJSON)
	}
	snap, ok = reg.Get("health-app")
	if !ok || !snap.Healthy || snap.Doc == nil || snap.Doc.Name != "Health App" {
		t.Fatalf("304 cache: %+v", snap)
	}
}

func TestDiscoverSendsIfNoneMatchAndAccepts304(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"wiki-1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"wiki-1"`)
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Wiki"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&discovery.Client{}).Discover(context.Background(), srv.URL, "", "wiki", `"wiki-1"`)
	if err != nil {
		t.Fatal(err)
	}
	if !res.NotModified {
		t.Fatalf("expected 304 NotModified, got %+v", res)
	}
}

func TestIgnoredHealthFieldDoesNotRejectMetadata(t *testing.T) {
	doc, err := discovery.ParseDocument([]byte(`{"name":"Legacy","health":{"path":"/healthz"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "Legacy" {
		t.Fatalf("name=%q", doc.Name)
	}
}

func containsName(raw, name string) bool {
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return false
	}
	got, _ := doc["name"].(string)
	return got == name
}
