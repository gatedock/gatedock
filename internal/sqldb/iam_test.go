package sqldb

import (
	"context"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestIAMSchemaCascadeAndCycle(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	now := time.Now().UTC()

	u := &store.User{ID: "u1", Username: "alice", Email: "a@x", DisplayName: "Alice", IsLocal: true, PasswordHash: "hash", CreatedAt: now, UpdatedAt: now}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	g := &store.Group{ID: "g1", Name: "ops", CreatedAt: now}
	if err := st.CreateGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	if err := st.AddUserToGroup(ctx, u.ID, g.ID); err != nil {
		t.Fatal(err)
	}
	role := &store.Role{ID: "r1", Name: "viewer", Label: "Viewer", CreatedAt: now}
	if err := st.CreateRole(ctx, role); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignRole(ctx, store.PrincipalGroup, g.ID, role.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateGrant(ctx, &store.Grant{ID: "gr1", PrincipalID: role.ID, Path: "/Routes/iam/*", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateGrant(ctx, &store.Grant{ID: "bad", PrincipalID: role.ID, Path: "/Routes/{app-id}/*", CreatedAt: now}); err == nil {
		t.Fatal("expected brace rejection")
	}

	if err := st.CreatePrincipalEdge(ctx, &store.PrincipalEdge{SubjectID: role.ID, InheritsFromID: g.ID, Source: store.EdgeSourceManual}); err != store.ErrCycle {
		t.Fatalf("expected cycle rejection, got %v", err)
	}

	if err := st.DeleteGroup(ctx, g.ID); err != nil {
		t.Fatal(err)
	}
	edges, err := st.ListPrincipalEdges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edges {
		if e.SubjectID == g.ID || e.InheritsFromID == g.ID {
			t.Fatalf("edge survived group delete: %+v", e)
		}
	}

	if err := st.DeleteRole(ctx, role.ID); err != nil {
		t.Fatal(err)
	}
	grants, err := st.ListAllGrants(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 0 {
		t.Fatalf("grants survived role delete: %+v", grants)
	}
}

func TestPolicySnapshotReloadAndDisable(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	svc := &iam.Service{Store: st, Engine: iam.NewEngine(st, time.Second)}
	if _, err := svc.SeedAdmin(ctx, "admin", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Engine.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	admin, err := st.GetUserByUsername(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if !svc.Engine.Snapshot().Allows(admin.ID, "/Routes/iam") {
		t.Fatal("admin should access iam")
	}
	ver1, _ := st.GetPolicyVersion(ctx)
	admin.Disabled = true
	if err := st.UpdateUser(ctx, admin); err != nil {
		t.Fatal(err)
	}
	svc.Engine.ReloadIfChanged(ctx)
	ver2, _ := st.GetPolicyVersion(ctx)
	if ver2 <= ver1 {
		t.Fatalf("policy_version did not advance: %d -> %d", ver1, ver2)
	}
	if svc.Engine.Snapshot().Allows(admin.ID, "/Routes/iam") {
		t.Fatal("disabled admin must be denied after reload")
	}
}

func TestSnapshotSurvivesClosedStoreReads(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	eng := iam.NewEngine(st, time.Second)
	svc := &iam.Service{Store: st, Engine: eng}
	if _, err := svc.SeedAdmin(ctx, "admin", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := eng.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	admin, _ := st.GetUserByUsername(ctx, "admin")
	_ = st.Close()
	eng.ReloadIfChanged(ctx)
	if eng.Snapshot() == nil || !eng.Snapshot().Allows(admin.ID, "/Routes/iam") {
		t.Fatal("last known snapshot should survive DB outage")
	}
}
