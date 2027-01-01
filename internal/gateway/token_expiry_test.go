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

func TestNeverExpiringTokensAuthenticate(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	startPingApp(t, h, admin, "never-exp")

	user := seedLocalUser(t, st, "never-pat", "never-pat-pw")
	grantPaths(t, st, user.ID, iam.PermTokensCreateSelf, "/Routes/never-exp/*")
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "never-pat", "never-pat-pw")

	omit := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"never-omit"}`)
	if omit.Code != 200 {
		t.Fatalf("omit expiry: %d %s", omit.Code, omit.Body.String())
	}
	var omitted struct {
		ID        string     `json:"id"`
		Token     string     `json:"token"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(omit.Body.Bytes(), &omitted); err != nil {
		t.Fatal(err)
	}
	if omitted.ExpiresAt != nil {
		t.Fatalf("omitted expires_in_days should store NULL, got %v", omitted.ExpiresAt)
	}
	got, err := st.GetToken(context.Background(), omitted.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ExpiresAt != nil {
		t.Fatalf("stored expires_at=%v want NULL", got.ExpiresAt)
	}
	if rr := bearerGet(t, h, "/apps/never-exp/api/ping", omitted.Token); rr.Code != 200 {
		t.Fatalf("never-expiring PAT: %d %s", rr.Code, rr.Body.String())
	}

	nul := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"never-null","expires_in_days":null}`)
	if nul.Code != 200 {
		t.Fatalf("null expiry: %d %s", nul.Code, nul.Body.String())
	}
	var nullTok struct {
		Token     string     `json:"token"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(nul.Body.Bytes(), &nullTok); err != nil {
		t.Fatal(err)
	}
	if nullTok.ExpiresAt != nil {
		t.Fatalf("null expires_in_days should store NULL, got %v", nullTok.ExpiresAt)
	}
	if rr := bearerGet(t, h, "/apps/never-exp/api/ping", nullTok.Token); rr.Code != 200 {
		t.Fatalf("null-expiry PAT: %d %s", rr.Code, rr.Body.String())
	}

	if rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"bad-zero","expires_in_days":0}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("zero expiry: want 400, got %d %s", rr.Code, rr.Body.String())
	}

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin, `{"name":"never-bot"}`)
	if saRR.Code != 200 {
		t.Fatalf("sa: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}
	grantPrincipal(t, h, admin, "service_account", sa.ID, "/Routes/never-exp/*")
	saMint := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"never-sa","owner_type":"service_account","owner_id":"`+sa.ID+`","expires_in_days":null}`)
	if saMint.Code != 200 {
		t.Fatalf("sa never: %d %s", saMint.Code, saMint.Body.String())
	}
	var saTok struct {
		Token     string     `json:"token"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(saMint.Body.Bytes(), &saTok); err != nil {
		t.Fatal(err)
	}
	if saTok.ExpiresAt != nil {
		t.Fatalf("sa expires_at=%v want NULL", saTok.ExpiresAt)
	}
	if rr := bearerGet(t, h, "/apps/never-exp/api/ping", saTok.Token); rr.Code != 200 {
		t.Fatalf("never-expiring SA token: %d %s", rr.Code, rr.Body.String())
	}

	startPingApp(t, h, admin, "never-app")
	grantPrincipal(t, h, admin, "app", "never-app", "/Routes/never-exp/*")
	appMint := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"never-app-tok","owner_type":"app","owner_id":"never-app"}`)
	if appMint.Code != 200 {
		t.Fatalf("app never: %d %s", appMint.Code, appMint.Body.String())
	}
	var appTok struct {
		Token     string     `json:"token"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(appMint.Body.Bytes(), &appTok); err != nil {
		t.Fatal(err)
	}
	if appTok.ExpiresAt != nil {
		t.Fatalf("app expires_at=%v want NULL", appTok.ExpiresAt)
	}
	if rr := bearerGet(t, h, "/apps/never-exp/api/ping", appTok.Token); rr.Code != 200 {
		t.Fatalf("never-expiring app token: %d %s", rr.Code, rr.Body.String())
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 200, Path: "token.create"})
	if err != nil {
		t.Fatal(err)
	}
	foundNever := false
	for _, e := range events {
		if strings.Contains(e.DetailJSON, `"expires_at":"never"`) || strings.Contains(e.DetailJSON, `"expires_at": "never"`) {
			foundNever = true
			break
		}
	}
	if !foundNever {
		t.Fatalf("token.create audit missing expires_at never: %+v", events)
	}
}

func TestTokenCreateWithDaysSetsExpiry(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	user := seedLocalUser(t, st, "days-pat", "days-pat-pw")
	grantPaths(t, st, user.ID, iam.PermTokensCreateSelf)
	reloadPolicy(t, srv)
	cookie := loginAs(t, h, "days-pat", "days-pat-pw")

	rr := doJSON(t, h, http.MethodPost, "/api/me/tokens", cookie, `{"name":"week","expires_in_days":7}`)
	if rr.Code != 200 {
		t.Fatalf("mint: %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		ID        string     `json:"id"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ExpiresAt == nil {
		t.Fatal("expected expires_at for 7-day token")
	}
	got, err := st.GetToken(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ExpiresAt == nil {
		t.Fatal("stored 7-day token missing expires_at")
	}
	delta := got.ExpiresAt.Sub(time.Now().UTC())
	if delta < 6*24*time.Hour || delta > 8*24*time.Hour {
		t.Fatalf("expires_at delta=%s", delta)
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 50, Path: "token.create"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	want := got.ExpiresAt.UTC().Format(time.RFC3339)
	for _, e := range events {
		if strings.Contains(e.DetailJSON, want) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("token.create audit missing expires_at %s: %+v", want, events)
	}
}

func TestExpiredTokenIsRejected(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	startPingApp(t, h, admin, "expired-exp")

	user := seedLocalUser(t, st, "expired-pat", "expired-pat-pw")
	grantPaths(t, st, user.ID, "/Routes/expired-exp/*")
	reloadPolicy(t, srv)

	raw := "gd_expired_token_roundtrip_0001"
	past := time.Now().UTC().Add(-time.Hour)
	if err := st.CreateToken(context.Background(), &store.APIToken{
		ID: iam.NewTokenID(), Name: "expired", TokenHash: iam.HashToken(raw), Prefix: "gd_exp",
		OwnerType: store.PrincipalUser, OwnerID: user.ID, PrincipalID: user.ID,
		ExpiresAt: &past, CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	if rr := bearerGet(t, h, "/apps/expired-exp/api/ping", raw); rr.Code == 200 {
		t.Fatal("expired token must not authenticate")
	}
}
