package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAddGET(t *testing.T) {
	app := &API{Key: "secret"}
	req := httptest.NewRequest(http.MethodGet, "/api/add?a=12&b=30", nil)
	req.Header.Set("X-GateDock-User", "admin")
	req.Header.Set("X-GateDock-Assertion", "demo")
	rr := httptest.NewRecorder()
	app.add(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status %d", rr.Code)
	}
	if note := rr.Header().Get("X-GateDock-Audit-Note"); note != "added 12 + 30 = 42" {
		t.Fatalf("audit note: %q", note)
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["sum"].(float64) != 42 || body["user"] != "admin" || body["auth_type"] != "assertion" {
		t.Fatalf("body: %+v", body)
	}
}

func TestAddPOST(t *testing.T) {
	app := &API{}
	req := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader(`{"a":2,"b":3}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GateDock-User", "alice")
	rr := httptest.NewRecorder()
	app.add(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status %d", rr.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &body)
	if body["sum"].(float64) != 5 || body["auth_type"] != "header" {
		t.Fatalf("body: %+v", body)
	}
}

func TestAddInvalid(t *testing.T) {
	app := &API{}
	req := httptest.NewRequest(http.MethodGet, "/api/add?a=x&b=1", nil)
	rr := httptest.NewRecorder()
	app.add(rr, req)
	if rr.Code != 400 {
		t.Fatalf("status %d", rr.Code)
	}
}

func TestDiscoveryRequiresKey(t *testing.T) {
	app := &API{Key: "secret"}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock", app.requireKey(app.discovery))

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/.well-known/gatedock", nil))
	if rr.Code != 403 {
		t.Fatalf("expected 403, got %d", rr.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/.well-known/gatedock", nil)
	req.Header.Set("X-GateDock-Discovery-Key", "secret")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status %d body %s", rr.Code, rr.Body.String())
	}
	var doc map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["uiMode"] != "api-only" {
		t.Fatalf("uiMode: %v", doc["uiMode"])
	}
	if doc["openapi_url"] != "/openapi.json" {
		t.Fatalf("openapi_url: %v", doc["openapi_url"])
	}
}

func TestOpenAPI(t *testing.T) {
	app := &API{}
	rr := httptest.NewRecorder()
	app.openapi(rr, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	if rr.Code != 200 {
		t.Fatalf("status %d", rr.Code)
	}
	var doc map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["openapi"] != "3.0.3" {
		t.Fatalf("openapi: %v", doc["openapi"])
	}
	paths, _ := doc["paths"].(map[string]any)
	if _, ok := paths["/api/add"]; !ok {
		t.Fatalf("missing /api/add path: %+v", paths)
	}
}
