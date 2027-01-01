package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestPatchOwnTokenScopes(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	user := seedLocalUser(t, st, "scope-edit", "scope-edit-pw")
	grantPaths(t, st, user.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/*", "/IAM/Tokens/CreateSelf")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "scope-edit", "scope-edit-pw")

	created := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"editable","scopes":[{"path":"/IAM/Tokens/CreateSelf"}]}`)
	if created.Code != 200 {
		t.Fatalf("mint: %d %s", created.Code, created.Body.String())
	}
	var minted struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &minted); err != nil {
		t.Fatal(err)
	}

	rr := doJSON(t, h, http.MethodPatch, "/api/me/tokens/"+minted.ID, cookie, `{"scopes":[{"path":"/Routes/calc-api/api/add"}]}`)
	if rr.Code != 200 {
		t.Fatalf("happy path: %d %s", rr.Code, rr.Body.String())
	}
	var updated struct {
		ID     string `json:"id"`
		Scopes []struct {
			Path    string `json:"path"`
			Covered bool   `json:"covered"`
		} `json:"scopes"`
		ScopesUpdatedAt *time.Time `json:"scopes_updated_at"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.ID != minted.ID || len(updated.Scopes) != 1 || updated.Scopes[0].Path != "/Routes/calc-api/api/add" || !updated.Scopes[0].Covered {
		t.Fatalf("updated=%+v", updated)
	}
	if updated.ScopesUpdatedAt == nil {
		t.Fatal("expected scopes_updated_at")
	}

	got, err := st.GetToken(context.Background(), minted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.TokenHash != iam.HashToken(minted.Token) {
		t.Fatal("token value changed")
	}
	if got.ScopesUpdatedAt == nil {
		t.Fatal("store missing scopes_updated_at")
	}
	scopes, _ := iam.ParseScopesJSON(got.ScopesJSON)
	if len(scopes) != 1 || scopes[0].Path != "/Routes/calc-api/api/add" {
		t.Fatalf("stored scopes=%+v", scopes)
	}

	listed := doJSON(t, h, http.MethodGet, "/api/me/tokens", cookie, "")
	if listed.Code != 200 {
		t.Fatalf("list: %d %s", listed.Code, listed.Body.String())
	}
	var tokens []map[string]any
	if err := json.Unmarshal(listed.Body.Bytes(), &tokens); err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 1 || tokens[0]["scopes_updated_at"] == nil {
		t.Fatalf("list missing scopes_updated_at: %+v", tokens)
	}
	listedScopes, _ := tokens[0]["scopes"].([]any)
	if len(listedScopes) != 1 {
		t.Fatalf("list scopes=%+v", tokens[0]["scopes"])
	}
	listedScope, _ := listedScopes[0].(map[string]any)
	if listedScope["path"] != "/Routes/calc-api/api/add" || listedScope["covered"] != true {
		t.Fatalf("list scope coverage=%+v", listedScope)
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ev := range events {
		if ev.Path != "token.scopes_update" && !strings.Contains(ev.AuditNote, "updated scopes") {
			continue
		}
		found = true
		if !strings.Contains(ev.DetailJSON, "old_scopes") || !strings.Contains(ev.DetailJSON, "new_scopes") {
			t.Fatalf("audit detail missing old/new scopes: %s", ev.DetailJSON)
		}
		if !strings.Contains(ev.DetailJSON, "/IAM/Tokens/CreateSelf") || !strings.Contains(ev.DetailJSON, "/Routes/calc-api/api/add") {
			t.Fatalf("audit detail missing scope paths: %s", ev.DetailJSON)
		}
	}
	if !found {
		t.Fatal("expected token.scopes_update audit")
	}

	outside := doJSON(t, h, http.MethodPatch, "/api/me/tokens/"+minted.ID, cookie, `{"scopes":[{"path":"/Routes/iam/*"}]}`)
	if outside.Code != http.StatusForbidden {
		t.Fatalf("scope outside grants: want 403, got %d %s", outside.Code, outside.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens/"+minted.ID+"/revoke", cookie, ""); rr.Code != 200 {
		t.Fatalf("revoke: %d %s", rr.Code, rr.Body.String())
	}
	revoked := doJSON(t, h, http.MethodPatch, "/api/me/tokens/"+minted.ID, cookie, `{"scopes":[{"path":"/IAM/Tokens/CreateSelf"}]}`)
	if revoked.Code != http.StatusBadRequest {
		t.Fatalf("revoked token: want 400, got %d %s", revoked.Code, revoked.Body.String())
	}

	other := seedLocalUser(t, st, "scope-other", "scope-other-pw")
	grantPaths(t, st, other.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/*")
	reloadPolicy(t, srv)
	otherCookie := loginAs(t, h, "scope-other", "scope-other-pw")
	otherTok := doJSON(t, h, http.MethodPost, "/api/me/tokens", otherCookie, `{"name":"other-pat"}`)
	if otherTok.Code != 200 {
		t.Fatalf("other mint: %d %s", otherTok.Code, otherTok.Body.String())
	}
	var otherMinted struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(otherTok.Body.Bytes(), &otherMinted); err != nil {
		t.Fatal(err)
	}
	foreign := doJSON(t, h, http.MethodPatch, "/api/me/tokens/"+otherMinted.ID, cookie, `{"scopes":[{"path":"/IAM/Tokens/CreateSelf"}]}`)
	if foreign.Code != http.StatusNotFound {
		t.Fatalf("another user's token: want 404, got %d %s", foreign.Code, foreign.Body.String())
	}
}

func TestPatchKeepsUncoveredExistingScope(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	user := seedLocalUser(t, st, "scope-stale", "scope-stale-pw")
	grantPaths(t, st, user.ID, iam.PermTokensCreateSelf, "/Routes/calc-api/*")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "scope-stale", "scope-stale-pw")

	created := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"stale","scopes":[{"path":"/Routes/calc-api/api/add"}]}`)
	if created.Code != 200 {
		t.Fatalf("mint: %d %s", created.Code, created.Body.String())
	}
	var minted struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &minted); err != nil {
		t.Fatal(err)
	}

	grants, err := st.ListPrincipalGrants(context.Background(), store.PrincipalUser, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, grant := range grants {
		if grant.Path == "/Routes/calc-api/*" {
			if err := st.DeleteGrant(context.Background(), grant.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	reloadPolicy(t, srv)

	listed := doJSON(t, h, http.MethodGet, "/api/me/tokens", cookie, "")
	if listed.Code != 200 {
		t.Fatalf("list: %d %s", listed.Code, listed.Body.String())
	}
	var tokens []struct {
		ID     string `json:"id"`
		Scopes []struct {
			Path    string `json:"path"`
			Covered bool   `json:"covered"`
		} `json:"scopes"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &tokens); err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 1 || len(tokens[0].Scopes) != 1 || tokens[0].Scopes[0].Path != "/Routes/calc-api/api/add" || tokens[0].Scopes[0].Covered {
		t.Fatalf("expected uncovered scope, got %+v", tokens)
	}

	kept := doJSON(t, h, http.MethodPatch, "/api/me/tokens/"+minted.ID, cookie, `{"scopes":[{"path":"/Routes/calc-api/api/add"},{"path":"/IAM/Tokens/CreateSelf"}]}`)
	if kept.Code != 200 {
		t.Fatalf("keep uncovered scope: %d %s", kept.Code, kept.Body.String())
	}
	var updated struct {
		Scopes []struct {
			Path    string `json:"path"`
			Covered bool   `json:"covered"`
		} `json:"scopes"`
	}
	if err := json.Unmarshal(kept.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if len(updated.Scopes) != 2 {
		t.Fatalf("kept scopes=%+v", updated.Scopes)
	}
	covered := map[string]bool{}
	for _, scope := range updated.Scopes {
		covered[scope.Path] = scope.Covered
	}
	if covered["/Routes/calc-api/api/add"] || !covered["/IAM/Tokens/CreateSelf"] {
		t.Fatalf("coverage after keep=%+v", updated.Scopes)
	}

	added := doJSON(t, h, http.MethodPatch, "/api/me/tokens/"+minted.ID, cookie, `{"scopes":[{"path":"/Routes/calc-api/api/add"},{"path":"/IAM/Tokens/CreateSelf"},{"path":"/Routes/iam/*"}]}`)
	if added.Code != http.StatusForbidden {
		t.Fatalf("newly added uncovered scope: want 403, got %d %s", added.Code, added.Body.String())
	}
}
