package sqldb

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestPostgresIntegration(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_POSTGRES_URL not set")
	}
	runExternalStoreSuite(t, url)
}

func TestMySQLIntegration(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_MYSQL_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_MYSQL_URL not set")
	}
	runExternalStoreSuite(t, url)
}

func runExternalStoreSuite(t *testing.T, url string) {
	t.Helper()
	st, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	roles, err := st.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	builtIn := 0
	for _, r := range roles {
		if r.BuiltIn {
			builtIn++
		}
	}
	if builtIn != 3 {
		t.Fatalf("built-in roles=%d", builtIn)
	}
	now := time.Now().UTC()
	id := "u-" + now.Format("150405.000")
	if err := st.CreateUser(ctx, &store.User{ID: id, Username: id, CreatedAt: now, UpdatedAt: now, IsLocal: true}); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetUser(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != id {
		t.Fatalf("%+v", got)
	}
	v, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v < 2 {
		t.Fatalf("policy_version=%d", v)
	}
	if err := st.PutLoginState(ctx, "st-"+id, "oidc", `{}`, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TakeLoginState(ctx, "st-"+id); err != nil {
		t.Fatal(err)
	}

	roleID := "r-" + id
	if err := st.CreateRole(ctx, &store.Role{ID: roleID, Name: roleID, Label: roleID, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateGrant(ctx, &store.Grant{ID: "g-" + id, PrincipalID: roleID, Path: "/Routes/iam/*", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteRole(ctx, roleID); err != nil {
		t.Fatal(err)
	}
	grants, err := st.ListPrincipalGrants(ctx, store.PrincipalRole, roleID)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 0 {
		t.Fatalf("expected cascade delete of grants, got %+v", grants)
	}
	assertListAuditTimeRange(t, st)
}
