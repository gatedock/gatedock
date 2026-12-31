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
		t.Fatal("html accept should be a browser document when Sec-Fetch is absent")
	}

	nav := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	nav.Header.Set("Sec-Fetch-Mode", "navigate")
	nav.Header.Set("Sec-Fetch-Dest", "document")
	if !isBrowserDocument(nav) {
		t.Fatal("navigate document should be a browser document")
	}

	iframe := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	iframe.Header.Set("Sec-Fetch-Mode", "navigate")
	iframe.Header.Set("Sec-Fetch-Dest", "iframe")
	if !isBrowserDocument(iframe) {
		t.Fatal("navigate iframe should be a browser document")
	}

	head := httptest.NewRequest(http.MethodHead, "/apps/audit/", nil)
	head.Header.Set("Sec-Fetch-Mode", "navigate")
	head.Header.Set("Sec-Fetch-Dest", "document")
	if !isBrowserDocument(head) {
		t.Fatal("HEAD document should be a browser document")
	}

	navOnly := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	navOnly.Header.Set("Sec-Fetch-Mode", "navigate")
	if isBrowserDocument(navOnly) {
		t.Fatal("navigate without document/iframe dest must not be a browser document")
	}

	destOnly := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	destOnly.Header.Set("Sec-Fetch-Dest", "document")
	destOnly.Header.Set("Accept", "text/html")
	if isBrowserDocument(destOnly) {
		t.Fatal("document dest without navigate must not be a browser document")
	}

	fetch := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	fetch.Header.Set("Accept", "text/html")
	fetch.Header.Set("Sec-Fetch-Mode", "cors")
	fetch.Header.Set("Sec-Fetch-Dest", "empty")
	if isBrowserDocument(fetch) {
		t.Fatal("background fetch must not be a browser document")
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

func TestIsTopLevelDocumentNav(t *testing.T) {
	nav := httptest.NewRequest(http.MethodGet, "/apps/calc/", nil)
	nav.Header.Set("Sec-Fetch-Mode", "navigate")
	nav.Header.Set("Sec-Fetch-Dest", "document")
	if !isTopLevelDocumentNav(nav) {
		t.Fatal("navigate document should be a top-level navigation")
	}

	head := httptest.NewRequest(http.MethodHead, "/apps/calc/", nil)
	head.Header.Set("Sec-Fetch-Mode", "navigate")
	head.Header.Set("Sec-Fetch-Dest", "document")
	if !isTopLevelDocumentNav(head) {
		t.Fatal("HEAD document should be a top-level navigation")
	}

	html := httptest.NewRequest(http.MethodGet, "/apps/calc/", nil)
	html.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	if !isTopLevelDocumentNav(html) {
		t.Fatal("html accept should be a top-level navigation when Sec-Fetch is absent")
	}

	iframe := httptest.NewRequest(http.MethodGet, "/apps/calc/", nil)
	iframe.Header.Set("Sec-Fetch-Mode", "navigate")
	iframe.Header.Set("Sec-Fetch-Dest", "iframe")
	if isTopLevelDocumentNav(iframe) {
		t.Fatal("iframe dest must not be a top-level navigation")
	}

	fetch := httptest.NewRequest(http.MethodGet, "/apps/calc/", nil)
	fetch.Header.Set("Accept", "text/html")
	fetch.Header.Set("Sec-Fetch-Mode", "cors")
	fetch.Header.Set("Sec-Fetch-Dest", "empty")
	if isTopLevelDocumentNav(fetch) {
		t.Fatal("background fetch must not be a top-level navigation")
	}
}
