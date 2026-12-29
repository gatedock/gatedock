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

func TestRegistryRemoveAndRefreshAllDropsDeletedApps(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name": "Keep",
			"navigation": []map[string]any{
				{"category": "Demo", "label": "Keep", "path": "/"},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	ctx := context.Background()
	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "keep", BaseURL: srv.URL, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "gone", BaseURL: srv.URL, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	reg := discovery.NewRegistry(st)
	if err := reg.RefreshOne(ctx, "keep"); err != nil {
		t.Fatal(err)
	}
	if err := reg.RefreshOne(ctx, "gone"); err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.Get("gone"); !ok {
		t.Fatal("gone missing from cache")
	}

	reg.Remove("gone")
	if _, ok := reg.Get("gone"); ok {
		t.Fatal("Remove did not drop cache entry")
	}

	if err := reg.RefreshOne(ctx, "gone"); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteDockedApp(ctx, "gone"); err != nil {
		t.Fatal(err)
	}
	reg.RefreshAll(ctx)
	if _, ok := reg.Get("gone"); ok {
		t.Fatal("RefreshAll left deleted app in cache")
	}
	if _, ok := reg.Get("keep"); !ok {
		t.Fatal("RefreshAll dropped remaining app")
	}
}

func TestRefreshOneMarksDisabledWithoutDiscovery(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name": "Demo",
			"navigation": []map[string]any{
				{"category": "Demo", "label": "Demo", "path": "/"},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	ctx := context.Background()
	app := &store.DockedApp{ID: "demo", BaseURL: srv.URL, Enabled: true}
	if err := st.CreateDockedApp(ctx, app); err != nil {
		t.Fatal(err)
	}
	reg := discovery.NewRegistry(st)
	if err := reg.RefreshOne(ctx, "demo"); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetDockedApp(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	got.Enabled = false
	if err := st.UpdateDockedApp(ctx, got); err != nil {
		t.Fatal(err)
	}
	srv.Close()
	if err := reg.RefreshOne(ctx, "demo"); err != nil {
		t.Fatal(err)
	}
	snap, ok := reg.Get("demo")
	if !ok {
		t.Fatal("disabled app missing from cache")
	}
	if snap.Enabled {
		t.Fatal("disabled app still marked enabled in cache")
	}
	if snap.Doc == nil {
		t.Fatal("disabled refresh dropped last discovery document")
	}
}
