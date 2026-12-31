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
