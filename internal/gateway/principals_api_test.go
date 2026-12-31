package gateway_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestPrincipalsListIncludesEveryType(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"principals-ops"}`); rr.Code != 200 {
		t.Fatalf("group: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"principals-role","label":"Principals Role"}`); rr.Code != 200 {
		t.Fatalf("role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"principals-bot"}`); rr.Code != 200 {
		t.Fatalf("service account: %d %s", rr.Code, rr.Body.String())
	}

	rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/principals", admin, "")
	if rr.Code != 200 {
		t.Fatalf("principals: %d %s", rr.Code, rr.Body.String())
	}
	var rows []struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, row := range rows {
		seen[row.Type] = true
	}
	for _, want := range []string{
		store.PrincipalUser, store.PrincipalGroup, store.PrincipalRole, store.PrincipalService, store.PrincipalApp,
	} {
		if !seen[want] {
			t.Fatalf("principals list missing type %s: %+v", want, rows)
		}
	}
}

func TestGroupAndRoleMembershipAndServiceAccountEdit(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	user := seedLocalUser(t, st, "member-user", "member-pw")
	reloadPolicy(t, srv)

	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"member-group","description":"ops"}`)
	if groupRR.Code != 200 {
		t.Fatalf("group: %d %s", groupRR.Code, groupRR.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}

	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"member-role","label":"Member Role"}`)
	if roleRR.Code != 200 {
		t.Fatalf("role: %d %s", roleRR.Code, roleRR.Body.String())
	}
	var role store.Role
	if err := json.Unmarshal(roleRR.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"member-bot","description":"bot"}`)
	if saRR.Code != 200 {
		t.Fatalf("sa: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/groups/"+group.ID, admin, `{"description":"updated"}`); rr.Code != 200 {
		t.Fatalf("patch group: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups/"+group.ID+"/members", admin, `{"user_id":"`+user.ID+`"}`); rr.Code != 200 {
		t.Fatalf("add group member: %d %s", rr.Code, rr.Body.String())
	}
	membersRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/groups/"+group.ID+"/members", admin, "")
	if membersRR.Code != 200 {
		t.Fatalf("list members: %d %s", membersRR.Code, membersRR.Body.String())
	}
	var members []store.User
	if err := json.Unmarshal(membersRR.Body.Bytes(), &members); err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || members[0].ID != user.ID {
		t.Fatalf("group members = %+v", members)
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups/"+group.ID+"/roles", admin, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("group role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles/"+role.ID+"/members", admin, `{"principal_type":"user","principal_id":"`+user.ID+`"}`); rr.Code != 200 {
		t.Fatalf("role member: %d %s", rr.Code, rr.Body.String())
	}
	roleMembersRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/roles/"+role.ID+"/members", admin, "")
	if roleMembersRR.Code != 200 {
		t.Fatalf("list role members: %d %s", roleMembersRR.Code, roleMembersRR.Body.String())
	}
	var roleMembers []struct {
		PrincipalID string `json:"principal_id"`
	}
	if err := json.Unmarshal(roleMembersRR.Body.Bytes(), &roleMembers); err != nil {
		t.Fatal(err)
	}
	if len(roleMembers) < 2 {
		t.Fatalf("role members = %+v", roleMembers)
	}

	if rr := doJSON(t, h, http.MethodPatch, "/apps/iam/api/service-accounts/"+sa.ID, admin, `{"description":"updated bot"}`); rr.Code != 200 {
		t.Fatalf("patch sa: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts/"+sa.ID+"/roles", admin, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("sa role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts/"+sa.ID+"/groups", admin, `{"group_id":"`+group.ID+`"}`); rr.Code != 200 {
		t.Fatalf("sa group: %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/groups/"+group.ID+"/members?user_id="+user.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("remove group member: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/roles/"+role.ID+"/members?principal_id="+user.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("remove role member: %d %s", rr.Code, rr.Body.String())
	}
}

func TestAppPrincipalGrantsAndMembership(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	p, err := st.GetPrincipal(t.Context(), "iam")
	if err != nil {
		t.Fatalf("app principal: %v", err)
	}
	if p.Type != store.PrincipalApp {
		t.Fatalf("iam principal type=%s", p.Type)
	}

	grantRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"app","principal_id":"iam","path":"/Routes/iam"}`)
	if grantRR.Code != 200 {
		t.Fatalf("grant app: %d %s", grantRR.Code, grantRR.Body.String())
	}
	var grant store.Grant
	if err := json.Unmarshal(grantRR.Body.Bytes(), &grant); err != nil {
		t.Fatal(err)
	}
	if grant.PrincipalID != "iam" || grant.Path != "/Routes/iam" {
		t.Fatalf("grant=%+v", grant)
	}

	listRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/grants?principal_type=app&principal_id=iam", admin, "")
	if listRR.Code != 200 {
		t.Fatalf("list app grants: %d %s", listRR.Code, listRR.Body.String())
	}
	var grants []store.Grant
	if err := json.Unmarshal(listRR.Body.Bytes(), &grants); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, g := range grants {
		if g.ID == grant.ID && g.Path == "/Routes/iam" {
			found = true
		}
	}
	if !found {
		t.Fatalf("app grants=%+v", grants)
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/grants?id="+grant.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("delete app grant: %d %s", rr.Code, rr.Body.String())
	}
	listRR = doJSON(t, h, http.MethodGet, "/apps/iam/api/grants?principal_type=app&principal_id=iam", admin, "")
	if err := json.Unmarshal(listRR.Body.Bytes(), &grants); err != nil {
		t.Fatal(err)
	}
	for _, g := range grants {
		if g.ID == grant.ID {
			t.Fatalf("deleted grant still listed: %+v", grants)
		}
	}

	roleRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"app-role","label":"App Role"}`)
	if roleRR.Code != 200 {
		t.Fatalf("role: %d %s", roleRR.Code, roleRR.Body.String())
	}
	var role store.Role
	if err := json.Unmarshal(roleRR.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}
	groupRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"app-group"}`)
	if groupRR.Code != 200 {
		t.Fatalf("group: %d %s", groupRR.Code, groupRR.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(groupRR.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/apps/iam/roles", admin, `{"role_id":"`+role.ID+`"}`); rr.Code != 200 {
		t.Fatalf("app role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/apps/iam/groups", admin, `{"group_id":"`+group.ID+`"}`); rr.Code != 200 {
		t.Fatalf("app group: %d %s", rr.Code, rr.Body.String())
	}
	rolesRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/apps/iam/roles", admin, "")
	if rolesRR.Code != 200 {
		t.Fatalf("list app roles: %d %s", rolesRR.Code, rolesRR.Body.String())
	}
	var roles []store.Role
	if err := json.Unmarshal(rolesRR.Body.Bytes(), &roles); err != nil {
		t.Fatal(err)
	}
	if len(roles) != 1 || roles[0].ID != role.ID {
		t.Fatalf("app roles=%+v", roles)
	}
	groupsRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/apps/iam/groups", admin, "")
	if groupsRR.Code != 200 {
		t.Fatalf("list app groups: %d %s", groupsRR.Code, groupsRR.Body.String())
	}
	var groups []store.Group
	if err := json.Unmarshal(groupsRR.Body.Bytes(), &groups); err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].ID != group.ID {
		t.Fatalf("app groups=%+v", groups)
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/apps/iam/roles?role_id="+role.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("unassign app role: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/apps/iam/groups?group_id="+group.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("remove app group: %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"app","principal_id":"missing-app","path":"/Routes/iam"}`); rr.Code == 200 {
		t.Fatalf("grant missing app should fail: %d %s", rr.Code, rr.Body.String())
	}
}

func TestPrincipalsListRequiresIAM(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	seedLocalUser(t, st, "noadmin", "noadmin-pw")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "noadmin", "noadmin-pw")
	rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/principals", cookie, "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("non-admin principals: %d %s", rr.Code, rr.Body.String())
	}
}
