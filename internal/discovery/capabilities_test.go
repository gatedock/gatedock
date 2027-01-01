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
	matches := LookupProviders(apps, "object-store")
	if len(matches) != 1 || matches[0].App.ID != "store" || string(matches[0].Cap.Metadata) != `{"region":"east"}` {
		t.Fatalf("lookup=%+v", matches)
	}
	deps := DependentsOf(apps, "store")
	if len(deps) != 2 || deps[0] != "files" || deps[1] != "photos" {
		t.Fatalf("dependents=%v", deps)
	}
	last := LastProviderDependents(apps, "store")
	if len(last) != 2 || last[0] != "files" || last[1] != "photos" {
		t.Fatalf("last provider dependents=%v", last)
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

func TestMultipleProvidersStayHealthyUntilLastHealthyProviderIsGone(t *testing.T) {
	apps := []AppCapabilityState{
		{ID: "files", Enabled: true, Healthy: true, Requires: []Requirement{{Capability: "object-store"}}},
		{ID: "store-a", Enabled: true, Healthy: true, Provides: []Capability{{Type: "object-store"}}},
		{ID: "store-b", Enabled: true, Healthy: false, Provides: []Capability{{Type: "object-store", Metadata: json.RawMessage(`{"region":"west"}`)}}},
	}
	matches := LookupProviders(apps, "object-store")
	if len(matches) != 2 || matches[0].App.ID != "store-a" || matches[1].App.ID != "store-b" || matches[1].App.Healthy {
		t.Fatalf("lookup=%+v", matches)
	}
	if deps := DependentsOf(apps, "store-b"); len(deps) != 1 || deps[0] != "files" {
		t.Fatalf("dependents of second provider=%v", deps)
	}
	if last := LastProviderDependents(apps, "store-b"); len(last) != 0 {
		t.Fatalf("unhealthy provider should not be last healthy provider: %v", last)
	}
	if last := LastProviderDependents(apps, "store-a"); len(last) != 1 || last[0] != "files" {
		t.Fatalf("last healthy provider dependents=%v", last)
	}
	if degraded, reason := DegradedStatus(apps, "files"); degraded {
		t.Fatalf("one healthy provider should satisfy require: %s", reason)
	}
	apps[1].Healthy = false
	degraded, reason := DegradedStatus(apps, "files")
	if !degraded || reason == "" {
		t.Fatalf("expected degrade when no healthy provider remains, got %v %q", degraded, reason)
	}
	apps[2].Healthy = true
	if degraded, reason := DegradedStatus(apps, "files"); degraded {
		t.Fatalf("recovery when any provider returns: %s", reason)
	}
	order := RefreshOrder(apps)
	filesAt, aAt, bAt := -1, -1, -1
	for i, id := range order {
		switch id {
		case "files":
			filesAt = i
		case "store-a":
			aAt = i
		case "store-b":
			bAt = i
		}
	}
	if filesAt < 0 || aAt < 0 || bAt < 0 || aAt > filesAt || bAt > filesAt {
		t.Fatalf("order=%v", order)
	}
}

func TestProviderOverlapsListsOtherEnabledProviders(t *testing.T) {
	apps := []AppCapabilityState{
		{ID: "store-a", Enabled: true, Provides: []Capability{{Type: "object-store"}}},
		{ID: "store-b", Enabled: true, Provides: []Capability{{Type: "object-store"}}},
		{ID: "store-off", Enabled: false, Provides: []Capability{{Type: "object-store"}}},
		{ID: "files", Enabled: true, Provides: []Capability{{Type: "files"}}},
	}
	got := ProviderOverlaps(apps, "store-c", []Capability{{Type: "object-store"}, {Type: "files"}})
	if len(got) != 2 || got[0].Type != "files" || got[1].Type != "object-store" {
		t.Fatalf("overlaps=%+v", got)
	}
	if len(got[1].Providers) != 2 || got[1].Providers[0] != "store-a" || got[1].Providers[1] != "store-b" {
		t.Fatalf("object-store providers=%v", got[1].Providers)
	}
	if none := ProviderOverlaps(apps, "store-a", []Capability{{Type: "object-store"}}); len(none) != 1 || none[0].Providers[0] != "store-b" {
		t.Fatalf("self should be excluded: %+v", none)
	}
}

func TestLookupReturnsEveryEnabledProviderOfAType(t *testing.T) {
	apps := []AppCapabilityState{
		{ID: "context-a", Enabled: true, Healthy: true, Provides: []Capability{{Type: "user-context"}}},
		{ID: "context-b", Enabled: true, Healthy: true, Provides: []Capability{{Type: "user-context"}}},
		{ID: "context-off", Enabled: false, Healthy: true, Provides: []Capability{{Type: "user-context"}}},
	}
	matches := LookupProviders(apps, "user-context")
	if len(matches) != 2 || matches[0].App.ID != "context-a" || matches[1].App.ID != "context-b" {
		t.Fatalf("lookup=%+v", matches)
	}
}
