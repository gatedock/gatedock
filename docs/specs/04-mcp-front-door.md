# GateDock RFC 04 — Unified MCP Front Door (`/mcp`)

Status: **Accepted (phase 1)** · December 23, 2026 · Implements [#11](https://github.com/gatedock/gatedock/issues/11). Phase 1 runtime lives in `internal/gateway` (`POST /mcp`) and App Discovery `mcp_url`. RBAC examples follow RFC 01/02 **v0.4** (December 26, 2026): grants are a single path string.

## Proposed decisions in this RFC

- **One MCP endpoint on the Gateway:** `POST /mcp` as a Streamable HTTP MCP server that aggregates tools across Docked Apps. Clients never talk to each Docked App's MCP URL directly. See §1.
- **Advertise via App Discovery only:** optional `mcp_url` and/or inline `openapi` on the Docked App metadata document (RFC 02 §2, §11). See §2.
- **Tool names are instance-scoped:** public tool name = `{instance_id}__{local_name}` so `rc-east` and `rc-west` never collide. See §3.
- **Auth v1 = GateDock bearer tokens:** PATs and service tokens (`Authorization: Bearer gd_…`) reuse the existing opaque, revocable token path (RFC 01 §1). Full MCP OAuth 2.1 is a later optional façade, not a v1 requirement. See §4.
- **RBAC = `/Routes/...` at the Gateway, IAM API for finer checks:** `tools/list` is filtered and `tools/call` is enforced with the same single-string path grants as `/apps/<id>/…` proxy traffic. There is no separate `category` or `app_id` column. See §5 and RFC 01 §2.
- **Audit every MCP call like Gateway traffic:** same SIEM-ready JSON stream, with tool name and target Docked App instance on the record. See §6.
- **OpenAPI orchestration (#10) is a sibling, not a dependency:** shared App Discovery fields and cache; humans get Console API Docs (#10), agents get `/mcp` (#11). OpenAPI can seed tools when `mcp_url` is absent. See §7.

## Summary

GateDock already is the single front door for browsers, scripts, and app-to-app calls: authenticate, enforce URL-level `/Routes/...` permissions, inject identity, audit, proxy (`internal/gateway`, `internal/auth`, `internal/iam`, `internal/audit`). The MCP front door is the same idea for AI agents and MCP clients: one Streamable HTTP endpoint at `/mcp` that lists and invokes tools from Docked Apps the caller is allowed to use, under the same tokens, grants, and audit log.

Docked Apps stay dumb about portal SSO. They either expose a small MCP endpoint (preferred) or an OpenAPI document GateDock can turn into tools. GateDock owns namespacing, authn/authz, and the audit trail.

## Spec references (MCP)

This RFC targets the current MCP HTTP stack:

| Topic | URL |
|---|---|
| Streamable HTTP transport | https://modelcontextprotocol.io/specification/2025-11-25/basic/transports |
| Streamable HTTP (2026-07-28 revision) | https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http |
| Authorization (OAuth 2.1 for HTTP MCP) | https://modelcontextprotocol.io/specification/2025-11-25/basic/authorization |
| Authorization (2026-07-28) | https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization |
| Tools (`tools/list`, `tools/call`) | https://modelcontextprotocol.io/specification/2025-11-25/server/tools |

When the 2025-11-25 and 2026-07-28 revisions disagree, prefer **2026-07-28** for new GateDock work (single POST MCP endpoint, no protocol-level sessions, no GET stream). Keep a compatibility note for clients still on 2025-11-25 Streamable HTTP.

## 1. Gateway shape: `POST /mcp`

The Gateway (`internal/gateway`) grows one MCP server surface:

- **Path:** `/mcp` on the GateDock public origin (same host as the Console and `/apps/<id>/`).
- **Transport:** Streamable HTTP — client POSTs one JSON-RPC message per request; server answers with `application/json` or a request-scoped `text/event-stream` SSE body ([Streamable HTTP](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http)).
- **Methods GateDock implements in v1:** `initialize`, `tools/list`, `tools/call`, plus minimal ping/capabilities plumbing. Resources and prompts are out of scope for v1 (§9).
- **Security headers:** validate `Origin` when present (reject bad Origin with 403 per the transport security rules); require auth on every POST (§4).
- **Placement in code:** a dedicated handler next to `handleApps` in `internal/gateway`, reusing `auth.SessionManager.Resolve`, `iam.MatchAnyRoutes` / `iam.Service.Check`, `audit.Logger`, and `discovery.Registry` — not a second binary.

Illustrative call:

```http
POST /mcp HTTP/1.1
Host: gatedock.example
Authorization: Bearer gd_…
Content-Type: application/json
Accept: application/json, text/event-stream
MCP-Protocol-Version: 2025-11-25
Mcp-Method: tools/call
Mcp-Name: calc-api__add

{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"calc-api__add","arguments":{"a":12,"b":30}}}
```

The Gateway strips the instance prefix, resolves the Docked App, enforces the resolved `/Routes/<app-id>/...` grant, proxies or synthesizes the call, and writes one audit event.

## 2. How Docked Apps advertise tools (App Discovery)

An admin registers a Base URL and an optional Metadata URL; GateDock reads the single App Discovery document (`internal/discovery`) on startup, periodic poll, and manual Refresh (RFC 02 §1).

Two optional fields (already reserved in RFC 02 §2):

| Field | Meaning |
|---|---|
| `mcp_url` | Relative or absolute URL of the Docked App's own Streamable HTTP MCP endpoint (e.g. `/mcp`). GateDock fetches `tools/list` from here over the private app network using a Gateway discovery assertion, then renames and filters. |
| `openapi` | Inline OpenAPI 3.x object. Used by Console API Docs (#10) and, when `mcp_url` is absent, as a fallback tool source for `/mcp` (§7). |

Rules:

- Unknown fields stay ignored (forward compatible). Missing both fields → that Docked App contributes **no** tools.
- Prefer **`mcp_url` when both are present.** OpenAPI synthesis is a convenience for HTTP-only Docked Apps, not a second source of truth for the same operations.
- Cached with the rest of App Discovery. A failed metadata fetch keeps the last good tool catalog. After 2 consecutive failed fetches the Docked App is down and its MCP tools stay hidden.
- Core Docked Apps may advertise tools later the same way; v1 does not require any Core Docked App to expose MCP.

Example App Discovery fragment:

```json
{
  "name": "IP Address Management",
  "defaultUIMode": "api-only",
  "mcp_url": "/mcp",
  "openapi": { "openapi": "3.0.3", "info": { "title": "IPAM", "version": "1.2.0" }, "paths": {} }
}
```

### Mapping a tool to a `/Routes/...` path

Every exposed tool must resolve to a **`/Routes/...` permission path** for the Docked App instance so Gateway enforcement stays one mechanism. Docked Apps declare those paths with the `{app-id}` sentinel (e.g. `/Routes/{app-id}/API`); GateDock expands the sentinel on ingestion. Catalogs and `requires` values are concrete leaves only — never wildcards such as `/Routes/{app-id}/*`. The IAM Admin UI auto-generates `/*` grants at every tier (RFC 01 §2, §5).

| Source | How `requires` is chosen |
|---|---|
| Native `mcp_url` | Prefer `_meta.gatedock.path`, mapped to `/Routes/<app-id>/<path>`. Else `_meta.gatedock.requires`. Else `/Routes/<app-id>/*`. |
| OpenAPI-derived | Map each operation to `/Routes/<id>/<openapi path>` and apply the same Gateway path grant. |

Docked Apps that need row-level checks still call the IAM API (`POST /api/iam/check`) after the Gateway has allowed the tool call (RFC 01 §8) — grants are never stuffed into MCP tool schemas or headers.

## 3. Namespacing and aggregation

Public tool name:

```text
{instance_id} + "__" + {local_name}
```

Examples: `ipam__allocate_address`, `rc-east__list_extensions`, `calc-api__add`.

- **GateDock owns `instance_id`** at registration (RFC 02 §1). The Docked App's local MCP tool name stays stable inside the app; only the Gateway-facing name is prefixed.
- `tools/list` merges tools from every healthy, enabled Docked App that advertised `mcp_url` or (fallback) inline `openapi`, applies the prefix, then **drops tools the caller cannot invoke** under the caller's effective grants (personal access tokens also intersect token scope).
- `tools/call` rejects unknown names, wrong prefix, disabled or down apps, and unauthorized tools with a JSON-RPC error; unauthorized also yields the same audit `outcome: deny` pattern as `/apps/…`.
- Double-underscore is deliberate: App IDs are slugs without `__`, so splitting on the first `__` is unambiguous.

## 4. Authentication: PATs first, MCP OAuth later

### v1 (ship this)

Reuse GateDock's existing credential model (RFC 01 §1; `internal/auth`):

| Caller | Credential on `/mcp` |
|---|---|
| Person's agent / CLI | PAT: `Authorization: Bearer gd_…` |
| Automation | Service token, same bearer format |
| Browser session cookie | **Not** accepted on `/mcp` in v1 — agents and scripts use tokens; keeps CSRF/Origin rules simpler |

Personal access tokens remain **owner grants ∩ token scope**. Service account and app tokens inherit the principal's current effective permissions. Revoking the token or disabling the principal cuts off `/mcp` immediately (opaque DB-backed tokens, not JWTs at the front door).

This already satisfies the MCP transport rule that HTTP MCP servers SHOULD authenticate and that clients send `Authorization: Bearer …` on every request. GateDock does **not** need to stand up a full OAuth authorization server to be useful.

### Later (optional façade)

MCP's HTTP authorization profile asks protected servers to act as OAuth 2.1 resource servers with Protected Resource Metadata (RFC 9728) and an authorization server ([Authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization)). When agent clients demand that discovery dance:

1. Publish `/.well-known/oauth-protected-resource` for the `/mcp` resource.
2. Point authorization at GateDock (or the org IdP) issuing **short-lived** tokens that map onto the same grant/scope machinery — ideally the “minted tokens” item already on the RFC 01 roadmap.
3. Keep PATs working as a non-OAuth bearer path for scripts and CI.

**Opinionated default:** do not block `/mcp` on building OAuth AS + DCR/Client ID Metadata Documents. Ship bearer PATs; add the OAuth façade when a concrete MCP client requires it.

## 5. RBAC enforcement

Same split as the rest of GateDock (RFC 01 §7–§8):

| Check | Where |
|---|---|
| Token valid | Gateway (`internal/auth`) |
| Tool visible in `tools/list` | Gateway filters by resolved `/Routes/...` grants (personal access tokens also apply token scope) |
| Tool allowed in `tools/call` | Gateway enforces that tool's resolved `requires` via `iam.MatchAnyRoutes` / equivalent |
| Fine-grained / row-level | Docked App via IAM API |
| Nav / Console visibility | Unchanged; MCP does not drive the sidebar |

Notes:

- The top-level segment stays **`/Routes/...`** for URL- and tool-level Gateway enforcement. Do not invent a parallel `/MCP/...` permission segment in v1 — operators already grant paths such as `/Routes/ipam/API`, `/Routes/f5/LoadBalancers`, or IAM-generated wildcards such as `/Routes/ipam/*`.
- Custom domain segments (`/Accounting/...`, `/Folders/...`, `/Extensions/...`) remain Docked App concerns through the IAM API. Instance-scoped domain paths include `{app-id}`; org-wide domain paths omit it.
- Matching always runs on resolved path strings (no braces). Literal `{` and `}` are forbidden in resolved permission paths; the only allowed brace token in App Discovery or `_meta.gatedock.requires` is `{app-id}` (RFC 01 §2).
- Denied `tools/call` → audit `outcome: deny`, HTTP/JSON-RPC error; do not proxy upstream. App 4xx is `allow`. App 5xx and Gateway upstream failures are `error`.

## 6. Audit logging

Every MCP request that authenticates (and every deny after auth) writes through `internal/audit` with the same fields as `/apps/<id>/…` traffic (RFC 01 §9):

| Field | MCP usage |
|---|---|
| `request_id` | New id; also sent upstream as `X-GateDock-Request-ID` when proxying |
| `actor` | user / pat / service + `token_id` |
| `app_id` | Target Docked App instance for `tools/call`; empty or `mcp` for purely local methods like `initialize` / aggregated `tools/list`. This is request metadata, separate from grant storage (RFC 01 §9) |
| `method` | MCP JSON-RPC method (`tools/call`, `tools/list`, …) |
| `path` | Public tool name for calls (e.g. `calc-api__add`), or `/mcp` for list/initialize |
| `outcome` | `allow` / `deny` / `error` |
| `audit_note` | Optional upstream `X-GateDock-Audit-Note`, same as today's proxy |

**Metadata only** — no tool argument dumps in the audit table (arguments can hold secrets). Docked Apps that want a human-readable summary set `X-GateDock-Audit-Note` on the upstream response, identical to Gateway API traffic.

## 7. Relation to OpenAPI orchestration (#10)

| | [#10 OpenAPI docs](https://github.com/gatedock/gatedock/issues/10) | [#11 MCP front door](https://github.com/gatedock/gatedock/issues/11) |
|---|---|---|
| Audience | Humans in the Console | Agents / MCP clients |
| Surface | Permission-filtered API Docs + Try-it via Gateway | `POST /mcp` |
| Discovery field | `openapi` | `mcp_url` (preferred) and/or `openapi` (fallback) |
| Authz | Same `/Routes/...` + session/token | Same `/Routes/...` + token |
| Audit | Gateway proxy / Try-it | Gateway MCP handler |

Shared work worth doing once:

- Parse and cache inline `openapi` beside App Discovery.
- Map OpenAPI operations → Gateway paths → `/Routes/<id>/<path>`.

Divergent work stays separate: Console rendering and Try-it belong to #10; JSON-RPC tool list/call and MCP transport belong to #11. Neither issue should block the other's first useful slice — #11 can ship with `mcp_url`-only apps before OpenAPI synthesis lands.

## 8. Phased rollout

| Phase | Deliverable |
|---|---|
| **0 — this RFC** | Lock design; no runtime code. |
| **1 — native aggregate** | App Discovery accepts `mcp_url`; Gateway `POST /mcp` with PAT/service auth; `tools/list` + `tools/call` proxy to Docked App MCP; instance prefix; `/Routes/...` filter/enforce; audit. One example Docked App (e.g. `calc-api` in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps)) advertises `mcp_url`. |
| **2 — OpenAPI fallback** | When `mcp_url` missing, synthesize tools from cached inline `openapi` (shared with #10). |
| **3 — MCP OAuth façade** | Protected Resource Metadata + AS integration / short-lived minted tokens for clients that cannot paste a PAT. |
| **4 — polish** | `subscriptions/listen` / list-changed if operators need live tool catalog push; richer `_meta.gatedock.*` conventions; optional Core Docked App admin view of aggregated tools. |

Skip phases that have no customer. Phase 1 alone closes the spirit of #11.

## 9. Non-goals (v1)

- Implementing MCP inside every Docked App by default, or requiring legacy PHP apps to speak MCP.
- Stdio MCP, DNS-rebinding “local desktop” hosting modes, or running GateDock as an MCP client.
- Resources, prompts, sampling, or elicitation in the aggregated front door.
- Forwarding grant lists into tool schemas or `X-GateDock-*` headers.
- A separate MCP gateway process, mesh sidecar, or per-app public MCP URL.
- Replacing `/apps/<id>/api/…` script access — tokens keep working on normal HTTP routes.
- Closing #10 inside this RFC.

## 10. Open questions → decisions (phase 1)

1. **Session cookie on `/mcp`?** **No in v1.** Only Bearer PAT/service tokens (`Authorization: Bearer gd_…`). Revisit if a browser-based MCP client becomes first-class and CSRF can stay boring.
2. **Exact `_meta.gatedock` schema** for native MCP tools: **ship the tiny convention.** Prefer `_meta.gatedock.path` (mapped to `/Routes/<app-id>/<path>`). Else `_meta.gatedock.requires`. If both are omitted, require `/Routes/<app-id>/*`. GateDock expands `{app-id}` before matching.
3. **Which OpenAPI operations become tools** — operations the caller can invoke under `/Routes/<id>/<openapi path>`. OpenAPI synthesis remains phase 2; phase 1 is `mcp_url` only.
4. **Protocol version pin** — **declare one:** `initialize` returns `protocolVersion: "2025-11-25"` (widest client support). Transport is stateless single-POST JSON (2026-07-28 Streamable HTTP style: no protocol-level sessions, no GET SSE stream in v1).
5. **Upstream auth to `mcp_url`** — **same strip/inject path as `handleApps`:** a Gateway discovery assertion (`gd_caller_type=gateway`, `gd_purpose=discovery`) for catalog fetch during App Discovery refresh; `tools/call` forwarding uses Gateway-injected `X-GateDock-*` identity headers and signed `X-GateDock-Assertion` (Bearer/Cookie stripped).

## 11. Fit to the current codebase

| Package | Role for `/mcp` |
|---|---|
| `internal/gateway` | New `/mcp` handler; reuse proxy identity inject/strip patterns from `proxy.go` |
| `internal/auth` | Resolve Bearer PAT/service token → `Identity` + effective grants |
| `internal/iam` | `MatchAnyRoutes` / `Check` for tool `requires` |
| `internal/discovery` | Cache `mcp_url` / inline `openapi` on `Document`; registry health from the metadata fetch |
| `internal/audit` | One `Record` per MCP request/deny |
| `internal/core` | Unchanged in v1 (no requirement that Core Docked Apps expose tools) |

Repository layout in RFC 03 stays valid; no new top-level package is required for phase 1.

## Next step

Phase 1 is implemented. Remaining roadmap items are phase 2+ in §8 (OpenAPI tool synthesis, MCP OAuth façade, list-changed polish).
