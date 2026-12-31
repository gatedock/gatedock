package core

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/sqlite"
)

func TestRegisterMountedDiscovery(t *testing.T) {
	t.Setenv(CoreAppsDevURLEnv, "")
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	handlers, err := Register(context.Background(), st)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"iam", "inventory", "audit", "apidocs"} {
		if handlers[id] == nil {
			t.Fatalf("missing handler for %s", id)
		}
		app, err := st.GetDockedApp(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := discovery.ParseDocument([]byte(app.DiscoveryJSON))
		if err != nil {
			t.Fatalf("%s discovery: %v", id, err)
		}
		if doc.DefaultUIMode != "mounted" {
			t.Fatalf("%s defaultUIMode=%q", id, doc.DefaultUIMode)
		}
		if doc.DefaultScriptModule != "/ui/"+id+".js" {
			t.Fatalf("%s defaultScriptModule=%q", id, doc.DefaultScriptModule)
		}
	}
}

func TestRegisterDevOverrideEntry(t *testing.T) {
	t.Setenv(CoreAppsDevURLEnv, "http://localhost:5175/")
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if _, err := Register(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"iam", "inventory", "audit", "apidocs"} {
		app, err := st.GetDockedApp(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := discovery.ParseDocument([]byte(app.DiscoveryJSON))
		if err != nil {
			t.Fatalf("%s discovery: %v", id, err)
		}
		want := "http://localhost:5175/src/" + id + "/entry.tsx"
		if doc.DefaultScriptModule != want {
			t.Fatalf("%s defaultScriptModule=%q, want %q", id, doc.DefaultScriptModule, want)
		}
	}
}

func TestRegisterWithDevURLEmptyKeepsEmbeddedEntry(t *testing.T) {
	t.Setenv(CoreAppsDevURLEnv, "http://localhost:5175")
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if _, err := RegisterWithDevURL(context.Background(), st, ""); err != nil {
		t.Fatal(err)
	}
	app, err := st.GetDockedApp(context.Background(), "iam")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := discovery.ParseDocument([]byte(app.DiscoveryJSON))
	if err != nil {
		t.Fatal(err)
	}
	if doc.DefaultScriptModule != "/ui/iam.js" {
		t.Fatalf("defaultScriptModule=%q, want embedded bundle path", doc.DefaultScriptModule)
	}
}

func TestServeMountedBundle(t *testing.T) {
	t.Setenv(CoreAppsDevURLEnv, "")
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	handlers, err := Register(context.Background(), st)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/ui/iam.js", nil)
	rr := httptest.NewRecorder()
	handlers["iam"].ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("bundle: %d %s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("content-type %q", ct)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "mount") || !strings.Contains(body, "unmount") {
		t.Fatal("bundle missing mount/unmount exports")
	}
	if strings.Contains(body, "<!DOCTYPE html>") {
		t.Fatal("core app still serving HTML")
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr = httptest.NewRecorder()
	handlers["iam"].ServeHTTP(rr, req)
	if rr.Code != 200 || rr.Body.String() != "ok" {
		t.Fatalf("healthz: %d %q", rr.Code, rr.Body.String())
	}
}

func TestDiscoveryJSONIsMounted(t *testing.T) {
	t.Setenv(CoreAppsDevURLEnv, "")
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := Register(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	app, err := st.GetDockedApp(context.Background(), "apidocs")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(app.DiscoveryJSON), &raw); err != nil {
		t.Fatal(err)
	}
	if raw["defaultUIMode"] != "mounted" {
		t.Fatalf("defaultUIMode=%v", raw["defaultUIMode"])
	}
	if raw["defaultScriptModule"] != "/ui/apidocs.js" {
		t.Fatalf("defaultScriptModule=%v", raw["defaultScriptModule"])
	}
	if _, ok := raw["scriptModule"]; ok {
		t.Fatalf("stored core metadata still has top-level scriptModule: %s", app.DiscoveryJSON)
	}
	if _, ok := raw["nav"]; ok {
		t.Fatalf("stored core metadata still has nav: %s", app.DiscoveryJSON)
	}
	if _, ok := raw["uiMode"]; ok {
		t.Fatalf("stored core metadata still has top-level uiMode: %s", app.DiscoveryJSON)
	}
	if _, ok := raw["navigation"]; !ok {
		t.Fatalf("stored core metadata missing navigation: %s", app.DiscoveryJSON)
	}
}
