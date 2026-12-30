package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsBrowserDocument(t *testing.T) {
	html := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	html.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	if !isBrowserDocument(html) {
		t.Fatal("html accept should be a browser document")
	}

	nav := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	nav.Header.Set("Sec-Fetch-Mode", "navigate")
	if !isBrowserDocument(nav) {
		t.Fatal("navigate should be a browser document")
	}

	head := httptest.NewRequest(http.MethodHead, "/apps/audit/", nil)
	head.Header.Set("Sec-Fetch-Dest", "document")
	if !isBrowserDocument(head) {
		t.Fatal("HEAD document should be a browser document")
	}

	jsonReq := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	jsonReq.Header.Set("Accept", "application/json")
	if isBrowserDocument(jsonReq) {
		t.Fatal("json accept must not be a browser document")
	}

	post := httptest.NewRequest(http.MethodPost, "/apps/audit/", nil)
	post.Header.Set("Accept", "text/html")
	if isBrowserDocument(post) {
		t.Fatal("POST must not be a browser document")
	}

	mixed := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	mixed.Header.Set("Accept", "application/json, text/html;q=0.1")
	if isBrowserDocument(mixed) {
		t.Fatal("json-preferring accept must not be a browser document")
	}
}
