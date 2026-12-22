package discovery

import "testing"

func TestMergeNav(t *testing.T) {
	ipam := &Document{
		UIMode: "server-rendered",
		Nav: []NavItem{
			{Category: "Networking", Label: "IP Networks", Path: "/networks", Order: 10},
			{Category: "Networking", Label: "MAC Registration Pools", Path: "/mac-pools", Order: 20},
		},
	}
	f5 := &Document{
		UIMode: "server-rendered",
		Nav: []NavItem{
			{Category: "Networking", Label: "Load Balancers", Path: "/load-balancers", Order: 30},
		},
	}
	items := MergeNav([]AppSnapshot{
		{ID: "ipam", Enabled: true, Doc: ipam},
		{ID: "f5", Enabled: true, Doc: f5},
		{ID: "ipam-east", Enabled: true, NavPrefix: "East", Doc: ipam},
	})
	if len(items) != 5 {
		t.Fatalf("got %d items: %+v", len(items), items)
	}
	// All under Networking
	for _, it := range items {
		if it.Category != "Networking" {
			t.Errorf("category %q", it.Category)
		}
	}
	found := false
	for _, it := range items {
		if it.AppID == "ipam-east" && it.Label == "East — IP Networks" {
			found = true
		}
	}
	if !found {
		t.Fatal("nav_prefix not applied")
	}
}

func TestParseDocumentRejectsUnknownUIMode(t *testing.T) {
	_, err := ParseDocument([]byte(`{"discoveryVersion":"0.1","name":"x","uiMode":"weird","routes":[]}`))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutePatternMatch(t *testing.T) {
	if !RoutePatternMatch("/api/*", "/api/networks") {
		t.Fatal("expected match")
	}
	if RoutePatternMatch("/networks", "/networks/x") {
		t.Fatal("exact should not match longer")
	}
}
