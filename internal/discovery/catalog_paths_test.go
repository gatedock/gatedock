package discovery

import (
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestStoredCatalogPathsIncludesLeavesAndRoutes(t *testing.T) {
	app := store.DockedApp{
		ID:              "books",
		PermissionsJSON: `["/Accounting/800101","/Routes/{app-id}/Invoices"]`,
		DiscoveryJSON:   `{"name":"Books","navigation":[{"category":"Finance","label":"Home","path":"/"}]}`,
	}
	got := StoredCatalogPaths(app)
	have := map[string]bool{}
	for _, p := range got {
		have[p] = true
	}
	for _, want := range []string{"/Accounting/800101", "/Routes/books/Invoices", "/Routes/books", "/Routes/books/*"} {
		if !have[want] {
			t.Fatalf("missing %s in %v", want, got)
		}
	}
}
