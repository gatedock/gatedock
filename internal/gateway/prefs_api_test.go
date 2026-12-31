package gateway_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestMePreferencesAuthIsolationAndLimits(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	rr := doJSON(t, h, http.MethodGet, "/api/me/preferences/grid/iam.users", nil, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET: %d %s", rr.Code, rr.Body.String())
	}

	admin := login(t, h)
	missing := doJSON(t, h, http.MethodGet, "/api/me/preferences/grid/iam.users", admin, "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing pref: %d %s", missing.Code, missing.Body.String())
	}

	badNS := doJSON(t, h, http.MethodGet, "/api/me/preferences/bad$key", admin, "")
	if badNS.Code != http.StatusBadRequest {
		t.Fatalf("invalid namespace: %d %s", badNS.Code, badNS.Body.String())
	}
	badKey := doJSON(t, h, http.MethodPut, "/api/me/preferences/grid/bad$key", admin, `{"ok":true}`)
	if badKey.Code != http.StatusBadRequest {
		t.Fatalf("invalid key: %d %s", badKey.Code, badKey.Body.String())
	}

	put := doJSON(t, h, http.MethodPut, "/api/me/preferences/grid/iam.users", admin, `{"columnOrder":["username"]}`)
	if put.Code != 200 {
		t.Fatalf("put: %d %s", put.Code, put.Body.String())
	}
	got := doJSON(t, h, http.MethodGet, "/api/me/preferences/grid/iam.users", admin, "")
	if got.Code != 200 {
		t.Fatalf("get: %d %s", got.Code, got.Body.String())
	}
	var pref store.UserPreference
	if err := json.Unmarshal(got.Body.Bytes(), &pref); err != nil {
		t.Fatal(err)
	}
	if pref.Namespace != "grid" || pref.Key != "iam.users" || !strings.Contains(string(pref.Value), "username") {
		t.Fatalf("pref=%+v", pref)
	}

	listed := doJSON(t, h, http.MethodGet, "/api/me/preferences/grid", admin, "")
	if listed.Code != 200 {
		t.Fatalf("list: %d %s", listed.Code, listed.Body.String())
	}
	var list struct {
		Preferences []store.UserPreference `json:"preferences"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Preferences) != 1 || list.Preferences[0].Key != "iam.users" {
		t.Fatalf("list=%+v", list.Preferences)
	}

	other := seedLocalUser(t, st, "prefs-other", "prefs-other-pw")
	_ = other
	otherCookie := loginAs(t, h, "prefs-other", "prefs-other-pw")
	isolated := doJSON(t, h, http.MethodGet, "/api/me/preferences/grid/iam.users", otherCookie, "")
	if isolated.Code != http.StatusNotFound {
		t.Fatalf("other user should not see admin pref: %d %s", isolated.Code, isolated.Body.String())
	}
	otherPut := doJSON(t, h, http.MethodPut, "/api/me/preferences/grid/iam.users", otherCookie, `{"columnOrder":["email"]}`)
	if otherPut.Code != 200 {
		t.Fatalf("other put: %d %s", otherPut.Code, otherPut.Body.String())
	}
	adminAgain := doJSON(t, h, http.MethodGet, "/api/me/preferences/grid/iam.users", admin, "")
	if !strings.Contains(adminAgain.Body.String(), "username") {
		t.Fatalf("admin pref overwritten: %s", adminAgain.Body.String())
	}

	tooBig := `"` + strings.Repeat("a", 33<<10) + `"`
	large := doJSON(t, h, http.MethodPut, "/api/me/preferences/grid/iam.users", admin, tooBig)
	if large.Code != http.StatusRequestEntityTooLarge && large.Code != http.StatusBadRequest {
		t.Fatalf("oversize: %d %s", large.Code, large.Body.String())
	}

	del := doJSON(t, h, http.MethodDelete, "/api/me/preferences/grid/iam.users", admin, "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", del.Code, del.Body.String())
	}
	gone := doJSON(t, h, http.MethodGet, "/api/me/preferences/grid/iam.users", admin, "")
	if gone.Code != http.StatusNotFound {
		t.Fatalf("deleted pref still present: %d %s", gone.Code, gone.Body.String())
	}

	oldPrefs := doJSON(t, h, http.MethodGet, "/api/me/prefs/iam.users", admin, "")
	if oldPrefs.Code != http.StatusNotFound {
		t.Fatalf("old prefs API should be gone: %d %s", oldPrefs.Code, oldPrefs.Body.String())
	}
	oldPatch := doJSON(t, h, http.MethodPatch, "/api/me/preferences", admin, `{"namespace":"console","preferences":{"sidebar_collapsed":true}}`)
	if oldPatch.Code != http.StatusNotFound {
		t.Fatalf("old PATCH should be gone: %d %s", oldPatch.Code, oldPatch.Body.String())
	}

	events, err := st.ListAudit(t.Context(), store.AuditFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Path == "preferences.update" && strings.Contains(e.AuditNote, "grid") && strings.Contains(e.AuditNote, "iam.users") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected preferences.update audit note with namespace and key")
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
