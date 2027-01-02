package sqldb

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestBuiltInRolesSeededAndImmutable(t *testing.T) {
	st := openTestStore(t, ":memory:")
	runBuiltInRolesSuite(t, st)
}

func TestBuiltInRolesSeededAndImmutablePostgres(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_POSTGRES_URL not set")
	}
	runBuiltInRolesSuite(t, openTestStore(t, url))
}

func TestBuiltInRolesSeededAndImmutableMySQL(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_MYSQL_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_MYSQL_URL not set")
	}
	runBuiltInRolesSuite(t, openTestStore(t, url))
}

func runBuiltInRolesSuite(t *testing.T, st *DB) {
	t.Helper()
	ctx := context.Background()

	roles, err := st.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	bySlug := map[string]store.Role{}
	for _, r := range roles {
		bySlug[r.Slug] = r
	}
	anon, ok := bySlug[iam.BuiltInAnonymousSlug]
	if !ok || !anon.BuiltIn || anon.ID != iam.BuiltInAnonymousID || anon.Label != iam.BuiltInAnonymousLabel {
		t.Fatalf("anonymous role: %+v", anon)
	}
	auth, ok := bySlug[iam.BuiltInAuthenticatedSlug]
	if !ok || !auth.BuiltIn || auth.ID != iam.BuiltInAuthenticatedID || auth.Label != iam.BuiltInAuthenticatedLabel {
		t.Fatalf("authenticated role: %+v", auth)
	}
	adminRole, ok := bySlug[iam.BuiltInGlobalAdminSlug]
	if !ok || !adminRole.BuiltIn || adminRole.ID != iam.BuiltInGlobalAdminID || adminRole.Label != iam.BuiltInGlobalAdminLabel {
		t.Fatalf("global admin role: %+v", adminRole)
	}
	adminGrants, err := st.ListPrincipalGrants(ctx, store.PrincipalRole, adminRole.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(adminGrants) != 1 || adminGrants[0].Path != "/*" {
		t.Fatalf("global admin grants=%+v", adminGrants)
	}
	appAdminRole, ok := bySlug[iam.BuiltInAppAdminSlug]
	if !ok || !appAdminRole.BuiltIn || appAdminRole.ID != iam.BuiltInAppAdminID || appAdminRole.Label != iam.BuiltInAppAdminLabel {
		t.Fatalf("app admin role: %+v", appAdminRole)
	}
	appAdminGrants, err := st.ListPrincipalGrants(ctx, store.PrincipalRole, appAdminRole.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantAppAdmin := map[string]bool{}
	for _, path := range iam.BuiltInAppAdminGrants() {
		wantAppAdmin[path] = true
	}
	if len(appAdminGrants) != len(wantAppAdmin) {
		t.Fatalf("app admin grants=%+v", appAdminGrants)
	}
	for _, g := range appAdminGrants {
		if !wantAppAdmin[g.Path] {
			t.Fatalf("unexpected app admin grant %s", g.Path)
		}
	}

	start, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureBuiltInRoles(ctx); err != nil {
		t.Fatal(err)
	}
	again, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again != start {
		t.Fatalf("idempotent seed bumped policy_version %d -> %d", start, again)
	}

	if err := st.UpdateRole(ctx, &store.Role{ID: anon.ID, Name: "nope", Label: "Nope"}); err == nil {
		t.Fatal("expected built-in rename to fail")
	}
	if err := st.DeleteRole(ctx, anon.ID); err == nil {
		t.Fatal("expected built-in delete to fail")
	}
	if err := st.CreateRole(ctx, &store.Role{Name: "anonymous", Label: "Custom"}); err == nil {
		t.Fatal("expected reserved role name to fail")
	}
	if err := st.CreateRole(ctx, &store.Role{Name: "app-admin", Label: "Custom"}); err == nil {
		t.Fatal("expected reserved app-admin role name to fail")
	}

	now := time.Now().UTC()
	suffix := now.Format("150405.000000")
	u := &store.User{ID: "u-builtin-" + suffix, Username: "pat-" + suffix, IsLocal: true, CreatedAt: now, UpdatedAt: now}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignRole(ctx, store.PrincipalUser, u.ID, anon.ID); err == nil {
		t.Fatal("expected built-in assignment to fail")
	}
	if err := st.AssignRole(ctx, store.PrincipalUser, u.ID, adminRole.ID); err != nil {
		t.Fatalf("global admin assignment: %v", err)
	}
	if err := st.AssignRole(ctx, store.PrincipalUser, u.ID, appAdminRole.ID); err != nil {
		t.Fatalf("app admin assignment: %v", err)
	}
	if err := st.CreateGrant(ctx, &store.Grant{ID: "grt_ga_" + suffix, PrincipalID: adminRole.ID, Path: "/IAM/*"}); err == nil {
		t.Fatal("expected global admin grant edit to fail")
	}
	if err := st.CreateGrant(ctx, &store.Grant{ID: "grt_aa_" + suffix, PrincipalID: appAdminRole.ID, Path: "/IAM/*"}); err == nil {
		t.Fatal("expected app admin grant edit to fail")
	}
	custom := &store.Role{ID: "rol_custom_builtin_" + suffix, Name: "helpdesk-" + suffix, Label: "Helpdesk " + suffix, CreatedAt: now}
	if err := st.CreateRole(ctx, custom); err != nil {
		t.Fatal(err)
	}
	if err := st.CreatePrincipalEdge(ctx, &store.PrincipalEdge{
		SubjectID: custom.ID, InheritsFromID: auth.ID, Source: store.EdgeSourceManual,
	}); err == nil {
		t.Fatal("expected custom role inheritance of built-in to fail")
	}
	if err := st.CreatePrincipalEdge(ctx, &store.PrincipalEdge{
		SubjectID: custom.ID, InheritsFromID: appAdminRole.ID, Source: store.EdgeSourceManual,
	}); err == nil {
		t.Fatal("expected custom role inheritance of App Administrator to fail")
	}
	if err := st.AddRoleNesting(ctx, appAdminRole.ID, custom.ID); err == nil {
		t.Fatal("expected App Administrator inheritance of another role to fail")
	}
	if err := st.AddRoleNesting(ctx, auth.ID, anon.ID); err == nil {
		t.Fatal("expected built-in inheritance of another built-in to fail")
	}
	if err := st.AddRoleNesting(ctx, auth.ID, custom.ID); err != nil {
		t.Fatalf("authenticated inherit custom: %v", err)
	}
	inherited, err := st.ListPrincipalRoles(ctx, store.PrincipalRole, auth.ID)
	if err != nil {
		t.Fatal(err)
	}
	foundCustom := false
	for _, role := range inherited {
		if role.ID == custom.ID {
			foundCustom = true
		}
	}
	if !foundCustom {
		t.Fatalf("authenticated inherits=%+v", inherited)
	}
	if err := st.RemoveRoleNesting(ctx, auth.ID, custom.ID); err != nil {
		t.Fatalf("remove authenticated inheritance: %v", err)
	}

	if _, err := st.SyncAppRoles(ctx, "fixture-mounted", []store.AppProvidedRole{
		{Slug: "viewer", Name: "Fixture Viewer", Permissions: []string{"/Routes/fixture-mounted/Use"}},
	}); err != nil {
		t.Fatal(err)
	}
	roles, err = st.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var viewer store.Role
	for _, r := range roles {
		if r.Slug == "fixture-mounted:viewer" {
			viewer = r
		}
	}
	if viewer.ID == "" {
		t.Fatal("app-provided viewer missing")
	}
	if err := st.AddRoleNesting(ctx, anon.ID, viewer.ID); err != nil {
		t.Fatalf("anonymous inherit app-provided: %v", err)
	}

	anonPath := "/Routes/fixture-ssr/Use-" + suffix
	if err := st.CreateGrant(ctx, &store.Grant{
		ID: "grt_anon_" + suffix, PrincipalID: anon.ID, Path: anonPath, CreatedAt: now,
	}); err != nil {
		t.Fatalf("grant on Anonymous: %v", err)
	}
	grants, err := st.ListPrincipalGrants(ctx, store.PrincipalRole, anon.ID)
	if err != nil {
		t.Fatal(err)
	}
	foundAnon := false
	for _, g := range grants {
		if g.Path == anonPath {
			foundAnon = true
		}
	}
	if !foundAnon {
		t.Fatalf("anonymous grants=%+v", grants)
	}
}
