package sqldb

import (
	"context"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestBuiltInRolesSeededAndImmutable(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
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

	now := time.Now().UTC()
	u := &store.User{ID: "u-builtin", Username: "pat", IsLocal: true, CreatedAt: now, UpdatedAt: now}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	if err := st.AssignRole(ctx, store.PrincipalUser, u.ID, anon.ID); err == nil {
		t.Fatal("expected built-in assignment to fail")
	}
	custom := &store.Role{ID: "rol_custom_builtin", Name: "helpdesk", Label: "Helpdesk", CreatedAt: now}
	if err := st.CreateRole(ctx, custom); err != nil {
		t.Fatal(err)
	}
	if err := st.CreatePrincipalEdge(ctx, &store.PrincipalEdge{
		SubjectID: custom.ID, InheritsFromID: auth.ID, Source: store.EdgeSourceManual,
	}); err == nil {
		t.Fatal("expected custom role inheritance of built-in to fail")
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
	if len(inherited) != 1 || inherited[0].ID != custom.ID {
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

	if err := st.CreateGrant(ctx, &store.Grant{
		ID: "grt_anon", PrincipalID: anon.ID, Path: "/Routes/fixture-ssr/Use", CreatedAt: now,
	}); err != nil {
		t.Fatalf("grant on Anonymous: %v", err)
	}
	grants, err := st.ListPrincipalGrants(ctx, store.PrincipalRole, anon.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 1 || grants[0].Path != "/Routes/fixture-ssr/Use" {
		t.Fatalf("anonymous grants=%+v", grants)
	}
}
