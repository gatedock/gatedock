# GateDock RFC 03 — Core Stack & Structure

Status: **v0.2 (Locked)** · December 22, 2026 · All v0.1 decisions locked in; grant storage and Gateway permission checks aligned with RFC 01/02 **v0.4** (December 26, 2026).

## Locked-in decisions in this RFC

- **SQLite default behind a swappable SQL storage interface (Dec 21–22):** plain SQL, no heavy ORM; PostgreSQL or other SQL later.
- **Go for the Gateway + embedded React Console (Dec 22):** one static binary.
- **Same-origin \`/apps/<id>/\` mounting (Dec 22).**
- **Core Docked Apps (Dec 22):** IAM Admin, App Inventory, Audit Log Viewer, and API Docs bundled in the binary as mounted React apps, swappable. See §5.
- **Customizable UI chrome (Dec 22):** config-only branding in v0.1; optional \`--console-dir\` for a full Console swap. See §6.
- **Grant storage (Dec 26, RFC 01/02 v0.4):** a grant is stored as a single normalized path string. There is no separate \`category\` column and no separate \`app_id\` column. Permission type is the first path segment (e.g. \`/Routes/rc-east/users\`, \`/Extensions/rc-east/1001\`, \`/Accounting/800101\`, \`/Floorplan/MainCampus/BellBuilding/1st\`). Docked Apps write the \`{app-id}\` sentinel for instance-scoped permissions and omit it for org-wide shared permissions; literal \`{\` and \`}\` are forbidden in resolved paths. Docked Apps report concrete leaf paths only; the IAM Admin UI auto-generates \`/*\` wildcards at every tier. Sidebar \`nav[].category\` is UI grouping, not a permission field. See Storage and RFC 01 §2.

## Recommendation

- **Gateway:** Go, one static binary, using the standard library \`net/http\` and \`net/http/httputil.ReverseProxy\`.
- **Console:** React + TypeScript, built with Vite, compiled to static files and embedded in the Go binary (\`embed.FS\`).
- **Storage (locked in):** SQLite by default (pure-Go driver, no CGO), behind a clean swappable Go storage interface that uses plain SQL, so PostgreSQL or another SQL backend can be added later without heavy ORMs.
- **Ships as:** one binary, or one small container, plus one database file.

Result: download, run, open the browser. No runtime, no separate frontend server, no database server required.

## Gateway language comparison

| | Go | TypeScript / Node | Rust |
|---|---|---|---|
| Proxy building blocks | \`ReverseProxy\` in stdlib, mature | http-proxy libraries, more glue | hyper / tower, powerful but more code |
| Deploy artifact | Single static binary | Node runtime + dependencies | Single static binary |
| Memory at idle | Tens of MB | Higher, plus runtime | Lowest |
| Concurrency | Goroutines, simple | Event loop, fine for I/O | Excellent, async complexity |
| Dev speed | Fast | Fastest, shares language with Console | Slowest |
| Long-term maintenance | Very stable APIs | Dependency churn | Stable, smaller contributor pool |
| Contributor pool for OSS | Large in infra/ops | Largest in web | Smaller |

Why Go: GateDock's Gateway is infrastructure that operators self-host. A single binary with a proven standard-library proxy, low memory, and boring upgrades is the lowest-maintenance choice. The Console being TypeScript doesn't argue for a Node Gateway, because the two only meet over HTTP.

## Console

- React + TypeScript + Vite. Thin Web Console: top bar with user-pinned quick-access shortcuts, unified sidebar (\`Category → Page\`, with optional \`menu\` sub-menus) built from every Docked App's nav items, user menu, session handling, viewport for the active Docked App. The left nav width is user-resizable.
- **Merged navigation:** the sidebar groups nav items by category across all Docked Apps (e.g. IPAM and F5 both under *Networking*), applies per-instance \`nav_label_override\` / \`category_override\`, and hides items and empty categories the user lacks permission for (RFC 02 §3).
- \`mounted\` Docked Apps load as ESM bundles into the viewport.
- \`server-rendered\` Docked Apps load in a full-bleed same-origin iframe (RFC 02 §7).
- Docked Apps may ask the Console to open any Page in a modal overlay or floating window (\`openWindow\`). The Console owns the window chrome; see [\`docs/windows.md\`](../windows.md).
- Talks to the Gateway's Console API: \`/api/console/me\`, \`/api/console/nav\`, \`/api/console/pins\`, plus inventory and dependency health warnings. Down Docked Apps keep last-good metadata; their sidebar links stay visible but greyed out and disabled.

## Gateway

- GateDock **is the API gateway**: the same front door serves browsers, scripts, and app-to-app calls, with token auth, URL-level \`/Routes/...\` permissions, and central audit logging built in. After \`{app-id}\` expansion, those checks match resolved paths such as \`/Routes/rc-east/users\` (RFC 01 §2, RFC 02 §4).
- Routes are mounted same-origin at \`/apps/<id>/\` for every Docked App's UI and API.
- Strips inbound \`X-GateDock-*\` headers; injects plain identity headers plus the 60-second signed \`X-GateDock-Assertion\` (RFC 01 §7). Grant lists are not forwarded.
- A Docked App calling another Docked App's API goes through \`/apps/<target>/api/...\` with a token that inherits the calling principal's current grants and is audited like any other call, with an optional parent request id linking it to the originating user (RFC 01 §6).
- Serves the IAM API that Docked Apps query for fine-grained checks on a single path string (RFC 01 §8). A Docked App may pass \`{app-id}\` in that path; GateDock expands it from the calling app's identity.

## Storage (locked in)

| Data | Default | Later (optional) |
|---|---|---|
| Docked App inventory (App ID, Base URL, optional Metadata URL, \`nav_label_override\`, \`category_override\`) + cached App Discovery (incl. nav, preset roles, dependencies) | SQLite | PostgreSQL or other SQL |
| Users, groups, roles (custom + accepted presets), grants stored as a single normalized path string (no separate \`category\` or \`app_id\` column), token scopes as the same path strings, tokens (hashed, \`last_used_at\`) | SQLite | PostgreSQL or other SQL |
| Sessions (opaque, DB-backed) | SQLite | PostgreSQL or other SQL |
| User-pinned nav shortcuts | SQLite | PostgreSQL or other SQL |
| Branding (Console chrome) | Startup config (YAML / env). Not stored | — |
| Audit log | SQLite (append-only table; optional retention prune) + optional JSONL file/stdout sinks for Alloy/SIEM | PostgreSQL, or export to syslog / SIEM / object storage |

- **Grant rows are one path string.** Stored grants and token scopes are resolved paths such as \`/Routes/rc-east/users\`, \`/Extensions/rc-east/1001\`, or \`/Accounting/800101\`. GateDock expands \`{app-id}\` before persistence. Audit \`app_id\` remains request metadata and is not a grant column (RFC 01 §2, §9).
- **SQLite is the default** (WAL mode), which handles a typical self-hosted IT workload comfortably.
- **Swappable storage interface:** all persistence goes through one small Go interface in \`internal/store/\`, implemented with plain SQL (\`database/sql\`). No heavy ORM. A PostgreSQL backend is a second implementation behind the same interface, added only when needed (e.g. multiple Gateway instances behind a load balancer).
- The interface stays thin: keep queries as ordinary SQL and avoid dialect-specific features where practical.

## 5. Core Docked Apps (locked in)

**IAM Admin**, **App Inventory**, the **Audit Log Viewer**, and **API Docs** are **Core Docked Apps**, bundled right inside the \`gatedock\` repo and binary — the same idea as core components shipped in the main repo versus extended components in separate repos: both take the same shape, but core ones can't be removed casually. API Docs lists Gateway-rewritten, \`/Routes/...\`-filtered OpenAPI from Docked Apps that advertise inline \`openapi\` (RFC 02 §11).

- They use the **same App Discovery contract and GateDock REST API** as any external Docked App.
- Each Core Docked App is a **mounted** React bundle built from \`web/core-apps\`, embedded with \`go:embed\`, and loaded by the Console through \`MountedApp\` (no iframe). React is shared with the Console as a singleton.
- **Out of the box:** one binary, no extra services, everything works immediately.
- **Swappable:** because they're registry entries talking to GateDock's core API, an org can disable a built-in Core Docked App and dock its own — e.g. a custom IAM UI wired into its own HR/provisioning system — or point \`/apps/iam/\` at it.

## 6. Customizable UI chrome (locked in)

- **Level 1 (v0.1) — config-only branding:** logo (\`logo_url\` / \`logo_file\`) replaces the GateDock mark, org title replaces the GateDock wordmark, optional subtitle under the title, header/nav backgrounds (\`header_bg\`, \`nav_bg\`), accent color, optional font family, and optional custom CSS. The Docked App content pane stays light. An organization can apply its brand colors and logo with no React code.
- **Level 2 — full chrome swap:** the binary embeds the default React Console and also accepts an optional \`--console-dir\` path. Point it at your own static build to replace the header, sidebar, or whole layout, talking to the same Console API (\`/api/console/me\`, \`/api/console/nav\`, \`/api/console/pins\`, \`/api/me/preferences/console\`).

Solid defaults for most users, clean escape hatches for the rest, almost no extra code.

## Other picks

| Concern | Pick |
|---|---|
| OIDC client | \`coreos/go-oidc\` + \`golang.org/x/oauth2\` |
| SAML 2.0 | \`crewjam/saml\` (SSO supports OIDC first + SAML 2.0 + optional local accounts) |
| Assertion signing | Ed25519, public keys at \`/.well-known/jwks.json\` on the Gateway; scheduled rotation with a multi-key JWKS (see \`docs/assertion-keys.md\`) |
| SQLite driver | \`modernc.org/sqlite\` (pure Go, keeps static builds) |
| TLS | Terminate at the existing reverse proxy / load balancer, or built-in ACME later |
| Config | One YAML or env-based file for startup only (listen address, DB, OIDC/SAML settings, \`--console-dir\`); everything else managed in the Console |

## Repository layout

\`\`\`
gatedock/
  cmd/gatedock/        main
  internal/gateway/    proxy, sessions, tokens, identity headers, audit (browser, script, app-to-app)
  internal/discovery/  App Discovery client + inventory + instances + nav merge + dependencies
  internal/iam/        groups, roles, preset roles, single-string path grants, tokens, IAM API
  internal/core/       Core Docked Apps: IAM Admin, App Inventory, Audit Log Viewer, API Docs
  internal/store/      storage interface; SQLite default, other SQL backends later
  web/console/         React + TypeScript (Vite), embedded; replaceable via --console-dir
  web/core-apps/       Mounted React Core Docked Apps, embedded in the binary
\`\`\`

Sample Docked Apps (\`calc-react\`, \`calc-php\`, \`calc-api\`, \`sandbox-python\`) live in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps). They talk to GateDock only over HTTP and the Docking Protocol.

## v0.2 / v0.3 roadmap (deferred past v0.1)

- Unified MCP front door (\`/mcp\`), RBAC-enforced and centrally audited.
- Optional hardening: short-lived minted tokens (OAuth2 Client Credentials / on-behalf-of token exchange) and Gateway↔App mTLS.

## Next step

v0.1 prototype in \`gatedock/gatedock\`: Go Gateway + embedded React Console + Core IAM/Inventory/Audit Docked Apps. Sample Docked Apps that prove the whole loop live in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps).
