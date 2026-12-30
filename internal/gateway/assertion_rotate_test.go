package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatedock/gatedock/internal/assertion"
	"github.com/gatedock/gatedock/internal/store"
)

func TestEmergencyRotateAPI(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)

	before := srv.Signer.Kid()
	token, err := srv.Signer.Sign(assertion.AppAudience("ipam", "https://ipam.internal"), assertion.Claims{
		UserID: "u1", Username: "admin", CallerType: "user", RequestID: "rot1",
	})
	if err != nil {
		t.Fatal(err)
	}

	statusRR := doJSON(t, h, http.MethodGet, "/apps/iam/api/assertion-keys", cookie, "")
	if statusRR.Code != 200 {
		t.Fatalf("status: %d %s", statusRR.Code, statusRR.Body.String())
	}
	var status assertion.Status
	if err := json.Unmarshal(statusRR.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.CurrentKID != before || status.Pinned {
		t.Fatalf("status=%+v", status)
	}

	rotateRR := doJSON(t, h, http.MethodPost, "/apps/iam/api/assertion-keys/rotate", cookie, "")
	if rotateRR.Code != 200 {
		t.Fatalf("rotate: %d %s", rotateRR.Code, rotateRR.Body.String())
	}
	if srv.Signer.Kid() == before {
		t.Fatal("kid did not change")
	}

	jwksRR := httptest.NewRecorder()
	h.ServeHTTP(jwksRR, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))
	if _, err := assertion.Verify(token, jwksRR.Body.Bytes(), "ipam"); err == nil {
		t.Fatal("old assertion should fail after emergency rotate")
	}
	fresh, err := srv.Signer.Sign(assertion.AppAudience("ipam", "https://ipam.internal"), assertion.Claims{
		UserID: "u1", Username: "admin", CallerType: "user", RequestID: "rot2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := assertion.Verify(fresh, jwksRR.Body.Bytes(), "ipam"); err != nil {
		t.Fatal(err)
	}

	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "iam", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Path == "assertion.rotate" && e.AuditNote != "" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing assertion.rotate audit event: %+v", events)
	}
}
