package sqldb

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

func TestNullTokenExpiryRoundTripSQLite(t *testing.T) {
	st := openTestStore(t, ":memory:")
	runNullTokenExpiryRoundTrip(t, st)
}

func TestNullTokenExpiryRoundTripPostgres(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_POSTGRES_URL not set")
	}
	st := openTestStore(t, url)
	runNullTokenExpiryRoundTrip(t, st)
}

func TestNullTokenExpiryRoundTripMySQL(t *testing.T) {
	url := os.Getenv("GATEDOCK_TEST_MYSQL_URL")
	if url == "" {
		t.Skip("GATEDOCK_TEST_MYSQL_URL not set")
	}
	st := openTestStore(t, url)
	runNullTokenExpiryRoundTrip(t, st)
}

func runNullTokenExpiryRoundTrip(t *testing.T, st *DB) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UTC().Format("150405.000000000")
	user := &store.User{
		ID: "usr-exp-" + suffix, Username: "exp-" + suffix, Email: "exp-" + suffix + "@example.test",
		DisplayName: "Expiry", IsLocal: true, PasswordHash: "hash", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := st.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	tok := &store.APIToken{
		ID: iam.NewTokenID(), Name: "never", TokenHash: "hash-never-" + suffix, Prefix: "gd_nev",
		PrincipalID: user.ID, OwnerID: user.ID, CreatedAt: time.Now().UTC(),
	}
	if err := st.CreateToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetToken(ctx, tok.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ExpiresAt != nil {
		t.Fatalf("GetToken expires_at=%v want NULL", got.ExpiresAt)
	}
	byHash, err := st.GetTokenByHash(ctx, tok.TokenHash)
	if err != nil {
		t.Fatal(err)
	}
	if byHash.ExpiresAt != nil {
		t.Fatalf("GetTokenByHash expires_at=%v want NULL", byHash.ExpiresAt)
	}
	listed, err := st.ListTokens(ctx, store.TokenFilter{OwnerID: user.ID, IncludeRevoked: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ExpiresAt != nil {
		t.Fatalf("ListTokens=%+v", listed)
	}
}
