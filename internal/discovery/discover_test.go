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

func TestDefaultMetadataURLJoinsBasePath(t *testing.T) {
	got, err := DefaultMetadataURL("https://www.example.com/my_app/")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://www.example.com/my_app/.well-known/gatedock/metadata.json" {
		t.Fatalf("default=%q", got)
	}
}

func TestResolveMetadataURLSameOriginCustomPath(t *testing.T) {
	got, err := ResolveMetadataURL(
		"https://legacy.example.edu/portal",
		"https://legacy.example.edu/portal/gatedock-metadata.php",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://legacy.example.edu/portal/gatedock-metadata.php" {
		t.Fatalf("custom=%q", got)
	}

	got, err = ResolveMetadataURL("https://legacy.example.edu:443/portal", "https://legacy.example.edu/other.json")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://legacy.example.edu/other.json" {
		t.Fatalf("default port=%q", got)
	}
}

func TestResolveMetadataURLRejectsCrossOrigin(t *testing.T) {
	_, err := ResolveMetadataURL("https://www.example.com/my_app", "https://evil.example/metadata.json")
	if err == nil || !strings.Contains(err.Error(), "same origin") {
		t.Fatalf("expected same-origin rejection, got %v", err)
	}
	_, err = ResolveMetadataURL("https://www.example.com/my_app", "http://www.example.com/metadata.json")
	if err == nil || !strings.Contains(err.Error(), "same origin") {
		t.Fatalf("expected scheme rejection, got %v", err)
	}
	_, err = ResolveMetadataURL("https://www.example.com:8443/my_app", "https://www.example.com/metadata.json")
	if err == nil || !strings.Contains(err.Error(), "same origin") {
		t.Fatalf("expected port rejection, got %v", err)
	}
}

func TestDiscoverDefaultWellKnownMetadata(t *testing.T) {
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
			w.Header().Set("ETag", `"wiki-1"`)
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Wiki"})
			return
		}
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "wiki", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Doc.Name != "Wiki" {
		t.Fatalf("name=%q", res.Doc.Name)
	}
	if !strings.HasSuffix(res.ManifestURL, WellKnownMetadataPath) {
		t.Fatalf("manifest=%q", res.ManifestURL)
	}
	if res.ETag != `"wiki-1"` {
		t.Fatalf("etag=%q", res.ETag)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range hits {
		if p == "/" {
			t.Fatalf("registered base URL was probed; hits=%v", hits)
		}
	}
}

func TestDiscoverCustomMetadataURL(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/portal/gatedock-metadata.php", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Legacy PHP"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL+"/portal", srv.URL+"/portal/gatedock-metadata.php", "legacy", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Doc.Name != "Legacy PHP" {
		t.Fatalf("name=%q", res.Doc.Name)
	}
	if res.ManifestURL != srv.URL+"/portal/gatedock-metadata.php" {
		t.Fatalf("manifest=%q", res.ManifestURL)
	}
}

func TestDiscoverDoesNotFallBackWhenCustomMetadataFails(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Fallback"})
	})
	mux.HandleFunc("/missing.php", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	_, err := (&Client{}).Discover(context.Background(), srv.URL, srv.URL+"/missing.php", "x", "")
	if err == nil {
		t.Fatal("expected custom metadata URL failure")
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

	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "foo", "")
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
	mu.Lock()
	defer mu.Unlock()
	for _, p := range hits {
		if strings.Contains(p, "nav.json") || strings.Contains(p, "permissions") || strings.Contains(p, "roles") || strings.Contains(p, "openapi") {
			t.Fatalf("speculative probe of %s; hits=%v", p, hits)
		}
	}
}

func TestDiscoverInlineDocument(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name": "Inline",
			"navigation": []map[string]any{
				{"category": "Demo", "label": "Home", "path": "/", "requiredPermission": "/Routes/{app-id}/View"},
			},
			"permissions": []string{
				"/Routes/{app-id}/View",
			},
			"roles": []map[string]any{
				{"roleId": "viewer", "name": "Viewer", "permissions": []string{"/Routes/{app-id}/View"}},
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
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "hyb", "")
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
	if res.Doc.Version != "1.2.3" || len(res.Doc.Packages) != 1 || res.Doc.Packages[0].Name != "php" {
		t.Fatalf("inventory fields: %+v", res.Doc)
	}
}

func TestParseMetadataRejectsPathStringsAndChildrenEndpoint(t *testing.T) {
	cases := []string{
		`{"name":"x","navigation":"nav.json"}`,
		`{"name":"x","permissions":"/api/permissions.php"}`,
		`{"name":"x","roles":"roles.json"}`,
		`{"name":"x","openapi":"openapi.json"}`,
		`{"name":"x","permissions":[{"path":"/Accounting","label":"Accounting","childrenEndpoint":"/permissions/accounts.json"}]}`,
		`{"name":"x","navigation":1}`,
		`{"name":"x","permissions":true}`,
		`{"name":"x","roles":{}}`,
		`{"name":"x","openapi":[]}`,
		`{"name":"x","packages":"php"}`,
	}
	for _, c := range cases {
		if _, err := ParseMetadata([]byte(c)); err == nil {
			t.Fatalf("expected error for %s", c)
		}
	}
}

func TestParseMetadataAcceptsLegacyPermissionObjectsAndRoleSlug(t *testing.T) {
	meta, err := ParseMetadata([]byte(`{
		"discoveryVersion":"0.7",
		"name":"Legacy",
		"permissions":[{"path":"/Accounting/800101","label":"Account 800101"}],
		"roles":[{"slug":"viewer","name":"Viewer","permissions":["/Accounting/800101"]}]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.Permissions) != 1 || meta.Permissions[0].Path != "/Accounting/800101" {
		t.Fatalf("permissions=%+v", meta.Permissions)
	}
	if len(meta.Roles) != 1 || meta.Roles[0].RoleID != "viewer" {
		t.Fatalf("roles=%+v", meta.Roles)
	}
}

func TestParseDocumentKeepsAppIDSentinelWithoutAppID(t *testing.T) {
	doc, err := ParseDocument([]byte(`{
		"name":"Preview",
		"permissions":["/Routes/{app-id}/View"],
		"roles":[{"roleId":"viewer","name":"Viewer","permissions":["/Routes/{app-id}/View"]}]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Permissions[0].Path != "/Routes/{app-id}/View" {
		t.Fatalf("permissions=%+v", doc.Permissions)
	}
	if doc.Roles[0].Permissions[0] != "/Routes/{app-id}/View" {
		t.Fatalf("roles=%+v", doc.Roles)
	}
}

func TestExpandAppIDRawEscapesAndCoversWholeDocument(t *testing.T) {
	raw := []byte(`{"name":"App {app-id}","navigation":[{"category":"Demo","label":"Home","path":"/","requiredPermission":"/Routes/{app-id}/View"}],"permissions":["/Routes/{app-id}/View"],"roles":[{"roleId":"viewer","name":"Viewer","permissions":["/Routes/{app-id}/View"]}],"openapi":{"openapi":"3.0.3","info":{"title":"{app-id}","version":"1"},"paths":{}}}`)
	expanded := ExpandAppIDRaw(raw, `a"b`)
	if !json.Valid(expanded) {
		t.Fatalf("expanded JSON invalid: %s", expanded)
	}
	doc, err := ParseDocument(expanded)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != `App a"b` {
		t.Fatalf("name=%q", doc.Name)
	}
	if doc.Navigation[0].RequiredPermission != `/Routes/a"b/View` {
		t.Fatalf("requiredPermission=%q", doc.Navigation[0].RequiredPermission)
	}
	if doc.Permissions[0].Path != `/Routes/a"b/View` {
		t.Fatalf("permissions=%+v", doc.Permissions)
	}
	if doc.Roles[0].Permissions[0] != `/Routes/a"b/View` {
		t.Fatalf("roles=%+v", doc.Roles)
	}
	if !strings.Contains(string(doc.OpenAPI), `a\"b`) && !strings.Contains(string(doc.OpenAPI), `a"b`) {
		t.Fatalf("openapi=%s", doc.OpenAPI)
	}
}

func TestDiscoverRejectsLeftoverBraces(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":        "Bad",
			"permissions": []string{"/Routes/{app}/View"},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	_, err := (&Client{}).Discover(context.Background(), srv.URL, "", "hyb", "")
	if err == nil || !strings.Contains(err.Error(), "brace") {
		t.Fatalf("expected leftover brace rejection, got %v", err)
	}
}

func TestDiscoverExpandsAppIDAcrossMetadata(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"name":"Whole",
			"navigation":[{"category":"Demo","label":"Home","path":"/","requiredPermission":"/Routes/{app-id}/View"}],
			"permissions":["/Routes/{app-id}/View","/Accounting/800101"],
			"roles":[{"roleId":"viewer","name":"Viewer","permissions":["/Routes/{app-id}/View"]}]
		}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	res, err := (&Client{}).Discover(context.Background(), srv.URL, "", "books", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Doc.Navigation[0].RequiredPermission != "/Routes/books/View" {
		t.Fatalf("nav=%+v", res.Doc.Navigation)
	}
	if res.Doc.Permissions[0].Path != "/Routes/books/View" {
		t.Fatalf("perms=%+v", res.Doc.Permissions)
	}
	if res.Doc.Roles[0].RoleID != "viewer" || res.Doc.Roles[0].Permissions[0] != "/Routes/books/View" {
		t.Fatalf("roles=%+v", res.Doc.Roles)
	}
}

func TestExpandAppIDRejectsOtherBraces(t *testing.T) {
	if _, err := ExpandAppID("/Routes/{app}/x", "ipam"); err == nil {
		t.Fatal("expected reject")
	}
	got, err := ExpandAppID("/Routes/ipam/x", "ipam")
	if err != nil || got != "/Routes/ipam/x" {
		t.Fatalf("%q %v", got, err)
	}
	got, err = ExpandAppID("/Routes/{app-id}/x", "ipam")
	if err != nil || got != "/Routes/ipam/x" {
		t.Fatalf("%q %v", got, err)
	}
}
