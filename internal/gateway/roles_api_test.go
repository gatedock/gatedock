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

func TestAppProvidedRoleAPIImmutabilityAndCycles(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)
	ctx := context.Background()

	if _, err := st.SyncAppRoles(ctx, "fixture-mounted", []store.AppProvidedRole{
		{Slug: "viewer", Name: "Fixture Viewer", Permissions: []string{"/Routes/fixture-mounted/Use"}},
	}); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)

	rolesRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/roles", cookie, "")
	if rolesRR.Code != 200 {
		t.Fatalf("list roles: %d %s", rolesRR.Code, rolesRR.Body.String())
	}
	var roles []store.Role
	if err := json.Unmarshal(rolesRR.Body.Bytes(), &roles); err != nil {
		t.Fatal(err)
	}
	var managed store.Role
	for _, r := range roles {
		if r.Slug == "fixture-mounted:viewer" {
			managed = r
		}
	}
	if managed.ID == "" {
		t.Fatalf("synced role missing: %+v", roles)
	}

	patch := doJSON(t, h, http.MethodPatch, "/apps/iam/api/roles/"+managed.ID, cookie, `{"label":"Nope"}`)
	if patch.Code != http.StatusForbidden {
		t.Fatalf("patch managed: %d %s", patch.Code, patch.Body.String())
	}
	del := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+managed.ID, cookie, "")
	if del.Code != http.StatusForbidden {
		t.Fatalf("delete managed: %d %s", del.Code, del.Body.String())
	}
	grant := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", cookie,
		`{"principal_type":"role","principal_id":"`+managed.ID+`","path":"/Routes/fixture-mounted/Admin"}`)
	if grant.Code != http.StatusForbidden {
		t.Fatalf("grant managed: %d %s", grant.Code, grant.Body.String())
	}
	inh := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+managed.ID+"/inherits", cookie, `{"role_id":"`+managed.ID+`"}`)
	if inh.Code != http.StatusForbidden && inh.Code != http.StatusBadRequest {
		t.Fatalf("inherit on managed: %d %s", inh.Code, inh.Body.String())
	}

	createA := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"custom-a","label":"Custom A"}`)
	if createA.Code != 200 {
		t.Fatalf("create A: %d %s", createA.Code, createA.Body.String())
	}
	createB := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"custom-b","label":"Custom B"}`)
	if createB.Code != 200 {
		t.Fatalf("create B: %d %s", createB.Code, createB.Body.String())
	}
	createC := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"custom-c","label":"Custom C"}`)
	if createC.Code != 200 {
		t.Fatalf("create C: %d %s", createC.Code, createC.Body.String())
	}
	var roleA, roleB, roleC store.Role
	_ = json.Unmarshal(createA.Body.Bytes(), &roleA)
	_ = json.Unmarshal(createB.Body.Bytes(), &roleB)
	_ = json.Unmarshal(createC.Body.Bytes(), &roleC)

	self := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+roleA.ID+"/inherits", cookie, `{"role_id":"`+roleA.ID+`"}`)
	if self.Code != http.StatusBadRequest || !strings.Contains(self.Body.String(), "cycle") {
		t.Fatalf("self cycle: %d %s", self.Code, self.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+roleA.ID+"/inherits", cookie, `{"role_id":"`+managed.ID+`"}`); rr.Code != 200 {
		t.Fatalf("inherit managed: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+roleA.ID+"/inherits", cookie, `{"role_id":"`+roleB.ID+`"}`); rr.Code != 200 {
		t.Fatalf("A inherit B: %d %s", rr.Code, rr.Body.String())
	}
	two := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+roleB.ID+"/inherits", cookie, `{"role_id":"`+roleA.ID+`"}`)
	if two.Code != http.StatusBadRequest || !strings.Contains(two.Body.String(), "cycle") {
		t.Fatalf("2-node cycle: %d %s", two.Code, two.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+roleB.ID+"/inherits", cookie, `{"role_id":"`+roleC.ID+`"}`); rr.Code != 200 {
		t.Fatalf("B inherit C: %d %s", rr.Code, rr.Body.String())
	}
	three := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+roleC.ID+"/inherits", cookie, `{"role_id":"`+roleA.ID+`"}`)
	if three.Code != http.StatusBadRequest || !strings.Contains(three.Body.String(), "cycle") {
		t.Fatalf("3-node cycle: %d %s", three.Code, three.Body.String())
	}

	user := seedLocalUser(t, st, "inherit-user", "pw")
	if err := st.AssignRole(ctx, store.PrincipalUser, user.ID, roleA.ID); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)
	if !srv.Engine.Snapshot().Allows(user.ID, "/Routes/fixture-mounted/Use") {
		t.Fatal("custom role inheritance should grant fixture viewer permission")
	}
}

func TestDiscoveryRefreshSyncsFixtureRoles(t *testing.T) {
	srv, _, st := setup(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name": "Fixture",
			"roles": []map[string]any{
				{"slug": "viewer", "name": "Fixture Viewer", "permissions": []string{"/Routes/{app-id}/Use"}},
			},
			"permissions": []map[string]string{{"path": "/Routes/{app-id}/Use", "label": "Use"}},
		})
	})
	app := httptest.NewServer(mux)
	t.Cleanup(app.Close)

	ctx := context.Background()
	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "fixture-mounted", BaseURL: app.URL, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(ctx, "fixture-mounted"); err != nil {
		t.Fatal(err)
	}
	roles, err := st.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range roles {
		if r.Slug == "fixture-mounted:viewer" && r.ManagedBy == "fixture-mounted" {
			found = true
			grants, _ := st.ListPrincipalGrants(ctx, store.PrincipalRole, r.ID)
			if len(grants) != 1 || grants[0].Path != "/Routes/fixture-mounted/Use" {
				t.Fatalf("grants=%+v", grants)
			}
		}
	}
	if !found {
		t.Fatalf("refresh did not sync role: %+v", roles)
	}
}
