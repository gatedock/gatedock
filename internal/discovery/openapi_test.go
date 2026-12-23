package discovery

import (
	"encoding/json"
	"testing"
)

func TestRewriteOpenAPIForGateway(t *testing.T) {
	raw := []byte(`{"openapi":"3.0.3","info":{"title":"T","version":"1"},"servers":[{"url":"http://127.0.0.1:8093"}],"paths":{"/api/add":{"get":{"summary":"Add"}}}}`)
	out, err := RewriteOpenAPIForGateway(raw, "calc-api")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	servers, _ := doc["servers"].([]any)
	if len(servers) != 1 {
		t.Fatalf("servers: %+v", servers)
	}
	s0, _ := servers[0].(map[string]any)
	if s0["url"] != "/apps/calc-api" {
		t.Fatalf("server url: %v", s0["url"])
	}
}

func TestFilterOpenAPI(t *testing.T) {
	req := "/Calc/*"
	doc := &Document{
		Routes: []Route{
			{Path: "/api/add", Methods: []string{"GET", "POST"}, Requires: &req, Scripts: true},
			{Path: "/api/secret", Methods: []string{"GET"}, Requires: strPtr("/Secret/*")},
		},
	}
	raw := []byte(`{
		"openapi":"3.0.3",
		"paths":{
			"/api/add":{"get":{"summary":"Add"},"post":{"summary":"Add POST"}},
			"/api/secret":{"get":{"summary":"Nope"}},
			"/api/orphan":{"get":{"summary":"No route"}}
		}
	}`)
	rewritten, err := RewriteOpenAPIForGateway(raw, "calc-api")
	if err != nil {
		t.Fatal(err)
	}
	allow := func(appID, path string) bool {
		return appID == "calc-api" && path == "/Calc/*"
	}
	hasAny := func(appID string) bool { return appID == "calc-api" }

	filtered, err := FilterOpenAPI(rewritten, "calc-api", doc, allow, hasAny)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	_ = json.Unmarshal(filtered, &root)
	paths, _ := root["paths"].(map[string]any)
	if _, ok := paths["/api/add"]; !ok {
		t.Fatal("expected /api/add")
	}
	if _, ok := paths["/api/secret"]; ok {
		t.Fatal("secret should be filtered out")
	}
	if _, ok := paths["/api/orphan"]; ok {
		t.Fatal("orphan should be filtered out")
	}

	entry, err := BuildCatalogEntry("calc-api", "API Calculator", "0.1.0", rewritten, doc, allow, hasAny)
	if err != nil || entry == nil {
		t.Fatalf("catalog: %v %#v", err, entry)
	}
	if entry.SpecURL != "/api/openapi/calc-api.json" {
		t.Fatalf("spec_url: %s", entry.SpecURL)
	}
	if len(entry.Operations) != 2 {
		t.Fatalf("ops: %+v", entry.Operations)
	}
	if entry.Operations[0].GatewayPath != "/apps/calc-api/api/add" {
		t.Fatalf("gateway path: %s", entry.Operations[0].GatewayPath)
	}
}

func TestFilterOpenAPIDenyAll(t *testing.T) {
	req := "/Calc/*"
	doc := &Document{
		Routes: []Route{{Path: "/api/add", Methods: []string{"GET"}, Requires: &req}},
	}
	raw := []byte(`{"openapi":"3.0.3","paths":{"/api/add":{"get":{}}}}`)
	rewritten, _ := RewriteOpenAPIForGateway(raw, "calc-api")
	entry, err := BuildCatalogEntry("calc-api", "X", "1", rewritten, doc,
		func(string, string) bool { return false },
		func(string) bool { return false },
	)
	if err != nil {
		t.Fatal(err)
	}
	if entry != nil {
		t.Fatalf("expected nil catalog when denied, got %+v", entry)
	}
}

func strPtr(s string) *string { return &s }
