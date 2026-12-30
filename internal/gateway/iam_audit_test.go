package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestIAMMutationAuditNotes(t *testing.T) {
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
	var viewer store.Role
	for _, r := range roles {
		if r.Slug == "fixture-mounted:viewer" {
			viewer = r
		}
	}
	if viewer.ID == "" {
		t.Fatalf("synced role missing: %+v", roles)
	}

	createRole := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", cookie, `{"name":"helpdesk-tier-1","label":"Helpdesk Tier 1"}`)
	if createRole.Code != 200 {
		t.Fatalf("create role: %d %s", createRole.Code, createRole.Body.String())
	}
	var custom store.Role
	if err := json.Unmarshal(createRole.Body.Bytes(), &custom); err != nil {
		t.Fatal(err)
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/roles/"+custom.ID, cookie, `{"description":"tier 1"}`); rr.Code != 200 {
		t.Fatalf("update role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+custom.ID+"/inherits", cookie, `{"role_id":"`+viewer.ID+`"}`); rr.Code != 200 {
		t.Fatalf("inherit: %d %s", rr.Code, rr.Body.String())
	}
	var authRole store.Role
	for _, r := range roles {
		if r.Slug == "system:authenticated" {
			authRole = r
		}
	}
	if authRole.ID == "" {
		t.Fatal("authenticated role missing")
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+authRole.ID+"/inherits", cookie, `{"role_id":"`+custom.ID+`"}`); rr.Code != 200 {
		t.Fatalf("authenticated inherit: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+authRole.ID+"/inherits?role_id="+custom.ID, cookie, ""); rr.Code != 200 {
		t.Fatalf("authenticated uninherit: %d %s", rr.Code, rr.Body.String())
	}

	createGrant := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", cookie,
		`{"principal_type":"role","principal_id":"`+custom.ID+`","path":"/Routes/fixture-mounted/*"}`)
	if createGrant.Code != 200 {
		t.Fatalf("grant: %d %s", createGrant.Code, createGrant.Body.String())
	}
	var grant store.Grant
	if err := json.Unmarshal(createGrant.Body.Bytes(), &grant); err != nil {
		t.Fatal(err)
	}

	createUser := doJSON(t, h, http.MethodPost, "/apps/iam/api/users", cookie,
		`{"username":"audit-alice","email":"audit-alice@example.com","display_name":"Audit Alice","password":"pw"}`)
	if createUser.Code != 200 {
		t.Fatalf("create user: %d %s", createUser.Code, createUser.Body.String())
	}
	var user store.User
	if err := json.Unmarshal(createUser.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}

	createGroup := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", cookie, `{"Name":"audit-ops","Description":"ops"}`)
	if createGroup.Code != 200 {
		t.Fatalf("create group: %d %s", createGroup.Code, createGroup.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(createGroup.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/groups", cookie, `{"group_id":"`+group.ID+`"}`); rr.Code != 200 {
		t.Fatalf("member add: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/users/"+user.ID+"/roles", cookie, `{"role_id":"`+custom.ID+`"}`); rr.Code != 200 {
		t.Fatalf("assign role: %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/grants?id="+grant.ID, cookie, ""); rr.Code != 200 {
		t.Fatalf("revoke grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+custom.ID+"/inherits?role_id="+viewer.ID, cookie, ""); rr.Code != 200 {
		t.Fatalf("uninherit: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+custom.ID, cookie, ""); rr.Code != 200 {
		t.Fatalf("delete role: %d %s", rr.Code, rr.Body.String())
	}

	events, err := st.ListAudit(ctx, store.AuditFilter{AppID: "iam", Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string][]store.AuditEvent{}
	for _, e := range events {
		if e.EventType != "iam" {
			continue
		}
		if e.AuditNote == e.Path {
			t.Fatalf("IAM note still repeats action %q: %+v", e.Path, e)
		}
		if e.Method == "IAM" || e.Method == "AUTH" {
			t.Fatalf("IAM event wrote a non-HTTP method %q: %+v", e.Method, e)
		}
		if e.Method == "" {
			t.Fatalf("IAM mutation should record the request method: %+v", e)
		}
		byPath[e.Path] = append(byPath[e.Path], e)
	}

	wantContains := map[string][]string{
		"role.create":    {`created role "Helpdesk Tier 1"`, custom.ID},
		"role.update":    {`updated role "Helpdesk Tier 1"`, custom.ID},
		"role.inherit":   {`role "Helpdesk Tier 1"`, custom.ID, "inherited", `"fixture-mounted:viewer"`, viewer.ID},
		"role.uninherit": {`role "Helpdesk Tier 1"`, custom.ID, "removed inheritance of", `"fixture-mounted:viewer"`, viewer.ID},
		"role.delete":    {`deleted role "Helpdesk Tier 1"`, custom.ID},
		"grant.create":   {"granted /Routes/fixture-mounted/* to", `role "Helpdesk Tier 1"`, custom.ID},
		"grant.delete":   {"revoked /Routes/fixture-mounted/* from", `role "Helpdesk Tier 1"`, custom.ID},
		"user.create":    {`created user "audit-alice"`, user.ID},
		"group.create":   {`created group "audit-ops"`, group.ID},
		"member.add":     {`user "audit-alice"`, user.ID, `group "audit-ops"`, group.ID},
		"role.assign":    {`role "Helpdesk Tier 1"`, custom.ID, `user "audit-alice"`, user.ID},
	}
	for path, needles := range wantContains {
		found := false
		for _, e := range byPath[path] {
			ok := true
			for _, n := range needles {
				if !strings.Contains(e.AuditNote, n) {
					ok = false
					break
				}
			}
			if ok {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing readable %s note containing %v; events=%+v", path, needles, byPath[path])
		}
	}

	foundAuthInherit, foundAuthUninherit := false, false
	for _, e := range byPath["role.inherit"] {
		if strings.Contains(e.AuditNote, "system:authenticated") && strings.Contains(e.AuditNote, "inherited") && strings.Contains(e.AuditNote, "Helpdesk Tier 1") {
			foundAuthInherit = true
		}
	}
	for _, e := range byPath["role.uninherit"] {
		if strings.Contains(e.AuditNote, "system:authenticated") && strings.Contains(e.AuditNote, "removed inheritance of") && strings.Contains(e.AuditNote, "Helpdesk Tier 1") {
			foundAuthUninherit = true
		}
	}
	if !foundAuthInherit || !foundAuthUninherit {
		t.Fatalf("missing built-in inherit audit notes: inherit=%+v uninherit=%+v", byPath["role.inherit"], byPath["role.uninherit"])
	}
}
