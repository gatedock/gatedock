package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestTokenLastUsedAndAdminDelete(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	mint := doJSON(t, h, http.MethodPost, "/api/me/tokens", admin, `{"name":"last-used-pat"}`)
	if mint.Code != 200 {
		t.Fatalf("mint: %d %s", mint.Code, mint.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(mint.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	listed := doJSON(t, h, http.MethodGet, "/api/me/tokens", admin, "")
	if listed.Code != 200 {
		t.Fatalf("list: %d %s", listed.Code, listed.Body.String())
	}
	var before []map[string]any
	if err := json.Unmarshal(listed.Body.Bytes(), &before); err != nil {
		t.Fatal(err)
	}
	if len(before) == 0 || before[0]["last_used_at"] != nil {
		t.Fatalf("new token should be unused: %+v", before)
	}
	if name, _ := before[0]["owner_name"].(string); name == "" {
		t.Fatalf("list should include owner_name: %+v", before[0])
	}

	if rr := bearerGet(t, h, "/api/console/me", created.Token); rr.Code != 200 {
		t.Fatalf("bearer: %d %s", rr.Code, rr.Body.String())
	}

	var firstUsed time.Time
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tok, err := st.GetToken(context.Background(), created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if tok.LastUsedAt != nil {
			firstUsed = *tok.LastUsedAt
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if firstUsed.IsZero() {
		t.Fatal("token auth should record last_used_at")
	}

	if rr := bearerGet(t, h, "/api/console/me", created.Token); rr.Code != 200 {
		t.Fatalf("second bearer: %d %s", rr.Code, rr.Body.String())
	}
	time.Sleep(200 * time.Millisecond)
	tok, err := st.GetToken(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tok.LastUsedAt == nil || !tok.LastUsedAt.Equal(firstUsed) {
		t.Fatalf("last_used_at should stay throttled within a minute: first=%v got=%v", firstUsed, tok.LastUsedAt)
	}

	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/tokens/"+created.ID, admin, ""); rr.Code != 200 {
		t.Fatalf("revoke: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodDelete, "/apps/iam/api/tokens/"+created.ID+"/delete", admin, ""); rr.Code != 200 {
		t.Fatalf("admin delete: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := st.GetToken(context.Background(), created.ID); err == nil {
		t.Fatal("deleted token still present")
	}
}
