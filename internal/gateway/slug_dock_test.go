package gateway_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDockRejectsInvalidAndReservedAppIDs(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"name":"Wiki"}`))
	}))
	t.Cleanup(upstream.Close)

	invalid := []string{"Wiki", "wiki:east", "wiki..east", "wiki--east", ".wiki", "wiki.", "wiki-", "1wiki", strings.Repeat("a", 64)}
	for _, id := range invalid {
		rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"`+id+`","base_url":"`+upstream.URL+`"}`)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("id %q: got %d %s", id, rr.Code, rr.Body.String())
		}
		if !strings.Contains(rr.Body.String(), "app id") {
			t.Fatalf("id %q: missing clear error: %s", id, rr.Body.String())
		}
	}
	for _, id := range []string{"iam", "inventory", "audit", "apidocs", "system", "console", "auth", "mcp"} {
		rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"`+id+`","base_url":"`+upstream.URL+`"}`)
		if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "reserved") {
			t.Fatalf("reserved %q: %d %s", id, rr.Code, rr.Body.String())
		}
	}

	okID := "a" + strings.Repeat("b", 62)
	created := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"`+okID+`","base_url":"`+upstream.URL+`"}`)
	if created.Code != 200 {
		t.Fatalf("63-char id: %d %s", created.Code, created.Body.String())
	}
}

func TestDockDuplicateAppIDReturnsConflict(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"name":"Wiki"}`))
	}))
	t.Cleanup(upstream.Close)

	first := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"wiki","base_url":"`+upstream.URL+`"}`)
	if first.Code != 200 {
		t.Fatalf("first dock: %d %s", first.Code, first.Body.String())
	}
	dup := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"wiki","base_url":"`+upstream.URL+`"}`)
	if dup.Code != http.StatusConflict {
		t.Fatalf("duplicate: %d %s", dup.Code, dup.Body.String())
	}
	if !strings.Contains(dup.Body.String(), "already registered") {
		t.Fatalf("duplicate message: %s", dup.Body.String())
	}
}

func TestCapabilityLookupRejectsInvalidType(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	rr := doJSON(t, h, http.MethodGet, "/api/capabilities/Object-Store", admin, "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("lookup: %d %s", rr.Code, rr.Body.String())
	}
}
