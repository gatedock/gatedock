package sqldb

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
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
	if builtIn != 2 {
		t.Fatalf("built-in roles=%d", builtIn)
	}
}

func TestLegacySQLiteUpgradePreservesData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = raw.Exec(`
CREATE TABLE users (
  id TEXT PRIMARY KEY,
  username TEXT NOT NULL UNIQUE,
  email TEXT NOT NULL DEFAULT '',
  display_name TEXT NOT NULL DEFAULT '',
  password_hash TEXT NOT NULL DEFAULT '',
  disabled INTEGER NOT NULL DEFAULT 0,
  is_local INTEGER NOT NULL DEFAULT 1,
  oidc_subject TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE docked_apps (
  id TEXT PRIMARY KEY,
  base_url TEXT NOT NULL,
  discovery_path TEXT NOT NULL DEFAULT '/.well-known/gatedock',
  discovery_key TEXT NOT NULL DEFAULT '',
  nav_prefix TEXT NOT NULL DEFAULT '',
  category_override TEXT NOT NULL DEFAULT '',
  core INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1,
  discovery_json TEXT NOT NULL DEFAULT '',
  permissions_json TEXT NOT NULL DEFAULT '',
  last_discovery_at TEXT,
  stale INTEGER NOT NULL DEFAULT 0,
  healthy INTEGER NOT NULL DEFAULT 0,
  health_message TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE audit_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  timestamp TEXT NOT NULL,
  request_id TEXT NOT NULL DEFAULT '',
  parent_request_id TEXT NOT NULL DEFAULT '',
  actor_user_id TEXT NOT NULL DEFAULT '',
  actor_username TEXT NOT NULL DEFAULT '',
  caller_type TEXT NOT NULL DEFAULT '',
  token_id TEXT NOT NULL DEFAULT '',
  on_behalf_of TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  method TEXT NOT NULL DEFAULT '',
  path TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 0,
  decision TEXT NOT NULL DEFAULT '',
  source_ip TEXT NOT NULL DEFAULT '',
  latency_ms INTEGER NOT NULL DEFAULT 0,
  audit_note TEXT NOT NULL DEFAULT '',
  event_type TEXT NOT NULL DEFAULT 'request',
  detail_json TEXT NOT NULL DEFAULT ''
);
INSERT INTO users (id, username, email, display_name, password_hash, disabled, is_local, oidc_subject, created_at, updated_at)
VALUES ('u1', 'admin', '', 'Admin', 'hash', 0, 1, '', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
INSERT INTO docked_apps (id, base_url, discovery_json, created_at, updated_at)
VALUES ('calc-react', 'http://127.0.0.1:8091', '{"uiMode":"federated","name":"React Calculator"}', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
`)
	if err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()

	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	u, err := st.GetUserByUsername(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != "u1" {
		t.Fatalf("user=%+v", u)
	}
	app, err := st.GetDockedApp(ctx, "calc-react")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(app.DiscoveryJSON), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["uiMode"] != "mounted" {
		t.Fatalf("uiMode=%v", doc["uiMode"])
	}
	if err := st.InsertAudit(ctx, &store.AuditEvent{EventType: "auth", Decision: "allow"}); err != nil {
		t.Fatal(err)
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

func TestDockedAppMetadataPersistence(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	now := time.Now().UTC()
	app := &store.DockedApp{
		ID: "ipam", BaseURL: "http://127.0.0.1:9", Enabled: true,
		AppVersion: "1.2.0", DefaultUIMode: "mounted",
		ProvidesJSON: `["ipam.allocate"]`, RequiresJSON: `[{"capability":"dns.lookup","optional":true}]`,
		PackagesJSON: `[{"name":"go","version":"1.23.0"}]`, HealthURL: "http://127.0.0.1:9/.well-known/gatedock/metadata.json",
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
	if got.HealthURL == "" {
		t.Fatal("expected health_url")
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
