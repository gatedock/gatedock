package discovery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestResolveDiscoveryURLRelativeAndLeadingSlash(t *testing.T) {
	manifest := "https://www.example.com/my_app/.well-known/gatedock/metadata.json"
	base := "https://www.example.com/my_app"

	got, err := ResolveDiscoveryURL(manifest, base, "nav.json")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://www.example.com/my_app/.well-known/gatedock/nav.json" {
		t.Fatalf("relative: %s", got)
	}

	got, err = ResolveDiscoveryURL(manifest, base, "/api/permissions.php")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://www.example.com/my_app/api/permissions.php" {
		t.Fatalf("leading slash: %s", got)
	}
}

func TestResolveDiscoveryURLRejectsCrossOrigin(t *testing.T) {
	manifest := "https://www.example.com/my_app/.well-known/gatedock/metadata.json"
	base := "https://www.example.com/my_app"
	for _, ref := range []string{
		"https://evil.example/nav.json",
		"http://www.example.com/my_app/nav.json",
		"//evil.example/nav.json",
		"file:///etc/passwd",
	} {
		if _, err := ResolveDiscoveryURL(manifest, base, ref); err == nil {
			t.Fatalf("expected reject for %q", ref)
		}
	}
}

func TestSplitRegisteredURLMetadataSuffix(t *testing.T) {
	base, direct := SplitRegisteredURL("https://www.example.com/my_app/.well-known/gatedock/metadata.json")
	if base != "https://www.example.com/my_app" {
		t.Fatalf("base=%q", base)
	}
	if direct != "https://www.example.com/my_app/.well-known/gatedock/metadata.json" {
		t.Fatalf("direct=%q", direct)
	}
}

func TestDiscoverDirectManifestURL(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Direct"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL+"/manifest.json", "", "", "direct")
	if err != nil {
		t.Fatal(err)
	}
	if res.Doc.Name != "Direct" {
		t.Fatalf("name=%q", res.Doc.Name)
	}
	if res.ManifestURL != srv.URL+"/manifest.json" {
		t.Fatalf("manifest=%q", res.ManifestURL)
	}
}

func TestDiscoverAutoWellKnownMetadata(t *testing.T) {
	var hits []string
	var mu sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits = append(hits, r.URL.Path)
		mu.Unlock()
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>app</html>"))
			return
		}
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Wiki"})
			return
		}
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "", "wiki")
	if err != nil {
		t.Fatal(err)
	}
	if res.Doc.Name != "Wiki" {
		t.Fatalf("name=%q", res.Doc.Name)
	}
	if !strings.HasSuffix(res.ManifestURL, WellKnownMetadataPath) {
		t.Fatalf("manifest=%q", res.ManifestURL)
	}
	if res.HealthURL != res.ManifestURL {
		t.Fatalf("default health URL=%q want %q", res.HealthURL, res.ManifestURL)
	}
}

func TestDiscoverMinimalDefaultsAndNoProbe(t *testing.T) {
	var hits []string
	var mu sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits = append(hits, r.URL.Path)
		mu.Unlock()
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Foo"})
			return
		}
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "", "foo")
	if err != nil {
		t.Fatal(err)
	}
	doc := res.Doc
	if doc.DefaultUIMode != UIModeServerRendered {
		t.Fatalf("defaultUIMode=%q", doc.DefaultUIMode)
	}
	if len(doc.Navigation) != 0 {
		t.Fatalf("navigation=%v", doc.Navigation)
	}
	if len(doc.Roles) != 0 {
		t.Fatalf("roles=%v", doc.Roles)
	}
	if len(doc.OpenAPI) != 0 {
		t.Fatalf("openapi=%s", doc.OpenAPI)
	}
	if len(doc.Permissions) != 1 || doc.Permissions[0].Path != "/Routes/foo/*" {
		t.Fatalf("permissions=%v", doc.Permissions)
	}
	if len(doc.Routes) != 1 || doc.Routes[0].Path != "/*" {
		t.Fatalf("routes=%v", doc.Routes)
	}
	if doc.Routes[0].Requires == nil || *doc.Routes[0].Requires != "/Routes/foo/*" {
		t.Fatalf("route requires=%v", doc.Routes[0].Requires)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range hits {
		if strings.Contains(p, "nav.json") || strings.Contains(p, "permissions") || strings.Contains(p, "roles") || strings.Contains(p, "openapi") {
			t.Fatalf("speculative probe of %s; hits=%v", p, hits)
		}
	}
}

func TestDiscoverHybridInlineAndPath(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":        "Hybrid",
			"navigation":  "nav.json",
			"permissions": "/api/permissions.php",
			"roles": []map[string]any{
				{"slug": "viewer", "name": "Viewer", "permissions": []string{"/Routes/{app-id}/View"}},
			},
			"openapi":       map[string]any{"openapi": "3.0.3", "info": map[string]any{"title": "H", "version": "1"}, "paths": map[string]any{}},
			"health":        "/healthz",
			"version":       "1.2.3",
			"defaultUIMode": "server-rendered",
			"provides":      []string{"demo.cap"},
			"requires":      []any{"other-app"},
			"packages":      map[string]string{"php": "8.3.12"},
		})
	})
	mux.HandleFunc("/.well-known/gatedock/nav.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"category": "Demo", "label": "Home", "path": "/", "requiredPermission": "/Routes/{app-id}/View"},
		})
	})
	mux.HandleFunc("/api/permissions.php", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]string{
			{"path": "/Routes/{app-id}/View", "label": "View"},
		})
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "", "hyb")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Doc.Navigation) != 1 || res.Doc.Navigation[0].RequiredPermission != "/Routes/hyb/View" {
		t.Fatalf("nav=%+v", res.Doc.Navigation)
	}
	if len(res.Doc.Permissions) != 1 || res.Doc.Permissions[0].Path != "/Routes/hyb/View" {
		t.Fatalf("perms=%+v", res.Doc.Permissions)
	}
	if len(res.Doc.Roles) != 1 || res.Doc.Roles[0].Permissions[0] != "/Routes/hyb/View" {
		t.Fatalf("roles=%+v", res.Doc.Roles)
	}
	if len(res.Doc.OpenAPI) == 0 {
		t.Fatal("expected inline openapi")
	}
	if res.Doc.Health != "/healthz" || !strings.HasSuffix(res.HealthURL, "/healthz") {
		t.Fatalf("health=%q url=%q", res.Doc.Health, res.HealthURL)
	}
	if res.Doc.Version != "1.2.3" || len(res.Doc.Packages) != 1 || res.Doc.Packages[0].Name != "php" {
		t.Fatalf("inventory fields: %+v", res.Doc)
	}
}

func TestDiscoverHybridPathOpenAPIAndRoles(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":        "Paths",
			"navigation":  []any{},
			"permissions": []map[string]string{{"path": "/Routes/{app-id}/App", "label": "App"}},
			"roles":       "roles.json",
			"openapi":     "openapi.json",
		})
	})
	mux.HandleFunc("/.well-known/gatedock/roles.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"roles": []map[string]any{
				{"slug": "admin", "name": "Admin", "permissions": []string{"/Routes/{app-id}/App"}},
			},
		})
	})
	mux.HandleFunc("/.well-known/gatedock/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"openapi": "3.0.3", "paths": map[string]any{}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "", "paths")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Doc.Roles) != 1 || res.Doc.Roles[0].Slug != "admin" {
		t.Fatalf("roles=%+v", res.Doc.Roles)
	}
	if len(res.OpenAPI) == 0 {
		t.Fatal("expected fetched openapi")
	}
}

func TestDiscoverRejectsCrossOriginHybridPath(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":       "Bad",
			"navigation": "https://evil.example/nav.json",
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	_, err := (&Client{}).Discover(context.Background(), srv.URL, "", "", "bad")
	if err == nil || !strings.Contains(err.Error(), "outside the Docked App origin") {
		t.Fatalf("expected cross-origin rejection, got %v", err)
	}
}

func TestParseMetadataMalformedHybridKeys(t *testing.T) {
	cases := []string{
		`{"name":"x","navigation":1}`,
		`{"name":"x","permissions":true}`,
		`{"name":"x","roles":{}}`,
		`{"name":"x","openapi":[]}`,
		`{"name":"x","health":{"path":"/healthz"}}`,
		`{"name":"x","packages":"php"}`,
	}
	for _, c := range cases {
		if _, err := ParseMetadata([]byte(c)); err == nil {
			t.Fatalf("expected error for %s", c)
		}
	}
}

func TestExpandAppIDRejectsOtherBraces(t *testing.T) {
	if _, err := ExpandAppID("/Routes/{app}/x", "ipam"); err == nil {
		t.Fatal("expected reject")
	}
	got, err := ExpandAppID("/Routes/{app-id}/x", "ipam")
	if err != nil || got != "/Routes/ipam/x" {
		t.Fatalf("%q %v", got, err)
	}
}
