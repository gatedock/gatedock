package discovery

import (
	"strings"
	"testing"
)

func TestMergeNav(t *testing.T) {
	react := &Document{
		UIMode: "mounted",
		Entry:  "/ui/calc-react.js",
		Nav: []NavItem{
			{Category: "Calculators", Label: "React Calculator", Path: "/", Order: 10},
		},
	}
	php := &Document{
		UIMode: "server-rendered",
		Nav: []NavItem{
			{Category: "Calculators", Label: "PHP Calculator", Path: "/", Order: 20},
		},
	}
	items := MergeNav([]AppSnapshot{
		{ID: "calc-react", Enabled: true, Doc: react},
		{ID: "calc-php", Enabled: true, Doc: php},
		{ID: "calc-react-east", Enabled: true, NavPrefix: "East", Doc: react},
	})
	if len(items) != 3 {
		t.Fatalf("got %d items: %+v", len(items), items)
	}
	for _, it := range items {
		if it.Category != "Calculators" {
			t.Errorf("category %q", it.Category)
		}
	}
	found := false
	for _, it := range items {
		if it.AppID == "calc-react" && it.Entry != "/ui/calc-react.js" {
			t.Fatalf("expected entry on mounted nav item, got %q", it.Entry)
		}
		if it.AppID == "calc-react-east" && it.Label == "East — React Calculator" {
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
	msg := err.Error()
	if !strings.Contains(msg, "unknown uiMode") || !strings.Contains(msg, "mounted") || !strings.Contains(msg, "server-rendered") || !strings.Contains(msg, "api-only") {
		t.Fatalf("error should name valid uiMode values, got %q", msg)
	}
}

func TestParseDocumentRejectsFederatedUIMode(t *testing.T) {
	_, err := ParseDocument([]byte(`{"discoveryVersion":"0.1","name":"x","uiMode":"federated","routes":[]}`))
	if err == nil {
		t.Fatal("expected federated uiMode to be rejected")
	}
	if !strings.Contains(err.Error(), "mounted") {
		t.Fatalf("error should mention mounted, got %q", err.Error())
	}
}

func TestParseDocumentAcceptsMountedUIMode(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"discoveryVersion":"0.1","name":"x","uiMode":"mounted","routes":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.UIMode != UIModeMounted {
		t.Fatalf("uiMode=%q", doc.UIMode)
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
