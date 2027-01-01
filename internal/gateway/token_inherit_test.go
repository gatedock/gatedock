package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func bearerGet(t *testing.T, h http.Handler, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func startPingApp(t *testing.T, h http.Handler, admin *http.Cookie, id string) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": id})
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"`+id+`","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create app %s: %d %s", id, create.Code, create.Body.String())
	}
}

func mintPrincipalToken(t *testing.T, h http.Handler, admin *http.Cookie, ownerType, ownerID, name string) string {
	t.Helper()
	rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"`+name+`","owner_type":"`+ownerType+`","owner_id":"`+ownerID+`"}`)
	if rr.Code != 200 {
		t.Fatalf("mint %s token: %d %s", ownerType, rr.Code, rr.Body.String())
	}
	var created struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Token == "" {
		t.Fatal("missing token value")
	}
	return created.Token
}

func grantPrincipal(t *testing.T, h http.Handler, admin *http.Cookie, principalType, principalID, path string) string {
	t.Helper()
	rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"`+principalType+`","principal_id":"`+principalID+`","path":"`+path+`"}`)
	if rr.Code != 200 {
		t.Fatalf("grant %s: %d %s", path, rr.Code, rr.Body.String())
	}
	var g store.Grant
	if err := json.Unmarshal(rr.Body.Bytes(), &g); err != nil {
		t.Fatal(err)
	}
	if g.ID == "" {
		t.Fatalf("grant missing id: %s", rr.Body.String())
	}
	return g.ID
}

func TestServiceAccountTokenFollowsLiveGrants(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	startPingApp(t, h, admin, "sa-live")

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"live-bot"}`)
	if saRR.Code != 200 {
		t.Fatalf("sa: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}

	token := mintPrincipalToken(t, h, admin, "service_account", sa.ID, "live-sa")
	if rr := bearerGet(t, h, "/apps/sa-live/api/ping", token); rr.Code != http.StatusForbidden {
		t.Fatalf("before grant: want 403, got %d %s", rr.Code, rr.Body.String())
	}

	grantID := grantPrincipal(t, h, admin, "service_account", sa.ID, "/Routes/sa-live/*")
	if rr := bearerGet(t, h, "/apps/sa-live/api/ping", token); rr.Code != 200 {
		t.Fatalf("after grant: want 200, got %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/grants?id="+grantID, admin, ""); rr.Code != 200 {
		t.Fatalf("revoke grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := bearerGet(t, h, "/apps/sa-live/api/ping", token); rr.Code != http.StatusForbidden {
		t.Fatalf("after revoke: want 403, got %d %s", rr.Code, rr.Body.String())
	}
}

func TestAppTokenFollowsLiveGrants(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	startPingApp(t, h, admin, "app-live")
	startPingApp(t, h, admin, "app-caller")

	token := mintPrincipalToken(t, h, admin, "app", "app-caller", "live-app")
	if rr := bearerGet(t, h, "/apps/app-live/api/ping", token); rr.Code != http.StatusForbidden {
		t.Fatalf("before grant: want 403, got %d %s", rr.Code, rr.Body.String())
	}

	grantID := grantPrincipal(t, h, admin, "app", "app-caller", "/Routes/app-live/*")
	if rr := bearerGet(t, h, "/apps/app-live/api/ping", token); rr.Code != 200 {
		t.Fatalf("after grant: want 200, got %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/grants?id="+grantID, admin, ""); rr.Code != 200 {
		t.Fatalf("revoke grant: %d %s", rr.Code, rr.Body.String())
	}
	if rr := bearerGet(t, h, "/apps/app-live/api/ping", token); rr.Code != http.StatusForbidden {
		t.Fatalf("after revoke: want 403, got %d %s", rr.Code, rr.Body.String())
	}
}

func TestServiceAccountAndAppTokenScopesRejected(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"scope-bot"}`)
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

	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"sa-scoped","owner_type":"service_account","owner_id":"`+sa.ID+`","scopes":[{"path":"/Routes/calc-api/*"}]}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("sa scopes: want 400, got %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"sa-empty-scopes","owner_type":"service_account","owner_id":"`+sa.ID+`","scopes":[]}`); rr.Code != 200 {
		t.Fatalf("sa empty scopes: %d %s", rr.Code, rr.Body.String())
	}

	apps, err := st.ListDockedApps(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) == 0 {
		t.Fatal("expected core apps")
	}
	appID := apps[0].ID
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"app-scoped","owner_type":"app","owner_id":"`+appID+`","scopes":[{"path":"/Routes/iam/*"}]}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("app scopes: want 400, got %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"app-unscoped","owner_type":"app","owner_id":"`+appID+`"}`); rr.Code != 200 {
		t.Fatalf("app mint: %d %s", rr.Code, rr.Body.String())
	}
}

func TestExistingScopedServiceAccountAndAppTokensInherit(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	startPingApp(t, h, admin, "inherit-a")
	startPingApp(t, h, admin, "inherit-b")

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"inherit-bot"}`)
	if saRR.Code != 200 {
		t.Fatalf("sa: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}
	grantPrincipal(t, h, admin, "service_account", sa.ID, "/Routes/inherit-a/*")
	grantPrincipal(t, h, admin, "service_account", sa.ID, "/Routes/inherit-b/*")

	saRaw := "gd_legacy_sa_scoped_token_0001"
	if err := st.CreateToken(context.Background(), &store.APIToken{
		ID: iam.NewTokenID(), Name: "legacy-sa", TokenHash: iam.HashToken(saRaw), Prefix: "gd_leg",
		OwnerType: store.PrincipalService, OwnerID: sa.ID, PrincipalID: sa.ID,
		ScopesJSON: `["/Routes/inherit-a/*"]`, CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	if rr := bearerGet(t, h, "/apps/inherit-a/api/ping", saRaw); rr.Code != 200 {
		t.Fatalf("legacy sa inherit-a: %d %s", rr.Code, rr.Body.String())
	}
	if rr := bearerGet(t, h, "/apps/inherit-b/api/ping", saRaw); rr.Code != 200 {
		t.Fatalf("legacy sa scoped token must inherit inherit-b: %d %s", rr.Code, rr.Body.String())
	}

	startPingApp(t, h, admin, "inherit-app")
	grantPrincipal(t, h, admin, "app", "inherit-app", "/Routes/inherit-a/*")
	grantPrincipal(t, h, admin, "app", "inherit-app", "/Routes/inherit-b/*")
	appRaw := "gd_legacy_app_scoped_token_0001"
	if err := st.CreateToken(context.Background(), &store.APIToken{
		ID: iam.NewTokenID(), Name: "legacy-app", TokenHash: iam.HashToken(appRaw), Prefix: "gd_leg",
		OwnerType: store.PrincipalApp, OwnerID: "inherit-app", PrincipalID: "inherit-app",
		ScopesJSON: `["/Routes/inherit-a/*"]`, CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	if rr := bearerGet(t, h, "/apps/inherit-b/api/ping", appRaw); rr.Code != 200 {
		t.Fatalf("legacy app scoped token must inherit inherit-b: %d %s", rr.Code, rr.Body.String())
	}
}

func TestUserPATScopesStillApply(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	startPingApp(t, h, admin, "pat-a")
	startPingApp(t, h, admin, "pat-b")

	user := seedLocalUser(t, st, "pat-scope", "pat-scope-pw")
	grantPaths(t, st, user.ID, iam.PermTokensCreateSelf, "/Routes/pat-a/*", "/Routes/pat-b/*")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "pat-scope", "pat-scope-pw")

	rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie,
		`{"name":"narrow-pat","scopes":[{"path":"/Routes/pat-a/*"}]}`)
	if rr.Code != 200 {
		t.Fatalf("mint scoped pat: %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if rr := bearerGet(t, h, "/apps/pat-a/api/ping", created.Token); rr.Code != 200 {
		t.Fatalf("scoped pat allowed path: %d %s", rr.Code, rr.Body.String())
	}
	if rr := bearerGet(t, h, "/apps/pat-b/api/ping", created.Token); rr.Code != http.StatusForbidden {
		t.Fatalf("scoped pat denied path: want 403, got %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie,
		`{"name":"too-wide-pat","scopes":[{"path":"/Routes/iam/*"}]}`); rr.Code != http.StatusForbidden {
		t.Fatalf("pat scope exceeds owner: want 403, got %d %s", rr.Code, rr.Body.String())
	}
}
