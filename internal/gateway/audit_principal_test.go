package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestServiceAccountPATRecordsPrincipalName(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	ctx := context.Background()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "SA Audit"})
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)

	createApp := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"sa-audit","base_url":"`+upstream.URL+`"}`)
	if createApp.Code != 200 {
		t.Fatalf("create app: %d %s", createApp.Code, createApp.Body.String())
	}

	saRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/service-accounts", admin,
		`{"Name":"billing-bot","Description":"audit principal"}`)
	if saRR.Code != 200 {
		t.Fatalf("create service account: %d %s", saRR.Code, saRR.Body.String())
	}
	var sa store.ServiceAccount
	if err := json.Unmarshal(saRR.Body.Bytes(), &sa); err != nil {
		t.Fatal(err)
	}
	if sa.ID == "" || sa.Name != "billing-bot" {
		t.Fatalf("service account: %+v", sa)
	}

	grant := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
		`{"principal_type":"service_account","principal_id":"`+sa.ID+`","path":"/Routes/sa-audit/*"}`)
	if grant.Code != 200 {
		t.Fatalf("grant: %d %s", grant.Code, grant.Body.String())
	}

	tokRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/tokens", admin,
		`{"name":"billing-pat","owner_type":"service_account","owner_id":"`+sa.ID+`","scopes":[{"path":"/Routes/sa-audit/*"}]}`)
	if tokRR.Code != 200 {
		t.Fatalf("mint token: %d %s", tokRR.Code, tokRR.Body.String())
	}
	var minted struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(tokRR.Body.Bytes(), &minted); err != nil {
		t.Fatal(err)
	}
	if minted.ID == "" || minted.Token == "" {
		t.Fatalf("minted token: %+v", minted)
	}

	req := httptest.NewRequest(http.MethodGet, "/apps/sa-audit/api/ping", nil)
	req.Header.Set("Authorization", "Bearer "+minted.Token)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("service account request: %d %s", rr.Code, rr.Body.String())
	}

	events, err := st.ListAudit(ctx, store.AuditFilter{AppID: "sa-audit", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	var found *store.AuditEvent
	for i := range events {
		e := events[i]
		if e.Path == "/apps/sa-audit/api/ping" && e.Outcome == "allow" {
			found = &events[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("missing allow audit for service account PAT: %+v", events)
	}
	if found.ActorUsername == "" {
		t.Fatal("service account PAT audit principal is blank")
	}
	if found.ActorUsername == minted.ID || found.ActorUsername == minted.Token {
		t.Fatalf("principal recorded token material %q", found.ActorUsername)
	}
	if found.ActorUsername != "billing-bot" {
		t.Fatalf("actor_username=%q want billing-bot", found.ActorUsername)
	}
	if found.ActorUserID != sa.ID {
		t.Fatalf("actor_user_id=%q want %q", found.ActorUserID, sa.ID)
	}
	if found.CallerType != store.CallerService {
		t.Fatalf("caller_type=%q want %q", found.CallerType, store.CallerService)
	}
	if found.TokenID != minted.ID {
		t.Fatalf("token_id=%q want %q", found.TokenID, minted.ID)
	}
}
