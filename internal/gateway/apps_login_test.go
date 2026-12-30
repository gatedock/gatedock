package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func browserGET(path string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Dest", "document")
	return req
}

func cookieByName(rr *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rr.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestAppsBrowserNavigationRedirectsToLogin(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	req := browserGET("/apps/audit/")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("no cookie: want 302, got %d body=%q", rr.Code, rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "/login?return=%2Fapps%2Faudit%2F" {
		t.Fatalf("Location=%q", loc)
	}
	if strings.Contains(rr.Header().Get("Location"), "reason=") {
		t.Fatalf("missing session must not set reason: %q", rr.Header().Get("Location"))
	}
	ret := cookieByName(rr, "gatedock_return")
	if ret == nil || ret.Value != "/apps/audit/" {
		t.Fatalf("return cookie=%v", ret)
	}

	loginPage := httptest.NewRecorder()
	h.ServeHTTP(loginPage, httptest.NewRequest(http.MethodGet, rr.Header().Get("Location"), nil))
	if loginPage.Code != 200 {
		t.Fatalf("login page: %d", loginPage.Code)
	}
	if strings.Contains(loginPage.Body.String(), "Your session expired. Sign in to continue where you left off.") {
		t.Fatal("missing session must not show the expired message")
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "audit", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Outcome == "deny" && e.AuditNote == store.DenyUnauthenticated && e.Status == http.StatusFound {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected unauthenticated deny redirect: %+v", events)
	}
}

func TestAppsStaleSessionCookieRedirectsAndClears(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	req := browserGET("/apps/audit/")
	req.AddCookie(&http.Cookie{Name: "gatedock_session", Value: "stale-session-id"})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("stale cookie: want 302, got %d body=%q", rr.Code, rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "/login?return=%2Fapps%2Faudit%2F&reason=expired" {
		t.Fatalf("Location=%q", loc)
	}
	cleared := cookieByName(rr, "gatedock_session")
	if cleared == nil || cleared.MaxAge >= 0 && cleared.Value != "" {
		t.Fatalf("stale session cookie not cleared: %+v", cleared)
	}
	ret := cookieByName(rr, "gatedock_return")
	if ret == nil || ret.Value != "/apps/audit/" {
		t.Fatalf("return cookie=%v", ret)
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "audit", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Outcome == "deny" && e.AuditNote == store.DenySessionExpired {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected session_expired deny: %+v", events)
	}

	loginPage := httptest.NewRecorder()
	h.ServeHTTP(loginPage, httptest.NewRequest(http.MethodGet, rr.Header().Get("Location"), nil))
	if loginPage.Code != 200 {
		t.Fatalf("login page: %d", loginPage.Code)
	}
	if !strings.Contains(loginPage.Body.String(), "Your session expired. Sign in to continue where you left off.") {
		t.Fatalf("expired login page missing message: %s", loginPage.Body.String())
	}
}

func TestLoginPageMapsReasonCodesAndRejectsInjection(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	ok := httptest.NewRecorder()
	h.ServeHTTP(ok, httptest.NewRequest(http.MethodGet, "/login?reason=expired", nil))
	if ok.Code != 200 {
		t.Fatalf("expired login: %d", ok.Code)
	}
	if !strings.Contains(ok.Body.String(), "Your session expired. Sign in to continue where you left off.") {
		t.Fatalf("mapped message missing: %s", ok.Body.String())
	}

	inject := httptest.NewRecorder()
	h.ServeHTTP(inject, httptest.NewRequest(http.MethodGet, "/login?reason=%3Cscript%3Ealert(1)%3C%2Fscript%3E", nil))
	if inject.Code != 200 {
		t.Fatalf("inject login: %d", inject.Code)
	}
	body := inject.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") || strings.Contains(body, "alert(1)") {
		t.Fatalf("arbitrary reason text rendered: %s", body)
	}
	if strings.Contains(body, "Your session expired. Sign in to continue where you left off.") {
		t.Fatal("unknown reason must not show the expired message")
	}

	plain := httptest.NewRecorder()
	h.ServeHTTP(plain, httptest.NewRequest(http.MethodGet, "/login", nil))
	if strings.Contains(plain.Body.String(), "Your session expired. Sign in to continue where you left off.") {
		t.Fatal("plain login must not show the expired message")
	}
}

func TestConsoleStaleSessionRedirectsWithExpiredReason(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	missing := httptest.NewRecorder()
	h.ServeHTTP(missing, browserGET("/"))
	if missing.Code != http.StatusFound || missing.Header().Get("Location") != "/login" {
		t.Fatalf("no cookie: %d loc=%q", missing.Code, missing.Header().Get("Location"))
	}

	stale := browserGET("/")
	stale.AddCookie(&http.Cookie{Name: "gatedock_session", Value: "stale-session-id"})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, stale)
	if rr.Code != http.StatusFound {
		t.Fatalf("stale console: %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "/login?reason=expired" {
		t.Fatalf("stale console Location=%q", loc)
	}
}

func TestAppsAPIAndTokenCallersStayUnauthorized(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	cases := []struct {
		name string
		req  *http.Request
	}{
		{
			name: "json accept",
			req: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
				req.Header.Set("Accept", "application/json")
				return req
			}(),
		},
		{
			name: "fetch dest empty",
			req: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/apps/audit/api/events", nil)
				req.Header.Set("Accept", "application/json")
				req.Header.Set("Sec-Fetch-Mode", "cors")
				req.Header.Set("Sec-Fetch-Dest", "empty")
				return req
			}(),
		},
		{
			name: "post",
			req: func() *http.Request {
				req := httptest.NewRequest(http.MethodPost, "/apps/audit/", strings.NewReader("{}"))
				req.Header.Set("Accept", "text/html")
				return req
			}(),
		},
		{
			name: "bearer",
			req: func() *http.Request {
				req := browserGET("/apps/audit/")
				req.Header.Set("Authorization", "Bearer gd_thisisnotavalidtokenvalue")
				return req
			}(),
		},
		{
			name: "stale cookie json",
			req: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
				req.Header.Set("Accept", "application/json")
				req.AddCookie(&http.Cookie{Name: "gatedock_session", Value: "stale-session-id"})
				return req
			}(),
		},
	}
	for _, tc := range cases {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, tc.req)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("%s: want 401, got %d loc=%q body=%q", tc.name, rr.Code, rr.Header().Get("Location"), rr.Body.String())
		}
		if loc := rr.Header().Get("Location"); loc != "" {
			t.Fatalf("%s: redirected to %q", tc.name, loc)
		}
	}
}

func TestAppsLoginReturnsToOriginalPathAndClearsReturnCookie(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	nav := browserGET("/apps/audit/?tab=recent")
	nr := httptest.NewRecorder()
	h.ServeHTTP(nr, nav)
	if nr.Code != http.StatusFound {
		t.Fatalf("nav: %d", nr.Code)
	}
	if loc := nr.Header().Get("Location"); loc != "/login?return=%2Fapps%2Faudit%2F%3Ftab%3Drecent" {
		t.Fatalf("Location=%q", loc)
	}

	loginPage := httptest.NewRequest(http.MethodGet, "/login?return=%2Fapps%2Faudit%2F%3Ftab%3Drecent", nil)
	if c := cookieByName(nr, "gatedock_return"); c != nil {
		loginPage.AddCookie(c)
	}
	lp := httptest.NewRecorder()
	h.ServeHTTP(lp, loginPage)
	if lp.Code != 200 {
		t.Fatalf("login page: %d", lp.Code)
	}

	body := bytes.NewBufferString(`{"username":"admin","password":"admin","return":"/apps/audit/?tab=recent"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	if c := cookieByName(lp, "gatedock_return"); c != nil {
		req.AddCookie(c)
	} else if c := cookieByName(nr, "gatedock_return"); c != nil {
		req.AddCookie(c)
	}
	lr := httptest.NewRecorder()
	h.ServeHTTP(lr, req)
	if lr.Code != 200 {
		t.Fatalf("login: %d %s", lr.Code, lr.Body.String())
	}
	var out map[string]string
	_ = json.Unmarshal(lr.Body.Bytes(), &out)
	if out["redirect"] != "/apps/audit/?tab=recent" {
		t.Fatalf("redirect=%q", out["redirect"])
	}
	cleared := cookieByName(lr, "gatedock_return")
	if cleared == nil || cleared.MaxAge >= 0 && cleared.Value != "" {
		t.Fatalf("return cookie not cleared: %+v", cleared)
	}

	session := cookieByName(lr, "gatedock_session")
	if session == nil {
		t.Fatal("no session cookie")
	}
	page := browserGET("/apps/audit/?tab=recent")
	page.AddCookie(session)
	pr := httptest.NewRecorder()
	h.ServeHTTP(pr, page)
	if pr.Code != 200 {
		t.Fatalf("returned page: %d %s", pr.Code, pr.Body.String())
	}
}

func TestAppsReturnPathRejectsOpenRedirect(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	req := browserGET("/login?return=https://evil.example")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("login: %d", rr.Code)
	}

	body := bytes.NewBufferString(`{"username":"admin","password":"admin","return":"https://evil.example"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	loginReq.Header.Set("Content-Type", "application/json")
	lr := httptest.NewRecorder()
	h.ServeHTTP(lr, loginReq)
	var out map[string]string
	_ = json.Unmarshal(lr.Body.Bytes(), &out)
	if out["redirect"] != "/" {
		t.Fatalf("open redirect leaked: %q", out["redirect"])
	}

	body = bytes.NewBufferString(`{"username":"admin","password":"admin","return":"//evil.example/phish"}`)
	loginReq = httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	loginReq.Header.Set("Content-Type", "application/json")
	lr = httptest.NewRecorder()
	h.ServeHTTP(lr, loginReq)
	_ = json.Unmarshal(lr.Body.Bytes(), &out)
	if out["redirect"] != "/" {
		t.Fatalf("protocol-relative redirect leaked: %q", out["redirect"])
	}
}

func TestBackgroundFetchDoesNotOverwriteReturnCookie(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()

	nav := browserGET("/apps/audit/")
	nr := httptest.NewRecorder()
	h.ServeHTTP(nr, nav)
	if nr.Code != http.StatusFound {
		t.Fatalf("nav: %d", nr.Code)
	}
	ret := cookieByName(nr, "gatedock_return")
	if ret == nil || ret.Value != "/apps/audit/" {
		t.Fatalf("return cookie=%v", ret)
	}

	fetch := httptest.NewRequest(http.MethodGet, "/apps/audit/", nil)
	fetch.Header.Set("Accept", "text/html")
	fetch.Header.Set("Sec-Fetch-Mode", "cors")
	fetch.Header.Set("Sec-Fetch-Dest", "empty")
	fetch.AddCookie(ret)
	fr := httptest.NewRecorder()
	h.ServeHTTP(fr, fetch)
	if fr.Code != http.StatusUnauthorized {
		t.Fatalf("background fetch: want 401, got %d loc=%q", fr.Code, fr.Header().Get("Location"))
	}
	if loc := fr.Header().Get("Location"); loc != "" {
		t.Fatalf("background fetch redirected to %q", loc)
	}
	if overwritten := cookieByName(fr, "gatedock_return"); overwritten != nil {
		t.Fatalf("background fetch touched return cookie: %+v", overwritten)
	}

	consoleFetch := httptest.NewRequest(http.MethodGet, "/", nil)
	consoleFetch.Header.Set("Accept", "application/json")
	consoleFetch.Header.Set("Sec-Fetch-Mode", "cors")
	consoleFetch.Header.Set("Sec-Fetch-Dest", "empty")
	consoleFetch.AddCookie(ret)
	cr := httptest.NewRecorder()
	h.ServeHTTP(cr, consoleFetch)
	if cr.Code != http.StatusUnauthorized {
		t.Fatalf("console background fetch: want 401, got %d loc=%q", cr.Code, cr.Header().Get("Location"))
	}
	if cookieByName(cr, "gatedock_return") != nil {
		t.Fatal("console background fetch touched return cookie")
	}

	loginPage := httptest.NewRequest(http.MethodGet, "/login?return=%2F.well-known%2Fappspecific%2Fcom.chrome.devtools.json", nil)
	loginPage.AddCookie(ret)
	lp := httptest.NewRecorder()
	h.ServeHTTP(lp, loginPage)
	if lp.Code != 200 {
		t.Fatalf("login page: %d", lp.Code)
	}
	if overwritten := cookieByName(lp, "gatedock_return"); overwritten != nil && overwritten.Value != "/apps/audit/" && overwritten.MaxAge >= 0 {
		t.Fatalf("rejected return query overwrote cookie: %+v", overwritten)
	}
}

func TestChromeDevToolsProbeIsPlainNotFound(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/.well-known/appspecific/com.chrome.devtools.json", nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.AddCookie(&http.Cookie{Name: "gatedock_return", Value: "/apps/audit/"})
	req.AddCookie(&http.Cookie{Name: "gatedock_session", Value: "stale-session-id"})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("devtools probe: want 404, got %d loc=%q body=%q", rr.Code, rr.Header().Get("Location"), rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "" {
		t.Fatalf("devtools probe redirected to %q", loc)
	}
	if cookieByName(rr, "gatedock_return") != nil || cookieByName(rr, "gatedock_session") != nil {
		t.Fatalf("devtools probe set cookies: %v", rr.Result().Cookies())
	}

	nav := browserGET("/.well-known/appspecific/com.chrome.devtools.json")
	nr := httptest.NewRecorder()
	h.ServeHTTP(nr, nav)
	if nr.Code != http.StatusNotFound || nr.Header().Get("Location") != "" {
		t.Fatalf("devtools document probe: %d loc=%q", nr.Code, nr.Header().Get("Location"))
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if strings.Contains(e.Path, "com.chrome.devtools.json") {
			t.Fatalf("devtools probe was audited: %+v", e)
		}
	}
}

func TestAnonymousGrantedAppStillServesLoggedOutBrowser(t *testing.T) {
	srv, st := setupConsole(t, false)
	h := srv.Handler()
	registerDemoApp(t, srv, st)
	grantAnonymous(t, st, "/Routes/demo/*")
	reloadPolicy(t, srv)

	req := browserGET("/apps/demo/")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("anonymous granted browser nav: %d %s loc=%q", rr.Code, rr.Body.String(), rr.Header().Get("Location"))
	}
}
