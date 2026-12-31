package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestTokenCreateSelfAndCreatePermissions(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	selfUser := seedLocalUser(t, st, "pat-self", "pat-self-pw")
	other := seedLocalUser(t, st, "pat-other", "pat-other-pw")
	grantPaths(t, st, selfUser.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/*")
	reloadPolicy(t, srv)
	selfCookie := loginAs(t, h, "pat-self", "pat-self-pw")

	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", selfCookie, `{"name":"self-ok","scopes":[{"path":"/Routes/calc-api/*"}]}`); rr.Code != 200 {
		t.Fatalf("CreateSelf mint: %d %s", rr.Code, rr.Body.String())
	}

	seedLocalUser(t, st, "pat-none", "pat-none-pw")
	reloadPolicy(t, srv)
	noneCookie := loginAs(t, h, "pat-none", "pat-none-pw")
	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", noneCookie, `{"name":"denied-self"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("mint without CreateSelf: want 403, got %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", selfCookie,
		`{"name":"other-denied","owner_type":"user","owner_id":"`+other.ID+`"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("CreateSelf must not mint for another user: %d %s", rr.Code, rr.Body.String())
	}

	creator := seedLocalUser(t, st, "pat-admin", "pat-admin-pw")
	grantPaths(t, st, creator.ID, "/Routes/iam/*", iam.PermTokensCreate)
	grantPaths(t, st, other.ID, "/Routes/fixture-api/*")
	reloadPolicy(t, srv)
	creatorCookie := loginAs(t, h, "pat-admin", "pat-admin-pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", creatorCookie,
		`{"name":"for-other","owner_type":"user","owner_id":"`+other.ID+`","scopes":[{"path":"/Routes/fixture-api/*"}]}`); rr.Code != 200 {
		t.Fatalf("Tokens/Create for another user: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", creatorCookie, `{"name":"admin-self-denied"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("Tokens/Create must not mint a self PAT: %d %s", rr.Code, rr.Body.String())
	}

	iamStar := seedLocalUser(t, st, "pat-iam-star", "pat-iam-star-pw")
	grantPaths(t, st, iamStar.ID, "/IAM/*")
	reloadPolicy(t, srv)
	starCookie := loginAs(t, h, "pat-iam-star", "pat-iam-star-pw")
	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", starCookie, `{"name":"iam-star-self"}`); rr.Code != 200 {
		t.Fatalf("/IAM/* self mint: %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", admin, `{"name":"global-self"}`); rr.Code != 200 {
		t.Fatalf("/* self mint: %d %s", rr.Code, rr.Body.String())
	}
}

func TestTokenCreateServiceAccountAndApp(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"token-bot"}`)
	if saRR.Code != 200 {
		t.Fatalf("sa: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"service_account","principal_id":"`+sa.ID+`","path":"/Routes/calc-api/*"}`); rr.Code != 200 {
		t.Fatalf("sa grant: %d %s", rr.Code, rr.Body.String())
	}

	saMgr := seedLocalUser(t, st, "sa-token-mgr", "sa-token-mgr-pw")
	grantPaths(t, st, saMgr.ID, "/Routes/iam/*", iam.PermServiceAccountsManageTokens)
	reloadPolicy(t, srv)
	saCookie := loginAs(t, h, "sa-token-mgr", "sa-token-mgr-pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", saCookie,
		`{"name":"sa-pat","owner_type":"service_account","owner_id":"`+sa.ID+`","scopes":[{"path":"/Routes/calc-api/*"}]}`); rr.Code != 200 {
		t.Fatalf("ManageTokens mint: %d %s", rr.Code, rr.Body.String())
	}

	createOnly := seedLocalUser(t, st, "tokens-create-only", "tokens-create-only-pw")
	grantPaths(t, st, createOnly.ID, "/Routes/iam/*", iam.PermTokensCreate)
	reloadPolicy(t, srv)
	createCookie := loginAs(t, h, "tokens-create-only", "tokens-create-only-pw")
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", createCookie,
		`{"name":"sa-denied","owner_type":"service_account","owner_id":"`+sa.ID+`"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("Tokens/Create must not mint service account tokens: %d %s", rr.Code, rr.Body.String())
	}

	apps, err := st.ListDockedApps(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) == 0 {
		t.Fatal("expected core apps")
	}
	appID := apps[0].ID
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", createCookie,
		`{"name":"app-pat","owner_type":"app","owner_id":"`+appID+`"}`); rr.Code != 200 {
		t.Fatalf("Tokens/Create app mint: %d %s", rr.Code, rr.Body.String())
	}
}

func TestTokenScopeCannotExceedOwner(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	user := seedLocalUser(t, st, "scope-user", "scope-user-pw")
	grantPaths(t, st, user.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/api/add")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "scope-user", "scope-user-pw")

	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie,
		`{"name":"narrow-ok","scopes":[{"path":"/Routes/calc-api/api/add"}]}`); rr.Code != 200 {
		t.Fatalf("owned scope: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie,
		`{"name":"too-wide","scopes":[{"path":"/Routes/calc-api/*"}]}`); rr.Code != http.StatusForbidden {
		t.Fatalf("wider scope: want 403, got %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie,
		`{"name":"foreign","scopes":[{"path":"/Routes/iam/*"}]}`); rr.Code != http.StatusForbidden {
		t.Fatalf("foreign scope: want 403, got %d %s", rr.Code, rr.Body.String())
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 200, Path: "iam.denied"})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("expected iam.denied for token scope or permission denial")
	}
}

func TestOwnTokensListRevokeDeleteWithoutCreateSelf(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	user := seedLocalUser(t, st, "token-owner", "token-owner-pw")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "token-owner", "token-owner-pw")

	raw := "gd_test_self_manage_token_001"
	tok := &store.APIToken{
		ID: iam.NewTokenID(), Name: "seeded-self", TokenHash: iam.HashToken(raw), Prefix: "gd_tes",
		OwnerType: store.PrincipalUser, OwnerID: user.ID, PrincipalID: user.ID,
	}
	if err := st.CreateToken(context.Background(), tok); err != nil {
		t.Fatal(err)
	}

	rr := doJSON(t, h, http.MethodGet, "/api/me/tokens", cookie, "")
	if rr.Code != 200 {
		t.Fatalf("list own: %d %s", rr.Code, rr.Body.String())
	}
	var listed []map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &listed)
	if len(listed) != 1 {
		t.Fatalf("listed=%+v", listed)
	}

	seedLocalUser(t, st, "token-other", "token-other-pw")
	reloadPolicy(t, srv)
	otherCookie := loginAs(t, h, "token-other", "token-other-pw")
	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens/"+tok.ID+"/revoke", otherCookie, ""); rr.Code != http.StatusForbidden {
		t.Fatalf("revoke other token: want 403, got %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens/"+tok.ID+"/revoke", cookie, ""); rr.Code != 200 {
		t.Fatalf("revoke own: %d %s", rr.Code, rr.Body.String())
	}
	got, err := st.GetToken(context.Background(), tok.ID)
	if err != nil || got.RevokedAt == nil {
		t.Fatalf("revoked row: %+v %v", got, err)
	}

	if rr := doJSON(t, h, http.MethodDelete, "/api/me/tokens/"+tok.ID, cookie, ""); rr.Code != 200 {
		t.Fatalf("delete own: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := st.GetToken(context.Background(), tok.ID); err == nil {
		t.Fatal("deleted token still present")
	}
}

func TestAllTokensReadAndRevoke(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", admin, `{"name":"all-tokens-seed"}`); rr.Code != 200 {
		t.Fatalf("seed: %d %s", rr.Code, rr.Body.String())
	}

	reader := seedLocalUser(t, st, "token-reader", "token-reader-pw")
	grantPaths(t, st, reader.ID, "/Routes/iam/*", iam.PermTokensRead)
	reloadPolicy(t, srv)
	readerCookie := loginAs(t, h, "token-reader", "token-reader-pw")
	rr := doJSON(t, h, http.MethodGet, "/apps/iam/api/tokens", readerCookie, "")
	if rr.Code != 200 {
		t.Fatalf("Tokens/Read list: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", readerCookie, `{"name":"reader-create"}`); rr.Code != http.StatusForbidden {
		t.Fatalf("All tokens must not create: %d %s", rr.Code, rr.Body.String())
	}

	var listed []map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &listed)
	if len(listed) == 0 {
		t.Fatal("expected tokens in all-tokens list")
	}
	id, _ := listed[0]["id"].(string)
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/tokens/"+id, readerCookie, ""); rr.Code != http.StatusForbidden {
		t.Fatalf("revoke without Tokens/Revoke: %d %s", rr.Code, rr.Body.String())
	}

	revoker := seedLocalUser(t, st, "token-revoker", "token-revoker-pw")
	grantPaths(t, st, revoker.ID, "/Routes/iam/*", iam.PermTokensRead, iam.PermTokensRevoke)
	reloadPolicy(t, srv)
	revokerCookie := loginAs(t, h, "token-revoker", "token-revoker-pw")
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/tokens/"+id, revokerCookie, ""); rr.Code != 200 {
		t.Fatalf("Tokens/Revoke: %d %s", rr.Code, rr.Body.String())
	}
}
