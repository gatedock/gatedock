package discovery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatedock/gatedock/internal/assertion"
)

func TestDiscoverSendsGatewayAssertion(t *testing.T) {
	signer, err := assertion.NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}
	jwks, err := json.Marshal(signer.JWKS())
	if err != nil {
		t.Fatal(err)
	}

	var saw string
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		saw = r.Header.Get("X-GateDock-Assertion")
		if r.Header.Get("X-GateDock-Discovery-Key") != "" {
			t.Errorf("discovery key header still sent")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Signed"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client := &Client{Signer: signer}
	res, err := client.Discover(context.Background(), srv.URL, "", "signed", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Doc.Name != "Signed" {
		t.Fatalf("name=%q", res.Doc.Name)
	}
	if saw == "" {
		t.Fatal("missing discovery assertion")
	}
	claims, err := assertion.Verify(saw, jwks, "signed")
	if err != nil {
		t.Fatal(err)
	}
	if claims.CallerType != assertion.CallerGateway || claims.Purpose != assertion.PurposeDiscovery {
		t.Fatalf("claims=%+v", claims)
	}
	if claims.Issuer != "https://gatedock.example" {
		t.Fatalf("iss=%q", claims.Issuer)
	}
	wantURL := assertion.NormalizeBaseURL(srv.URL)
	if !assertion.AudienceContains(claims.Audience, wantURL) {
		t.Fatalf("aud=%v want %q", claims.Audience, wantURL)
	}
}

func TestDiscoverDoesNotSendAssertionOffOrigin(t *testing.T) {
	signer, err := assertion.NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}
	var offOrigin string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		offOrigin = r.Header.Get("X-GateDock-Assertion")
		_ = json.NewEncoder(w).Encode([]map[string]string{{"path": "/X", "label": "X"}})
	}))
	t.Cleanup(other.Close)

	client := &Client{Signer: signer}
	_, err = client.FetchMCPTools(context.Background(), "http://app.example", other.URL+"/mcp", "app")
	if err == nil {
		t.Fatal("expected off-origin MCP fetch to fail without a tools payload")
	}
	if offOrigin != "" {
		t.Fatal("assertion sent off the Docked App origin")
	}
}
