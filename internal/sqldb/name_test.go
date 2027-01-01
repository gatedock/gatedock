package sqldb

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestGroupAndRoleNameValidation(t *testing.T) {
	st := openTestStore(t, ":memory:")
	ctx := context.Background()
	now := time.Now().UTC()

	dn := `cn=Smith\, John,ou=groups,dc=example,dc=edu`
	if err := st.CreateGroup(ctx, &store.Group{ID: "g-dn", Name: dn, CreatedAt: now}); err != nil {
		t.Fatalf("DN group: %v", err)
	}
	got, err := st.GetGroupByName(ctx, dn)
	if err != nil || got.Name != dn {
		t.Fatalf("lookup DN: %+v %v", got, err)
	}

	if err := st.CreateGroup(ctx, &store.Group{Name: "IT-Admins", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateGroup(ctx, &store.Group{Name: "it-admins", CreatedAt: now}); err == nil {
		t.Fatal("expected case-insensitive group uniqueness")
	}
	if _, err := st.GetGroupByName(ctx, "it-admins"); err != nil {
		t.Fatalf("case-insensitive lookup: %v", err)
	}

	if err := st.CreateGroup(ctx, &store.Group{Name: "bad\nname", CreatedAt: now}); err == nil {
		t.Fatal("expected control character rejection")
	}
	if err := st.CreateGroup(ctx, &store.Group{Name: "zw\u200bwidth", CreatedAt: now}); err == nil {
		t.Fatal("expected bidi/format rejection")
	}
	if err := st.CreateGroup(ctx, &store.Group{Name: strings.Repeat("g", iam.MaxPrincipalNameLen+1), CreatedAt: now}); err == nil {
		t.Fatal("expected 512 limit")
	}

	if err := st.CreateRole(ctx, &store.Role{Name: "ops-quoted", Label: `Ops "quoted"`, CreatedAt: now}); err != nil {
		t.Fatalf("special role label: %v", err)
	}
	if err := st.CreateRole(ctx, &store.Role{Name: "ops-quoted", Label: "Other", CreatedAt: now}); err == nil {
		t.Fatal("expected case-insensitive role uniqueness")
	}
	if err := st.CreateRole(ctx, &store.Role{Name: `Ops "quoted" \ role`, Label: "Nope", CreatedAt: now}); err == nil {
		t.Fatal("expected custom role name slug rejection")
	}

	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "voip", BaseURL: "http://127.0.0.1:9", Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateRole(ctx, &store.Role{Name: "voip:admin", Label: "Nope", CreatedAt: now}); err == nil {
		t.Fatal("expected colon rejection")
	}
	if err := st.CreateRole(ctx, &store.Role{Name: "iam:ops", Label: "Nope", CreatedAt: now}); err == nil {
		t.Fatal("expected reserved iam prefix rejection")
	}
	if err := st.CreateRole(ctx, &store.Role{Name: "other:admin", Label: "Other Admin", CreatedAt: now}); err == nil {
		t.Fatal("expected colon rejection")
	}
}

func TestAuditLikeEscapesWildcards(t *testing.T) {
	st := openTestStore(t, ":memory:")
	ctx := context.Background()
	now := time.Now().UTC()
	insert := func(note string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: now, ActorUserID: "admin", ActorUsername: "admin",
			AppID: "iam", Method: "POST", Path: "group.create", Status: 200,
			Outcome: "allow", AuditNote: note, EventType: "iam",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert(`created group "100%off"`)
	insert(`created group "1000off"`)
	insert(`created group "under_score"`)
	insert(`created group "underXscore"`)
	insert(`created group "bang!name"`)
	insert(`created group "bangXname"`)

	pct, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: "100%", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(pct) != 1 || !strings.Contains(pct[0].AuditNote, "100%off") {
		t.Fatalf("percent filter: %+v", pct)
	}
	us, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: "under_score", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(us) != 1 || !strings.Contains(us[0].AuditNote, "under_score") {
		t.Fatalf("underscore filter: %+v", us)
	}
	bang, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: "bang!name", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(bang) != 1 || !strings.Contains(bang[0].AuditNote, "bang!name") {
		t.Fatalf("escape-character filter: %+v", bang)
	}
}
