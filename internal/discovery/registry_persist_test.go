package discovery_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func TestRefreshPersistsMetadataInventory(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>ipam</html>"))
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"ipam-1"`)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":                "IPAM",
			"version":             "1.2.0",
			"defaultUIMode":       "mounted",
			"defaultScriptModule": "/ui/ipam.js",
			"provides":            []string{"ipam.allocate"},
			"requires":            []any{map[string]any{"capability": "dns.lookup", "optional": true}},
			"packages":            map[string]string{"go": "1.23.0"},
			"navigation": []map[string]any{
				{"category": "Networking", "label": "IP Networks", "path": "/networks", "uiMode": "mounted"},
			},
			"nav":    []map[string]any{{"category": "Networking", "label": "Alias", "path": "/alias"}},
			"uiMode": "server-rendered",
			"permissions": []map[string]string{
				{"path": "/Routes/{app-id}/Networks", "label": "IP Networks"},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	ctx := context.Background()
	if err := st.CreateDockedApp(ctx, &store.DockedApp{
		ID: "ipam", BaseURL: srv.URL, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	reg := discovery.NewRegistry(st)
	if err := reg.RefreshOne(ctx, "ipam"); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetDockedApp(ctx, "ipam")
	if err != nil {
		t.Fatal(err)
	}
	if got.AppVersion != "1.2.0" || got.DefaultUIMode != "mounted" {
		t.Fatalf("inventory columns: %+v", got)
	}
	if got.ProvidesJSON != `["ipam.allocate"]` {
		t.Fatalf("provides=%s", got.ProvidesJSON)
	}
	if got.HealthURL == "" || got.HealthURL != srv.URL+"/.well-known/gatedock/metadata.json" {
		t.Fatalf("health_url=%q", got.HealthURL)
	}
	if !got.Healthy {
		t.Fatalf("expected healthy default metadata check, msg=%s", got.HealthMessage)
	}
	if got.MetadataETag != `"ipam-1"` {
		t.Fatalf("metadata_etag=%q", got.MetadataETag)
	}
	var stored map[string]any
	if err := json.Unmarshal([]byte(got.DiscoveryJSON), &stored); err != nil {
		t.Fatal(err)
	}
	if stored["defaultUIMode"] != "mounted" {
		t.Fatalf("stored defaultUIMode=%v", stored["defaultUIMode"])
	}
	if stored["defaultScriptModule"] != "/ui/ipam.js" {
		t.Fatalf("stored defaultScriptModule=%v", stored["defaultScriptModule"])
	}
	if _, ok := stored["scriptModule"]; ok {
		t.Fatalf("stored metadata still has top-level scriptModule: %s", got.DiscoveryJSON)
	}
	if _, ok := stored["nav"]; ok {
		t.Fatalf("stored metadata still has nav: %s", got.DiscoveryJSON)
	}
	if _, ok := stored["uiMode"]; ok {
		t.Fatalf("stored metadata still has top-level uiMode: %s", got.DiscoveryJSON)
	}
	nav, _ := stored["navigation"].([]any)
	if len(nav) != 1 {
		t.Fatalf("stored navigation=%v", stored["navigation"])
	}
	page, _ := nav[0].(map[string]any)
	if page["uiMode"] != "mounted" || page["label"] != "IP Networks" {
		t.Fatalf("stored page=%v", page)
	}
	var pkgs []discovery.Package
	if err := json.Unmarshal([]byte(got.PackagesJSON), &pkgs); err != nil || len(pkgs) != 1 || pkgs[0].Name != "go" {
		t.Fatalf("packages=%s err=%v", got.PackagesJSON, err)
	}
}
