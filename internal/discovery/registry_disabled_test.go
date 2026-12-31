package discovery_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func TestRefreshAllSkipsDisabledDockedAppFetches(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	var mu sync.Mutex
	hits := map[string]int{}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		switch r.URL.Path {
		case "/.well-known/gatedock/metadata.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":    "Skip Disabled",
				"health":  "/healthz",
				"mcp_url": "/mcp",
			})
		case "/healthz":
			w.WriteHeader(http.StatusOK)
		case "/mcp":
			_, _ = io.ReadAll(r.Body)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": 1, "result": map[string]any{"tools": []any{}},
			})
		default:
			w.WriteHeader(http.StatusOK)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	ctx := context.Background()
	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "skip-me", BaseURL: srv.URL, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	reg := discovery.NewRegistry(st)
	if err := reg.RefreshOne(ctx, "skip-me"); err != nil {
		t.Fatal(err)
	}

	got, err := st.GetDockedApp(ctx, "skip-me")
	if err != nil {
		t.Fatal(err)
	}
	got.Enabled = false
	if err := st.UpdateDockedApp(ctx, got); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	hits = map[string]int{}
	mu.Unlock()
	reg.RefreshAll(ctx)

	mu.Lock()
	defer mu.Unlock()
	for _, path := range []string{"/", "/.well-known/gatedock/metadata.json", "/healthz", "/mcp"} {
		if hits[path] != 0 {
			t.Fatalf("RefreshAll contacted disabled app %s: %v", path, hits)
		}
	}
	if len(hits) != 0 {
		t.Fatalf("RefreshAll contacted disabled app: %v", hits)
	}
	snap, ok := reg.Get("skip-me")
	if !ok || snap.Enabled {
		t.Fatalf("disabled cache entry: ok=%v enabled=%v", ok, snap.Enabled)
	}
	if snap.Doc == nil || !strings.Contains(snap.Doc.Name, "Skip Disabled") {
		t.Fatalf("RefreshAll dropped stored document: %+v", snap.Doc)
	}
}
