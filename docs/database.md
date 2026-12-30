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

## Migrations

Numbered SQL files are embedded per dialect and applied automatically on startup. Applied versions are recorded in `schema_migrations`.

Startup takes a database lock so concurrent Gateway pods do not race on DDL:

- Postgres: `pg_advisory_lock`
- MySQL / MariaDB: `GET_LOCK`
- SQLite: single-writer file locking plus `busy_timeout`

Existing SQLite databases created by earlier GateDock versions upgrade in place: missing columns are added, cached App Discovery `uiMode: federated` is rewritten to `mounted`, and rows are preserved.

## Multi-pod notes

Postgres or MySQL is the right store when more than one Gateway replica shares state.

- Sessions, tokens, IAM, and Docked App inventory already live in the database.
- OIDC `state` / PKCE verifier / nonce and SAML request IDs are stored in `login_states` with expiry.
- The Ed25519 assertion key is loaded from `GATEDOCK_ASSERTION_KEY` or `GATEDOCK_ASSERTION_KEY_FILE` when set. Otherwise GateDock generates a key once and stores it in `gateway_meta` so every replica publishes the same JWKS.
- `policy_version` is a monotonic counter bumped on IAM, token, service-account, and Docked App writes. Each Gateway pod polls it every few seconds and atomically swaps an in-memory `PolicySnapshot` so route matching and grant checks stay in RAM.
- IAM rows live in `principals`, `user_identities`, `principal_edges`, path-only `grants`, and `api_tokens`. Foreign keys use `ON DELETE CASCADE`.
- Per-user DataGrid layouts live in `user_prefs` (`user_id`, `key`, JSON `value_json`, `updated_at`). The table is part of the principals schema.
- Audit rows store `outcome` (`allow`, `deny`, `error`). There is no `deny_reason` column.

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
