# Database

GateDock stores IAM, sessions, Docked App inventory, and audit rows in SQL. SQLite is the default so a single binary plus one file is enough for local and single-node installs.

## Connection URL

Configure one URL with `db_url` / `GATEDOCK_DB_URL` (or `GATEDOCK_DB_URL_FILE`). When that is empty, GateDock uses `db` / `GATEDOCK_DB` as a SQLite path.

| Form | Example |
|---|---|
| SQLite path | `gatedock.db`, `/data/gatedock.db` |
| SQLite URL | `sqlite://gatedock.db`, `sqlite:///data/gatedock.db`, `sqlite://:memory:` |
| Postgres | `postgres://user:pass@host:5432/gatedock?sslmode=disable` (`postgresql://` is accepted) |
| MySQL / MariaDB | `mysql://user:pass@host:3306/gatedock` |

Drivers are pure Go (`modernc.org/sqlite`, `github.com/jackc/pgx/v5`, `github.com/go-sql-driver/mysql`), so release builds stay CGO-free.

Existing `GATEDOCK_DB` SQLite paths keep working unchanged.

## Schema

Each dialect has one base schema, `0001_init.sql`, applied automatically on startup. Applied versions are recorded in `schema_migrations`. Until the first release, schema changes edit that file directly. See [contributing](contributing.md).

Startup takes a database lock so concurrent Gateway pods do not race on DDL:

- Postgres: `pg_advisory_lock`
- MySQL / MariaDB: `GET_LOCK`
- SQLite: single-writer file locking plus `busy_timeout`

## Multi-pod notes

Postgres or MySQL is the right store when more than one Gateway replica shares state.

- Sessions, tokens, IAM, and Docked App inventory already live in the database.
- OIDC `state` / PKCE verifier / nonce and SAML request IDs are stored in `login_states` with expiry.
- Assertion keys are loaded from `GATEDOCK_ASSERTION_KEY` or `GATEDOCK_ASSERTION_KEY_FILE` when set. That pins the operator-managed key and disables automatic rotation. Otherwise GateDock stores a rotating key set in `gateway_meta` (`assertion_keyset`) so every replica signs with and publishes the same JWKS. Updates use compare-and-swap; pods reload the set on the `policy_poll` interval. Encrypt stored keys with `GATEDOCK_KEY_ENCRYPTION_KEY` or `GATEDOCK_KEY_ENCRYPTION_KEY_FILE`. See [assertion-keys.md](assertion-keys.md).
- `policy_version` is a monotonic counter bumped on IAM, token, service-account, and Docked App writes. Each Gateway pod polls it every few seconds and atomically swaps an in-memory `PolicySnapshot` so route matching and grant checks stay in RAM.
- IAM rows live in `principals`, `user_identities`, `principal_edges`, path-only `grants`, and `api_tokens`. Foreign keys use `ON DELETE CASCADE`. Principals use `enabled` (default true) instead of a status string.
- Per-user preferences live in `user_preferences` (`user_id`, `namespace`, `key`, JSON `value_json`, `updated_at`). Console settings use namespace `console`; DataGrid layouts use `grid`. Foreign keys use `ON DELETE CASCADE`, so deleting a principal removes that user's preferences. SQLite enables `PRAGMA foreign_keys=ON` on every connection. See [preferences.md](preferences.md).
- Audit rows store `outcome` (`allow`, `deny`, `error`). There is no `deny_reason` column.
- Web Consoles live in `web_consoles`. Startup seeds the built-in Web Console `default` at `/`.

SQLite remains single-writer. Keep one replica (Helm default) when using the default file database.

## Tests

```bash
go test ./...
```

Optional integration coverage:

```bash
GATEDOCK_TEST_POSTGRES_URL='postgres://gatedock:gatedock@127.0.0.1:5432/gatedock?sslmode=disable' \
GATEDOCK_TEST_MYSQL_URL='mysql://gatedock:gatedock@127.0.0.1:3306/gatedock' \
go test ./internal/sqldb
```
