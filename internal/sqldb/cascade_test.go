package sqldb

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestUserDeleteCascadesSQLite(t *testing.T) {
	st := openTestStore(t, ":memory:")
	runUserDeleteCascadeSuite(t, st)
}

func TestUserDeleteCascadesPostgres(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_POSTGRES_URL not set")
	}
	st := openTestStore(t, url)
	runUserDeleteCascadeSuite(t, st)
}

func TestUserDeleteCascadesMySQL(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_MYSQL_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_MYSQL_URL not set")
	}
	st := openTestStore(t, url)
	runUserDeleteCascadeSuite(t, st)
}

func runUserDeleteCascadeSuite(t *testing.T, st *DB) {
	t.Helper()
	ctx := context.Background()
	assertForeignKeysActive(t, st)

	now := time.Now().UTC()
	id := "cascade-" + now.Format("150405.000000")
	user := &store.User{
		ID: id, Username: id, Email: id + "@example.test", DisplayName: id,
		IsLocal: true, PasswordHash: "hash", CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := st.PutUserPreference(ctx, id, "console", "sidebar_collapsed", json.RawMessage("true")); err != nil {
		t.Fatal(err)
	}
	if err := st.PutUserPreference(ctx, id, "grid", "iam.users", json.RawMessage(`{"columnOrder":["username"]}`)); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPins(ctx, id, []store.Pin{{AppID: "iam", Path: "/", Label: "IAM", Order: 1}}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSession(ctx, &store.Session{
		ID: "sess-" + id, UserID: id, CreatedAt: now, ExpiresAt: now.Add(time.Hour), LastSeen: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateToken(ctx, &store.APIToken{
		ID: "tok-" + id, Name: "cascade", TokenHash: "hash-" + id, Prefix: "gd_cas",
		PrincipalID: id, OwnerID: id, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	if n := countRows(t, st, `SELECT COUNT(*) FROM user_preferences WHERE user_id=?`, id); n != 2 {
		t.Fatalf("preferences before delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM pins WHERE user_id=?`, id); n != 1 {
		t.Fatalf("pins before delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM sessions WHERE user_id=?`, id); n != 1 {
		t.Fatalf("sessions before delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM api_tokens WHERE principal_id=?`, id); n != 1 {
		t.Fatalf("tokens before delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM user_identities WHERE principal_id=?`, id); n != 1 {
		t.Fatalf("identities before delete=%d", n)
	}

	if _, err := st.exec(ctx, `DELETE FROM principals WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}

	if n := countRows(t, st, `SELECT COUNT(*) FROM user_preferences WHERE user_id=?`, id); n != 0 {
		t.Fatalf("preferences after delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM pins WHERE user_id=?`, id); n != 0 {
		t.Fatalf("pins after delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM sessions WHERE user_id=?`, id); n != 0 {
		t.Fatalf("sessions after delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM api_tokens WHERE principal_id=?`, id); n != 0 {
		t.Fatalf("tokens after delete=%d", n)
	}
	if n := countRows(t, st, `SELECT COUNT(*) FROM user_identities WHERE principal_id=?`, id); n != 0 {
		t.Fatalf("identities after delete=%d", n)
	}
}

func assertForeignKeysActive(t *testing.T, st *DB) {
	t.Helper()
	switch st.DialectName() {
	case "sqlite":
		var enabled int
		if err := st.sqlDB.QueryRow(`PRAGMA foreign_keys`).Scan(&enabled); err != nil {
			t.Fatal(err)
		}
		if enabled != 1 {
			t.Fatalf("sqlite PRAGMA foreign_keys=%d, want 1 on every connection", enabled)
		}
	case "mysql":
		for _, table := range []string{"user_preferences", "pins", "sessions", "api_tokens", "user_identities"} {
			var engine string
			err := st.sqlDB.QueryRow(
				`SELECT ENGINE FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`,
				table,
			).Scan(&engine)
			if err != nil {
				t.Fatalf("%s engine: %v", table, err)
			}
			if engine != "InnoDB" {
				t.Fatalf("%s engine=%q, want InnoDB for ON DELETE CASCADE", table, engine)
			}
		}
	}
}

func countRows(t *testing.T, st *DB, query, id string) int {
	t.Helper()
	var n int
	if err := st.queryRow(context.Background(), query, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
