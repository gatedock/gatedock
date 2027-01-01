package gateway_test

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/gateway"
	"github.com/gatedock/gatedock/internal/sqlite"
)

func startFakeOIDCIssuer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	var issuer string
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                issuer,
			"authorization_endpoint":                issuer + "/auth",
			"token_endpoint":                        issuer + "/token",
			"jwks_uri":                              issuer + "/jwks",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	srv := httptest.NewServer(mux)
	issuer = srv.URL
	t.Cleanup(srv.Close)
	return issuer
}

func setupSSOLogin(t *testing.T, local bool, saml bool) http.Handler {
	t.Helper()
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.LocalAuth = local
	cfg.OIDC.Enabled = true
	cfg.OIDC.Issuer = startFakeOIDCIssuer(t)
	cfg.OIDC.ClientID = "gatedock"
	cfg.OIDC.RedirectURL = "http://localhost:8080/auth/oidc/callback"
	console := &mapFS{files: map[string]string{"index.html": "<html>console</html>"}}
	srv, err := gateway.New(cfg, st, console)
	if err != nil {
		t.Fatal(err)
	}
	if saml {
		// The login page only checks whether SAML is enabled. Init is not
		// required to render the provider button.
		srv.SAML.Cfg.Enabled = true
	}
	_ = srv.Registry.LoadFromStore(context.Background())
	return srv.Handler()
}

func assertSSOLoginPage(t *testing.T, body string, wantSAML bool) {
	t.Helper()
	text := html.UnescapeString(body)
	if !strings.Contains(text, "Your session expired.") {
		t.Fatalf("SSO login page missing expired alert: %s", body)
	}
	if !strings.Contains(text, "Sign in with your organization's account to continue.") {
		t.Fatalf("SSO login page missing continue hint: %s", body)
	}
	if strings.Contains(text, "Sign in to continue where you left off.") {
		t.Fatal("SSO-only login must not show the local continue hint")
	}
	if strings.Contains(text, "Redirecting you to sign in") {
		t.Fatal("SSO login page must not claim an auto-redirect")
	}
	if strings.Contains(body, `id="u"`) || strings.Contains(body, `for="u"`) {
		t.Fatal("SSO-only login must not render the local sign-in form")
	}
	if !strings.Contains(body, `href="/auth/oidc/login`) {
		t.Fatalf("SSO login page missing OIDC button: %s", body)
	}
	if wantSAML && !strings.Contains(body, `href="/auth/saml/login`) {
		t.Fatalf("SSO login page missing SAML button: %s", body)
	}
	for _, forbid := range []string{
		`http-equiv="refresh"`,
		"location.replace",
		"location.href",
		"window.location",
	} {
		if strings.Contains(body, forbid) {
			t.Fatalf("SSO login page must not auto-redirect (%q): %s", forbid, body)
		}
	}
}

func TestSSOOnlyStaleSessionRendersLoginInsteadOfRedirectingToIdP(t *testing.T) {
	h := setupSSOLogin(t, false, false)

	stale := browserGET("/")
	stale.AddCookie(&http.Cookie{Name: "gatedock_session", Value: "stale-session-id"})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, stale)
	if rr.Code != http.StatusFound {
		t.Fatalf("stale SSO session: want 302 to login, got %d loc=%q", rr.Code, rr.Header().Get("Location"))
	}
	if loc := rr.Header().Get("Location"); loc != "/login?reason=expired" {
		t.Fatalf("stale SSO session Location=%q, want login page rather than an IdP redirect", loc)
	}

	loginPage := httptest.NewRecorder()
	h.ServeHTTP(loginPage, httptest.NewRequest(http.MethodGet, rr.Header().Get("Location"), nil))
	if loginPage.Code != 200 {
		t.Fatalf("SSO login page: %d loc=%q", loginPage.Code, loginPage.Header().Get("Location"))
	}
	assertSSOLoginPage(t, loginPage.Body.String(), false)
}

func TestSSOOnlyMultipleProvidersShowPickerHint(t *testing.T) {
	h := setupSSOLogin(t, false, true)

	loginPage := httptest.NewRecorder()
	h.ServeHTTP(loginPage, httptest.NewRequest(http.MethodGet, "/login?reason=expired", nil))
	if loginPage.Code != 200 {
		t.Fatalf("SSO login page: %d", loginPage.Code)
	}
	assertSSOLoginPage(t, loginPage.Body.String(), true)
}

func TestLocalAndSSOExpiredLoginKeepsLocalContinueHint(t *testing.T) {
	h := setupSSOLogin(t, true, true)

	loginPage := httptest.NewRecorder()
	h.ServeHTTP(loginPage, httptest.NewRequest(http.MethodGet, "/login?reason=expired", nil))
	if loginPage.Code != 200 {
		t.Fatalf("login page: %d", loginPage.Code)
	}
	body := loginPage.Body.String()
	if !strings.Contains(body, "Your session expired.") || !strings.Contains(body, "Sign in to continue where you left off.") {
		t.Fatalf("local+SSO login missing local continue copy: %s", body)
	}
	if strings.Contains(body, "Sign in with your organization's account to continue.") {
		t.Fatal("local sign-in enabled must keep the local continue hint")
	}
}
