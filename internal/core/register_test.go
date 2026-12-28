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
		if doc.Entry != "/ui/"+id+".js" {
			t.Fatalf("%s entry=%q", id, doc.Entry)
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
		if doc.Entry != want {
			t.Fatalf("%s entry=%q, want %q", id, doc.Entry, want)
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
	if doc.Entry != "/ui/iam.js" {
		t.Fatalf("entry=%q, want embedded bundle path", doc.Entry)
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
}
