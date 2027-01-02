# Deploying a WAF in front of GateDock

GateDock is the SSO, RBAC, routing, and audit front door. A Web Application Firewall (WAF) is a separate layer you put **in front of the Gateway**. This guide covers why that split exists, how one Gateway simplifies WAF operations, which products fit, how OpenAPI can help, and the operational details that usually break first.

## Why GateDock does not embed a WAF

GateDock’s job is:

- SSO (local, OIDC, SAML) at the Gateway
- Fine-grained `/Routes/...` RBAC
- Same-origin `/apps/<id>/` routing to Docked Apps
- Central, SIEM-ready audit logging

Request inspection, virtual patching, bot challenges, IP reputation, and edge rate limits belong in a dedicated WAF stacked in front of the Gateway. After the WAF allows a request through, the Gateway still enforces authentication, `/Routes/...` grants, and audit.

## One Gateway, one WAF choke point

Browsers, scripts, workflows, and AI agents all enter through the same Gateway host:

| Caller | Path |
|---|---|
| Console and Docked App UI | `/`, `/apps/<id>/…` |
| Scripts and PATs | `/apps/<id>/api/…` with `Authorization: Bearer gd_…` |
| AI agents | `POST /mcp` (Bearer PAT or service token) |

Protecting that one hostname covers every Docked App mounted behind it, with one WAF policy, one TLS certificate, and one allow-list.

```
Clients (browser, script, agent)
        │
        ▼
   WAF / edge
        │
        ▼
 GateDock Gateway   ← SSO, RBAC, audit
        │
        ▼
 Docked Apps        ← private network only
```

Keep Docked App listeners on a private network so every client request still passes through the WAF and the Gateway.

## Recommended WAF options

Pick the product your team already operates when you can. The options below are common fits you run separately from GateDock.

### CrowdSec (open source)

Run [CrowdSec AppSec](https://docs.crowdsec.net/docs/appsec/intro/) on the reverse proxy in front of GateDock (Nginx, Apache, Traefik, HAProxy, and similar bouncers). In-band AppSec rules can block the current request; scenarios and bouncers handle longer bans and rate limits.

GateDock’s optional JSONL audit sinks ([docs/audit-sinks.md](audit-sinks.md)) emit one structured event per line, including `client_ip` / `source_ip`, `event_type` (`request` / `auth` / `iam`), `outcome`, and `reason` (`unauthenticated`, `missing_permission`, `token_revoked`). Enable `GATEDOCK_AUDIT_FILE` or `GATEDOCK_AUDIT_STDOUT` and point CrowdSec at that stream.

This repository ships no first-party CrowdSec parser for GateDock logs. Write a parser (or ship the same JSONL to your SIEM) that maps those fields, then use scenarios for repeated `auth` `login.failed` events or bursts of `outcome=deny`. Until [trusted-proxy support](#client-ips-behind-a-waf) lands, treat `client_ip` as spoofable when clients can set `X-Forwarded-For`.

### F5 Distributed Cloud

[F5 Distributed Cloud WAAP](https://docs.f5.com/distributed-cloud/how-to/advanced-security/import-openapi-spec/) sits at the edge in front of the Gateway hostname. API Protection can import an OpenAPI document, build an API definition, and validate requests (and optionally responses) against that schema. Enforcement can start in **Report** and move to **Block**. Endpoints missing from the spec follow the load balancer’s fall-through mode (default allow).

See [OpenAPI-assisted WAF enforcement](#openapi-assisted-waf-enforcement) for what GateDock can export today.

### Cloudflare WAF and API Shield

Put the GateDock hostname on Cloudflare, enable the WAF, and (where your plan includes it) [API Shield schema validation](https://developers.cloudflare.com/api-shield/security/schema-validation/). Upload an OpenAPI 3.0 document. Schema validation **detects** mismatches; blocking requires a WAF custom rule on `cf.schema_validation.uploaded.violated`. A fall-through rule (`cf.api_gateway.fallthrough_detected`) covers paths that are not in the uploaded schema.

Cloudflare accepts OpenAPI 3.0 JSON or YAML. GateDock currently fetches and serves **OpenAPI 3 JSON** only.

### General / existing WAFs

Any reverse-proxy or cloud WAF in front of the Gateway works the same way:

- [Coraza](https://coraza.io/) or ModSecurity on Nginx, Apache, or a sidecar proxy
- AWS WAF on an ALB or CloudFront distribution
- An existing enterprise WAF or ADC your organization already runs

Point the WAF origin at the Gateway listen address. Apply managed rules first, then add path-specific exceptions for SSO callbacks (see [Operational notes](#operational-notes)).

## OpenAPI-assisted WAF enforcement

OpenAPI-aware WAFs (F5 Distributed Cloud API Security, Cloudflare API Shield, and similar) use a spec as a **positive security** model: allow documented paths, methods, and payload shapes; report or block undocumented routes, unexpected methods, and malformed bodies.

GateDock already collects OpenAPI from Docked Apps through **App Discovery**:

1. A Docked App may advertise an optional inline `openapi` object in its metadata document.
2. The Gateway reads that object during App Discovery, rewrites `servers` to `/apps/<app-id>`, and caches it.
3. The Console **API Docs** Core Docked App lists operations the signed-in caller may use.
4. Authenticated callers can read:
   - `GET /api/openapi` — catalog of Docked Apps and allowed operations
   - `GET /api/openapi/<id>.json` — rewritten spec **filtered to that caller’s `/Routes/...` grants**

That catalog is built for signed-in humans. A WAF needs the full operator view of every documented route:

| Need | Today |
|---|---|
| Per-app OpenAPI 3 JSON, `servers` rewritten to `/apps/<id>` | Yes, when the Docked App advertises inline `openapi` |
| Unfiltered spec for operators | Cached internally after App Discovery; no admin or unauthenticated export |
| Caller-filtered `/api/openapi/<id>.json` | Yes; requires a session or token; omits operations the caller cannot invoke |
| One aggregated OpenAPI document for the whole Gateway | Absent in v0.1 |
| YAML OpenAPI or OpenAPI 2 | Out of scope |
| Gateway-owned paths (`/login`, `/auth/*`, `/api/*`, `/mcp`, Console assets, `/healthz`) | Covered by Gateway routes; Docked App specs omit them |

Practical import path today:

1. Use the Docked App’s own inline `openapi` document so the WAF sees the full advertised surface.
2. Rewrite `servers` to the public Gateway URL and prefix paths with `/apps/<app-id>` so they match what the WAF sees. Example: Docked App path `/api/add` becomes `/apps/calc-api/api/add` when `calc-api` from [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps) is docked.
3. Add explicit allow rules (or extra schema operations) for Gateway routes the Console, SSO, health checks, and MCP clients need.
4. Upload one schema per Docked App if the WAF accepts multiple specs (Cloudflare does). Otherwise merge by hand until an aggregated export exists.
5. Start in report / log mode. Console HTML, SAML ACS POSTs, and MCP JSON-RPC bodies sit outside a Docked App API schema.

Use `/api/openapi/<id>.json` for Console API Docs. That document is filtered to one caller, so a WAF allow-list built from it would hide routes other users and scripts still need.

v0.1 has no aggregated, unfiltered Gateway OpenAPI export.

## Operational notes

### TLS termination

The Gateway process listens with HTTP (`ListenAndServe` on `--listen`). Terminate client TLS on the WAF, load balancer, or ingress, then forward to GateDock.

Set:

- `public_url` / `GATEDOCK_PUBLIC_URL` to the public `https://` URL clients use
- `cookie_secure: true` / `GATEDOCK_COOKIE_SECURE=true`
- OIDC `redirect_url` and SAML `acs_url` / `entity_id` to that same public host

An `https://` `public_url` with `cookie_secure: false` logs a startup warning. TLS from the Gateway to Docked Apps, and TLS on GateDock’s own listener, are tracked in [#40](https://github.com/gatedock/gatedock/issues/40). Until those land, keep the WAF-to-Gateway hop on a private network.

### Client IPs behind a WAF

Audit events record `auth.ClientIP()`: if `X-Forwarded-For` is present, GateDock uses the **first** hop; otherwise it uses `RemoteAddr`. Trusted-proxy configuration is still planned ([#39](https://github.com/gatedock/gatedock/issues/39)). Until then, any client that can reach the Gateway can send `X-Forwarded-For` and choose the IP stored in the audit log.

Until [#39](https://github.com/gatedock/gatedock/issues/39) ships:

- Make the Gateway reachable only from the WAF / load balancer
- Have the WAF **overwrite** `X-Forwarded-For` (and `X-Real-IP` if you use it) with the real client address
- Bind `--listen` to a private interface

When trusted proxies exist, honor forwarded headers only when the direct peer is on that list.

### Network-isolate Docked Apps

The Gateway signs every App Discovery fetch with a short-lived `X-GateDock-Assertion` (`gd_caller_type=gateway`, `gd_purpose=discovery`). Pair assertion checks with network isolation:

- Bind Docked Apps to localhost or a private address
- Allow inbound traffic only from the Gateway
- Publish Docked App ports only on the private network that the Gateway uses

The Gateway strips inbound `X-GateDock-*` headers, injects identity plus a short-lived `X-GateDock-Assertion`, and proxies `/apps/<id>/…` only when the caller holds a grant matching `/Routes/<id>/…`. Direct access to a Docked App skips SSO, RBAC, WAF policy, and the audit log.

### WAF exceptions that usually matter

Inspect these Gateway paths before you enable a strict block policy:

| Path | Why it is sensitive |
|---|---|
| `/auth/saml/acs` | Browser HTTP-POST of a SAML assertion |
| `/auth/oidc/callback` | IdP redirect with `code` and `state` |
| `/login`, `/api/auth/login` | Local sign-in form and JSON body |
| `/mcp` | JSON-RPC POST from agents |
| `/healthz` | Load balancer and orchestrator probes |
| `/apps/<id>/…` | Docked App UI and API, including file uploads if an app uses them |

Leave `/healthz` reachable from the probe network. If the WAF challenges every request, health checks and non-browser API clients will fail.

SSO setup: [docs/oidc.md](oidc.md), [docs/saml.md](saml.md). Audit shipping: [docs/audit-sinks.md](audit-sinks.md).

## Related

- [Audit sinks (Alloy / SIEM)](audit-sinks.md)
- [RFC 02 — App Discovery](specs/02-app-discovery.md) (§11 OpenAPI orchestration)
- [RFC 03 — Core Stack](specs/03-core-stack.md)
- [RFC 04 — MCP Front Door](specs/04-mcp-front-door.md)
