package sqldb

import (
	"context"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
	_ "modernc.org/sqlite"
)

func TestMigrateIdempotent(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	start, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	v, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v != start {
		t.Fatalf("policy_version=%d want %d", v, start)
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
	if builtIn != 4 {
		t.Fatalf("built-in roles=%d", builtIn)
	}
}

func TestMigrateAppliesBaseSchema(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	var versions []string
	rows, err := st.sqlDB.Query(`SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			t.Fatal(err)
		}
		versions = append(versions, version)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(versions) != 2 || versions[0] != "0001" || versions[1] != "0002" {
		t.Fatalf("schema_migrations=%v", versions)
	}

	cols := map[string]bool{}
	colRows, err := st.sqlDB.Query(`PRAGMA table_info(audit_events)`)
	if err != nil {
		t.Fatal(err)
	}
	defer colRows.Close()
	for colRows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := colRows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		cols[name] = true
	}
	if err := colRows.Err(); err != nil {
		t.Fatal(err)
	}
	if !cols["outcome"] || cols["decision"] || cols["deny_reason"] || !cols["channel"] {
		t.Fatalf("audit columns=%v", cols)
	}

	var prefs string
	if err := st.sqlDB.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='user_preferences'`).Scan(&prefs); err != nil {
		t.Fatal(err)
	}
	if err := st.sqlDB.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='user_prefs'`).Scan(&prefs); err == nil {
		t.Fatal("user_prefs table should be gone")
	}
	var index string
	if err := st.sqlDB.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_audit_ts_id'`).Scan(&index); err != nil {
		t.Fatal(err)
	}
	if err := st.sqlDB.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_audit_channel'`).Scan(&index); err != nil {
		t.Fatal(err)
	}
	c, err := st.GetWebConsole(context.Background(), store.DefaultWebConsoleID)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Builtin || c.Prefix != "/" || c.AllowAnonymous {
		t.Fatalf("default Web Console=%+v", c)
	}
}

func TestPolicyVersionBumpsOnIAMAndApps(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	start, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	if err := st.CreateUser(ctx, &store.User{ID: "u1", Username: "alice", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateGroup(ctx, &store.Group{ID: "g1", Name: "ops", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateDockedApp(ctx, &store.DockedApp{ID: "calc", BaseURL: "http://127.0.0.1:9", Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got != start+3 {
		t.Fatalf("policy_version=%d want %d", got, start+3)
	}

	if err := st.CreateSession(ctx, &store.Session{ID: "s1", UserID: "u1", CreatedAt: now, ExpiresAt: now.Add(time.Hour), LastSeen: now}); err != nil {
		t.Fatal(err)
	}
	afterSession, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if afterSession != got {
		t.Fatalf("session write bumped policy_version to %d", afterSession)
	}
}

func TestAppPrincipalBackfillGrantAndDelete(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	now := time.Now().UTC()
	if err := st.CreateDockedApp(ctx, &store.DockedApp{
		ID: "calc", BaseURL: "http://127.0.0.1:9", Enabled: true, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	p, err := st.GetPrincipal(ctx, "calc")
	if err != nil {
		t.Fatal(err)
	}
	if p.Type != store.PrincipalApp || !p.Enabled {
		t.Fatalf("app principal=%+v", p)
	}

	if _, err := st.exec(ctx, `DELETE FROM principals WHERE id=?`, "calc"); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureAppPrincipals(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetPrincipal(ctx, "calc"); err != nil {
		t.Fatalf("backfill: %v", err)
	}
	start, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureAppPrincipals(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetPolicyVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got != start {
		t.Fatalf("idempotent EnsureAppPrincipals bumped policy_version to %d", got)
	}

	grant := &store.Grant{PrincipalType: store.PrincipalApp, PrincipalID: "calc", Path: "/Routes/calc"}
	if err := st.CreateGrant(ctx, grant); err != nil {
		t.Fatal(err)
	}
	listed, err := st.ListGrants(ctx, store.GrantFilter{PrincipalType: store.PrincipalApp, PrincipalID: "calc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Path != "/Routes/calc" {
		t.Fatalf("grants=%+v", listed)
	}
	if err := st.DeleteGrant(ctx, grant.ID); err != nil {
		t.Fatal(err)
	}

	if err := st.DeleteDockedApp(ctx, "calc"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetPrincipal(ctx, "calc"); err != store.ErrNotFound {
		t.Fatalf("deleted app principal still present: %v", err)
	}
}

func TestDockedAppMetadataPersistence(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	now := time.Now().UTC()
	app := &store.DockedApp{
		ID: "ipam", BaseURL: "http://127.0.0.1:9", MetadataURL: "http://127.0.0.1:9/portal/gatedock-metadata.php", MetadataETag: `"ipam-1"`, Enabled: true,
		AppVersion: "1.2.0", DefaultUIMode: "mounted",
		ProvidesJSON: `["ipam.allocate"]`, RequiresJSON: `[{"capability":"dns.lookup","optional":true}]`,
		PackagesJSON: `[{"name":"go","version":"1.23.0"}]`, Healthy: true,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateDockedApp(ctx, app); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetDockedApp(ctx, "ipam")
	if err != nil {
		t.Fatal(err)
	}
	if got.AppVersion != "1.2.0" || got.DefaultUIMode != "mounted" {
		t.Fatalf("version/mode: %+v", got)
	}
	if got.ProvidesJSON != `["ipam.allocate"]` || got.PackagesJSON != `[{"name":"go","version":"1.23.0"}]` {
		t.Fatalf("provides/packages: %+v", got)
	}
	if !got.Healthy {
		t.Fatal("expected healthy")
	}
	if got.MetadataURL != "http://127.0.0.1:9/portal/gatedock-metadata.php" {
		t.Fatalf("metadata_url=%q", got.MetadataURL)
	}
	if got.MetadataETag != `"ipam-1"` {
		t.Fatalf("metadata_etag=%q", got.MetadataETag)
	}
	got.AppVersion = "1.2.1"
	got.RequiresJSON = `[]`
	if err := st.UpdateDockedApp(ctx, got); err != nil {
		t.Fatal(err)
	}
	again, err := st.GetDockedApp(ctx, "ipam")
	if err != nil {
		t.Fatal(err)
	}
	if again.AppVersion != "1.2.1" || again.RequiresJSON != `[]` {
		t.Fatalf("update: %+v", again)
	}
}

func TestLoginStateRoundTripAndExpiry(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.PutLoginState(ctx, "abc", "oidc", `{"nonce":"n"}`, time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	got, err := st.TakeLoginState(ctx, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if got.Payload != `{"nonce":"n"}` {
		t.Fatalf("%+v", got)
	}
	if _, err := st.TakeLoginState(ctx, "abc"); err == nil {
		t.Fatal("expected consumed state to disappear")
	}

	if err := st.PutLoginState(ctx, "old", "oidc", `{}`, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetLoginState(ctx, "old"); err == nil {
		t.Fatal("expected expired state to be rejected")
	}
}

func TestCompareAndSwapMeta(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if _, err := st.EnsureMeta(ctx, "assertion_keyset", "v1"); err != nil {
		t.Fatal(err)
	}
	ok, err := st.CompareAndSwapMeta(ctx, "assertion_keyset", "v1", "v2")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected first swap to succeed")
	}
	ok, err = st.CompareAndSwapMeta(ctx, "assertion_keyset", "v1", "v3")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("stale swap should fail")
	}
	got, err := st.GetMeta(ctx, "assertion_keyset")
	if err != nil {
		t.Fatal(err)
	}
	if got != "v2" {
		t.Fatalf("value=%q", got)
	}
}
