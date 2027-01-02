package sqldb

import (
	"context"
	"strings"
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
	for _, g := range grants {
		if g.PrincipalID != iam.BuiltInGlobalAdminID && g.PrincipalID != iam.BuiltInAppAdminID {
			t.Fatalf("grants survived role delete: %+v", grants)
		}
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
	admin.Enabled = false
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

func TestPrefixedIAMIDsOnCreate(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	svc := &iam.Service{Store: st, Engine: iam.NewEngine(st, time.Second)}

	admin, err := svc.SeedAdmin(ctx, "admin", "admin")
	if err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, admin.ID, "usr_")

	roles, err := st.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 4 {
		t.Fatalf("roles=%d", len(roles))
	}
	builtIn := 0
	var globalAdmin, appAdmin store.Role
	for _, r := range roles {
		if r.BuiltIn {
			builtIn++
		}
		if r.Slug == iam.BuiltInGlobalAdminSlug {
			globalAdmin = r
		}
		if r.Slug == iam.BuiltInAppAdminSlug {
			appAdmin = r
		}
	}
	if builtIn != 4 || globalAdmin.ID != iam.BuiltInGlobalAdminID || appAdmin.ID != iam.BuiltInAppAdminID {
		t.Fatalf("expected four built-in roles including Global Administrator and App Administrator: %+v", roles)
	}

	grants, err := st.ListAllGrants(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) == 0 {
		t.Fatal("expected seeded grants")
	}
	for _, g := range grants {
		mustPrefix(t, g.ID, "grt_")
	}

	edges, err := st.ListPrincipalEdges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) == 0 {
		t.Fatal("expected seeded role assignment edge")
	}
	for _, e := range edges {
		mustPrefix(t, e.ID, "edg_")
	}

	var identityID string
	if err := st.sqlDB.QueryRow(`SELECT id FROM user_identities WHERE principal_id=?`, admin.ID).Scan(&identityID); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, identityID, "uid_")

	u := &store.User{Username: "bob", Email: "b@x", DisplayName: "Bob", IsLocal: true, PasswordHash: "hash"}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, u.ID, "usr_")

	g := &store.Group{Name: "ops"}
	if err := st.CreateGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, g.ID, "grp_")
	if err := st.AddUserToGroup(ctx, u.ID, g.ID); err != nil {
		t.Fatal(err)
	}

	role := &store.Role{Name: "viewer", Label: "Viewer"}
	if err := st.CreateRole(ctx, role); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, role.ID, "rol_")
	if err := st.AssignRole(ctx, store.PrincipalUser, u.ID, role.ID); err != nil {
		t.Fatal(err)
	}

	grant := &store.Grant{PrincipalID: role.ID, Path: "/Routes/iam/*"}
	if err := st.CreateGrant(ctx, grant); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, grant.ID, "grt_")

	edge := &store.PrincipalEdge{SubjectID: g.ID, InheritsFromID: role.ID, Source: store.EdgeSourceManual}
	if err := st.CreatePrincipalEdge(ctx, edge); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, edge.ID, "edg_")

	sa := &store.ServiceAccount{Name: "ci-bot"}
	if err := st.CreateServiceAccount(ctx, sa); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, sa.ID, "sa_")

	tok := &store.APIToken{Name: "pat", TokenHash: "hash", Prefix: "gd_tes", PrincipalID: u.ID, OwnerID: u.ID}
	if err := st.CreateToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	mustPrefix(t, tok.ID, "tok_")

	// Unprefixed IDs from older databases remain valid lookup keys.
	legacy := &store.User{ID: "legacy-user", Username: "legacy", Email: "l@x", DisplayName: "Legacy", IsLocal: true, PasswordHash: "hash"}
	if err := st.CreateUser(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetUser(ctx, "legacy-user")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "legacy-user" {
		t.Fatalf("legacy lookup id=%s", got.ID)
	}
}

func mustPrefix(t *testing.T, id, prefix string) {
	t.Helper()
	if !strings.HasPrefix(id, prefix) {
		t.Fatalf("id %q missing prefix %s", id, prefix)
	}
	if len(strings.TrimPrefix(id, prefix)) != 32 {
		t.Fatalf("id %q does not keep 128-bit suffix", id)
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
