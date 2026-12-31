package gateway_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestAuditCSVExportPermissionAndStreaming(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	ctx := context.Background()

	note := "csv-export-" + time.Now().UTC().Format("150405.000000000")
	for i := 0; i < 3; i++ {
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), ActorUserID: "admin", ActorUsername: "admin",
			AppID: "iam", Method: "POST", Path: "user.create", Status: 200,
			Outcome: "allow", AuditNote: note, EventType: "iam",
		}); err != nil {
			t.Fatal(err)
		}
	}

	unauth := doJSON(t, h, http.MethodGet, "/apps/audit/api/events.csv?audit_note="+note, nil, "")
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauth export: %d %s", unauth.Code, unauth.Body.String())
	}

	seedLocalUser(t, st, "no-audit", "no-audit-pw")
	denied := loginAs(t, h, "no-audit", "no-audit-pw")
	forbid := doJSON(t, h, http.MethodGet, "/apps/audit/api/events.csv?audit_note="+note, denied, "")
	if forbid.Code != http.StatusForbidden {
		t.Fatalf("forbidden export: %d %s", forbid.Code, forbid.Body.String())
	}

	ok := doJSON(t, h, http.MethodGet, "/apps/audit/api/events.csv?audit_note="+note+"&columns=audit_note,actor_username", admin, "")
	if ok.Code != 200 {
		t.Fatalf("export: %d %s", ok.Code, ok.Body.String())
	}
	if ct := ok.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Fatalf("content-type=%q", ct)
	}
	body := ok.Body.String()
	if !strings.HasPrefix(body, "Note,Principal\n") {
		t.Fatalf("header=%q", body)
	}
	if strings.Count(body, note) != 3 {
		t.Fatalf("expected 3 matching rows, body=%q", body)
	}

	all := doJSON(t, h, http.MethodGet, "/apps/audit/api/events.csv?audit_note="+note, admin, "")
	if all.Code != 200 {
		t.Fatalf("default export: %d %s", all.Code, all.Body.String())
	}
	if !strings.HasPrefix(all.Body.String(), "Time,Principal,Principal type,Channel,Console,IP,App,Method,Path,Status,Outcome,Note,Type,Token,On behalf of\n") {
		t.Fatalf("default header=%q", all.Body.String())
	}

	events, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: "exported audit events as CSV", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ev := range events {
		if ev.Path == "audit.export" && ev.AppID == "audit" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected audit.export control event")
	}

	page := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&limit=2&offset=0", admin, "")
	if page.Code != 200 {
		t.Fatalf("paged list: %d %s", page.Code, page.Body.String())
	}
	if page.Header().Get("X-Total-Count") != "3" {
		t.Fatalf("total=%q", page.Header().Get("X-Total-Count"))
	}
}
