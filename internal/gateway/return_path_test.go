package gateway

import "testing"

func TestSafeReturnPath(t *testing.T) {
	cases := map[string]string{
		"":                        "/",
		"/":                       "/",
		"/apps/iam/":              "/apps/iam/",
		"/apps/fixture-ssr/?x=1":  "/apps/fixture-ssr/?x=1",
		"https://evil.example/":   "/",
		"//evil.example/phish":    "/",
		"/\\evil":                 "/",
		" /apps/ok":               "/apps/ok",
		"/login?return=https://x": "/",
		"/login":                  "/",
		"/logged-out":             "/",
		"/logout":                 "/",
		"/.well-known/appspecific/com.chrome.devtools.json": "/",
		"/.well-known/jwks.json":                            "/",
		"/api/console/me":                                   "/",
		"/api/auth/login":                                   "/",
		"/auth/oidc/callback":                               "/",
		"/console/ui/v1/gatedock-ui.js":                     "/",
		"/_gatedock/gatedock.js":                            "/",
		"/favicon.svg":                                      "/",
		"/assets/index.js":                                  "/",
		"http://localhost/apps/x":                           "/",
		"/apps/foo\\bar":                                    "/",
		"/%2f%2fevil.example":                               "/",
		"/%2F%2Fevil.example/phish":                         "/",
		"/apps/iam/%2e%2e":                                  "/apps/iam/%2e%2e",
	}
	for in, want := range cases {
		if got := SafeReturnPath(in); got != want {
			t.Errorf("SafeReturnPath(%q)=%q want %q", in, got, want)
		}
	}
}

func TestLoginURL(t *testing.T) {
	if got := loginURL("/"); got != "/login" {
		t.Fatalf("loginURL(/)=%q", got)
	}
	if got := loginURL("/apps/iam/"); got != "/login?return=%2Fapps%2Fiam%2F" {
		t.Fatalf("loginURL=%q", got)
	}
	if got := loginURL("https://evil.example"); got != "/login" {
		t.Fatalf("open redirect leaked: %q", got)
	}
	if got := loginURLReason("/apps/audit/", "expired"); got != "/login?return=%2Fapps%2Faudit%2F&reason=expired" {
		t.Fatalf("loginURLReason=%q", got)
	}
	if got := loginURLReason("/", "expired"); got != "/login?reason=expired" {
		t.Fatalf("loginURLReason(/)=%q", got)
	}
	if got := loginURLReason("/apps/audit/", "<script>"); got != "/login?return=%2Fapps%2Faudit%2F" {
		t.Fatalf("unknown reason leaked: %q", got)
	}
	if got := loginReasonMessage("<script>alert(1)</script>"); got != "" {
		t.Fatalf("injection mapped to %q", got)
	}
	if got := loginReasonMessage("expired"); got != "Your session expired." {
		t.Fatalf("expired message=%q", got)
	}
	if got := loginContinueMessage(true, true); got != "Sign in to continue where you left off." {
		t.Fatalf("local continue=%q", got)
	}
	if got := loginContinueMessage(false, true); got != "Sign in with your organization's account to continue." {
		t.Fatalf("sso continue=%q", got)
	}
	if got := loginContinueMessage(false, false); got != "" {
		t.Fatalf("no-auth continue=%q", got)
	}
}
