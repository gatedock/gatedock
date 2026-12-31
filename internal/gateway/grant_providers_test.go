package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func startPermFixture(t *testing.T, name string, permissions []string) *httptest.Server {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          name,
				"defaultUIMode": "api-only",
				"permissions":   permissions,
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)
	return upstream
}

func TestDisableSoleProviderExcludesGrantAndReenableRestores(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	books := startPermFixture(t, "Books", []string{"/Routes/{app-id}", "/Accounting/800101"})
	ledger := startPermFixture(t, "Ledger", []string{"/Routes/{app-id}", "/Accounting/800101"})

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"ledger","base_url":"`+ledger.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create ledger: %d %s", rr.Code, rr.Body.String())
	}

	user := seedLocalUser(t, st, "grant-user", "grant-pw")
	for _, path := range []string{"/Routes/books", "/Accounting/800101", "/Accounting/*"} {
		body := `{"principal_type":"user","principal_id":"` + user.ID + `","path":"` + path + `"}`
		if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin, body); rr.Code != 200 {
			t.Fatalf("grant %s: %d %s", path, rr.Code, rr.Body.String())
		}
	}
	reloadPolicy(t, srv)
	if !srv.Engine.Snapshot().Allows(user.ID, "/Routes/books") {
		t.Fatal("sole grant should apply while books is enabled")
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/books", admin, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable books: %d %s", rr.Code, rr.Body.String())
	}
	reloadPolicy(t, srv)
	snap := srv.Engine.Snapshot()
	if snap.Allows(user.ID, "/Routes/books") {
		t.Fatal("sole-provider disable should exclude /Routes/books")
	}
	if !snap.Allows(user.ID, "/Accounting/800101") {
		t.Fatal("shared provider should keep /Accounting/800101")
	}
	if !snap.Allows(user.ID, "/Accounting/999") {
		t.Fatal("wildcard grant should stay active")
	}

	listed := doJSON(t, h, http.MethodGet, "/apps/iam/api/grants?principal_id="+user.ID, admin, "")
	if listed.Code != 200 {
		t.Fatalf("list grants: %d %s", listed.Code, listed.Body.String())
	}
	var grants []store.Grant
	if err := json.Unmarshal(listed.Body.Bytes(), &grants); err != nil {
		t.Fatal(err)
	}
	foundInactive := false
	for _, g := range grants {
		if g.Path == "/Routes/books" {
			if g.Status != iam.GrantStatusInactive || g.StatusNote != iam.GrantNoteProviderDisabled {
				t.Fatalf("expected inactive marker, got %+v", g)
			}
			foundInactive = true
		}
		if g.Path == "/Accounting/800101" && g.Status != "" {
			t.Fatalf("shared grant should stay active: %+v", g)
		}
		if g.Path == "/Accounting/*" && g.Status != "" {
			t.Fatalf("wildcard should stay active: %+v", g)
		}
	}
	if !foundInactive {
		t.Fatal("missing inactive grant in list")
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/books", admin, `{"enabled":true}`); rr.Code != 200 {
		t.Fatalf("enable books: %d %s", rr.Code, rr.Body.String())
	}
	reloadPolicy(t, srv)
	if !srv.Engine.Snapshot().Allows(user.ID, "/Routes/books") {
		t.Fatal("re-enable should restore the sole-provider grant")
	}
}

func TestSoleGrantsAPIAndDeleteCleanup(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	books := startPermFixture(t, "Books", []string{"/Routes/{app-id}", "/Accounting/800101"})
	ledger := startPermFixture(t, "Ledger", []string{"/Routes/{app-id}", "/Accounting/800101"})

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"ledger","base_url":"`+ledger.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create ledger: %d %s", rr.Code, rr.Body.String())
	}

	user := seedLocalUser(t, st, "cleanup-user", "cleanup-pw")
	for _, path := range []string{"/Routes/books", "/Accounting/800101", "/Accounting/*"} {
		body := `{"principal_type":"user","principal_id":"` + user.ID + `","path":"` + path + `"}`
		if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin, body); rr.Code != 200 {
			t.Fatalf("grant %s: %d %s", path, rr.Code, rr.Body.String())
		}
	}

	soleRR := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/books/sole-grants", admin, "")
	if soleRR.Code != 200 {
		t.Fatalf("sole-grants: %d %s", soleRR.Code, soleRR.Body.String())
	}
	var sole struct {
		AppID  string `json:"app_id"`
		Grants []struct {
			Path string `json:"path"`
		} `json:"grants"`
	}
	if err := json.Unmarshal(soleRR.Body.Bytes(), &sole); err != nil {
		t.Fatal(err)
	}
	if sole.AppID != "books" || len(sole.Grants) != 1 || sole.Grants[0].Path != "/Routes/books" {
		t.Fatalf("sole grants: %+v", sole)
	}

	keep := doJSON(t, h, http.MethodDelete, "/apps/inventory/api/apps/books?delete_grants=false", admin, "")
	if keep.Code != 200 {
		t.Fatalf("delete keep grants: %d %s", keep.Code, keep.Body.String())
	}
	left, err := st.ListGrants(context.Background(), store.GrantFilter{PrincipalID: user.ID})
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]store.Grant{}
	for _, g := range left {
		have[g.Path] = g
	}
	if _, ok := have["/Routes/books"]; !ok {
		t.Fatal("unchecked delete should keep the sole grant")
	}

	listed := doJSON(t, h, http.MethodGet, "/apps/iam/api/grants?principal_id="+user.ID, admin, "")
	var annotated []store.Grant
	if err := json.Unmarshal(listed.Body.Bytes(), &annotated); err != nil {
		t.Fatal(err)
	}
	foundOrphan := false
	for _, g := range annotated {
		if g.Path == "/Routes/books" {
			if g.Status != iam.GrantStatusOrphaned || g.StatusNote != iam.GrantNoteNoProvider {
				t.Fatalf("kept grant should be orphaned: %+v", g)
			}
			foundOrphan = true
		}
	}
	if !foundOrphan {
		t.Fatal("missing orphaned grant")
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("recreate books: %d %s", rr.Code, rr.Body.String())
	}
	del := doJSON(t, h, http.MethodDelete, "/apps/inventory/api/apps/books?delete_grants=true", admin, "")
	if del.Code != 200 {
		t.Fatalf("delete with grant cleanup: %d %s", del.Code, del.Body.String())
	}
	left, err = st.ListGrants(context.Background(), store.GrantFilter{PrincipalID: user.ID})
	if err != nil {
		t.Fatal(err)
	}
	have = map[string]store.Grant{}
	for _, g := range left {
		have[g.Path] = g
	}
	if _, ok := have["/Routes/books"]; ok {
		t.Fatal("default delete should remove sole-provided grants")
	}
	if _, ok := have["/Accounting/800101"]; !ok {
		t.Fatal("shared path must stay")
	}
	if _, ok := have["/Accounting/*"]; !ok {
		t.Fatal("wildcard must stay")
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	sawDelete := false
	sawGrant := false
	for _, e := range events {
		if e.Path == "app.delete" && strings.Contains(e.AuditNote, "books") {
			sawDelete = true
		}
		if e.Path == "grant.delete" && strings.Contains(e.AuditNote, "/Routes/books") {
			sawGrant = true
		}
	}
	if !sawDelete {
		t.Fatal("missing app.delete audit")
	}
	if !sawGrant {
		t.Fatal("missing grant.delete audit for removed sole grant")
	}
}
