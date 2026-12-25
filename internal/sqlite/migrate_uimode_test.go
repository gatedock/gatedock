package sqlite

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestMigrateMountedUIMode(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	now := time.Now().UTC()
	app := &store.DockedApp{
		ID: "calc-react", BaseURL: "http://127.0.0.1:8091", DiscoveryPath: "/.well-known/gatedock",
		Enabled: true, DiscoveryJSON: `{"discoveryVersion":"0.1","name":"React Calculator","uiMode":"federated","entry":"/ui/calc-react.js","routes":[]}`,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateDockedApp(ctx, app); err != nil {
		t.Fatal(err)
	}

	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	got, err := st.GetDockedApp(ctx, "calc-react")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(got.DiscoveryJSON), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["uiMode"] != "mounted" {
		t.Fatalf("uiMode=%v json=%s", doc["uiMode"], got.DiscoveryJSON)
	}
}

func TestMigrateLeavesOtherUIModes(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	now := time.Now().UTC()
	app := &store.DockedApp{
		ID: "calc-php", BaseURL: "http://127.0.0.1:8092", DiscoveryPath: "/.well-known/gatedock",
		Enabled: true, DiscoveryJSON: `{"discoveryVersion":"0.1","name":"PHP Calculator","uiMode":"server-rendered","routes":[]}`,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateDockedApp(ctx, app); err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetDockedApp(ctx, "calc-php")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(got.DiscoveryJSON), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["uiMode"] != "server-rendered" {
		t.Fatalf("uiMode=%v", doc["uiMode"])
	}
}
