package gateway_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestMePrefsAuthIsolationAndLimits(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	rr := doJSON(t, h, http.MethodGet, "/api/me/prefs/iam.users", nil, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET: %d %s", rr.Code, rr.Body.String())
	}

	admin := login(t, h)
	missing := doJSON(t, h, http.MethodGet, "/api/me/prefs/iam.users", admin, "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing pref: %d %s", missing.Code, missing.Body.String())
	}

	badKey := doJSON(t, h, http.MethodPut, "/api/me/prefs/bad$key", admin, `{"value":{"ok":true}}`)
	if badKey.Code != http.StatusBadRequest {
		t.Fatalf("invalid key: %d %s", badKey.Code, badKey.Body.String())
	}

	put := doJSON(t, h, http.MethodPut, "/api/me/prefs/iam.users", admin, `{"value":{"columnOrder":["username"]}}`)
	if put.Code != 200 {
		t.Fatalf("put: %d %s", put.Code, put.Body.String())
	}
	got := doJSON(t, h, http.MethodGet, "/api/me/prefs/iam.users", admin, "")
	if got.Code != 200 {
		t.Fatalf("get: %d %s", got.Code, got.Body.String())
	}
	var pref store.UserPref
	if err := json.Unmarshal(got.Body.Bytes(), &pref); err != nil {
		t.Fatal(err)
	}
	if pref.Key != "iam.users" || !strings.Contains(string(pref.Value), "username") {
		t.Fatalf("pref=%+v", pref)
	}

	other := seedLocalUser(t, st, "prefs-other", "prefs-other-pw")
	_ = other
	otherCookie := loginAs(t, h, "prefs-other", "prefs-other-pw")
	isolated := doJSON(t, h, http.MethodGet, "/api/me/prefs/iam.users", otherCookie, "")
	if isolated.Code != http.StatusNotFound {
		t.Fatalf("other user should not see admin pref: %d %s", isolated.Code, isolated.Body.String())
	}
	otherPut := doJSON(t, h, http.MethodPut, "/api/me/prefs/iam.users", otherCookie, `{"value":{"columnOrder":["email"]}}`)
	if otherPut.Code != 200 {
		t.Fatalf("other put: %d %s", otherPut.Code, otherPut.Body.String())
	}
	adminAgain := doJSON(t, h, http.MethodGet, "/api/me/prefs/iam.users", admin, "")
	if !strings.Contains(adminAgain.Body.String(), "username") {
		t.Fatalf("admin pref overwritten: %s", adminAgain.Body.String())
	}

	tooBig := `{"value":"` + strings.Repeat("a", 33<<10) + `"}`
	large := doJSON(t, h, http.MethodPut, "/api/me/prefs/iam.users", admin, tooBig)
	if large.Code != http.StatusRequestEntityTooLarge && large.Code != http.StatusBadRequest {
		t.Fatalf("oversize: %d %s", large.Code, large.Body.String())
	}
}

func TestConsoleUIRuntime(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	js := doJSON(t, h, http.MethodGet, "/console/ui/v1/gatedock-ui.js", nil, "")
	if js.Code != 200 {
		t.Fatalf("runtime js: %d %s", js.Code, js.Body.String())
	}
	if !strings.Contains(js.Body.String(), "DataGrid") && !strings.Contains(js.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("unexpected runtime response content-type=%q", js.Header().Get("Content-Type"))
	}
	tgz := doJSON(t, h, http.MethodGet, "/console/ui/gatedock-ui-0.1.0.tgz", nil, "")
	if tgz.Code != 200 {
		t.Fatalf("tarball: %d", tgz.Code)
	}
	if tgz.Body.Len() < 100 {
		t.Fatalf("tarball too small: %d", tgz.Body.Len())
	}
}
