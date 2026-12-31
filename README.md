# GateDock

**GateDock** is a single-binary portal Gateway: SSO + IAM, App Discovery, same-origin `/apps/<id>/` mounting, central audit, and an embedded React Console.

This repository contains the **v0.1 prototype** implementing the locked architecture RFCs in [`docs/specs/`](docs/specs/), including the Docking Protocol (`metadata.json` as one self-contained document, **v0.7**) and the **v0.4** permission model (single-string path grants). The metadata fetch is the Docked App health check: `2xx` or `304` is healthy, and two consecutive failures mark the app down.

Audit rows now use `outcome` (`allow`, `deny`, `error`) instead of `decision`, and `deny_reason` is removed. Gateway deny and error notes start with a reason code in `audit_note`. This is a pre-1.0 breaking change.

## Quickstart (dev binary)

```bash
# Build the React Console, Core Docked Apps, and the GateDock binary
make

# Terminal 1 — GateDock
./gatedock --dev --listen :8080 --db gatedock.db
```

Open [http://localhost:8080](http://localhost:8080) and sign in with **`admin` / `admin`**.

Example Docked Apps live in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps). Start one there, then dock it from App Inventory or with `--app`. The sandbox listens on `:9090`:

```bash
# in a gatedock/example-docked-apps checkout
(cd sandbox-python && python3 server.py)

# in this repository (embedded Console, no Vite HMR)
./scripts/dev-up.sh --app sandbox=http://localhost:9090
```

## Dev mode (Vite HMR)

For Console live reload while developing on a Mac (Rancher Desktop / nerdctl compose or plain local Go):

```bash
make dev                 # Gateway + Console Vite + Core Docked Apps HMR
make dev AIR=1           # optional Go auto-reload via Air (never required)
make dev-compose         # backend in Compose; Console Vite on the host
make dev ARGS='--app sandbox=http://localhost:9090'   # dock an external app
```

`./scripts/dev.sh` and `./scripts/dev-up.sh` accept repeatable `--app <id>=<base-url>`. That is how you dock apps in dev. In Compose, give `--app` a URL the container can reach (`host.lima.internal` or `host.docker.internal` for a process on the host).

```bash
./scripts/dev.sh --app sandbox=http://localhost:9090
```

Open **[http://localhost:5173](http://localhost:5173)** (`admin` / `admin`). Prefer `localhost` over `127.0.0.1` so the session cookie stays on one host.

Full commands, nerdctl notes, and Core Docked Apps mounted HMR details: **[docs/dev-mode.md](docs/dev-mode.md)**.

## Quickstart (Docker)

Published multi-arch images (`linux/amd64`, `linux/arm64`) are on GHCR as `ghcr.io/gatedock/gatedock`.

```bash
docker run --rm -p 8080:8080 \
  -v gatedock-data:/data \
  -e GATEDOCK_PUBLIC_URL=http://localhost:8080 \
  -e GATEDOCK_DEV=true \
  ghcr.io/gatedock/gatedock:edge
```

Sign in at [http://localhost:8080](http://localhost:8080) with **`admin` / `admin`** when `GATEDOCK_DEV=true`. SQLite lives at `/data/gatedock.db` inside the volume. The image runs as UID `65532` (non-root).

Tags: `edge` on `main`; semver (`1.2.3`, `1.2`, `1`) plus `latest` on `v*` releases.

`:edge` can be rebuilt via Actions, Container, Run workflow on `main`.

## Quickstart (Docker Compose)

```bash
docker compose up --build
# or: nerdctl compose up --build
```

Compose boots GateDock. Sign in at [http://localhost:8080](http://localhost:8080) with **`admin` / `admin`**, then dock apps from App Inventory or with `make dev-compose ARGS='--app …'`.

For a Compose stack that includes the example calculators and sandbox, use [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps). For Console HMR against a Compose backend, use `make dev-compose` (see [docs/dev-mode.md](docs/dev-mode.md)).

## Quickstart (Helm)

Kubernetes is optional. For clusters that want it, a chart lives at [`deploy/helm/gatedock`](deploy/helm/gatedock):

```bash
helm upgrade --install gatedock deploy/helm/gatedock \
  --namespace gatedock --create-namespace \
  --set config.public_url=https://gatedock.example.com \
  --set config.cookie_secure=true \
  --set config.dev=false \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=gatedock.example.com \
  --set ingress.hosts[0].paths[0].path=/ \
  --set ingress.hosts[0].paths[0].pathType=Prefix
```

The chart ships a single replica with a `Recreate` strategy (SQLite), a PVC at `/data`, a ConfigMap for YAML config, `/healthz` probes, and optional Ingress. Mount existing Secret keys as files for `*_FILE` settings (for example OIDC):

```bash
kubectl -n gatedock create secret generic gatedock-oidc \
  --from-literal=client_secret='…'

helm upgrade --install gatedock deploy/helm/gatedock \
  --namespace gatedock \
  --set config.oidc.enabled=true \
  --set config.oidc.issuer=https://login.example.com \
  --set config.oidc.client_id=gatedock \
  --set config.oidc.redirect_url=https://gatedock.example.com/auth/oidc/callback \
  --set-json 'secretFiles=[{"name":"oidc-client-secret","secretName":"gatedock-oidc","secretKey":"client_secret","mountPath":"/var/run/secrets/gatedock/oidc-client-secret","env":"GATEDOCK_OIDC_CLIENT_SECRET_FILE"}]'
```

Port-forward for a quick check:

```bash
kubectl -n gatedock port-forward svc/gatedock 8080:8080
curl -sf http://127.0.0.1:8080/healthz
```


## Example Docked Apps

Sample Docked Apps live in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps): `calc-react` (`mounted`), `calc-php` (`server-rendered`), `calc-api` (`api-only`, OpenAPI + MCP), and `sandbox-python` (`server-rendered` Request Inspector on `:9090`). They talk to GateDock only over HTTP. An empty Metadata URL uses `<base URL>/.well-known/gatedock/metadata.json`.

Start the sandbox from that repo, then dock it:

```bash
./scripts/dev.sh --app sandbox=http://localhost:9090
```

With the calculators running from that repo, call the headless API through the Gateway (create a PAT in **IAM Admin** first):

```bash
curl -sS -H "Authorization: Bearer gd_…" \
  'http://localhost:8080/apps/calc-api/api/add?a=12&b=30'
# {"a":12,"b":30,"sum":42,"user":"…","auth_type":"assertion"}
```

Or open **API Docs** in the Console for a `/Routes/...`-filtered catalog and `/api/openapi/calc-api.json`.

MCP agents use the unified front door (`POST /mcp`, Bearer PAT/service token only):

```bash
curl -sS -H "Authorization: Bearer gd_…" -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"calc-api__add","arguments":{"a":12,"b":30}}}' \
  http://localhost:8080/mcp
```

Successful adds set `X-GateDock-Audit-Note` (visible in the **Audit Log Viewer**).

## What v0.1 proves

- Opaque DB-backed session cookies + scoped revocable `gd_…` Bearer tokens
- URL-level `/Routes/...` enforcement on `/apps/<id>/` with header strip/inject + Ed25519 `X-GateDock-Assertion` + `/.well-known/jwks.json`
- IAM API for fine-grained single-string path checks (e.g. `/Accounting/800101`, `/Extensions/{app-id}/1001`)
- App Discovery (startup + 5m poll + manual Refresh) via `metadata.json` and merged `Category → Page` nav. `permissions` is a flat array of path strings; `{app-id}` is expanded across the whole metadata document. Suggested permissions in metadata are only catalog entries and grant nothing until an admin assigns them
- OpenAPI orchestration: optional top-level `openapi` key, Gateway rewrite to `/apps/<id>/`, permission-filtered `/api/openapi`
- Unified MCP front door: `POST /mcp` aggregates Docked App `mcp_url` tools with `/Routes/...` RBAC + audit
- Core Docked Apps: **IAM Admin**, **App Inventory**, **Audit Log Viewer**, **API Docs** (mounted React, loaded by the Console with no iframe)
- Example Docked Apps in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps) (calculators, sandbox, MCP `add`)
- Console Page windows: Docked Apps can open any Page in a modal overlay or floating window (`openWindow`; see [`docs/windows.md`](docs/windows.md))

## Configuration

See [`config.example.yaml`](config.example.yaml).

**Precedence:** defaults → YAML (`--config` or `GATEDOCK_CONFIG`) → `GATEDOCK_*` env vars → CLI flags.

| Flag / env | Meaning |
|---|---|
| `--dev` / `GATEDOCK_DEV` | Seed `admin`/`admin`, enable local auth |
| `--console-dir` / `GATEDOCK_CONSOLE_DIR` | Serve Console from a directory instead of the embed |
| `--db` / `GATEDOCK_DB` | SQLite path (pure Go `modernc.org/sqlite`, no CGO) |
| `--db-url` / `GATEDOCK_DB_URL` | Database URL: `sqlite://…` (default), `postgres://…`, or `mysql://…` |
| `GATEDOCK_ASSERTION_KEY` / `GATEDOCK_ASSERTION_KEY_FILE` | Operator-managed Ed25519 assertion key (PEM or base64). Pins that key and disables automatic rotation. When unset, GateDock generates keys, rotates them, and stores them in the DB |
| `GATEDOCK_KEY_ENCRYPTION_KEY` / `GATEDOCK_KEY_ENCRYPTION_KEY_FILE` | Encrypts assertion keys stored in the database. Without it, GateDock logs a startup warning |
| `GATEDOCK_ASSERTION_ROTATE_EVERY` / `GATEDOCK_ASSERTION_PREPUBLISH` / `GATEDOCK_ASSERTION_GRACE` | Scheduled assertion-key rotation (defaults 90d / 24h / 5m). See [`docs/assertion-keys.md`](docs/assertion-keys.md) |
| `--listen` / `GATEDOCK_LISTEN` | Listen address |
| `--public-url` / `GATEDOCK_PUBLIC_URL` | Public base URL |
| `--config` / `GATEDOCK_CONFIG` | YAML config path |
| `GATEDOCK_COOKIE_SECURE`, `GATEDOCK_LOCAL_AUTH`, `GATEDOCK_OIDC_*`, `GATEDOCK_SAML_*` | Other startup settings |
| `GATEDOCK_OIDC_CLIENT_SECRET_FILE` | Read OIDC client secret from a mounted file |
| `GATEDOCK_SAML_CERT_FILE`, `GATEDOCK_SAML_KEY_FILE` | SP certificate and private key PEM paths |
| `GATEDOCK_SAML_METADATA_FILE` / `GATEDOCK_SAML_METADATA_URL` | IdP metadata (file preferred when both set) |
| `GATEDOCK_BRANDING_*` | Console chrome branding (see below) |
| `GATEDOCK_AUDIT_FILE` | Optional JSONL audit file sink (off by default) |
| `GATEDOCK_AUDIT_STDOUT` | Optional JSONL audit lines on stdout (off by default) |
| `GATEDOCK_AUDIT_RETENTION_DAYS` | Prune SQLite audit rows older than N days (`0` = keep) |
| Web Console `allow_anonymous` | Per-Web Console setting in App Inventory → Web Consoles (default `false`). See [docs/web-consoles.md](docs/web-consoles.md) |

Startup validation fails fast if OIDC/SAML is enabled without required fields, or if every auth method is disabled. An `https://` `public_url` with `cookie_secure: false` logs a warning. A set `branding.logo_file` that is missing, a directory, or an invalid path fails startup; setting both `logo_file` and `logo_url` logs a warning (`logo_file` wins).

Assertion signing-key rotation, JWKS `kid` handling, and key encryption are documented in [`docs/assertion-keys.md`](docs/assertion-keys.md). OIDC (authorization code + PKCE) is documented in [`docs/oidc.md`](docs/oidc.md). SAML 2.0 SP wiring is documented in [`docs/saml.md`](docs/saml.md). Deploying a WAF in front of the Gateway is documented in [`docs/waf.md`](docs/waf.md). Audit coverage, `app_id` filtering, and control-plane event types are documented in [`docs/audit.md`](docs/audit.md).

### Console branding

Outer Console chrome (header + nav rail) comes from startup config and is not written to SQLite. The Docked App content pane stays light.

| Field / env | Meaning |
|---|---|
| `branding.org_title` / `GATEDOCK_BRANDING_ORG_TITLE` | Wordmark title (default `GateDock`) |
| `branding.subtitle` / `GATEDOCK_BRANDING_SUBTITLE` | Optional line under the title (blank by default) |
| `branding.header_bg` / `GATEDOCK_BRANDING_HEADER_BG` | Top bar background (default GateDock Slate `#0F172A`) |
| `branding.nav_bg` / `GATEDOCK_BRANDING_NAV_BG` | Left nav panel background (default Slate) |
| `branding.accent_color` / `GATEDOCK_BRANDING_ACCENT_COLOR` | Accent / active highlight (default Sky `#0EA5E9`) |
| `branding.font_family` / `GATEDOCK_BRANDING_FONT_FAMILY` | Optional CSS font stack for Console chrome |
| `branding.logo_url` / `GATEDOCK_BRANDING_LOGO_URL` | External or relative logo URL; replaces the default GateDock mark |
| `branding.logo_file` / `GATEDOCK_BRANDING_LOGO_FILE` | Local/mounted image path GateDock serves at `/api/console/branding/logo` (takes precedence over `logo_url`) |
| `branding.custom_css` / `GATEDOCK_BRANDING_CUSTOM_CSS` | Optional CSS injected into the Console |

`header_color` / `GATEDOCK_BRANDING_HEADER_COLOR` remains accepted as a legacy alias for `header_bg`.

OIDC and SAML 2.0 are first-class SSO at the Gateway (see [`docs/oidc.md`](docs/oidc.md) and [`docs/saml.md`](docs/saml.md)).

## Tests

```bash
go test ./...
```

Browser E2E (Playwright, Dex OIDC, SAML test IdP):

```bash
make e2e
```

See [docs/e2e.md](docs/e2e.md). Headed debugging: `make e2e E2E_HEADED=1`.

## Glossary

Use these terms only: **Console**, **Gateway**, **Docked App**, **Core Docked App**, **App Discovery**, **UI Mode** (`mounted`, `server-rendered`, `api-only`).

## Console navigation refresh

The Web Console loads `/api/console/nav` on each full page load. After any change that affects the sidebar, a reload shows the current nav for every signed-in user. Live push without reload is not required.

That includes Docked App add, remove, disable, enable, and discovery refresh, plus IAM changes: grants added or removed, group or role membership, and custom role inheritance. Those updates apply whether they affect the user directly or through groups and roles.

The Gateway rebuilds nav from the live discovery registry and PolicySnapshot on each request. JSON API responses send `Cache-Control: private, no-store`. Removing a Docked App deletes it from inventory, drops its cached discovery document, stops `/apps/<id>/` proxying, and writes an `app.delete` audit event. App-provided roles for that instance are deleted with the app, together with their grants and memberships; the delete confirmation lists those roles and how many principals use them. The confirmation also offers to delete grants under `/Routes/<app-id>/`, checked by default. Domain grants and other wildcards stay. While a Docked App is disabled, its app-managed roles and its App principal are inactive in PolicySnapshot and shown as Disabled (`app disabled`). An App principal is active only when `principals.enabled` and `docked_apps.enabled` are both true. The app's PAT authorizes nothing. Direct grants on other principals stay active. Re-enabling restores the roles and the App principal.

## Audit sinks

SQLite audit logging is always on. Optional Alloy/SIEM JSONL sinks and retention are documented in [docs/audit-sinks.md](docs/audit-sinks.md).

## Database

SQLite is the default. Postgres and MySQL/MariaDB are supported through `db_url` / `GATEDOCK_DB_URL`. The base schema is applied automatically on startup. See [docs/database.md](docs/database.md).

## WAF

Stack a dedicated WAF in front of the Gateway. See [docs/waf.md](docs/waf.md).

## Specs

- [Shared UI and DataGrid](docs/ui.md)
- [User preferences](docs/preferences.md)
- [Dev mode (Vite HMR)](docs/dev-mode.md)
- [Playwright end-to-end tests](docs/e2e.md)
- [Web Consoles](docs/web-consoles.md)
- [WAF in front of the Gateway](docs/waf.md)
- [Group and role names](docs/iam-names.md)
- [RFC 01 — Auth & IAM](docs/specs/01-auth-iam.md)
- [RFC 02 — App Discovery](docs/specs/02-app-discovery.md)
- [RFC 03 — Core Stack](docs/specs/03-core-stack.md)
- [RFC 04 — MCP Front Door](docs/specs/04-mcp-front-door.md)
- [Audit sinks (Alloy / SIEM)](docs/audit-sinks.md)
- [Database (SQLite, Postgres, MySQL)](docs/database.md)
- [Contributing](docs/contributing.md)

## License

Apache License 2.0 — see [LICENSE](./LICENSE).
