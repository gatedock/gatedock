package auth_test

import (
	"context"
	"testing"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func TestUpsertFromSSOSkipsInvalidIdPGroupNames(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	auditLog := audit.New(audit.Options{Store: st})
	t.Cleanup(auditLog.Close)
	p := &auth.Provisioner{Store: st, Audit: auditLog}
	ctx := context.Background()

	user, err := p.UpsertFromSSO(ctx, auth.SSOClaims{
		SubjectKey: "saml:skip",
		Username:   "skip-user",
		Email:      "skip@example.edu",
		Groups:     []string{"Employee", "bad\nname", "zw\u200bwidth", `cn=Smith\, John,ou=groups,dc=example,dc=edu`},
	})
	if err != nil {
		t.Fatalf("login should succeed: %v", err)
	}
	groups, err := st.ListUserGroups(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	names := groupNames(groups)
	if !names["Employee"] || !names[`cn=Smith\, John,ou=groups,dc=example,dc=edu`] {
		t.Fatalf("expected valid groups, got %#v", names)
	}
	if names["bad\nname"] || names["zw\u200bwidth"] {
		t.Fatalf("invalid groups were synced: %#v", names)
	}
	events, err := st.ListAudit(ctx, store.AuditFilter{Path: "group.sync.skip", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) < 2 {
		t.Fatalf("expected skip audit events, got %+v", events)
	}
}
