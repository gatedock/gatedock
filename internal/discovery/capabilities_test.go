package discovery

import (
	"encoding/json"
	"testing"
)

func TestParseProvidesStringsAndMetadata(t *testing.T) {
	doc, err := ParseDocument([]byte(`{
		"name":"Store",
		"provides":[
			"object-store",
			{"type":"user-context","metadata":{"backend":"sql","buckets":["a"]}}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Provides) != 2 || doc.Provides[0].Type != "object-store" {
		t.Fatalf("provides=%+v", doc.Provides)
	}
	if doc.Provides[1].Type != "user-context" {
		t.Fatalf("second=%+v", doc.Provides[1])
	}
	var meta map[string]any
	if err := json.Unmarshal(doc.Provides[1].Metadata, &meta); err != nil {
		t.Fatal(err)
	}
	if meta["backend"] != "sql" {
		t.Fatalf("metadata=%v", meta)
	}
}

func TestParseRequiresHardOnly(t *testing.T) {
	doc, err := ParseDocument([]byte(`{
		"name":"Files",
		"requires":[
			"object-store",
			{"capability":"user-context","reason":"Needs settings"},
			{"capability":"metrics","optional":true}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Requires) != 2 {
		t.Fatalf("requires=%+v", doc.Requires)
	}
	if doc.Requires[0].Capability != "object-store" || doc.Requires[1].Capability != "user-context" {
		t.Fatalf("requires=%+v", doc.Requires)
	}
	if doc.Requires[1].Reason != "Needs settings" {
		t.Fatalf("reason=%q", doc.Requires[1].Reason)
	}
}

func TestParseRequiresRejectsAppID(t *testing.T) {
	_, err := ParseMetadata([]byte(`{"name":"x","requires":[{"app":"ipam"}]}`))
	if err == nil {
		t.Fatal("expected App ID requires to be rejected")
	}
}

func TestLookupDependentsDegradedAndOrder(t *testing.T) {
	apps := []AppCapabilityState{
		{ID: "files", Enabled: true, Healthy: true, Requires: []Requirement{{Capability: "object-store"}}},
		{ID: "store", Enabled: true, Healthy: true, Provides: []Capability{{Type: "object-store", Metadata: json.RawMessage(`{"region":"east"}`)}}},
		{ID: "photos", Enabled: true, Healthy: true, Requires: []Requirement{{Capability: "object-store"}}},
	}
	provider, cap, ok := LookupProvider(apps, "object-store")
	if !ok || provider.ID != "store" || string(cap.Metadata) != `{"region":"east"}` {
		t.Fatalf("lookup=%+v cap=%+v ok=%v", provider, cap, ok)
	}
	deps := DependentsOf(apps, "store")
	if len(deps) != 2 || deps[0] != "files" || deps[1] != "photos" {
		t.Fatalf("dependents=%v", deps)
	}
	if degraded, reason := DegradedStatus(apps, "files"); degraded {
		t.Fatalf("unexpected degraded: %s", reason)
	}
	order := RefreshOrder(apps)
	storeAt, filesAt := -1, -1
	for i, id := range order {
		if id == "store" {
			storeAt = i
		}
		if id == "files" {
			filesAt = i
		}
	}
	if storeAt < 0 || filesAt < 0 || storeAt > filesAt {
		t.Fatalf("order=%v", order)
	}
	apps[1].Healthy = false
	degraded, reason := DegradedStatus(apps, "files")
	if !degraded || reason == "" {
		t.Fatalf("expected unhealthy degrade, got %v %q", degraded, reason)
	}
	apps[1].Enabled = false
	apps[1].Healthy = true
	degraded, reason = DegradedStatus(apps, "files")
	if !degraded || reason == "" {
		t.Fatalf("expected disabled degrade, got %v %q", degraded, reason)
	}
}

func TestEnabledProviderConflict(t *testing.T) {
	apps := []AppCapabilityState{
		{ID: "store", Enabled: true, Provides: []Capability{{Type: "object-store"}}},
		{ID: "store-b", Enabled: false, Provides: []Capability{{Type: "object-store"}}},
	}
	if err := EnabledProviderConflict(apps, "store-b", []Capability{{Type: "object-store"}}); err == nil {
		t.Fatal("expected conflict")
	}
	apps[0].Enabled = false
	if err := EnabledProviderConflict(apps, "store-b", []Capability{{Type: "object-store"}}); err != nil {
		t.Fatal(err)
	}
}
