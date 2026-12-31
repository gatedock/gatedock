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
	return startRoleFixture(t, name, permissions, nil)
}

func startRoleFixture(t *testing.T, name string, permissions []string, roles []map[string]any) *httptest.Server {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			doc := map[string]any{
				"name":          name,
				"defaultUIMode": "api-only",
				"permissions":   permissions,
			}
			if len(roles) > 0 {
				doc["roles"] = roles
			}
			_ = json.NewEncoder(w).Encode(doc)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)
	return upstream
}

func findRoleBySlug(t *testing.T, st store.Store, slug string) store.Role {
	t.Helper()
	roles, err := st.ListRoles(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roles {
		if r.Slug == slug {
			return r
		}
	}
	t.Fatalf("missing role %s", slug)
	return store.Role{}
}

func TestDisableLeavesDirectGrantsAndExcludesManagedRoles(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	books := startRoleFixture(t, "Books", []string{"/Routes/{app-id}", "/Accounting/800101"}, []map[string]any{
		{"roleId": "viewer", "name": "Books Viewer", "permissions": []string{"/Routes/{app-id}", "/Accounting/800101"}},
	})
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books: %d %s", rr.Code, rr.Body.String())
	}

	role := findRoleBySlug(t, st, "books:viewer")
	user := seedLocalUser(t, st, "managed-user", "managed-pw")
	if err := st.AssignRole(context.Background(), store.PrincipalUser, user.ID, role.ID); err != nil {
		t.Fatal(err)
	}
	direct := seedLocalUser(t, st, "direct-user", "direct-pw")
	for _, path := range []string{"/Routes/books", "/Accounting/800101"} {
		body := `{"principal_type":"user","principal_id":"` + direct.ID + `","path":"` + path + `"}`
		if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin, body); rr.Code != 200 {
			t.Fatalf("grant %s: %d %s", path, rr.Code, rr.Body.String())
		}
	}
	createCustom := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"helpdesk","label":"Helpdesk"}`)
	if createCustom.Code != 200 {
		t.Fatalf("create custom role: %d %s", createCustom.Code, createCustom.Body.String())
	}
	var custom store.Role
	if err := json.Unmarshal(createCustom.Body.Bytes(), &custom); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+custom.ID+"/inherits", admin, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("inherit managed role: %d %s", rr.Code, rr.Body.String())
	}
	reloadPolicy(t, srv)
	if !srv.Engine.Snapshot().Allows(user.ID, "/Accounting/800101") || !srv.Engine.Snapshot().Allows(custom.ID, "/Routes/books") {
		t.Fatal("enabled managed role should grant assignees and inheriting roles")
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/books", admin, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable books: %d %s", rr.Code, rr.Body.String())
	}
	reloadPolicy(t, srv)
	snap := srv.Engine.Snapshot()
	if snap.Allows(user.ID, "/Accounting/800101") || snap.Allows(user.ID, "/Routes/books") {
		t.Fatal("disabled app managed role should grant nothing to assignees")
	}
	if snap.Allows(custom.ID, "/Accounting/800101") || snap.Allows(role.ID, "/Routes/books") {
		t.Fatal("disabled app managed role should grant nothing to inheriting roles")
	}
	if !snap.Allows(direct.ID, "/Routes/books") || !snap.Allows(direct.ID, "/Accounting/800101") {
		t.Fatal("direct grants must stay active while the app is disabled")
	}
	stored, err := st.GetPrincipal(context.Background(), role.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != store.PrincipalActive {
		t.Fatalf("disable must not rewrite stored role status: %+v", stored)
	}

	listed := doJSON(t, h, http.MethodGet, "/apps/iam/api/principals", admin, "")
	if listed.Code != 200 {
		t.Fatalf("principals: %d %s", listed.Code, listed.Body.String())
	}
	var rows []struct {
		ID         string `json:"id"`
		Status     string `json:"status"`
		StatusNote string `json:"status_note"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	foundRole := false
	for _, row := range rows {
		if row.ID == role.ID {
			if row.Status != iam.RoleStatusInactive || row.StatusNote != iam.RoleNoteAppDisabled {
				t.Fatalf("managed role should be inactive: %+v", row)
			}
			foundRole = true
		}
	}
	if !foundRole {
		t.Fatal("missing managed role in principals list")
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/books", admin, `{"enabled":true}`); rr.Code != 200 {
		t.Fatalf("enable books: %d %s", rr.Code, rr.Body.String())
	}
	reloadPolicy(t, srv)
	if !srv.Engine.Snapshot().Allows(user.ID, "/Accounting/800101") || !srv.Engine.Snapshot().Allows(custom.ID, "/Routes/books") {
		t.Fatal("re-enable should restore the managed role")
	}
}

func TestDisabledAppPrincipalDeniesPATUntilReenabled(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	books := startPermFixture(t, "Books", []string{"/Routes/{app-id}"})
	ledger := startPermFixture(t, "Ledger", []string{"/Routes/{app-id}"})
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"ledger","base_url":"`+ledger.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create ledger: %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin, `{"principal_type":"app","principal_id":"books","path":"/Routes/ledger/direct"}`); rr.Code != 200 {
		t.Fatalf("direct app grant: %d %s", rr.Code, rr.Body.String())
	}
	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"ledger-reader","label":"Ledger Reader"}`)
	if roleRR.Code != 200 {
		t.Fatalf("role: %d %s", roleRR.Code, roleRR.Body.String())
	}
	var role store.Role
	if err := json.Unmarshal(roleRR.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin, `{"principal_type":"role","principal_id":"`+role.ID+`","path":"/Routes/ledger/inherited"}`); rr.Code != 200 {
		t.Fatalf("role grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/apps/books/roles", admin, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("assign app role: %d %s", rr.Code, rr.Body.String())
	}

	tokRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin, `{"name":"books-pat","owner_type":"app","owner_id":"books"}`)
	if tokRR.Code != 200 {
		t.Fatalf("app token: %d %s", tokRR.Code, tokRR.Body.String())
	}
	var created struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(tokRR.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Token == "" {
		t.Fatal("missing app token")
	}

	call := func(path string, obo bool) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+created.Token)
		if obo {
			req.Header.Set("X-GateDock-On-Behalf-Of", "user-assertion")
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr.Code
	}
	if code := call("/apps/ledger/direct", false); code != 200 {
		t.Fatalf("enabled app PAT direct: %d", code)
	}
	if code := call("/apps/ledger/inherited", true); code != 200 {
		t.Fatalf("enabled app PAT inherited: %d", code)
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/books", admin, `{"enabled":false}`); rr.Code != 200 {
		t.Fatalf("disable books: %d %s", rr.Code, rr.Body.String())
	}
	reloadPolicy(t, srv)
	stored, err := st.GetPrincipal(context.Background(), "books")
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != store.PrincipalActive {
		t.Fatalf("disable must not rewrite stored app principal status: %+v", stored)
	}
	if srv.Engine.Snapshot().Allows("books", "/Routes/ledger/direct") || srv.Engine.Snapshot().Allows("books", "/Routes/ledger/inherited") {
		t.Fatal("disabled app principal should authorize nothing")
	}
	if code := call("/apps/ledger/direct", false); code == 200 {
		t.Fatal("disabled app PAT should be denied")
	}
	if code := call("/apps/ledger/inherited", true); code == 200 {
		t.Fatal("disabled app on-behalf-of call should be denied")
	}

	listed := doJSON(t, h, http.MethodGet, "/apps/iam/api/principals", admin, "")
	if listed.Code != 200 {
		t.Fatalf("principals: %d %s", listed.Code, listed.Body.String())
	}
	var rows []struct {
		ID         string `json:"id"`
		Type       string `json:"type"`
		Status     string `json:"status"`
		StatusNote string `json:"status_note"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if row.Type == store.PrincipalApp && row.ID == "books" {
			if row.Status != iam.RoleStatusInactive || row.StatusNote != iam.RoleNoteAppDisabled {
				t.Fatalf("disabled app principal should be inactive: %+v", row)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("missing books app principal")
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/books", admin, `{"enabled":true}`); rr.Code != 200 {
		t.Fatalf("enable books: %d %s", rr.Code, rr.Body.String())
	}
	reloadPolicy(t, srv)
	if code := call("/apps/ledger/direct", false); code != 200 {
		t.Fatalf("re-enabled app PAT direct: %d", code)
	}
	if code := call("/apps/ledger/inherited", true); code != 200 {
		t.Fatalf("re-enabled app PAT inherited: %d", code)
	}
}

func TestDeletePreviewAndRoutesGrantCleanup(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	books := startRoleFixture(t, "Books", []string{"/Routes/{app-id}", "/Accounting/800101"}, []map[string]any{
		{"roleId": "viewer", "name": "Books Viewer", "permissions": []string{"/Routes/{app-id}"}},
	})
	books2 := startPermFixture(t, "Books Two", []string{"/Routes/{app-id}"})
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books2","base_url":"`+books2.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books2: %d %s", rr.Code, rr.Body.String())
	}

	role := findRoleBySlug(t, st, "books:viewer")
	user := seedLocalUser(t, st, "cleanup-user", "cleanup-pw")
	if err := st.AssignRole(context.Background(), store.PrincipalUser, user.ID, role.ID); err != nil {
		t.Fatal(err)
	}
	createCustom := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"helpdesk-del","label":"Helpdesk Del"}`)
	if createCustom.Code != 200 {
		t.Fatalf("create custom role: %d %s", createCustom.Code, createCustom.Body.String())
	}
	var custom store.Role
	if err := json.Unmarshal(createCustom.Body.Bytes(), &custom); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+custom.ID+"/inherits", admin, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("inherit managed role: %d %s", rr.Code, rr.Body.String())
	}
	for _, path := range []string{"/Routes/books", "/Routes/books/Admin", "/Routes/books2", "/Accounting/800101", "/Accounting/*"} {
		body := `{"principal_type":"user","principal_id":"` + user.ID + `","path":"` + path + `"}`
		if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin, body); rr.Code != 200 {
			t.Fatalf("grant %s: %d %s", path, rr.Code, rr.Body.String())
		}
	}

	preview := doJSON(t, h, http.MethodGet, "/apps/inventory/api/apps/books/delete-preview", admin, "")
	if preview.Code != 200 {
		t.Fatalf("delete-preview: %d %s", preview.Code, preview.Body.String())
	}
	var got struct {
		AppID            string `json:"app_id"`
		RoutesGrantCount int    `json:"routes_grant_count"`
		ManagedRoles     []struct {
			Slug          string `json:"slug"`
			AssigneeCount int    `json:"assignee_count"`
		} `json:"managed_roles"`
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.AppID != "books" || got.RoutesGrantCount != 2 {
		t.Fatalf("delete preview: %+v", got)
	}
	if len(got.ManagedRoles) != 1 || got.ManagedRoles[0].Slug != "books:viewer" || got.ManagedRoles[0].AssigneeCount != 2 {
		t.Fatalf("managed roles for delete: %+v", got.ManagedRoles)
	}

	keep := doJSON(t, h, http.MethodDelete, "/apps/inventory/api/apps/books?delete_grants=false", admin, "")
	if keep.Code != 200 {
		t.Fatalf("delete keep grants: %d %s", keep.Code, keep.Body.String())
	}
	if _, err := st.GetRole(context.Background(), role.ID); err == nil {
		t.Fatal("managed role should be deleted with the app")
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
		t.Fatal("unchecked delete should keep /Routes grants")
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
		t.Fatal("checked delete should remove /Routes/books")
	}
	if _, ok := have["/Routes/books/Admin"]; ok {
		t.Fatal("checked delete should remove /Routes/books/Admin")
	}
	if _, ok := have["/Routes/books2"]; !ok {
		t.Fatal("/Routes/books2 must stay")
	}
	if _, ok := have["/Accounting/800101"]; !ok {
		t.Fatal("domain grant must stay")
	}
	if _, ok := have["/Accounting/*"]; !ok {
		t.Fatal("wildcard must stay")
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	sawDelete, sawGrant, sawRole, sawUnassign := false, false, false, false
	for _, e := range events {
		if e.Path == "app.delete" && strings.Contains(e.AuditNote, "books") {
			sawDelete = true
		}
		if e.Path == "grant.delete" && strings.Contains(e.AuditNote, "/Routes/books") {
			sawGrant = true
		}
		if e.Path == "role.delete" && strings.Contains(e.AuditNote, "books:viewer") {
			sawRole = true
		}
		if e.Path == "role.unassign" && strings.Contains(e.AuditNote, "books:viewer") {
			sawUnassign = true
		}
	}
	if !sawDelete || !sawGrant || !sawRole || !sawUnassign {
		t.Fatalf("missing delete audits app=%v grant=%v role=%v unassign=%v", sawDelete, sawGrant, sawRole, sawUnassign)
	}
}

func TestDeleteAppRemovesManagedRolesGrantsAndEdges(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	books := startRoleFixture(t, "Books", []string{"/Routes/{app-id}"}, []map[string]any{
		{"roleId": "viewer", "name": "Books Viewer", "permissions": []string{"/Routes/{app-id}"}},
	})
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books: %d %s", rr.Code, rr.Body.String())
	}

	role := findRoleBySlug(t, st, "books:viewer")
	user := seedLocalUser(t, st, "delete-role-user", "delete-pw")
	if err := st.AssignRole(context.Background(), store.PrincipalUser, user.ID, role.ID); err != nil {
		t.Fatal(err)
	}
	createCustom := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"helpdesk-edge","label":"Helpdesk Edge"}`)
	if createCustom.Code != 200 {
		t.Fatalf("create custom role: %d %s", createCustom.Code, createCustom.Body.String())
	}
	var custom store.Role
	if err := json.Unmarshal(createCustom.Body.Bytes(), &custom); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+custom.ID+"/inherits", admin, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("inherit managed role: %d %s", rr.Code, rr.Body.String())
	}

	del := doJSON(t, h, http.MethodDelete, "/apps/inventory/api/apps/books?delete_grants=false", admin, "")
	if del.Code != 200 {
		t.Fatalf("delete app: %d %s", del.Code, del.Body.String())
	}
	if _, err := st.GetRole(context.Background(), role.ID); err == nil {
		t.Fatal("managed role should be deleted with the app")
	}
	left, err := st.ListGrants(context.Background(), store.GrantFilter{PrincipalID: role.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("managed role grants survived delete: %+v", left)
	}
	edges, err := st.ListPrincipalEdges(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edges {
		if e.InheritsFromID == role.ID || e.SubjectID == role.ID {
			t.Fatalf("edge pointing at deleted managed role survived: %+v", e)
		}
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	sawRole, sawGrant, sawUnassign, sawUninherit, sawApp := false, false, false, false, false
	for _, e := range events {
		if e.Path == "role.delete" && strings.Contains(e.AuditNote, "books:viewer") {
			sawRole = true
		}
		if e.Path == "grant.delete" && strings.Contains(e.AuditNote, "/Routes/books") {
			sawGrant = true
		}
		if e.Path == "role.unassign" && strings.Contains(e.AuditNote, "books:viewer") {
			sawUnassign = true
		}
		if e.Path == "role.uninherit" && strings.Contains(e.AuditNote, "books:viewer") {
			sawUninherit = true
		}
		if e.Path == "app.delete" && strings.Contains(e.AuditNote, "books") {
			sawApp = true
		}
	}
	if !sawRole || !sawGrant || !sawUnassign || !sawUninherit || !sawApp {
		t.Fatalf("missing delete audits role=%v grant=%v unassign=%v uninherit=%v app=%v", sawRole, sawGrant, sawUnassign, sawUninherit, sawApp)
	}
}
