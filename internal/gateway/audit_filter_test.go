package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestAuditPrincipalAndIPFilters(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	ctx := context.Background()
	note := "principal-ip-" + time.Now().UTC().Format("150405.000000000")

	insert := func(user, ip string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), ActorUserID: user, ActorUsername: user,
			CallerType: store.CallerUser, AppID: "iam", Method: "POST", Path: "user.create",
			Status: 200, Outcome: "allow", SourceIP: ip, AuditNote: note, EventType: "iam",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert("alice", "10.0.0.8")
	insert("bob", "192.168.1.20")
	insert("alice", "10.0.0.9")

	principal := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&actor_username=ali", admin, "")
	if principal.Code != 200 {
		t.Fatalf("principal filter: %d %s", principal.Code, principal.Body.String())
	}
	var principalPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(principal.Body.Bytes(), &principalPage); err != nil {
		t.Fatal(err)
	}
	if principalPage.Total != 2 || len(principalPage.Events) != 2 {
		t.Fatalf("principal filter total=%d events=%d", principalPage.Total, len(principalPage.Events))
	}
	for _, e := range principalPage.Events {
		if e.ActorUsername != "alice" {
			t.Fatalf("principal filter leaked %+v", e)
		}
	}

	ip := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&source_ip=10.0.0", admin, "")
	if ip.Code != 200 {
		t.Fatalf("ip filter: %d %s", ip.Code, ip.Body.String())
	}
	var ipPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(ip.Body.Bytes(), &ipPage); err != nil {
		t.Fatal(err)
	}
	if ipPage.Total != 2 || len(ipPage.Events) != 2 {
		t.Fatalf("ip filter total=%d events=%d", ipPage.Total, len(ipPage.Events))
	}
	for _, e := range ipPage.Events {
		if e.SourceIP != "10.0.0.8" && e.SourceIP != "10.0.0.9" {
			t.Fatalf("ip filter leaked %+v", e)
		}
	}

	alias := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&principal=bob&ip=192.168", admin, "")
	if alias.Code != 200 {
		t.Fatalf("alias filter: %d %s", alias.Code, alias.Body.String())
	}
	var aliasPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(alias.Body.Bytes(), &aliasPage); err != nil {
		t.Fatal(err)
	}
	if aliasPage.Total != 1 || len(aliasPage.Events) != 1 || aliasPage.Events[0].ActorUsername != "bob" {
		t.Fatalf("alias filter: %+v", aliasPage)
	}
}
