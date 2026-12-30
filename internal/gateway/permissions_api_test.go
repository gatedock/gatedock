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

func TestPermissionCatalogAndHolders(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/gatedock/metadata.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.5",
				"name":             "Books",
				"defaultUIMode":    "api-only",
				"permissions": []map[string]string{
					{"path": "/Accounting", "label": "Accounting", "childrenEndpoint": "/permissions/accounts.json"},
					{"path": "/Routes/{app-id}", "label": "Use books"},
				},
			})
		case "/permissions/accounts.json":
			_ = json.NewEncoder(w).Encode([]map[string]string{
				{"path": "/Accounting/800101", "label": "Account 800101"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	app := &store.DockedApp{
		ID: "books", BaseURL: upstream.URL, Enabled: true,
		DiscoveryPath: "/.well-known/gatedock/metadata.json",
	}
	if err := st.CreateDockedApp(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	if err := srv.Registry.RefreshOne(context.Background(), "books"); err != nil {
		t.Fatal(err)
	}

	rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/permissions", admin, "")
	if rr.Code != 200 {
		t.Fatalf("catalog: %d %s", rr.Code, rr.Body.String())
	}
	var catalog struct {
		Permissions []iam.AssignablePermission `json:"permissions"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	have := map[string]iam.AssignablePermission{}
	for _, p := range catalog.Permissions {
		have[p.Path] = p
	}
	for _, path := range []string{"/Routes/iam", "/Routes/books", "/Accounting/800101", "/Accounting/*"} {
		if _, ok := have[path]; !ok {
			t.Fatalf("catalog missing %s: %+v", path, catalog.Permissions)
		}
	}

	user := seedLocalUser(t, st, "holder", "holder-pw")
	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"books-reader","label":"Books Reader"}`)
	if roleRR.Code != 200 {
		t.Fatalf("role: %d %s", roleRR.Code, roleRR.Body.String())
	}
	var role store.Role
	if err := json.Unmarshal(roleRR.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}
	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"Name":"books-ops","Description":"ops"}`)
	if groupRR.Code != 200 {
		t.Fatalf("group: %d %s", groupRR.Code, groupRR.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"role","principal_id":"`+role.ID+`","path":"/Accounting/*"}`); rr.Code != 200 {
		t.Fatalf("grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/groups", admin,
		`{"group_id":"`+group.ID+`"}`); rr.Code != 200 {
		t.Fatalf("member: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+role.ID+"/inherits", admin,
		`{"role_id":"`+role.ID+`"}`); rr.Code == 200 {
		t.Fatal("self inherit should fail")
	}
	// Assign the wildcard role to the group so the user inherits through group + role.
	if err := st.AssignRole(context.Background(), store.PrincipalGroup, group.ID, role.ID); err != nil {
		t.Fatal(err)
	}
	reloadPolicy(t, srv)

	holdersRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/permissions/holders?path="+
		"/Accounting/800101", admin, "")
	if holdersRR.Code != 200 {
		t.Fatalf("holders: %d %s", holdersRR.Code, holdersRR.Body.String())
	}
	var holders struct {
		Path       string                 `json:"path"`
		Principals []iam.PermissionHolder `json:"principals"`
	}
	if err := json.Unmarshal(holdersRR.Body.Bytes(), &holders); err != nil {
		t.Fatal(err)
	}
	foundUser, foundGroup, foundRole, foundAdmin := false, false, false, false
	for _, p := range holders.Principals {
		switch p.PrincipalID {
		case user.ID:
			foundUser = true
			if len(p.Reasons) == 0 {
				t.Fatal("user holder missing Explain reasons")
			}
		case group.ID:
			foundGroup = true
		case role.ID:
			foundRole = true
		}
		if p.Name == "admin" || p.DisplayName == "Administrator" {
			foundAdmin = true
		}
	}
	if !foundUser || !foundGroup || !foundRole || !foundAdmin {
		t.Fatalf("holders=%+v", holders.Principals)
	}

	who := doJSON(t, h, http.MethodGet, "/apps/iam/api/who?path=/Accounting/800101", admin, "")
	if who.Code != 404 {
		t.Fatalf("old who endpoint should be gone, got %d", who.Code)
	}

	alice := seedLocalUser(t, st, "noadmin", "noadmin-pw")
	_ = alice
	reloadPolicy(t, srv)
	denied := doJSON(t, h, http.MethodGet, "/apps/iam/api/permissions", loginAs(t, h, "noadmin", "noadmin-pw"), "")
	if denied.Code != http.StatusForbidden {
		t.Fatalf("non-admin catalog: %d", denied.Code)
	}
	deniedHolders := doJSON(t, h, http.MethodGet, "/apps/iam/api/permissions/holders?path=/Accounting/800101",
		loginAs(t, h, "noadmin", "noadmin-pw"), "")
	if deniedHolders.Code != http.StatusForbidden {
		t.Fatalf("non-admin holders: %d", deniedHolders.Code)
	}
}

func TestCoreIAMPageDeepLinkServesConsole(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	req := httptest.NewRequest(http.MethodGet, "/apps/iam/permissions?path=/Routes/iam", nil)
	req.AddCookie(admin)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("deep link: %d %s", rr.Code, rr.Body.String())
	}
	if body := rr.Body.String(); !strings.Contains(body, "<html>console</html>") {
		t.Fatalf("expected Web Console document, got %q", body)
	}
}
