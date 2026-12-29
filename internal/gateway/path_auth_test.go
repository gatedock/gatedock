package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestPathAuthNoRoutesAppIsLockedDown(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Bare"})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("bare-ok"))
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"bare","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	user := seedLocalUser(t, st, "bare-user", "pw")
	cookie := loginAs(t, h, "bare-user", "pw")
	denied := doJSON(t, h, http.MethodGet, "/apps/bare/secret", cookie, "")
	if denied.Code != http.StatusForbidden {
		t.Fatalf("ungranted path: want 403, got %d %s", denied.Code, denied.Body.String())
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "bare", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Decision == "deny" && e.DenyReason == store.DenyMissingPermission && strings.Contains(e.AuditNote, "required /Routes/bare/secret") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("deny audit missing required path: %+v", events)
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"user","principal_id":"`+user.ID+`","path":"/Routes/bare/api/*"}`); rr.Code != 200 {
		t.Fatalf("grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/bare/api/add", cookie, ""); rr.Code != 200 {
		t.Fatalf("api subtree: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/bare/ui/app.js", cookie, ""); rr.Code != http.StatusForbidden {
		t.Fatalf("ui outside api subtree: want 403, got %d", rr.Code)
	}
}

func TestPathAuthCanonicalizesAndRejectsTraversal(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	var seen string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "Canon"})
			return
		}
		seen = r.URL.Path
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"canon","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	ok := doJSON(t, h, http.MethodGet, "/apps/canon/foo/../api/add", admin, "")
	if ok.Code != 200 {
		t.Fatalf("dotdot resolve: %d %s", ok.Code, ok.Body.String())
	}
	if seen != "/api/add" {
		t.Fatalf("forwarded path %q, want /api/add", seen)
	}

	bad := doJSON(t, h, http.MethodGet, "/apps/canon/%2e%2e/iam", admin, "")
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("encoded dots: want 400, got %d %s", bad.Code, bad.Body.String())
	}
	slash := doJSON(t, h, http.MethodGet, "/apps/canon/foo%2fbar", admin, "")
	if slash.Code != http.StatusBadRequest {
		t.Fatalf("encoded slash: want 400, got %d %s", slash.Code, slash.Body.String())
	}
}

func TestIgnoredRoutesMetadataStillLoads(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name": "Legacy",
				"routes": []map[string]any{
					{"path": "/*", "methods": []string{"GET"}, "requires": "/Routes/{app-id}/App"},
				},
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("legacy-ok"))
	}))
	t.Cleanup(upstream.Close)
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"legacy","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("legacy routes metadata should load: %d %s", create.Code, create.Body.String())
	}
	rr := doJSON(t, h, http.MethodGet, "/apps/legacy/", admin, "")
	if rr.Code != 200 {
		t.Fatalf("admin /* should still reach legacy app: %d %s", rr.Code, rr.Body.String())
	}
}
