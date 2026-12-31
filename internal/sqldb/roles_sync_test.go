package sqldb

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestAppRoleSyncAndImmutability(t *testing.T) {
	st := openTestStore(t, ":memory:")
	runAppRoleSyncSuite(t, st)
}

func TestDeleteDockedAppRemovesManagedRolesGrantsAndEdges(t *testing.T) {
	st := openTestStore(t, ":memory:")
	ctx := context.Background()
	now := time.Now().UTC()
	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "books", BaseURL: "http://127.0.0.1:9", Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SyncAppRoles(ctx, "books", []store.AppProvidedRole{
		{Slug: "viewer", Name: "Books Viewer", Permissions: []string{"/Routes/books"}},
	}); err != nil {
		t.Fatal(err)
	}
	roles, err := st.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var managed store.Role
	for _, r := range roles {
		if r.Slug == "books:viewer" {
			managed = r
		}
	}
	if managed.ID == "" {
		t.Fatal("missing managed role")
	}
	user := &store.User{ID: "u-del", Username: "del", Email: "del@x", DisplayName: "Del", IsLocal: true, PasswordHash: "hash", CreatedAt: now, UpdatedAt: now}
	if err := st.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignRole(ctx, store.PrincipalUser, user.ID, managed.ID); err != nil {
		t.Fatal(err)
	}
	custom := &store.Role{ID: "r-custom", Name: "helpdesk", Label: "Helpdesk", CreatedAt: now}
	if err := st.CreateRole(ctx, custom); err != nil {
		t.Fatal(err)
	}
	if err := st.AddRoleNesting(ctx, custom.ID, managed.ID); err != nil {
		t.Fatal(err)
	}

	if err := st.DeleteDockedApp(ctx, "books"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetRole(ctx, managed.ID); err == nil {
		t.Fatal("managed role should be deleted with the app")
	}
	grants, err := st.ListGrants(ctx, store.GrantFilter{PrincipalID: managed.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 0 {
		t.Fatalf("managed role grants survived: %+v", grants)
	}
	edges, err := st.ListPrincipalEdges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edges {
		if e.InheritsFromID == managed.ID || e.SubjectID == managed.ID {
			t.Fatalf("edge survived app delete: %+v", e)
		}
	}
	if _, err := st.GetRole(ctx, custom.ID); err != nil {
		t.Fatal("custom role should stay")
	}
}

func TestAppRoleSyncPostgres(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_POSTGRES_URL not set")
	}
	st := openTestStore(t, url)
	runAppRoleSyncSuite(t, st)
}

func TestAppRoleSyncMySQL(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_MYSQL_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_MYSQL_URL not set")
	}
	st := openTestStore(t, url)
	runAppRoleSyncSuite(t, st)
}

func openTestStore(t *testing.T, url string) *DB {
	t.Helper()
	st, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

func runAppRoleSyncSuite(t *testing.T, st *DB) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UTC().Format("150405.000000")
	appA := "appa-" + suffix
	appB := "appb-" + suffix

	changed, err := st.SyncAppRoles(ctx, appA, []store.AppProvidedRole{
		{Slug: "viewer", Name: "A Viewer", Permissions: []string{"/Routes/" + appA + "/Use"}},
		{Slug: "admin", Name: "A Admin", Permissions: []string{"/Routes/" + appA + "/Admin"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected create to change policy")
	}
	changed, err = st.SyncAppRoles(ctx, appB, []store.AppProvidedRole{
		{Slug: "viewer", Name: "B Viewer", Permissions: []string{"/Routes/" + appB + "/Use"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected second app create to change policy")
	}

	roles, err := st.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var aViewer, bViewer, aAdmin store.Role
	for _, r := range roles {
		switch r.Slug {
		case appA + ":viewer":
			aViewer = r
		case appB + ":viewer":
			bViewer = r
		case appA + ":admin":
			aAdmin = r
		}
	}
	if aViewer.ID == "" || bViewer.ID == "" || aAdmin.ID == "" {
		t.Fatalf("missing synced roles: %+v", roles)
	}
	if aViewer.ID == bViewer.ID {
		t.Fatal("cross-app viewer slugs collided")
	}
	if aViewer.ManagedBy != appA || bViewer.ManagedBy != appB {
		t.Fatalf("managed_by a=%s b=%s", aViewer.ManagedBy, bViewer.ManagedBy)
	}

	ver1, _ := st.GetPolicyVersion(ctx)
	changed, err = st.SyncAppRoles(ctx, appA, []store.AppProvidedRole{
		{Slug: "viewer", Name: "A Viewer", Permissions: []string{"/Routes/" + appA + "/Use", "/Routes/" + appA + "/Read"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected grant update and admin removal to change policy")
	}
	ver2, _ := st.GetPolicyVersion(ctx)
	if ver2 <= ver1 {
		t.Fatalf("policy_version did not advance: %d -> %d", ver1, ver2)
	}
	if _, err := st.GetRole(ctx, aAdmin.ID); err != store.ErrNotFound {
		t.Fatalf("removed app role still present: %v", err)
	}
	grants, err := st.ListPrincipalGrants(ctx, store.PrincipalRole, aViewer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 2 {
		t.Fatalf("updated grants=%+v", grants)
	}

	custom := &store.Role{Name: "helpdesk-" + suffix, Label: "Helpdesk"}
	if err := st.CreateRole(ctx, custom); err != nil {
		t.Fatal(err)
	}
	if err := st.AddRoleNesting(ctx, custom.ID, aViewer.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.AddRoleNesting(ctx, custom.ID, bViewer.ID); err != nil {
		t.Fatal(err)
	}

	if err := st.UpdateRole(ctx, &store.Role{ID: aViewer.ID, Name: "hacked", Label: "Hacked"}); !errors.Is(err, store.ErrManaged) {
		t.Fatalf("expected immutable update, got %v", err)
	}
	if err := st.DeleteRole(ctx, aViewer.ID); !errors.Is(err, store.ErrManaged) {
		t.Fatalf("expected immutable delete, got %v", err)
	}
	if err := st.CreateGrant(ctx, &store.Grant{PrincipalID: aViewer.ID, Path: "/Routes/" + appA + "/Extra"}); !errors.Is(err, store.ErrManaged) {
		t.Fatalf("expected immutable grant add, got %v", err)
	}
	direct, _ := st.ListPrincipalGrants(ctx, store.PrincipalRole, aViewer.ID)
	if err := st.DeleteGrant(ctx, direct[0].ID); !errors.Is(err, store.ErrManaged) {
		t.Fatalf("expected immutable grant delete, got %v", err)
	}
	if err := st.AddRoleNesting(ctx, aViewer.ID, custom.ID); !errors.Is(err, store.ErrManaged) {
		t.Fatalf("expected immutable inheritance edit, got %v", err)
	}

	if err := st.CreateRole(ctx, &store.Role{Name: "x", AppID: appA}); !errors.Is(err, store.ErrManaged) {
		t.Fatalf("expected create with app_id rejected, got %v", err)
	}

	// Removing remaining app A roles must not delete the custom role or the other app's viewer.
	if _, err := st.SyncAppRoles(ctx, appA, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetRole(ctx, custom.ID); err != nil {
		t.Fatalf("custom role removed: %v", err)
	}
	if _, err := st.GetRole(ctx, bViewer.ID); err != nil {
		t.Fatalf("other app role removed: %v", err)
	}

	u := &store.User{Username: "user-" + suffix, Email: suffix + "@x", DisplayName: "U", IsLocal: true, PasswordHash: "h"}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignRole(ctx, store.PrincipalUser, u.ID, custom.ID); err != nil {
		t.Fatal(err)
	}

	eng := iam.NewEngine(st, time.Second)
	if err := eng.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if !eng.Snapshot().Allows(u.ID, "/Routes/"+appB+"/Use") {
		t.Fatal("user should inherit app-b viewer through custom role")
	}
	if eng.Snapshot().Allows(u.ID, "/Routes/"+appA+"/Use") {
		t.Fatal("removed app-a role should no longer grant access")
	}
	ex := eng.Snapshot().Explain(u.ID, "/Routes/"+appB+"/Use")
	if !ex.Allowed {
		t.Fatalf("explain: %+v", ex)
	}
}

func TestCycleRejectionOnWrite(t *testing.T) {
	st := openTestStore(t, ":memory:")
	runCycleSuite(t, st)
}

func TestCycleRejectionPostgres(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_POSTGRES_URL not set")
	}
	runCycleSuite(t, openTestStore(t, url))
}

func TestCycleRejectionMySQL(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_MYSQL_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_MYSQL_URL not set")
	}
	runCycleSuite(t, openTestStore(t, url))
}

func runCycleSuite(t *testing.T, st *DB) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UTC().Format("150405.000000")
	a := &store.Role{Name: "cycle-a-" + suffix, Label: "A"}
	b := &store.Role{Name: "cycle-b-" + suffix, Label: "B"}
	c := &store.Role{Name: "cycle-c-" + suffix, Label: "C"}
	for _, r := range []*store.Role{a, b, c} {
		if err := st.CreateRole(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddRoleNesting(ctx, a.ID, a.ID); err != store.ErrCycle {
		t.Fatalf("self-loop: %v", err)
	}
	if err := st.AddRoleNesting(ctx, a.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.AddRoleNesting(ctx, b.ID, a.ID); err != store.ErrCycle {
		t.Fatalf("2-node cycle: %v", err)
	}
	if err := st.AddRoleNesting(ctx, b.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.AddRoleNesting(ctx, c.ID, a.ID); err != store.ErrCycle {
		t.Fatalf("3-node cycle: %v", err)
	}

	g1 := &store.Group{Name: "g1-" + suffix}
	g2 := &store.Group{Name: "g2-" + suffix}
	if err := st.CreateGroup(ctx, g1); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateGroup(ctx, g2); err != nil {
		t.Fatal(err)
	}
	if err := st.CreatePrincipalEdge(ctx, &store.PrincipalEdge{SubjectID: g1.ID, InheritsFromID: g2.ID}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreatePrincipalEdge(ctx, &store.PrincipalEdge{SubjectID: g2.ID, InheritsFromID: g1.ID}); err != store.ErrCycle {
		t.Fatalf("group cycle: %v", err)
	}
}
