package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestAdminUserTokenPermissions(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	owner := seedLocalUser(t, st, "pat-owner", "pat-owner-pw")
	grantPaths(t, st, owner.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/*")
	reloadPolicy(t, srv)
	ownerCookie := loginAs(t, h, "pat-owner", "pat-owner-pw")
	minted := mintUserToken(t, h, ownerCookie, "owner-pat")

	type call struct {
		name   string
		method string
		path   string
		body   string
		perm   string
	}
	base := "/apps/iam/api/users/" + owner.ID + "/tokens"
	calls := []call{
		{name: "view", method: http.MethodGet, path: base, perm: iam.PermUsersTokensView},
		{name: "revoke", method: http.MethodPost, path: base + "/" + minted + "/revoke", perm: iam.PermUsersTokensRevoke},
		{name: "edit scopes", method: http.MethodPatch, path: base + "/" + minted, body: `{"scopes":[{"path":"/Routes/calc-api/api/add"}]}`, perm: iam.PermUsersTokensEditScopes},
		{name: "delete", method: http.MethodDelete, path: base + "/" + minted, perm: iam.PermUsersTokensDelete},
	}

	denied := seedLocalUser(t, st, "pat-denied", "pat-denied-pw")
	grantPaths(t, st, denied.ID, "/Routes/iam/*")
	reloadPolicy(t, srv)
	deniedCookie := loginAs(t, h, "pat-denied", "pat-denied-pw")
	for _, tc := range calls {
		rr := doJSON(t, h, tc.method, tc.path, deniedCookie, tc.body)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("%s without permission: want 403, got %d %s", tc.name, rr.Code, rr.Body.String())
		}
	}

	for _, tc := range calls {
		actor := seedLocalUser(t, st, "pat-"+strings.ReplaceAll(tc.name, " ", "-"), "pat-allow-pw")
		grantPaths(t, st, actor.ID, "/Routes/iam/*", tc.perm)
		reloadPolicy(t, srv)
		cookie := loginAs(t, h, "pat-"+strings.ReplaceAll(tc.name, " ", "-"), "pat-allow-pw")
		tokenID := minted
		path := tc.path
		if tc.name != "view" {
			tokenID = mintUserToken(t, h, ownerCookie, "owner-"+strings.ReplaceAll(tc.name, " ", "-"))
			path = strings.ReplaceAll(tc.path, minted, tokenID)
		}
		rr := doJSON(t, h, tc.method, path, cookie, tc.body)
		if rr.Code != 200 {
			t.Fatalf("%s with %s: %d %s", tc.name, tc.perm, rr.Code, rr.Body.String())
		}
	}

	wildcard := seedLocalUser(t, st, "pat-iam-star", "pat-iam-star-pw")
	grantPaths(t, st, wildcard.ID, "/Routes/iam/*", "/IAM/*")
	reloadPolicy(t, srv)
	starCookie := loginAs(t, h, "pat-iam-star", "pat-iam-star-pw")
	starTok := mintUserToken(t, h, ownerCookie, "owner-star")
	if rr := doJSON(t, h, http.MethodGet, base, starCookie, ""); rr.Code != 200 {
		t.Fatalf("/IAM/* view: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, base+"/"+starTok, starCookie, ""); rr.Code != 200 {
		t.Fatalf("/IAM/* delete: %d %s", rr.Code, rr.Body.String())
	}
}

func TestAdminUserTokenScopeEditUsesOwnerGrants(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	owner := seedLocalUser(t, st, "scope-owner", "scope-owner-pw")
	grantPaths(t, st, owner.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/*")
	admin := seedLocalUser(t, st, "scope-admin", "scope-admin-pw")
	grantPaths(t, st, admin.ID, "/Routes/iam/*", iam.PermUsersTokensEditScopes, "/Routes/other-api/*")
	reloadPolicy(t, srv)
	ownerCookie := loginAs(t, h, "scope-owner", "scope-owner-pw")
	adminCookie := loginAs(t, h, "scope-admin", "scope-admin-pw")
	tokenID := mintUserToken(t, h, ownerCookie, "scoped-pat")

	ok := doJSON(t, h, http.MethodPatch, "/apps/iam/api/users/"+owner.ID+"/tokens/"+tokenID, adminCookie, `{"scopes":[{"path":"/Routes/calc-api/api/add"}]}`)
	if ok.Code != 200 {
		t.Fatalf("owner-covered scope: %d %s", ok.Code, ok.Body.String())
	}
	denied := doJSON(t, h, http.MethodPatch, "/apps/iam/api/users/"+owner.ID+"/tokens/"+tokenID, adminCookie, `{"scopes":[{"path":"/Routes/other-api/x"}]}`)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("scope outside owner grants: want 403, got %d %s", denied.Code, denied.Body.String())
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ev := range events {
		if ev.Path != "token.scopes_update" {
			continue
		}
		if strings.Contains(ev.DetailJSON, tokenID) && strings.Contains(ev.DetailJSON, admin.ID) && strings.Contains(ev.DetailJSON, owner.ID) {
			found = true
		}
	}
	if !found {
		t.Fatal("expected admin scope audit with actor and target user")
	}
}

func TestAdminUserTokenRoutesRejectNonUserPrincipals(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"token-route-sa","description":"not a user"}`)
	if saRR.Code != 200 {
		t.Fatalf("create sa: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/users/"+sa.ID+"/tokens", admin, ""); rr.Code != http.StatusNotFound {
		t.Fatalf("service account tokens route: want 404, got %d %s", rr.Code, rr.Body.String())
	}

	owner := seedLocalUser(t, st, "pat-route-owner", "pat-route-owner-pw")
	grantPaths(t, st, owner.ID, iam.PermTokensCreateSelf)
	reloadPolicy(t, srv)
	ownerCookie := loginAs(t, h, "pat-route-owner", "pat-route-owner-pw")
	userTok := mintUserToken(t, h, ownerCookie, "user-only")

	saTokRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin, `{"name":"sa-tok","owner_type":"service_account","owner_id":"`+sa.ID+`"}`)
	if saTokRR.Code != 200 {
		t.Fatalf("mint sa token: %d %s", saTokRR.Code, saTokRR.Body.String())
	}
	var saTok struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(saTokRR.Body.Bytes(), &saTok); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/users/"+owner.ID+"/tokens/"+saTok.ID, admin, ""); rr.Code != http.StatusNotFound {
		t.Fatalf("service account token on user route: want 404, got %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/users/"+owner.ID+"/tokens", admin, ""); rr.Code != 200 {
		t.Fatalf("user tokens: %d %s", rr.Code, rr.Body.String())
	}
	_ = userTok
}

func TestDeleteActiveTokenWithoutRevoke(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	user := seedLocalUser(t, st, "delete-active", "delete-active-pw")
	grantPaths(t, st, user.ID, iam.PermTokensCreateSelf)
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "delete-active", "delete-active-pw")
	tokenID := mintUserToken(t, h, cookie, "active-delete")

	if rr := doJSON(t, h, http.MethodDelete, "/api/me/tokens/"+tokenID, cookie, ""); rr.Code != 200 {
		t.Fatalf("delete active own token: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := st.GetToken(context.Background(), tokenID); err == nil {
		t.Fatal("active token still present after delete")
	}

	adminTok := mintUserToken(t, h, login(t, h), "admin-active-delete")
	admin := login(t, h)
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/tokens/"+adminTok+"/delete", admin, ""); rr.Code != 200 {
		t.Fatalf("admin delete active token: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := st.GetToken(context.Background(), adminTok); err == nil {
		t.Fatal("admin-deleted active token still present")
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ev := range events {
		if ev.Path != "token.delete" || !strings.Contains(ev.DetailJSON, tokenID) {
			continue
		}
		found = true
		for _, key := range []string{`"token_id"`, `"name"`, `"prefix"`, `"owner_id"`, `"actor_user_id"`, `"actor_username"`} {
			if !strings.Contains(ev.DetailJSON, key) {
				t.Fatalf("delete audit missing %s: %s", key, ev.DetailJSON)
			}
		}
	}
	if !found {
		t.Fatal("expected token.delete audit for the active token")
	}
}

func mintUserToken(t *testing.T, h http.Handler, cookie *http.Cookie, name string) string {
	t.Helper()
	rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"`+name+`"}`)
	if rr.Code != 200 {
		t.Fatalf("mint %s: %d %s", name, rr.Code, rr.Body.String())
	}
	var minted struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &minted); err != nil {
		t.Fatal(err)
	}
	return minted.ID
}
