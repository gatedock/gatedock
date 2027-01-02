# GateDock RFC 02 — App Discovery Spec

Status: **v0.7** · December 31, 2026 · v0.4 permission rules remain in force (single-string path grants, `{app-id}` sentinel, concrete leaves, allow-only default deny). App Discovery is one self-contained metadata document. This revision also locks app-provided roles as immutable, instance-scoped, live-synced IAM objects. The metadata fetch is the Docked App health check.

## Locked-in decisions in this RFC

- **Many-to-many navigation (Dec 22):** each Docked App contributes any number of Pages, each with a category; several Docked Apps can contribute Pages under the same category; GateDock merges them into one sidebar and filters per user. See §3.
- **App-to-app capabilities (Dec 21, refined Jan 1):** Docked Apps declare `provides` as canonical capability types and `requires` as hard dependencies on those types. Any number of Docked Apps may provide the same type. The Gateway looks up every enabled provider by type, scans metadata with `/Gateway/Metadata/Read`, blocks a new dock or enable when no enabled healthy provider remains, and marks already-docked dependents degraded only when that last provider is gone. Choosing among providers for Gateway-routed capabilities is left to #148 and #155. See §5.
- **App-provided roles (Dec 21–22, refined Dec 27):** Docked Apps may advertise bundled roles through the top-level `roles` key as inline JSON. GateDock live-syncs them as immutable app-managed roles scoped to `<app-id>`. See §2.6 and §6.
- **Multi-instance Docked Apps (Dec 22):** the same app can be docked more than once; GateDock owns each install's App ID. Optional `nav_label_override` and `category_override` on registration resolve menu collisions. See §1, §3.
- **Nested sidebar (Dec 30):** `Category → Page`, with optional sub-menus declared by the `menu` navigation path. Docked Apps own their internal tabs, sub-views, and modals. See §3.
- **User-pinned quick-access shortcuts (Dec 22):** in the Web Console top bar, stored per user. See §3.
- **Full-bleed same-origin iframe for `server-rendered` apps (Dec 22):** legacy PHP/HTML/CSS/jQuery runs untouched. See §7.
- **Same-origin `/apps/<id>/` mounting (Dec 22):** for every Docked App's UI and API. See §4.
- **Cached App Discovery refresh (Dec 22):** startup + periodic poll + manual Refresh. See §1.
- **OpenAPI Docs Orchestration (refined Dec 27):** optional top-level `openapi` key; GateDock caches rewritten specs and serves `/Routes/...`-filtered `/api/openapi` (see §11).
- **Permission catalog (Dec 26):** permissions are a single normalized path (RFC 01 §2). Docked Apps report concrete leaf paths only — never wildcards — and omit a separate `category` key. Multiple Docked Apps may contribute leaves under the same top-level segment (e.g. `/Floorplan/...` or `/Networking/...`); the IAM Admin UI merges them into one tree, auto-generates `/*` grants at every branch, and may tag which Docked App instance(s) registered each leaf. See §2 and RFC 01 §4–§5.
- **Single-string grants and `{app-id}` sentinel (Dec 26, v0.4):** a grant is one path string with no separate `app_id` column (RFC 01 §2). Docked Apps do not need to know their installed App ID. Routes are always instance-scoped: the Gateway authorizes `/apps/<id>/<path>` against `/Routes/<id>/<path>`. Instance-scoped domain permissions include the sentinel (e.g. `/Extensions/{app-id}/1001`); org-wide domain permissions omit it (e.g. `/Accounting/800101`). GateDock expands `{app-id}` across the whole metadata document before parsing, and also expands it in IAM API queries made by a Docked App. The only allowed brace token in path fields is the exact sentinel `{app-id}`; any other `{...}` or stray brace is rejected. Suggested permissions in metadata are only catalog entries and grant nothing until an admin assigns them. See §1–§2, §6 and RFC 01 §2, §4, §8.
- **Path-based Gateway authorization (issue #88):** Docked Apps no longer advertise `routes`, `methods`, or `scripts`. The Gateway canonicalizes `/apps/<id>/…`, authorizes the canonical path as `/Routes/<id>/…`, and forwards that same path. Old metadata that still contains `routes` loads with a warning and the field is ignored.
- **Navigation visibility (Dec 29):** a sidebar Page is visible only when the user holds a grant matching `/Routes/<id>/<page path>`. Optional `requiredPermission` is an additional grant; the user needs both. Because the route check is automatic, `requiredPermission` may be any permission path. Navigating to the Page URL is enforced by the Gateway path check; `requiredPermission` only affects nav visibility unless the Docked App enforces it itself.
- **Self-contained metadata document (Dec 30, v0.6):** the discovery document is one JSON object. `self` is implicit. There is no nested `endpoints` object. `navigation`, `permissions`, `roles`, and `openapi` are inline. Path strings that name further documents are rejected. See §2.
- **Package inventory (Dec 27):** optional `packages` lets App Inventory answer fleet questions such as which Docked Apps still run PHP 7.4. See §2.
- **Metadata fetch is the health check (Dec 31, v0.7):** each poll fetches the Metadata URL. Success (`2xx`, or `304 Not Modified`) means **healthy**. Failure means a consecutive miss; GateDock marks the app **down** only after 2 consecutive failed fetches and recovers on the first success. Disabled apps are not polled. Down apps keep last-good metadata; Web Console nav links are greyed out and disabled. There is no separate health probe and no `health` metadata field. See §2, §3.
- **Per-Page UI Mode (Dec 27):** root `defaultUIMode` is `mounted`, `server-rendered`, or `api-only`. A navigation Page may override with its own `uiMode`. See §2, §3.
- **Static or dynamic Docking Protocol (Dec 27, health note Dec 31):** the metadata document is a plain HTTP `GET` that returns JSON. A static file web server can host it with zero backend code. A dynamic app serves the same URL from live code. GateDock treats both the same for docking. For health, a dynamic metadata endpoint is recommended: it can check the database and upstreams and return non-2xx when the app is unhealthy. A static `metadata.json` stays healthy while that web server can still read the file. See §2.
- **Sensible defaults / minimal manifest (Dec 27):** the Docking Protocol favors sensible defaults that an app can override. The absolute minimum valid metadata document is `{ "name": "…" }`. Only `name` is required. See §2.
- **Base URL and optional Metadata URL (Dec 30):** registration stores a Base URL (the proxy target) and an optional Metadata URL. An empty Metadata URL defaults to `<base URL>/.well-known/gatedock/metadata.json`. A set Metadata URL may use any path or extension on the same origin as the Base URL. See §1.

## Summary

Every Docked App publishes one JSON metadata document that tells GateDock how to mount it. An admin registers a **Base URL** (for example `https://www.example.com/my_app`) and may optionally set a **Metadata URL**. If Metadata URL is empty, GateDock fetches `<base URL>/.well-known/gatedock/metadata.json`. The metadata document is always JSON, whether a static file or a dynamic handler served it. Only `name` is required. `navigation`, `permissions`, `roles`, and `openapi` are inline. An omitted key applies the sensible default immediately with no extra HTTP probe. The metadata fetch is also the health check. Advertised roles live-sync as immutable IAM objects scoped to the App ID. The Gateway mounts the app at `/apps/<id>/`, the Web Console builds the sidebar, and IAM Admin builds the permission tree.

The Docking Protocol is HTTP `GET` plus JSON. A Markdown wiki or other static site can publish the metadata document as a plain file. A database-backed app can generate the same document on each request. GateDock reads the URL and does not need to know which kind of host answered.

The protocol favors **sensible defaults** that can be overridden. A Docked App can start with `{ "name": "Internal Wiki" }` and add fields only when it needs them.

## 1. Admin workflow, instances, and refresh

1. The Docked App team publishes metadata and gives the admin the Docked App Base URL. Trust is the signed Gateway assertion on every discovery fetch, plus network isolation (private network or IP allowlist). mTLS client certs remain optional.
2. In the Web Console, an admin opens **Docked Apps → Add**, enters:
   - the **Base URL** (for example `https://www.example.com/my_app`);
   - an optional **Metadata URL** (any same-origin URL, such as `https://legacy.example.edu/portal/gatedock-metadata.php`);
   - the **App ID** — a unique slug chosen at registration (e.g. `rc-east`). App IDs match `^[a-z][a-z0-9]*([.-][a-z0-9]+)*$`, are at most 63 characters, and cannot be a reserved id (`iam`, `inventory`, `audit`, `apidocs`, `system`, `console`, `auth`, `mcp`). Colon is reserved as the namespace separator. A duplicate App ID returns HTTP 409;
   - optional **`nav_label_override`** (Nav Link Label Override). Empty leaves the metadata label unchanged. The value is a template: every `{label}` is replaced with the nav label from metadata, so `"RC East — {label}"` turns `Phones` into `RC East — Phones`. A template with no `{label}` replaces the label entirely. Basic HTML with inline styles is allowed, e.g. `{label}<sup style="color: red;">dev</sup>`;
   - optional **`category_override`** (e.g. force all its items under `"RingCentral (East)"`, or fix a `"Network"` vs. `"Networking"` mismatch).
3. GateDock fetches the single metadata URL (§2), validates the document, applies defaults for omitted keys, shows a preview (name, default UI Mode, Pages, permissions, app-provided roles, `provides` / `requires`, packages), and the admin confirms.
4. GateDock stores the last good documents in the inventory and wires routes and navigation under the App ID.
5. If a refresh fails, GateDock keeps the last good documents and applies the health rules in §2.

Required discovery traffic is a plain HTTP `GET`. The Gateway signs every discovery fetch with a fresh `X-GateDock-Assertion` (Ed25519). A static file server that ignores unknown headers still works. Hosts that can verify the assertion should reject discovery requests that lack a valid Gateway assertion. The same assertion rules apply to the metadata fetch and MCP `tools/list`. Network isolation is still recommended.

### Discovery assertion

On every discovery request to the Docked App's own origin, the Gateway sends `X-GateDock-Assertion` with:

- `iss`: the Gateway issuer URL
- `aud`: an array of the app id and the normalized registered base URL, for example `["calc-react", "https://calc.internal:8091"]`
- `gd_caller_type`: `gateway` (no user claims, and `sub` is omitted)
- `gd_purpose`: `discovery`
- `gd_authenticated`: `false`
- `exp`: about 60 seconds, plus `iat` and `jti`

Claim names follow the JWT/OIDC rule in RFC 01 §7: standard names where one fits, `gd_` prefix for GateDock-specific claims.

The assertion is sent only to the registered Docked App origin. Redirects that leave that origin are rejected.

Base URL normalization keeps the path, lowercases the scheme and host, drops the default port (80 or 443), and drops a trailing slash.

User assertions on proxied `/apps/<id>/…` requests use the same `aud` array.

### Docked App verification

A Docked App that checks the assertion should:

1. Fetch the Gateway JWKS from `/.well-known/jwks.json` and cache it. Select the key by JWT `kid`. Refresh the JWKS on an unknown `kid` (the Gateway pre-publishes the next key before a scheduled rotation and may drop a compromised key immediately). Pinning a public key is safe only when that key never rotates. See [assertion-keys.md](../assertion-keys.md).
2. Pin `alg` to `EdDSA` and verify the signature.
3. Check that `iss` is in the trusted issuer list. Multiple Gateways are allowed.
4. Check that `aud` contains the app's configured id **or** one of its configured URLs. The app picks which to check, so an app docked several times or to several Gateways can check its URL.
5. Check `exp`.
6. On discovery endpoints, require `gd_caller_type == gateway` and `gd_purpose == discovery`.

Suggested app config: `GATEDOCK_ISSUERS`, `GATEDOCK_JWKS_URL` (or a pinned key), and `GATEDOCK_APP_ID` and/or `GATEDOCK_AUDIENCES`.

Skipping the `aud` check is an explicit opt-in only (`GATEDOCK_SKIP_AUDIENCE=1`). The app logs a startup warning. That opt-in is safe only on a private network reachable only by the Gateway. Without `aud`, a compromised app on the same Gateway can replay a user's assertion to another app within its TTL.

When a Docked App presents a user assertion on behalf of a caller (for example `X-GateDock-On-Behalf-Of`), the assertion audience must include the calling app id.

### Manifest discovery

A registration has a **Base URL**, which is the proxy target, and an optional **Metadata URL**.

- If Metadata URL is empty, GateDock fetches `<base URL>/.well-known/gatedock/metadata.json`. For Base URL `https://www.example.com/my_app`, that is `https://www.example.com/my_app/.well-known/gatedock/metadata.json`.
- If Metadata URL is set, it can be any URL on the same origin as the Base URL (same scheme, host, and port), with any path or extension. Example: `https://legacy.example.edu/portal/gatedock-metadata.php`. Legacy PHP apps cannot always serve a dynamic `.json` path.
- A Metadata URL on a different origin is rejected with a validation error.

There is exactly one fetch URL. GateDock does not probe the Base URL, guess a well-known suffix, or fall back to another path.

The metadata document is always JSON. A static file server and a dynamic handler both satisfy that rule. The JSON schema is [`metadata.schema.json`](metadata.schema.json).

### Multi-instance Docked Apps (locked in)

The same Docked App can be docked more than once. Example: an app that manages one RingCentral account (its own account number and API token in its backend). To manage a second account without rewriting the app for multiple accounts, run a second backend and dock it again.

- **GateDock owns the App ID.** The app's code never picks its public slug; the registration does. Two installs become `rc-east` and `rc-west`. The Docked App does not need to know that slug: wherever a permission should be scoped to the install, it writes `{app-id}`.
- This automatically separates routes (`/apps/rc-east/`, `/apps/rc-west/`) and instance-scoped permission paths (`/Routes/rc-east/...` vs `/Routes/rc-west/...`, `/Extensions/rc-east/1001` vs `/Extensions/rc-west/1001`), so access to one account can be granted without the other.
- Org-wide domain permissions omit the sentinel (e.g. `/Accounting/800101`, `/Floorplan/MainCampus/BellBuilding/1st`). Two different Docked Apps can share those grants, and an admin only grants them once.
- **`nav_label_override` and `category_override`** are two optional text fields that resolve label/category collisions. Leave both blank for a single install and the app's own labels show as-is. `nav_label_override` is a template: `{label}` is replaced by the metadata nav label, so admins can add a prefix, a suffix, or both. HTML is sanitized on save and again in the Console. No drag-and-drop nav editor and no general override system in v0.1 (admin category overrides are deferred as unnecessary complexity for now).
- **Scripts and vendor secrets:** only the `rc-east` backend holds Account A's credentials. A script uses one GateDock token and points at `/apps/rc-east/api/...` or `/apps/rc-west/api/...`; GateDock enforces who may touch which account and logs every call centrally. The Docked App acts as an in-house facade that can normalize vendor APIs, add guardrails, and swap the vendor later without rewriting scripts.

### App Discovery refresh (locked in)

App Discovery is **cached in GateDock** and refreshed:

- on startup,
- by a periodic background poll (default every 5 minutes),
- by a manual **Refresh** button in the admin UI.

Each refresh re-reads the single metadata document. Omitted keys apply defaults with no extra HTTP probe. On each successful discovery, GateDock replaces `{app-id}` in the raw metadata JSON with the registered App ID, then parses the document and rejects any leftover brace token in a path field. Suggested permissions in that document are only catalog entries and grant nothing until an admin assigns them. A successful refresh also live-syncs advertised app-provided roles for that instance (§2.6, §6). GateDock stores the last successful metadata document, the fetch time, and the response `ETag` when the Docked App sends one. App Inventory **View metadata** shows that stored document. For Core Docked Apps the dialog is display-only rewritten: URL values that point at the internal HMR origin or the embedded `/ui/<id>.js` bundle are shown as stable `core://` URLs such as `core://iam/entry.tsx`. The stored document and runtime module URLs are unchanged. Refresh in that dialog uses the same refresh path as the row action. Each poll fetches the metadata document and sends `If-None-Match` with the stored ETag. A `304 Not Modified` is a successful health check and reuses the cached metadata.

A disabled Docked App is not contacted: startup, the background poll, and **Refresh Discovery** skip it, and a manual refresh returns `409`. The last stored metadata stays viewable. Re-enabling the app triggers an immediate refresh.

## 2. Self-contained metadata document

The Docked App may report a suggested id, but the **App ID is assigned by GateDock at registration** and is what appears in URLs. Permission paths that need instance scoping use the sentinel `{app-id}`; GateDock expands it to that App ID. The Docked App does not embed the slug itself.

`self` is implicit: the resolved `metadata.json` URL is the app's identity document. The manifest does not need a `self` field. There is no nested `endpoints` object.

### Docking Protocol: static files or dynamic handlers

The metadata document is required. GateDock fetches exactly one URL with HTTP `GET` and parses the response as JSON. Everything discovery needs is inline in that one document.

| Key | Form | Required for docking |
|---|---|---|
| metadata document | `<base URL>/.well-known/gatedock/metadata.json`, or the registered Metadata URL | yes; only `name` is required inside it |
| `navigation` | inline array/object | no; omitted key defaults to no sidebar entries (`[]`) |
| `permissions` | inline array/object | no; omitted key defaults to the instance route grant `/Routes/{app-id}/*` |
| `roles` | inline array/object | no; omitted key defaults to `[]` |
| `openapi` | inline OpenAPI object | no; omitted key defaults to none |

A simple static file web server can host this document. The minimum is one metadata file. Example: a Markdown wiki with zero backend code can publish only:

```
/.well-known/gatedock/metadata.json     { "name": "Internal Wiki" }
```

A dynamic app serves the same `GET` URL from code. A PHP app that cannot serve a dynamic `.json` path can set Metadata URL to a script such as `/portal/gatedock-metadata.php`. The handler may compute live permission leaves, run a database health check, or refresh `packages` from the running process. GateDock uses the same client, cache, and validation for both.

The required protocol stays static-friendly:

- Plain `GET`. No required request body or cookies.
- JSON responses. GateDock expands `{app-id}`, builds the permission tree, and offers wildcards.
- Gateway discovery assertion on the metadata fetch. A static host may ignore the header. A dynamic host may verify it.
- Health: a metadata `GET` that returns `2xx` or `304 Not Modified` is healthy.
- Optional features (`openapi`, `roles`, `mcp_url`) are unused unless the app advertises them.

`{app-id}` stays in the static JSON. GateDock expands it after fetch, so one document can be docked as `rc-east` and again as `rc-west`.

### Inline keys and omitted-key defaults

If `navigation`, `permissions`, `roles`, or `openapi` is **omitted**, GateDock applies the sensible default immediately, with **no extra HTTP probe**: `navigation` defaults to `[]`, `permissions` defaults to `/Routes/{app-id}/*`, `roles` defaults to `[]`, and `openapi` defaults to none.

A path string in those keys is a validation error. `childrenEndpoint` is also rejected; list every permission leaf inline.

A leftover `health` field from older metadata is ignored.

### Sensible defaults / minimal manifest

The Docking Protocol favors **sensible defaults** that can be easily overridden as desired. The absolute minimum valid metadata document is just:

```json
{ "name": "…" }
```

Only `name` is required. Every other field is optional. When an optional key is omitted, GateDock applies these defaults immediately, with no extra HTTP probe:

| Omitted item | Default GateDock applies |
|---|---|
| `defaultUIMode` | `"server-rendered"` |
| `navigation` | No navigation (sidebar) entries (`[]`) |
| `permissions` | A single route grant (`/Routes/{app-id}/*`) |
| `roles` | `[]` |
| `openapi` | none |
| health | Healthy when the metadata fetch returns `2xx` or `304` |
| `version`, `provides`, `requires`, `packages` | All optional; omitted means none |

The default permission `/Routes/{app-id}/*` is the instance-wide route grant. It expands to `/Routes/<app-id>/*`. Users still need that grant. Allow-only, default deny remains in force: omitting `permissions` does not make the app public.

An app that wants sidebar Pages publishes `navigation` inline. An app that wants `mounted`, `api-only`, or finer grants overrides the matching field. A dynamic metadata handler should run the app's own checks (database, upstreams) and return a non-2xx status when the app is unhealthy.

`defaultUIMode` is optional. A mounted Page loads `scriptModule` when the Page sets one, otherwise `defaultScriptModule`. Discovery drops a mounted Page that has neither module and logs a warning. An `api-only` app sets `defaultUIMode` to `"api-only"` and typically omits `navigation`. A leftover `routes` field is ignored with a log warning. A leftover `discoveryVersion` field is ignored.

### 2.1 `metadata.json`

`GET` on the resolved manifest URL returns metadata:

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | Display name in the Web Console |
| `id` | no | Suggested slug only; GateDock assigns the App ID at registration. When present, the value must match the shared slug rule |
| `version` | no | Docked App version, shown in admin |
| `defaultUIMode` | no | `mounted`, `server-rendered`, or `api-only`. Defaults to `server-rendered`. A navigation Page may override this with its own `uiMode` |
| `defaultScriptModule` | mounted Pages | Default ESM module URL for mounted Pages. A Page may override this with its own `scriptModule`. A relative URL resolves under `/apps/<id>/` |
| `provides` | no | Canonical capability types this Docked App offers, each with optional free-form JSON metadata (see §5) |
| `requires` | no | Hard capability-type dependencies. Optional requires are not declared (see §5) |
| `packages` | no | Runtime and library inventory (see below) |
| `tags` | no | Default navigation tags for every entry. Lowercase slugs such as `ops`. An entry's own `tags` overrides this list |
| `navigation` | no | Inline Page array/object. Omitted key defaults to `[]` with no extra HTTP probe |
| `permissions` | no | Inline array of path strings. Omitted key defaults to `/Routes/{app-id}/*` with no extra HTTP probe |
| `roles` | no | Inline app-provided role list. Omitted key defaults to `[]` with no extra HTTP probe. See §2.6 |
| `openapi` | no | Inline OpenAPI 3 object. Omitted key defaults to none with no extra HTTP probe |
| `mcp_url` | no | Optional Streamable HTTP MCP endpoint. GateDock fetches `tools/list` during discovery refresh, caches tools, and aggregates them under Gateway `POST /mcp` (RFC 04) |

Root `requires` lists app-to-app capabilities. The Gateway always authorizes `/apps/<id>/<rest>` against a grant matching `/Routes/<id>/<rest>`.

Typical inline layout:

```json
{
  "name": "IP Address Management",
  "navigation": [
    { "category": "Networking", "label": "IP Networks", "path": "/networks" }
  ],
  "permissions": [
    "/Routes/{app-id}/Networks"
  ],
  "roles": [
    { "roleId": "viewer", "name": "Viewer", "permissions": ["/Routes/{app-id}/Networks"] }
  ],
  "openapi": { "openapi": "3.0.3", "info": { "title": "IPAM", "version": "1.2.0" }, "paths": {} }
}
```

`navigation`, `permissions`, `roles`, and `openapi` are optional. An `api-only` app sets `defaultUIMode` to `"api-only"` and may omit `navigation`.

**`packages`** is an optional runtime and library inventory so App Inventory can search the fleet. Either form is valid:

```json
{ "php": "7.4.33", "jquery": "3.6.0" }
```

```json
[
  { "name": "php", "version": "7.4.33" },
  { "name": "jquery", "version": "3.6.0" }
]
```

Admins can then ask questions such as *which Docked Apps are still running PHP 7.4?*

Example: the minimum valid metadata document. GateDock fills in `defaultUIMode: "server-rendered"`, proxies `/apps/<app-id>/*` to the registered base URL, contributes no sidebar entries, synthesizes the instance route grant, creates no bundled roles, loads no OpenAPI spec, and treats a successful metadata fetch as healthy. No extra HTTP probe is made for omitted keys.

```json
{ "name": "Internal Wiki" }
```

Example: an IPAM Docked App manifest, showing the full advanced form. `self` is the `metadata.json` URL itself.

```json
{
  "name": "IP Address Management",
  "version": "1.2.0",
  "defaultUIMode": "mounted",
  "defaultScriptModule": "/ui/ipam.js",
  "provides": ["ipam-allocate", "ipam-lookup"],
  "requires": [],
  "packages": {
    "go": "1.23.0"
  },
  "navigation": [
    { "category": "Networking", "label": "Home", "path": "/" }
  ],
  "permissions": [
    "/Routes/{app-id}"
  ],
  "openapi": { "openapi": "3.0.3", "info": { "title": "IPAM", "version": "1.2.0" }, "paths": {} },
  "roles": [
    { "roleId": "viewer", "name": "Viewer", "permissions": ["/Routes/{app-id}"] }
  ]
}
```

Every path under `/apps/<id>/` proxies to the registered base URL after the Gateway authorizes `/Routes/<id>/…`. The base URL may include a path; the Gateway joins that path with the request rest. After ingestion, the IAM Admin UI offers `/Routes/<app-id>/*`, so an admin can allow the whole instance with one wildcard. Docked Apps still report concrete permission leaves only.

Example: an F5 Docked App that uses `server-rendered` as its default UI Mode, and a PHP permissions handler.

```json
{
  "name": "F5 Load Balancers",
  "version": "0.9.0",
  "defaultUIMode": "server-rendered",
  "provides": ["f5-load-balancers"],
  "requires": [],
  "packages": [
    { "name": "php", "version": "8.3.12" }
  ],
  "navigation": [
    { "category": "Networking", "label": "Home", "path": "/" }
  ],
  "permissions": [
    "/Routes/{app-id}/LoadBalancers"
  ]
}
```

Example: a VM deployment Docked App that requires IPAM.

```json
{
  "name": "VM Deployment",
  "version": "0.3.0",
  "defaultUIMode": "mounted",
  "defaultScriptModule": "/ui/vmdeploy.js",
  "provides": ["compute-vms"],
  "requires": [
    { "capability": "ipam-allocate", "reason": "Allocates an IP address for each new VM" }
  ],
  "navigation": [
    { "category": "Networking", "label": "Home", "path": "/" }
  ],
  "permissions": [
    "/Routes/{app-id}"
  ]
}
```

Example: a phones Docked App docked twice as `rc-east` and `rc-west`. The app never writes those slugs itself.

```json
{
  "name": "Phones",
  "version": "1.0.0",
  "defaultUIMode": "mounted",
  "defaultScriptModule": "/ui/phones.js",
  "provides": ["phones-directory"],
  "requires": [],
  "navigation": [
    { "category": "Networking", "label": "Home", "path": "/" }
  ],
  "permissions": [
    "/Routes/{app-id}"
  ],
  "roles": [
    { "roleId": "viewer", "name": "Viewer", "permissions": ["/Routes/{app-id}/users"] }
  ]
}
```

Example: a tiny calculator that inlines its short navigation and permission list.

```json
{
  "name": "Calculator",
  "version": "0.1.0",
  "defaultUIMode": "mounted",
  "defaultScriptModule": "/ui/calc.js",
  "navigation": [
    {
      "category": "Calculators",
      "label": "Add",
      "path": "/",
      "requiredPermission": "/Accounting/*"
    }
  ],
  "permissions": [
    "/Routes/{app-id}"
  ]
}
```

Registration-only fields (set by the admin in GateDock, not advertised by the app): `App ID`, Base URL, optional Metadata URL, `nav_label_override`, `category_override`.

Validation: unknown fields are ignored (forward compatible); a missing `name` or an unknown `defaultUIMode` reject the refresh and keep the last good response. The error names the valid modes: `mounted`, `server-rendered`, and `api-only`. `navigation`, `permissions`, `roles`, and `openapi` must be inline. Omitted optional fields use the sensible defaults above, with no extra HTTP probe. `{app-id}` may appear in any string value of the metadata document. GateDock replaces that sentinel on the raw JSON with the registered App ID before parsing. After parsing, any leftover `{...}` or stray brace in a path field rejects the refresh. Suggested permissions, including `/Routes/...` paths for another App ID, are only catalog entries and grant nothing until an admin assigns them. `requiredPermission` may also be a domain path such as `/Accounting/*` or `/Extensions/{app-id}/*`. Old metadata that still sends permission objects is accepted: GateDock uses `path`, ignores `label`, and logs a warning. Old metadata that still sends `roles[].slug` is accepted as `roleId` with a warning.

### 2.2 `navigation`

The `navigation` key returns the Docked App's sidebar Pages and optional sub-menus. If `navigation` is omitted, GateDock uses no navigation (sidebar) entries (`[]`) immediately, with no extra HTTP probe. Each advertised Page has `path`, `label`, `category`, `requiredPermission`, and optional per-Page `uiMode` and `scriptModule`. When `uiMode` is omitted, the Page uses `defaultUIMode`. When a mounted Page omits `scriptModule`, it uses `defaultScriptModule`. `path` is the only Page location field. One Docked App can therefore mix `mounted` and `server-rendered` Pages, and mounted Pages can load different modules.

A navigation entry with `menu` and no `path` declares a **sub-menu**. The `menu` value is the sub-menu's navigation path, such as `Accounting` or `Accounting/Reports`. A Page (or nested sub-menu) attaches under that folder by setting `menu` to the same path. Several Docked Apps can declare or attach to the same sub-menu in a category, just as they share categories today. Entries without `menu` attach where they do today: directly under `category`.

| Field | Required | Meaning |
|---|---|---|
| `category` | yes | Sidebar heading, e.g. `Networking`. Pages from different Docked Apps with the same category are merged |
| `label` | yes | Text shown in the sidebar |
| `path` | Pages | Page path, relative to the Docked App. Omit `path` when the entry is a sub-menu |
| `menu` | sub-menus | Sub-menu navigation path. On a sub-menu entry this is the folder's own path. On a Page it is the path of the sub-menu the Page attaches to, e.g. `Accounting/Reports`. Nested paths use `/` between segments |
| `requiredPermission` | no | Additional grant the user needs to see this Page, as a single path. The Gateway always also requires `/Routes/<id>/<page path>`. `requiredPermission` may be any permission path, including `/Accounting/*`, `/Extensions/{app-id}/*`, or `/Routes/...` for another App ID. GateDock expands `{app-id}` on ingestion. Suggested permissions are only catalog entries and grant nothing until an admin assigns them. If omitted, the Page is shown when the user holds the page path grant |
| `uiMode` | no | Per-Page UI Mode. Falls back to `defaultUIMode` |
| `scriptModule` | no | Per-Page ESM module URL for a mounted Page. Falls back to `defaultScriptModule`. A relative URL resolves under `/apps/<id>/`. Ignored for `server-rendered` Pages, which use `path` only |
| `order` | no | Sort order within the category or sub-menu (lower first); ties fall back to label |
| `icon` | no | Lucide icon name for the sidebar (kebab-case or PascalCase), e.g. `network`, `calculator`, `shield`, `users`, `boxes`, `scroll-text`. Unrecognized names fall back to a generic icon; the category rail uses the first known icon in the category |
| `tags` | no | Optional list of lowercase slug tags such as `ops` or `self-serv`. When omitted, the entry inherits top-level `tags` from `metadata.json`. An explicit list, including `[]`, overrides that default. Invalid tags are dropped with a discovery warning |

Only human UI Pages go here. API paths belong in the permission catalog as `/Routes/{app-id}/...` leaves when an app wants finer grants than `/Routes/{app-id}/*`.

Navigation tags let one Docked App expose different Pages to different Web Consoles. Tags are free-form lowercase slugs. An empty `nav_tags_include` shows every Page the user may see. A non-empty include list shows only entries that carry at least one included tag; untagged entries stay hidden. `nav_tags_exclude` then hides entries that carry any excluded tag, and exclude wins over include. See [Web Consoles](../web-consoles.md).

Example: one app, two Web Consoles.

```json
{
  "name": "Service Desk",
  "tags": ["ops"],
  "navigation": [
    { "category": "Work", "label": "Queue", "path": "/queue" },
    { "category": "Work", "label": "My requests", "path": "/mine", "tags": ["self-serv"] },
    { "category": "Work", "label": "Help", "path": "/help", "tags": [] }
  ]
}
```

**Queue** inherits `ops`. **My requests** overrides with `self-serv`. **Help** overrides with an empty list and stays untagged. An `ops` Web Console (`nav_tags_include: ["ops"]`) shows **Queue**. A `self-serv` Web Console (`nav_tags_include: ["self-serv"]`) shows **My requests**. The built-in Web Console with empty include and exclude lists shows every Page the user is permitted to see.

Example: IPAM inline `navigation` array. Two Pages under **Networking**.

```json
[
  {
    "category": "Networking",
    "label": "IP Networks",
    "path": "/networks",
    "order": 10,
    "icon": "network"
  },
  {
    "category": "Networking",
    "label": "MAC Registration Pools",
    "path": "/mac-pools",
    "order": 20
  }
]
```

Example: nested sub-menus. `Accounting` and `Accounting/Reports` are folders; Pages attach with the same `menu` path. A second Docked App can add another Page under `Accounting/Reports`.

```json
[
  {
    "category": "Finance",
    "label": "Accounting",
    "menu": "Accounting",
    "order": 10
  },
  {
    "category": "Finance",
    "label": "Reports",
    "menu": "Accounting/Reports",
    "order": 11
  },
  {
    "category": "Finance",
    "label": "Ledger",
    "path": "/ledger",
    "menu": "Accounting",
    "order": 12
  },
  {
    "category": "Finance",
    "label": "Monthly Report",
    "path": "/reports/monthly",
    "menu": "Accounting/Reports",
    "order": 13
  }
]
```

If a Page's `menu` path matches no declared sub-menu in that category, GateDock keeps the Page under the category and logs a discovery warning so the app author can fix the path. A sub-menu with no visible children is hidden.

Example: one Docked App mixing UI Modes. The inventory Page is `mounted`; the legacy report Page stays `server-rendered`.

```json
[
  {
    "category": "Networking",
    "label": "IP Networks",
    "path": "/networks",
    "uiMode": "mounted"
  },
  {
    "category": "Networking",
    "label": "Legacy Reports",
    "path": "/reports",
    "requiredPermission": "/Accounting/*",
    "uiMode": "server-rendered"
  }
]
```

### 2.3 `permissions`

The `permissions` key is a flat array of path strings listing every assignable permission the Docked App advertises. If `permissions` is omitted, GateDock synthesizes one instance route grant (`/Routes/{app-id}/*`) immediately, with no extra HTTP probe. The catalog keeps the v0.4 single-string path grant model and the `{app-id}` sentinel (RFC 01 §2, §4). IAM Admin shows the path only.

- Concrete leaf paths only. Docked Apps never report wildcards such as `/*`, `/Networking/*`, or `/Routes/{app-id}/*`.
- Route grants use `/Routes/{app-id}/...` and match the Docked App request path. Explore Permissions lists `/Routes/<id>/<page path>` from navigation Pages, `/Routes/<id>/<openapi path>` from advertised OpenAPI paths, and `/Routes/<id>/*`. A simple app may omit `permissions` and receive the synthesized `/Routes/{app-id}/*` grant.
- Custom and dynamic domain lists stay on the same path model, e.g. `/Accounting/800101`.
- There is no separate `category` key and no separate `app_id` key alongside `path`. Sidebar Page `category` is UI grouping, unrelated to the permission path.
- Instance-scoped domain leaves include `{app-id}` (e.g. `/Extensions/{app-id}/1001`). Org-wide domain leaves omit it (e.g. `/Accounting/800101`).
- Every leaf is listed inline. `childrenEndpoint` is rejected.

Example: IPAM permission catalog.

```json
[
  "/Routes/{app-id}/Networks",
  "/Routes/{app-id}/MACPools",
  "/Networking/600101",
  "/Networking/600102"
]
```

Example: F5 permission catalog, contributing under the same `/Networking/...` segment. Its route leaf uses `{app-id}`; `/Networking/lb-edge-01` is org-wide.

```json
[
  "/Routes/{app-id}/LoadBalancers",
  "/Networking/lb-edge-01"
]
```

Example: phones permission catalog for a multi-instance install.

```json
[
  "/Routes/{app-id}/users",
  "/Extensions/{app-id}/1001",
  "/CallCenter/{app-id}/BillingQueue"
]
```

After ingestion, `rc-east` resolves those paths to `/Routes/rc-east/users`, `/Extensions/rc-east/1001`, and `/CallCenter/rc-east/BillingQueue`. `rc-west` resolves them to `/Routes/rc-west/users`, `/Extensions/rc-west/1001`, and `/CallCenter/rc-west/BillingQueue`.

The IAM Admin UI builds the tree from those leaves after sentinel expansion and offers `/*`, `/Routes/*`, `/Routes/ipam/*`, `/Networking/*`, `/Extensions/rc-east/*`, and the other branch wildcards. Docked Apps do not advertise those wildcards.

### 2.4 Health and down behavior

The metadata fetch **is** the health check. Each poll fetches the Metadata URL.

- Success: HTTP `2xx`, or `304 Not Modified` after `If-None-Match`. The app is **healthy**. A `304` reuses the cached metadata.
- Failure: timeout, connection error, non-success status, or invalid metadata. GateDock counts consecutive failures.
- Anti-flap: one failed fetch leaves a previously healthy app **healthy**. Two consecutive failed fetches mark the app **down**. The first success recovers to **healthy**.
- Disabled apps are not polled. Health states are exactly `healthy`, `down`, and `disabled`. App Inventory may also show **degraded** when an otherwise healthy app has an unmet hard require.

**Dynamic metadata is recommended.** The metadata endpoint should be generated by the app and run its own checks (database, upstreams), returning a non-2xx status when unhealthy. A static `metadata.json` served by a separate web server stays healthy even if the app behind it is dead.

A leftover `health` field in older metadata is ignored. GateDock does not probe a separate health URL.

**Down UX:**

- GateDock keeps serving the cached last-good metadata.
- In the Web Console sidebar, that Docked App's Pages stay listed for users who can see them (page path grant, plus `requiredPermission` when set), but they render **greyed out and disabled** (not clickable), with a title tooltip saying the app is down.
- `/apps/<id>/...` and API or script traffic for a down app is still proxied. GateDock does not return 503 because of health; the backend returns its own error if it is actually down.
- MCP tools for a down app stay hidden.
- App Inventory flags the down Docked App in the Health column.
- A new dock or enable is blocked when a hard require has no enabled, healthy provider; the app is not registered or enabled. An already-docked app stays registered and is marked **degraded**, with a clear reason, only when no enabled, healthy provider of a required type remains. The app recovers when any provider of that type is enabled and healthy again. Degraded `/apps/<id>/...` routes return 503 until then.

### 2.5 Optional `openapi`

- Top-level **`openapi`** is an inline OpenAPI 3 JSON object. If the key is omitted, GateDock loads no OpenAPI spec and makes no extra HTTP probe. GateDock uses a loaded spec for the API Docs catalog, the merged permission-filtered `/openapi.json` surface (`/api/openapi`), and future MCP tool synthesis (see §11 and RFC 04).
- **`mcp_url`** is the optional MCP advertisement used by RFC 04. MCP `tools/list` is a live protocol and is outside the static-file docking set.

### 2.6 `roles`

Top-level `roles` is optional. When present, it lists the Docked App's **app-provided (bundled) roles** inline. If `roles` is omitted, GateDock creates no app-provided roles for that instance and makes no extra HTTP probe.

Each role object:

| Field | Required | Meaning |
|---|---|---|
| `roleId` | yes | Stable role id unique within this Docked App, e.g. `admin`, `viewer`. Must match the shared slug rule. GateDock scopes it as `<app-id>:<roleId>` |
| `name` | yes | Display name shown in IAM Admin, e.g. `VoIP Admin` |
| `description` | no | Short human description of the job function |
| `permissions` | yes | Array of single path strings. Same `{app-id}` sentinel rules as the `permissions` catalog: instance-scoped paths include `{app-id}`; org-wide domain paths omit it. Concrete leaves only; no wildcards |

GateDock live-syncs these roles into IAM as **immutable app-managed roles** scoped to the registered App ID (`managed_by: <app-id>`, identifier `<app-id>:<roleId>`). Two Docked Apps that both advertise roleId `admin` become distinct roles such as `ipam:admin` and `voip:admin`. See §6 and RFC 01 §3.

Example: VoIP inline `roles` array.

```json
[
  {
    "roleId": "admin",
    "name": "VoIP Admin",
    "description": "Full administration of this VoIP instance",
    "permissions": [
      "/Routes/{app-id}/Admin",
      "/Routes/{app-id}/users",
      "/Extensions/{app-id}/1001"
    ]
  },
  {
    "roleId": "viewer",
    "name": "VoIP Viewer",
    "description": "Read-only access to this VoIP instance",
    "permissions": [
      "/Routes/{app-id}/users"
    ]
  }
]
```

After ingestion for instance `voip`, those roles are stored as `voip:admin` and `voip:viewer`, with `{app-id}` expanded to `voip`.

## 3. Navigation (locked in)

Navigation is contributed by Docked Apps and is **many-to-many**, not one menu per Docked App. Categories (e.g. *Networking*) hold Pages and the permission layer decides who sees what. In a typical legacy PHP portal each menu entry is a file in one app; in GateDock the Pages can come from different Docked Apps.

**Sidebar: `Category → Page`, with optional sub-menus.** Docked Apps may declare sub-menus with the `menu` navigation path and attach Pages under those paths. Nested paths such as `Accounting/Reports` create a two-level folder. Docked Apps still own their own internal tabs, sub-views, and dialogs, and browser tabs handle multi-tabbing.

How the sidebar is built:

1. Collect every navigation Page from every Docked App instance in the inventory, including down instances. An instance whose `navigation` key is omitted contributes no sidebar Pages.
2. Apply per-instance registration settings: apply `nav_label_override` to Page labels if set; replace `category` with `category_override` if set. Sidebar links render the sanitized HTML label. Title attributes, window titles, iframe titles, and other plain-text contexts use the text-only rendering with tags stripped.
3. Group Pages and sub-menus by `category` name. IPAM's `IP Networks` and `MAC Registration Pools` land under **Networking** next to F5's `Load Balancers`. Attach each Page or nested sub-menu whose `menu` path matches a declared sub-menu in that category. If the path matches nothing, keep the Page under the category and log a discovery warning.
4. Sort Pages and sub-menus within a category or folder by `order`, then label; categories alphabetically unless an admin order is set.
5. Filter per user: drop each Page unless the user holds a grant matching `/Routes/<id>/<page path>`. When `requiredPermission` is set, the user must also hold that grant. Then drop any sub-menu or category left with no visible Pages. `requiredPermission` is matched after `{app-id}` expansion (e.g. declared `/Extensions/{app-id}/*` on instance `rc-east` becomes `/Extensions/rc-east/*`). RBAC rules for Pages are unchanged: a sub-menu is not itself a grant.
6. Each healthy Page links to `/apps/<id>/<path>` and renders with its Page `uiMode`, or with `defaultUIMode` when the Page omits `uiMode`.
7. Each down Page stays visible to users who have access, rendered greyed out and disabled, with a title tooltip saying the app is down, and does not navigate.

Result for a Networking admin (illustrative):

```
Networking
  IP Networks              (ipam)
  MAC Registration Pools   (ipam)
  Load Balancers           (f5)
Compute
  Virtual Machines         (vmdeploy)
RC East
  RC East — Phones         (rc-east)
RC West
  RC West — Phones         (rc-west)
Admin
  Docked Apps              (inventory)
  Users & Permissions      (iam)
  Audit Log                (audit)
```

A user with only `/Routes/f5/load-balancers` (the Load Balancers Page path) sees **Networking** with just `Load Balancers`, unless that Page also sets `requiredPermission`.

**User-pinned quick-access shortcuts (locked in):** similar to AWS Console favorites. A user can pin any navigation Page they can see; pins appear in the Web Console top bar and are stored per user in SQLite, so the feature works across every Docked App. Pins to Pages the user later loses access to are hidden. Pins to Pages whose Docked App is down stay visible and render greyed out and disabled, with a title tooltip saying the app is down.

## 4. Routing (locked in)

- Every Docked App is mounted under **`/apps/<id>/`** on the GateDock host, where `<id>` is the GateDock-owned App ID. Same origin for everything means one TLS cert, one session cookie, no CORS, predictable URLs for scripts and future OpenAPI docs, clean multi-instance isolation, and simple audit attribution.
- `/apps/<id>/…` maps to the Docked App's own paths. Scripts and other Docked Apps use the same URLs with a bearer token.
- Every path under `/apps/<app-id>/` proxies to the app's registered base URL after authorization. There is no advertised route table and no method-level matcher.
- The registered base URL may include a path, for example `https://legacy.example.com/selfserv`. The Gateway joins that base path with the authorized `/apps/<id>/…` rest, so `/apps/my-app/foo/bar.jpg` is forwarded as `/selfserv/foo/bar.jpg`. A base path of `/` or empty behaves as an upstream root mount. Query strings are preserved. Authorization still uses `/Routes/<id>/<rest>`, and audit records the Gateway-visible `/apps/<id>/…` path.
- Same-host or relative `Location` responses have the base path stripped, then mapped onto `/apps/<id>/…`. A relative `Location` without a leading slash is resolved against the upstream request path. A same-host `Location` outside the base path keeps the previous mapping and is prefixed with `/apps/<id>` so the result stays a usable Gateway path. `Set-Cookie` `Path` values under the base path are rewritten to `/apps/<id>` plus the remainder; `Path=/` on an app with a base path is scoped to `/apps/<id>/`. A cookie `Domain` that names the upstream host is dropped.
- GateDock is also the **API gateway**: token auth, URL-level permissions, and central audit logging are all in the same front door; no separate gateway is needed.
- URL-level checks always use `/Routes/<app-id>/<canonical path>`. `/apps/billing/` requires `/Routes/billing`; `/apps/billing/api/add` requires `/Routes/billing/api/add`. `/Routes/billing/api/*` covers the API subtree. A missing grant returns 403. Denied requests record `missing_permission` and the required path.
- Path canonicalization is the security boundary: resolve `.` and `..`, collapse `//`, strip a trailing slash except for root, reject encoded slashes (`%2F`, `%5C`), encoded dots (`%2E`), encoded NUL, double-encoded forms of those, invalid percent-encoding, and any path whose `..` segments escape `/apps/<id>` (HTTP 400). Matching is case-sensitive. The Gateway forwards exactly the canonical path that was authorized.

## 5. App-to-app capabilities (locked in)

- A Docked App lists `provides` as canonical capability types such as `object-store` or `user-context`. Each type must match the shared slug rule (`^[a-z][a-z0-9]*([.-][a-z0-9]+)*$`, 63 characters max). Discovery is by **type**, not App ID, so a provider can be swapped later.
- Each `provides` entry is a type string or an object `{ "type": "object-store", "metadata": { ... } }`. Capability metadata is free-form JSON. The Gateway stores and returns it without interpreting it.
- `requires` lists **hard** dependencies only. Each entry is a capability type string or `{ "capability": "object-store", "reason": "..." }`. Optional requires are not declared or tracked; a consumer looks up the registry at runtime and handles a missing provider itself.
- Any number of Docked Apps may provide the same capability type, including types the Gateway itself routes. Choosing among those providers is left to #148 and #155. Docking or enabling an app that provides a type another enabled app already provides succeeds. The Gateway API returns a `warnings` list naming each overlapping type and the existing providers. App Inventory asks for confirmation first; Cancel docks or enables nothing.
- An authenticated caller asks `GET /api/capabilities/<type>` for every enabled provider of that type. Each provider includes its App ID, name, capability metadata, and a `healthy` flag so the consumer can choose. The response is `{ "type", "providers": [ ... ] }`. An empty `providers` array means no enabled provider is registered.
- `GET /api/metadata` is the metadata scan endpoint. It requires `/Gateway/Metadata/Read` and returns every enabled Docked App's `provides`, `requires`, and capability metadata. `?type=` filters to apps that provide or require that type. `/Gateway/Metadata/Read` appears in the IAM permission picker.
- A hard require is met when at least one enabled, healthy provider of that type exists.
- **New dock or enable:** if a hard dependency has no enabled, healthy provider, GateDock blocks the dock or enable and returns a clear error immediately. A blocked new dock is not registered. A blocked enable stays disabled.
- **Already docked:** if the last enabled, healthy provider of a required type later goes offline or is disabled, the dependent Docked App stays registered and is marked **degraded** with a clear reason in App Inventory. Its `/apps/<id>/...` routes return 503 until any provider of that type is enabled and healthy again. Recovery is automatic.
- Startup and periodic refresh register and health-check providers before the apps that hard-require them. App Inventory shows each app's provides, requires, dependents, degraded state, and reason. Dependents are the Docked Apps that hard-require a type this app provides, computed per type across every provider of that type. Disabling a provider warns about dependents only when this app is the last enabled, healthy provider of a type they hard-require.
- Requirements do not install anything automatically and do not grant permissions. User-initiated backend calls use delegated OBO tokens; background workflows use service account tokens that inherit that account's grants (RFC 01 §6). Capability calls proxied through the Gateway are audited as usual. The Gateway remains the single audit writer.

## 6. App-provided roles (locked in)

- Top-level `roles` (inline) lets a Docked App ship bundled roles, e.g. `VoIP Admin` with its default permissions. The document schema is §2.6.
- GateDock **live-syncs** advertised roles on every successful App Discovery refresh. The IAM Admin UI treats them as **immutable**: admins assign them or inherit them from custom roles. Admins do not edit an app-provided role's name, description, or grants (RFC 01 §3).
- Each synced role is scoped to the registered instance: `managed_by: <app-id>`, identifier `<app-id>:<roleId>`, plus the advertised display `name`. Two Docked Apps declaring `"Admin"` or `"Viewer"` never collide.
- Role `permissions` are single path strings. Instance-scoped entries use `{app-id}` (always for `/Routes/...`, and for domain paths that must stay per-install). Org-wide domain entries omit the sentinel so two apps can share the same grant.
- GateDock expands `{app-id}` when the role is ingested. The synced role stores resolved paths such as `/Routes/ipam/Networks` or `/Extensions/rc-east/1001`.
- Docked Apps advertise concrete leaves only. An admin who wants IAM-generated wildcards such as `/Routes/ipam/*` or `/*` puts those grants on a custom role that inherits the app-provided role.
- An app upgrade that adds or removes a permission on an advertised role propagates on the next metadata refresh. Custom roles that inherit the app-provided role pick up those changes automatically.
- While the Docked App is disabled, its app-managed roles and its App principal stay stored but inactive. An App principal is active only when `principals.enabled` and `docked_apps.enabled` are both true. PolicySnapshot excludes the managed-role grants and everything the App principal holds, including inherited grants, until the app is re-enabled. Direct grants on other principals are unchanged. Deleting the app removes those roles, their grants, and memberships or inheritance edges that point at them.

Example: IPAM inline `roles`.

```json
[
  {
    "roleId": "admin",
    "name": "IPAM Admin",
    "description": "Manage networks and MAC registration pools on this IPAM instance",
    "permissions": ["/Routes/{app-id}/Networks", "/Routes/{app-id}/MACPools", "/Networking/600101", "/Networking/600102"]
  },
  {
    "roleId": "viewer",
    "name": "IPAM Viewer",
    "description": "Read-only access to this IPAM instance",
    "permissions": ["/Routes/{app-id}/Networks", "/Routes/{app-id}/MACPools"]
  }
]
```

After ingestion for instance `ipam`, those roles are `ipam:admin` and `ipam:viewer`. A custom role `helpdesk-tier-1` can inherit `ipam:viewer` together with `voip:viewer` and `audit:viewer` (RFC 01 §3).

## 7. "Lightly adapted, not rewritten" — the `server-rendered` contract

A legacy HTML/PHP/jQuery app keeps its language, framework, Pages, and data access. It changes only these things:

1. **Add App Discovery.** Publish one metadata document with inline `navigation` and `permissions` when the app wants sidebar Pages or finer grants. This can be a plain static JSON file, including for a Markdown wiki or other site with zero backend code. A PHP app can emit the same JSON from a script and register that script as the Metadata URL. `navigation` lists the app's Pages with their categories, optional `menu` sub-menu paths, and optional `tags`, so a category-and-Page sidebar can be reproduced from what the app advertises and scoped per Web Console.
2. **Stop doing its own login.** When GateDock identity headers are present, skip the app's login/session check and read `X-GateDock-User` instead. Keep the old login working only for direct access during transition, or disable it.
3. **Drop its own chrome when docked.** When `X-GateDock-Embedded: 1` is present, don't render the app's outer header, nav menu, login box, or footer. Render only the content. Typically one `if` around the header/footer includes.

   ```php
   <?php $gd = ($_SERVER['HTTP_X_GATEDOCK_EMBEDDED'] ?? '') === '1'; ?>
   <?php if (!$gd) include 'header.php'; ?>
   <!-- existing page content unchanged -->
   <?php if (!$gd) include 'footer.php'; ?>
   ```

4. **Make links and assets resolve under the mount prefix.** Pick one:
   - Add `<base href="/apps/<id>/">` and use relative URLs (`accounts.php`, `css/app.css`).
   - Or prefix root-relative URLs with the mount prefix from a config value.
   - Avoid absolute URLs pointing at the Docked App's own hostname.
5. **Redirects.** Use relative `Location` values, or let the Gateway rewrite upstream-host redirects to the mount prefix (Gateway does this by default).
6. **Cookies.** If the app uses its own session cookie for wizard or UI state, set its path to `/apps/<id>/`. It is never used for authentication.
7. **AJAX.** jQuery calls to relative URLs keep working because they stay on the GateDock origin and pass through the Gateway.
8. **Fine-grained checks.** If the app needs more than URL-level `/Routes/...` enforcement, point its permission checks at GateDock's IAM API (RFC 01 §8). Simple apps need no permission code at all. Grants are not forwarded in headers. The app may query with `{app-id}` in the path; GateDock expands it from the calling app's identity.
9. **Optional: publish permissions.** Set top-level `permissions` if the app has assignable permissions. Report concrete leaf paths only; use `{app-id}` for instance-scoped paths; the IAM Admin UI generates wildcard grants.
10. **IP allowlist (recommended).** Only accept connections from GateDock.

### Rendering in the Web Console (locked in)

- `server-rendered` Pages load in a **full-bleed same-origin iframe** inside the Web Console viewport. Only the legacy app's outer header/nav chrome is hidden when docked.
- This covers full page-reload apps (content included per Page) and jQuery/AJAX SPAs with their own in-app tabs, loaded once and updated via AJAX. Both run untouched: PHP/HTML/CSS/jQuery work as-is with **zero style or JS collisions** with the Web Console's React.
- Same origin means the iframe shares the GateDock session cookie. Browser-side calls from that Page stay inside the signed-in user's permissions (RFC 01 Trust Model).
- An optional tiny JS snippet can sync the iframe's URL and Page title back to the Web Console.

## 8. `mounted` contract (short)

The UI Mode value is `mounted` because a mounted app is an ES module loaded with a browser `import()` that exports `mount(el, ctx)` and `unmount(el)`. The earlier name `federated` implied Webpack Module Federation, which GateDock does not use.

- A mounted Page loads `scriptModule` when set, otherwise `defaultScriptModule`. That URL points to a JavaScript bundle (ESM) that exports `mount(element, context)` and `unmount(element)`.
- `context` gives the mount prefix, the Page `path`, current user identity, a `navigate` helper, and `ctx.preferences.get/set/delete`. The preferences helper defaults the namespace to the calling App ID. It does **not** carry grant lists; a mounted UI that needs permission details asks its backend or the IAM API.
- Per-user preferences use `GET/PUT/DELETE /api/me/preferences/<namespace>/<key>`. `console` and `grid` are reserved for GateDock. A Docked App uses its App ID as the namespace by convention. The Gateway does not enforce namespaces, because Docked Apps are trusted. Server-rendered Pages that load `gatedock.js` get the same helper on `gatedock.preferences`. API-only apps have no browser helper. See `docs/preferences.md`.
- A relative module URL is served through `/apps/<id>/` so it is same-origin and audited. The Web Console caches a loaded module by URL and calls `unmount` before mounting a different Page.
- API calls go to `/apps/<id>/api/...` through the Gateway with the session cookie, so they stay bounded by the current user's permissions (RFC 01 Trust Model).
- No shared runtime or build-time coupling with the Web Console beyond this small contract. Core Docked Apps additionally share the Web Console's React singleton through an import map; external mounted apps may bundle their own React.

## 9. `api-only`

- Set `defaultUIMode` to `"api-only"`. No navigation Pages, no UI. Routes are proxied for scripts and other Docked Apps, with token auth and audit at the Gateway. Omitting `defaultUIMode` selects the `server-rendered` default. Omitting `navigation` contributes no sidebar entries.

## 10. Core Docked Apps

IAM Admin, App Inventory, the Audit Log Viewer, and API Docs ship inside the `gatedock` binary and use this same App Discovery contract and GateDock REST API, so they appear in navigation and permissions like any other Docked App and can be disabled or replaced (RFC 03 §5). Each Core Docked App advertises `defaultUIMode: mounted` and a `defaultScriptModule` bundle served by GateDock at `/apps/<id>/ui/<id>.js`.

## 11. OpenAPI Docs Orchestration

Docked Apps may advertise top-level inline `openapi` as an **OpenAPI 3 JSON** object. GateDock:

1. Reads that object during App Discovery refresh (startup, periodic poll, manual Refresh).
2. Rewrites `servers` to the Gateway mount `[{"url":"/apps/<app-id>"}]` so paths stay relative to that base. The rewritten document is cached with discovery.
3. Serves:
   - `GET /api/openapi` — catalog of Docked Apps and operations the signed-in caller may use
   - `GET /api/openapi/<id>.json` — the rewritten spec with paths/methods filtered to that caller
   - a merged `/openapi.json` view of the operations the caller may use, assembled from those rewritten specs
4. Filters with the same **`/Routes/...`** rules as the Gateway proxy: allow-only, default deny. An operation is shown only when the caller's grants cover `/Routes/<id>/<openapi path>`. Apps with no remaining operations are omitted from the catalog and return 403 for the per-app spec.
5. The Core Docked App **API Docs** lists allowed operations, links to the raw filtered spec, and offers a minimal same-origin "Try it" against `/apps/<id>/…` (session cookie). No heavy Swagger UI bundle is embedded.

YAML OpenAPI and OpenAPI 2 are out of scope for this version.

## 12. v0.2 / v0.3 / v0.4 / v0.5 roadmap (deferred)

- **Unified MCP Front Door (`/mcp`):** phase 1 shipped — `POST /mcp` aggregates native MCP tools with Bearer PAT/service auth, `/Routes/...` filter/enforce, and central audit (RFC 04). Still deferred: OpenAPI→tools fallback, MCP OAuth façade, live list-changed.
- **`search` key (future, post-v0.1):** a later top-level App Discovery `search` key will power a global `Cmd-K` search bar in the Web Console across Docked Apps. Deferred past v0.1.
