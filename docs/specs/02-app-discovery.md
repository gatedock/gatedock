# GateDock RFC 02 — App Discovery Spec

Status: **v0.5 (Locked)** · December 27, 2026 · v0.4 permission rules remain in force (single-string path grants, `{app-id}` sentinel, concrete leaves, allow-only default deny). App Discovery is a root metadata document plus sub-endpoints. This revision also locks app-provided roles as immutable, instance-scoped, live-synced IAM objects.

## Locked-in decisions in this RFC

- **Many-to-many navigation (Dec 22):** each Docked App contributes any number of Pages, each with a category; several Docked Apps can contribute Pages under the same category; GateDock merges them into one sidebar and filters per user. See §3.
- **App-to-app capabilities (Dec 21, refined Dec 27):** Docked Apps declare `provides` and `requires`. The Web Console surfaces missing or unhealthy requirements. See §5.
- **App-provided roles (Dec 21–22, refined Dec 27):** Docked Apps may advertise bundled roles through `endpoints.roles`, or inline a short list on the root document. GateDock live-syncs them as immutable app-managed roles scoped to `<app-id>`. See §2.6 and §6.
- **Multi-instance Docked Apps (Dec 22):** the same app can be docked more than once; GateDock owns each install's instance id. Optional `nav_prefix` and `category_override` on registration resolve menu collisions. See §1, §3.
- **Flat 2-level sidebar (Dec 22):** `Category → Page`. Docked Apps own their internal tabs, sub-views, and modals. See §3.
- **User-pinned quick-access shortcuts (Dec 22):** in the Web Console top bar, stored per user. See §3.
- **Full-bleed same-origin iframe for `server-rendered` apps (Dec 22):** legacy PHP/HTML/CSS/jQuery runs untouched. See §7.
- **Same-origin `/apps/<id>/` mounting (Dec 22):** for every Docked App's UI and API. See §4.
- **Cached App Discovery refresh (Dec 22):** startup + periodic poll + manual Refresh, plus fetch of any advertised `childrenEndpoint` permission branches. See §1.
- **OpenAPI Docs Orchestration (refined Dec 27):** optional `endpoints.openapi`; GateDock caches rewritten specs and serves `/Routes/...`-filtered `/api/openapi` (see §11).
- **Permission catalog (Dec 26):** permissions are a single normalized path (RFC 01 §2). Docked Apps report concrete leaf paths only — never wildcards — and omit a separate `category` key. Multiple Docked Apps may contribute leaves under the same top-level segment (e.g. `/Floorplan/...` or `/Networking/...`); the IAM Admin UI merges them into one tree, auto-generates `/*` grants at every branch, and may tag which Docked App instance(s) registered each leaf. See §2 and RFC 01 §4–§5.
- **Single-string grants and `{app-id}` sentinel (Dec 26, v0.4):** a grant is one path string with no separate `app_id` column (RFC 01 §2). Docked Apps do not need to know their installed instance id. Routes are always instance-scoped and declared as `/Routes/{app-id}/...`. Instance-scoped domain permissions include the sentinel (e.g. `/Extensions/{app-id}/1001`); org-wide domain permissions omit it (e.g. `/Accounting/800101`). GateDock expands `{app-id}` during App Discovery ingestion (`routes[].requires`, `nav[].requiredPermission`, app-provided role `permissions`), permission catalog ingestion, and IAM API queries made by a Docked App. The only allowed brace token in those inputs is the exact sentinel `{app-id}`; any other `{...}` or stray brace is rejected. After expansion, `/Routes/...` entries declared by a Docked App must resolve under `/Routes/<app-id>/...`. See §1–§2, §6 and RFC 01 §2, §4, §8.
- **Root metadata and sub-endpoints (Dec 27, v0.5):** the discovery URL returns app metadata. `self` is implicit. `endpoints` links to `nav`, `permissions`, and optional `health`, `openapi`, and `roles`. Tiny apps may still inline simple `nav` or `permissions`. See §2.
- **Package inventory (Dec 27):** optional `packages` lets App Inventory answer fleet questions such as which Docked Apps still run PHP 7.4. See §2.
- **Health default and unhealthy nav (Dec 27):** a successful root metadata fetch (`200 OK`) means the Docked App is healthy unless a dedicated `endpoints.health` URL is advertised. Unhealthy apps keep their sidebar Pages visible but disabled and red; App Inventory flags the app and every dependent that lists it in `requires`. See §2, §3.
- **Per-Page UI Mode (Dec 27):** root `defaultUIMode` is `mounted`, `server-rendered`, or `api-only`. A nav Page may override with its own `uiMode`. See §2, §3.
- **Static or dynamic Docking Protocol (Dec 27):** every required discovery document is a plain HTTP `GET` that returns JSON. A static file web server can host those documents with zero backend code. A dynamic app serves the same URLs from live code. GateDock treats both the same. See §2.
- **Sensible defaults / minimal manifest (Dec 27):** the Docking Protocol favors sensible defaults that an app can override. The absolute minimum valid metadata document is `{ "name": "…" }`. Only `name` is required. See §2.

## Summary

Every Docked App exposes a discovery URL that tells GateDock how to mount it. An admin registers that URL (for example `https://myapp.internal/.well-known/gatedock`). The root document returns metadata. Only `name` is required. GateDock then reads `nav` and `permissions` when the app advertises them, applies sensible defaults when they are omitted, and follows any optional `health`, `openapi`, or `roles` links. Advertised roles live-sync as immutable IAM objects scoped to the instance id. The Gateway mounts the app at `/apps/<id>/`, the Web Console builds the sidebar, and IAM Admin builds the permission tree.

The Docking Protocol is HTTP `GET` plus JSON. A Markdown wiki or other static site can publish those documents as plain files. A database-backed app can generate the same documents on each request. GateDock reads the URL and does not need to know which kind of host answered.

The protocol favors **sensible defaults** that can be overridden. A Docked App can start with `{ "name": "Internal Wiki" }` and add fields only when it needs them.

## 1. Admin workflow, instances, and refresh

1. The Docked App team publishes its App Discovery documents and gives the admin the discovery URL. Trust can be network-only (private network or IP allowlist). A shared secret or mTLS client cert is optional, for hosts that can check it.
2. In the Web Console, an admin opens **Docked Apps → Add**, enters:
   - the discovery URL (default path `/.well-known/gatedock` on the app base URL), and an optional credential;
   - the **instance id** — a unique slug chosen at registration (e.g. `rc-east`);
   - optional **`nav_prefix`** (e.g. `"RC East"` → `Phones` becomes `RC East — Phones`);
   - optional **`category_override`** (e.g. force all its items under `"RingCentral (East)"`, or fix a `"Network"` vs. `"Networking"` mismatch).
3. GateDock calls `GET` on the discovery URL, validates the root metadata, follows `endpoints.nav` and `endpoints.permissions` (and any optional sub-endpoints), shows a preview (name, default UI Mode, Pages, permissions, app-provided roles, `provides` / `requires`, packages), and the admin confirms.
4. GateDock stores the last good documents in the inventory and wires routes and nav under the instance id.
5. If a refresh fails, GateDock keeps the last good documents, marks the Docked App stale, and applies the health rules in §2.

Required discovery traffic is a plain HTTP `GET`. Trust is network-level (private network or IP allowlist) unless the admin configures an optional shared-secret header such as `X-GateDock-Discovery-Key`, or mTLS. GateDock may send that credential when configured. A static file server that ignores unknown headers still works. Hosts that can check the credential may reject requests that lack it. The same optional credential is used for every sub-endpoint on the Docked App host. Network trust is enough for a static wiki or other host with no backend code.

### Multi-instance Docked Apps (locked in)

The same Docked App can be docked more than once. Example: an app that manages one RingCentral account (its own account number and API token in its backend). To manage a second account without rewriting the app for multiple accounts, run a second backend and dock it again.

- **GateDock owns the instance id.** The app's code never picks its public slug; the registration does. Two installs become `rc-east` and `rc-west`. The Docked App does not need to know that slug: wherever a permission should be scoped to the install, it writes `{app-id}`.
- This automatically separates routes (`/apps/rc-east/`, `/apps/rc-west/`) and instance-scoped permission paths (`/Routes/rc-east/...` vs `/Routes/rc-west/...`, `/Extensions/rc-east/1001` vs `/Extensions/rc-west/1001`), so access to one account can be granted without the other.
- Org-wide domain permissions omit the sentinel (e.g. `/Accounting/800101`, `/Floorplan/MainCampus/BellBuilding/1st`). Two different Docked Apps can share those grants, and an admin only grants them once.
- **`nav_prefix` and `category_override`** are two optional text fields that resolve label/category collisions. Leave both blank for a single install and the app's own labels show as-is. No drag-and-drop nav editor and no general override system in v0.1 (admin category overrides are deferred as unnecessary complexity for now).
- **Scripts and vendor secrets:** only the `rc-east` backend holds Account A's credentials. A script uses one GateDock token and points at `/apps/rc-east/api/...` or `/apps/rc-west/api/...`; GateDock enforces who may touch which account and logs every call centrally. The Docked App acts as an in-house facade that can normalize vendor APIs, add guardrails, and swap the vendor later without rewriting scripts.

### App Discovery refresh (locked in)

App Discovery is **cached in GateDock** and refreshed:

- on startup,
- by a periodic background poll (default every 5 minutes),
- by a manual **Refresh** button in the admin UI,
- plus a **live fetch** when an admin opens a permission branch that advertises `childrenEndpoint` (e.g. `/Accounting`, `/Folders`, `/Extensions/rc-east`) in the IAM UI, so newly created items appear immediately. A static catalog may publish those children as another JSON file, or list every leaf in the main permissions document and omit `childrenEndpoint`.

Each refresh re-reads the root metadata, then the linked sub-endpoints. On each successful discovery or catalog ingest, GateDock expands `{app-id}` to the registered instance id, rejects any other brace token, and requires expanded `/Routes/...` permission paths to sit under `/Routes/<app-id>/...`. A successful refresh also live-syncs advertised app-provided roles for that instance (§2.6, §6).

## 2. Root metadata and sub-endpoints (v0.5)

The Docked App may report a suggested id, but the **instance id is assigned by GateDock at registration** and is what appears in URLs. Permission paths that need instance scoping use the sentinel `{app-id}`; GateDock expands it to that instance id. The Docked App does not embed the slug itself.

`self` is implicit: the discovery URL the admin registered is the app's identity document. The root response does not need a `self` field.

### Docking Protocol: static files or dynamic handlers

The metadata document is required. Every discovery document, required or optional, is fetched with HTTP `GET` and parsed as JSON:

| Document | Typical URL | Required for docking |
|---|---|---|
| Root metadata | the registered discovery URL | yes; only `name` is required inside it |
| `nav` | `endpoints.nav`, or inline `nav` | no; GateDock applies the default sidebar entry |
| `permissions` | `endpoints.permissions`, or inline `permissions` | no; GateDock applies the default instance route grant |
| `roles` | `endpoints.roles`, or inline `roles` | no |
| `openapi` | `endpoints.openapi` | no |
| `health` | `endpoints.health` | no; default health is metadata `200 OK` |
| permission children | `childrenEndpoint` | no; a static catalog may list every leaf up front |

A simple static file web server can host this set. The minimum is one metadata file. Example: a Markdown wiki with zero backend code can publish only:

```
/.well-known/gatedock                 { "name": "Internal Wiki" }
```

A fuller static layout adds the optional documents when the wiki wants to override the defaults:

```
/.well-known/gatedock                 root metadata
/.well-known/gatedock/nav             sidebar Pages
/.well-known/gatedock/permissions     assignable grants
/.well-known/gatedock/roles           optional app-provided roles
/openapi.json                         optional OpenAPI 3 JSON
```

If the static server needs a filename extension, the admin registers the exact file URL (for example `https://wiki.internal/gatedock.json`). GateDock follows whatever URLs the metadata document lists.

A dynamic app serves the **same** `GET` URLs from code. It may compute live permission leaves, run a database health check, or refresh `packages` from the running process. GateDock uses the same client, cache, and validation for both.

The required protocol stays static-friendly:

- Plain `GET`. No required request body, cookies, or signed discovery payload.
- JSON responses. GateDock expands `{app-id}`, builds the permission tree, and offers wildcards.
- Optional discovery credential. Network trust is enough when the host cannot check a header.
- Default health: metadata `GET` returns `200 OK`.
- Optional features (`endpoints.health`, `childrenEndpoint`, `endpoints.openapi`, `endpoints.roles`, `endpoints.mcp`) are unused unless the app advertises them.

`{app-id}` stays in the static JSON. GateDock expands it after fetch, so one set of files can be docked as `rc-east` and again as `rc-west`.

### Sensible defaults / minimal manifest

The Docking Protocol favors **sensible defaults** that can be easily overridden as desired. The absolute minimum valid metadata document is just:

```json
{ "name": "…" }
```

Only `name` is required. Every other field and sub-endpoint is optional. When an optional field or sub-endpoint is omitted, GateDock applies these defaults:

| Omitted item | Default GateDock applies |
|---|---|
| `defaultUIMode` | `"server-rendered"` |
| `routes` | Routes under `/apps/<app-id>/*` automatically proxy to the app's registered base URL |
| `nav` | A single sidebar entry using the app's `name`, pointing to `/apps/<app-id>/` |
| `permissions` | A single route grant (`/{app-id}/*`) |
| `health` | Healthy when the metadata endpoint returns `200 OK` |
| `version`, `provides`, `requires`, `packages`, `openapi`, `roles` | All optional; omitted means none |

The default permission `/{app-id}/*` is the instance-wide route grant. GateDock stores and enforces it in the v0.4 `/Routes/...` namespace as `/Routes/{app-id}/*`, which expands to `/Routes/<app-id>/*`. Users still need that grant. Allow-only, default deny remains in force: omitting `permissions` does not make the app public.

The default nav entry uses the app `name` as its label and category, path `/`, UI Mode `server-rendered`, and `requiredPermission` equal to that default route grant. An app that wants `mounted`, `api-only`, extra Pages, finer grants, or a dedicated health check overrides the matching field.

`discoveryVersion`, `endpoints`, `routes`, and `defaultUIMode` are optional. `entry` is required only when the effective UI Mode is `mounted`. An `api-only` app sets `defaultUIMode` to `"api-only"` so GateDock does not create the default sidebar entry.

### 2.1 Root metadata endpoint

`GET` on the registered discovery URL returns metadata:

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | Display name in the Web Console |
| `discoveryVersion` | no | Spec version the Docked App implements (`0.5` for this document). Omitted is accepted |
| `id` | no | Suggested slug only; GateDock assigns the instance id at registration |
| `version` | no | Docked App version, shown in admin |
| `defaultUIMode` | no | `mounted`, `server-rendered`, or `api-only`. Defaults to `server-rendered`. A nav Page may override this with its own `uiMode` |
| `provides` | no | Capabilities this Docked App offers to others (see §5) |
| `requires` | no | Capabilities or Docked App instances this one depends on (see §5) |
| `packages` | no | Runtime and library inventory (see below) |
| `endpoints` | no | Map of sub-endpoint URLs: `nav`, `permissions`, and optional `health`, `openapi`, `roles`. Omitted `nav` or `permissions` use the defaults above |
| `nav` | no | Tiny apps may inline a short Page list instead of `endpoints.nav`. Omitted `nav` uses the default sidebar entry |
| `permissions` | no | Tiny apps may inline a short concrete-leaf catalog instead of `endpoints.permissions`. Omitted `permissions` uses the default instance route grant |
| `roles` | no | Tiny apps may inline app-provided roles instead of `endpoints.roles`. See §2.6 |
| `routes` | no | Paths (relative to the Docked App) the Gateway will proxy, with optional `methods`, `requires` (a `/Routes/...` grant as a single path, typically `/Routes/{app-id}/...`), and `scripts` flag for API routes. If omitted, `/apps/<app-id>/*` proxies to the registered base URL. A simple app may advertise one catch-all proxy matcher `/*`. GateDock expands `{app-id}` on ingestion and requires the resolved permission path to sit under `/Routes/<app-id>/...` |
| `entry` | `mounted` only | URL of the React bundle to load into the Web Console |
| `mcp_url` | no | Optional Streamable HTTP MCP endpoint. Prefer `endpoints.mcp` when present; `mcp_url` remains accepted. GateDock fetches `tools/list` during discovery refresh, caches tools, and aggregates them under Gateway `POST /mcp` (RFC 04) |

Root `requires` lists app-to-app capabilities. `routes[].requires` is a different field: the `/Routes/{app-id}/...` permission the Gateway enforces for that proxy path.

`endpoints` values are absolute URLs or paths relative to the Docked App base. Typical layout:

```json
{
  "endpoints": {
    "nav": "/.well-known/gatedock/nav",
    "permissions": "/.well-known/gatedock/permissions",
    "health": "/healthz",
    "openapi": "/openapi.json",
    "roles": "/.well-known/gatedock/roles"
  }
}
```

`nav`, `permissions`, `health`, `openapi`, and `roles` are optional. Omitted `nav` or `permissions` use the sensible defaults above. An `api-only` app sets `defaultUIMode` to `"api-only"` and may omit `nav`.

**Tiny apps** may skip the sub-endpoint split and inline a short `nav` list, a short `permissions` list, and/or a short `roles` list on the root document. If both an inline list and an `endpoints.*` link are present, GateDock uses the linked sub-endpoint.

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

Example: the minimum valid metadata document. GateDock fills in `defaultUIMode: "server-rendered"`, proxies `/apps/<app-id>/*` to the registered base URL, adds one sidebar entry named `Internal Wiki` pointing at `/apps/<app-id>/`, synthesizes the instance route grant, and treats metadata `200 OK` as healthy.

```json
{ "name": "Internal Wiki" }
```

Example: an IPAM Docked App root document, showing the full advanced form. `self` is the discovery URL itself.

```json
{
  "discoveryVersion": "0.5",
  "name": "IP Address Management",
  "version": "1.2.0",
  "defaultUIMode": "mounted",
  "entry": "/ui/ipam.js",
  "provides": ["ipam.allocate", "ipam.lookup"],
  "requires": [],
  "packages": {
    "go": "1.23.0"
  },
  "endpoints": {
    "nav": "/.well-known/gatedock/nav",
    "permissions": "/.well-known/gatedock/permissions",
    "health": "/healthz",
    "openapi": "/openapi.json",
    "roles": "/.well-known/gatedock/roles"
  },
  "routes": [
    { "path": "/*", "methods": ["GET", "POST"], "requires": "/Routes/{app-id}/App" }
  ]
}
```

A simple Docked App can advertise one catch-all proxy matcher `/*` so everything under `/apps/<id>/` routes to the app. URL-level access is still a `/Routes/{app-id}/...` grant. After ingestion, the IAM Admin UI offers `/Routes/<app-id>/*`, so an admin can allow the whole instance with one wildcard. Docked Apps still report concrete permission leaves only.

Example: an F5 Docked App that uses `server-rendered` as its default UI Mode.

```json
{
  "discoveryVersion": "0.5",
  "name": "F5 Load Balancers",
  "version": "0.9.0",
  "defaultUIMode": "server-rendered",
  "provides": ["f5.load-balancers"],
  "requires": [],
  "packages": [
    { "name": "php", "version": "8.3.12" }
  ],
  "endpoints": {
    "nav": "/.well-known/gatedock/nav",
    "permissions": "/.well-known/gatedock/permissions",
    "health": "/healthz"
  },
  "routes": [
    { "path": "/*", "methods": ["GET", "POST"], "requires": "/Routes/{app-id}/LoadBalancers" }
  ]
}
```

Example: a VM deployment Docked App that requires IPAM.

```json
{
  "discoveryVersion": "0.5",
  "name": "VM Deployment",
  "version": "0.3.0",
  "defaultUIMode": "mounted",
  "entry": "/ui/vmdeploy.js",
  "provides": ["compute.vms"],
  "requires": [
    { "capability": "ipam.allocate", "optional": false, "reason": "Allocates an IP address for each new VM" }
  ],
  "endpoints": {
    "nav": "/.well-known/gatedock/nav",
    "permissions": "/.well-known/gatedock/permissions",
    "health": "/healthz"
  },
  "routes": [
    { "path": "/*", "requires": "/Routes/{app-id}/VMs" },
    { "path": "/api/*", "scripts": true, "requires": "/Routes/{app-id}/API" }
  ]
}
```

Example: a phones Docked App docked twice as `rc-east` and `rc-west`. The app never writes those slugs itself.

```json
{
  "discoveryVersion": "0.5",
  "name": "Phones",
  "version": "1.0.0",
  "defaultUIMode": "mounted",
  "entry": "/ui/phones.js",
  "provides": ["phones.directory"],
  "requires": [],
  "endpoints": {
    "nav": "/.well-known/gatedock/nav",
    "permissions": "/.well-known/gatedock/permissions",
    "roles": "/.well-known/gatedock/roles"
  },
  "routes": [
    { "path": "/users*", "methods": ["GET"], "requires": "/Routes/{app-id}/users" }
  ]
}
```

Example: a tiny calculator that inlines its short nav and permission list.

```json
{
  "discoveryVersion": "0.5",
  "name": "Calculator",
  "version": "0.1.0",
  "defaultUIMode": "mounted",
  "entry": "/ui/calc.js",
  "nav": [
    {
      "category": "Calculators",
      "label": "Add",
      "path": "/",
      "requiredPermission": "/Routes/{app-id}/Add"
    }
  ],
  "permissions": [
    { "path": "/Routes/{app-id}/Add", "label": "Add" }
  ],
  "routes": [
    { "path": "/*", "requires": "/Routes/{app-id}/Add" }
  ]
}
```

Registration-only fields (set by the admin in GateDock, not advertised by the app): `instance id`, `nav_prefix`, `category_override`.

Validation: unknown fields are ignored (forward compatible); a missing `name` or an unknown `defaultUIMode` reject the refresh and keep the last good response. The error names the valid modes: `mounted`, `server-rendered`, and `api-only`. Omitted optional fields use the sensible defaults above. Permission strings in `routes[].requires`, `nav[].requiredPermission`, app-provided role `permissions`, and catalog `path` values may contain the exact sentinel `{app-id}`. Any other `{...}` token or stray `{` / `}` rejects the refresh or catalog fetch. After expansion, a `/Routes/...` permission declared by the Docked App must resolve under `/Routes/<app-id>/...`; a path that would claim another instance's route namespace is rejected.

### 2.2 `nav` sub-endpoint

`endpoints.nav` returns the Docked App's sidebar Pages. If `nav` is omitted, GateDock uses one default Page: label and category equal to the app `name`, path `/`, pointing at `/apps/<app-id>/`. Each advertised Page has `path`, `label`, `category`, `requiredPermission`, and optional per-Page `uiMode`. When `uiMode` is omitted, the Page uses `defaultUIMode`. One Docked App can therefore mix `mounted` and `server-rendered` Pages.

| Field | Required | Meaning |
|---|---|---|
| `nav[].category` | yes | Sidebar heading, e.g. `Networking`. Pages from different Docked Apps with the same category are merged |
| `nav[].label` | yes | Text shown in the sidebar |
| `nav[].path` | yes | Page path, relative to the Docked App |
| `nav[].requiredPermission` | no | `/Routes/...` grant the user needs to see this Page, as a single path, typically `/Routes/{app-id}/...`. GateDock expands `{app-id}` on ingestion. If omitted, the Page is shown to anyone who can reach the Docked App |
| `nav[].uiMode` | no | Per-Page UI Mode. Falls back to `defaultUIMode` |
| `nav[].order` | no | Sort order within the category (lower first); ties fall back to label |
| `nav[].icon` | no | Lucide icon name for the sidebar (kebab-case or PascalCase), e.g. `network`, `calculator`, `shield`, `users`, `boxes`, `scroll-text`. Unrecognized names fall back to a generic icon; the category rail uses the first known icon in the category |

Only human UI Pages go here. API endpoints belong under `routes` and the permission catalog.

Example: IPAM `nav` response. Two Pages under **Networking**.

```json
{
  "nav": [
    {
      "category": "Networking",
      "label": "IP Networks",
      "path": "/networks",
      "requiredPermission": "/Routes/{app-id}/Networks",
      "order": 10,
      "icon": "network"
    },
    {
      "category": "Networking",
      "label": "MAC Registration Pools",
      "path": "/mac-pools",
      "requiredPermission": "/Routes/{app-id}/MACPools",
      "order": 20
    }
  ]
}
```

Example: one Docked App mixing UI Modes. The inventory Page is `mounted`; the legacy report Page stays `server-rendered`.

```json
{
  "nav": [
    {
      "category": "Networking",
      "label": "IP Networks",
      "path": "/networks",
      "requiredPermission": "/Routes/{app-id}/Networks",
      "uiMode": "mounted"
    },
    {
      "category": "Networking",
      "label": "Legacy Reports",
      "path": "/reports",
      "requiredPermission": "/Routes/{app-id}/Reports",
      "uiMode": "server-rendered"
    }
  ]
}
```

### 2.3 `permissions` sub-endpoint

`endpoints.permissions` lists every assignable permission the Docked App advertises. If `permissions` is omitted, GateDock synthesizes one instance route grant (`/{app-id}/*`), stored and enforced as `/Routes/{app-id}/*`. The catalog keeps the v0.4 single-string path grant model and the `{app-id}` sentinel (RFC 01 §2, §4).

- Concrete leaf paths only. Docked Apps never report wildcards such as `/*`, `/Networking/*`, or `/Routes/{app-id}/*`.
- Route grants use `/Routes/{app-id}/...`. A simple app may advertise one concrete route leaf such as `/Routes/{app-id}/App` covering its whole UI; the IAM Admin UI then offers `/Routes/<app-id>/*` so an admin can grant everything under that instance slug in one click.
- Custom and dynamic domain lists stay on the same path model, e.g. `/Accounting/800101`.
- There is no separate `category` key and no separate `app_id` key alongside `path`. Sidebar `nav[].category` is UI grouping, unrelated to the permission path.
- A catalog entry may be a branch pointer with `childrenEndpoint`. That pointer is optional. A static app may list every concrete leaf in the permissions document, or publish each branch as another static JSON file. A dynamic app may generate children from its database. The pointer is not a wildcard; the children it returns are concrete leaves.
- Instance-scoped domain leaves include `{app-id}` (e.g. `/Extensions/{app-id}/1001`). Org-wide domain leaves omit it (e.g. `/Accounting/800101`).

Example: IPAM permission catalog.

```json
{
  "permissions": [
    { "path": "/Routes/{app-id}/Networks", "label": "IP Networks" },
    { "path": "/Routes/{app-id}/MACPools", "label": "MAC Registration Pools" },
    {
      "path": "/Networking",
      "label": "Networks",
      "childrenEndpoint": "/.well-known/gatedock/permissions/Networking"
    }
  ]
}
```

Example: live `/Networking` children from IPAM (concrete leaves only). These are org-wide, so they omit `{app-id}`.

```json
{
  "permissions": [
    { "path": "/Networking/600101", "label": "Network 600101" },
    { "path": "/Networking/600102", "label": "Network 600102" }
  ]
}
```

Example: F5 permission catalog, contributing under the same `/Networking/...` segment. Its route leaf uses `{app-id}`; `/Networking/lb-edge-01` is org-wide.

```json
{
  "permissions": [
    { "path": "/Routes/{app-id}/LoadBalancers", "label": "Load Balancers" },
    { "path": "/Networking/lb-edge-01", "label": "lb-edge-01" }
  ]
}
```

Example: phones permission catalog for a multi-instance install.

```json
{
  "permissions": [
    { "path": "/Routes/{app-id}/users", "label": "Users" },
    { "path": "/Extensions/{app-id}/1001", "label": "Extension 1001" },
    { "path": "/CallCenter/{app-id}/BillingQueue", "label": "Billing queue" }
  ]
}
```

After ingestion, `rc-east` resolves those paths to `/Routes/rc-east/users`, `/Extensions/rc-east/1001`, and `/CallCenter/rc-east/BillingQueue`. `rc-west` resolves them to `/Routes/rc-west/users`, `/Extensions/rc-west/1001`, and `/CallCenter/rc-west/BillingQueue`.

The IAM Admin UI builds the tree from those leaves after sentinel expansion and offers `/*`, `/Routes/*`, `/Routes/ipam/*`, `/Networking/*`, `/Extensions/rc-east/*`, and the other branch wildcards. Docked Apps do not advertise those wildcards. URL patterns in `routes[].path` (for example `/networks*` or `/*`) are Gateway proxy matchers, separate from permission paths.

### 2.4 `health` sub-endpoint and unhealthy behavior

**Default:** if GateDock can successfully pull the root metadata endpoint (`200 OK`), the Docked App is considered healthy. A static JSON file that the web server can read satisfies this check. No health handler is required.

**Optional dedicated health URL:** a dynamic app may link a deeper check in `endpoints.health` that tests database connectivity, upstream dependencies, and similar internals. GateDock polls that URL after a successful metadata fetch. A non-success response, timeout, or connection error marks the Docked App unhealthy. Static apps omit `endpoints.health`.

**Unhealthy UX:**

- In the Web Console sidebar, that Docked App's Pages stay listed for users who have the matching `requiredPermission`, but they render **disabled and red**. Users can see that the Page exists and that the app is down.
- App Inventory flags the unhealthy Docked App.
- App Inventory also flags every Docked App whose `requires` names that app or a capability only that app currently provides.

A failed root metadata refresh keeps the last good documents and marks the Docked App stale. Stale is distinct from unhealthy: stale means GateDock could not refresh discovery; unhealthy means the health rule above failed.

### 2.5 Optional `openapi` sub-endpoint

- **`endpoints.openapi`** points at an OpenAPI 3 JSON document. That document may be a static `openapi.json` file or a dynamically generated spec. GateDock uses it for the API Docs catalog, the merged permission-filtered `/openapi.json` surface (`/api/openapi`), and future MCP tool synthesis (see §11 and RFC 04).
- **`endpoints.mcp`** is the optional MCP advertisement used by RFC 04. MCP `tools/list` is a live protocol and is outside the static-file docking set. `mcp_url` on the root document remains accepted.

### 2.6 `roles` sub-endpoint

`endpoints.roles` is optional. When present, it lists the Docked App's **app-provided (bundled) roles**. A tiny app may inline the same list on the root document. A static file server may publish the document as JSON. If `roles` is omitted, GateDock creates no app-provided roles for that instance.

Each role object:

| Field | Required | Meaning |
|---|---|---|
| `slug` | yes | Stable role slug unique within this Docked App, e.g. `admin`, `viewer`. GateDock scopes it as `<app-id>:<slug>` |
| `name` | yes | Display name shown in IAM Admin, e.g. `VoIP Admin` |
| `description` | no | Short human description of the job function |
| `permissions` | yes | Array of single path strings. Same `{app-id}` sentinel rules as the `permissions` catalog: instance-scoped paths include `{app-id}`; org-wide domain paths omit it. Concrete leaves only; no wildcards |

GateDock live-syncs these roles into IAM as **immutable app-managed roles** scoped to the registered instance id (`managed_by: <app-id>`, identifier `<app-id>:<slug>`). Two Docked Apps that both advertise slug `admin` become distinct roles such as `ipam:admin` and `voip:admin`. See §6 and RFC 01 §3.

Example: VoIP `roles` response.

```json
{
  "roles": [
    {
      "slug": "admin",
      "name": "VoIP Admin",
      "description": "Full administration of this VoIP instance",
      "permissions": [
        "/Routes/{app-id}/Admin",
        "/Routes/{app-id}/users",
        "/Extensions/{app-id}/1001"
      ]
    },
    {
      "slug": "viewer",
      "name": "VoIP Viewer",
      "description": "Read-only access to this VoIP instance",
      "permissions": [
        "/Routes/{app-id}/users"
      ]
    }
  ]
}
```

After ingestion for instance `voip`, those roles are stored as `voip:admin` and `voip:viewer`, with `{app-id}` expanded to `voip`.

## 3. Navigation (locked in)

Navigation is contributed by Docked Apps and is **many-to-many**, not one menu per Docked App. Categories (e.g. *Networking*) hold Pages and the permission layer decides who sees what. In a typical legacy PHP portal each menu entry is a file in one app; in GateDock the Pages can come from different Docked Apps.

**Flat 2-level sidebar: `Category → Page`.** Nested sub-menus are powerful but add complexity when designing Pages; v0.1 uses the simpler two-level model, which fits the AWS-console idea. Docked Apps own their own internal tabs, sub-views, and dialogs, and browser tabs handle multi-tabbing. `category` is just a string, so a future `"Networking / Wireless"` convention would be backwards compatible.

How the sidebar is built:

1. Collect every `nav` Page from every Docked App instance in the inventory, including unhealthy instances. An instance that omitted `nav` contributes the default Page named after the app.
2. Apply per-instance registration settings: prepend `nav_prefix` to labels if set; replace `category` with `category_override` if set.
3. Group Pages by `category` name. IPAM's `IP Networks` and `MAC Registration Pools` land under **Networking** next to F5's `Load Balancers`.
4. Sort Pages within a category by `order`, then label; categories alphabetically unless an admin order is set.
5. Filter per user: drop each Page whose `requiredPermission` the user lacks, then drop any category left with no visible Pages. `requiredPermission` is matched after `{app-id}` expansion (e.g. declared `/Routes/{app-id}/LoadBalancers` on instance `f5` becomes `/Routes/f5/LoadBalancers`).
6. Each healthy Page links to `/apps/<id>/<path>` and renders with its Page `uiMode`, or with `defaultUIMode` when the Page omits `uiMode`.
7. Each unhealthy Page stays visible to users who have access, rendered disabled and red, and does not navigate.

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

A user with only `/Routes/f5/LoadBalancers` sees **Networking** with just `Load Balancers`.

**User-pinned quick-access shortcuts (locked in):** similar to AWS Console favorites. A user can pin any nav Page they can see; pins appear in the Web Console top bar and are stored per user in SQLite, so the feature works across every Docked App. Pins to Pages the user later loses access to are hidden. Pins to Pages whose Docked App is unhealthy stay visible and render disabled and red.

## 4. Routing (locked in)

- Every Docked App is mounted under **`/apps/<id>/`** on the GateDock host, where `<id>` is the GateDock-owned instance id. Same origin for everything means one TLS cert, one session cookie, no CORS, predictable URLs for scripts and future OpenAPI docs, clean multi-instance isolation, and simple audit attribution.
- `/apps/<id>/…` maps to the Docked App's own paths. Scripts and other Docked Apps use the same URLs with a bearer token.
- If `routes` is omitted, every path under `/apps/<app-id>/*` proxies to the app's registered base URL. If `routes` is present, only listed paths are proxied and anything else returns 404 at the Gateway. A simple app may list one catch-all matcher `/*` so every path under the instance slug is forwarded.
- GateDock is also the **API gateway**: token auth, URL-level permissions, and central audit logging are all in the same front door; no separate gateway is needed.
- URL-level checks use the resolved `/Routes/<app-id>/...` grant. A Docked App declares `requires` with `{app-id}`; GateDock expands it and matches the caller's grants against the resolved path.

## 5. App-to-app capabilities (locked in)

- A Docked App may list `provides` (capabilities it offers) and `requires` (capabilities or instance ids it needs).
- `requires` entries may be a capability string, an instance id, or an object with `capability` or `app`, optional `optional` (default false), and optional `reason`.
- GateDock matches each requirement against the inventory: an instance id must be installed; a capability must be provided by at least one installed Docked App. It then checks that provider's health.
- The Web Console's Docked Apps admin view flags a Docked App whose required provider is **not installed**, **stale**, or **unhealthy**.
- Requirements are informational for operators: they don't install anything automatically and don't grant permissions. User-initiated backend calls use delegated OBO tokens; background workflows use scoped service account tokens (RFC 01 §6).
- A Docked App whose requirement is missing can still be added (shown as a warning), so Docked Apps can be added in any order.

## 6. App-provided roles (locked in)

- `endpoints.roles` (or an inline `roles` list on a tiny app) lets a Docked App ship bundled roles, e.g. `VoIP Admin` with its default permissions. The document schema is §2.6.
- GateDock **live-syncs** advertised roles on every successful App Discovery refresh. The IAM Admin UI treats them as **immutable**: admins assign them, inherit them from custom roles, or **Clone to custom role**. Admins do not edit an app-provided role's name, description, or grants (RFC 01 §3).
- Each synced role is scoped to the registered instance: `managed_by: <app-id>`, identifier `<app-id>:<slug>`, plus the advertised display `name`. Two Docked Apps declaring `"Admin"` or `"Viewer"` never collide.
- Role `permissions` are single path strings. Instance-scoped entries use `{app-id}` (always for `/Routes/...`, and for domain paths that must stay per-install). Org-wide domain entries omit the sentinel so two apps can share the same grant.
- GateDock expands `{app-id}` when the role is ingested. The synced role stores resolved paths such as `/Routes/ipam/Networks` or `/Extensions/rc-east/1001`.
- Docked Apps advertise concrete leaves only. An admin who wants IAM-generated wildcards such as `/Routes/ipam/*` or `/*` puts those grants on a custom role that inherits the app-provided role, or on a cloned custom role.
- An app upgrade that adds or removes a permission on an advertised role propagates on the next metadata refresh. A cloned custom role never follows later app-role changes.

Example: IPAM `roles` response.

```json
{
  "roles": [
    {
      "slug": "admin",
      "name": "IPAM Admin",
      "description": "Manage networks and MAC registration pools on this IPAM instance",
      "permissions": ["/Routes/{app-id}/Networks", "/Routes/{app-id}/MACPools", "/Networking/600101", "/Networking/600102"]
    },
    {
      "slug": "viewer",
      "name": "IPAM Viewer",
      "description": "Read-only access to this IPAM instance",
      "permissions": ["/Routes/{app-id}/Networks", "/Routes/{app-id}/MACPools"]
    }
  ]
}
```

After ingestion for instance `ipam`, those roles are `ipam:admin` and `ipam:viewer`. A custom role `Helpdesk Tier 1` can inherit `ipam:viewer` together with `voip:viewer` and `audit:viewer` (RFC 01 §3).

## 7. "Lightly adapted, not rewritten" — the `server-rendered` contract

A legacy HTML/PHP/jQuery app keeps its language, framework, Pages, and data access. It changes only these things:

1. **Add App Discovery.** Publish root metadata plus `nav` and `permissions` (tiny apps may inline those lists). These can be plain static JSON files, including for a Markdown wiki or other site with zero backend code. A PHP app can also emit the same JSON from a handful of small files. `nav` lists the app's Pages with their categories, so a category-and-Page sidebar can be reproduced from what the app advertises.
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
9. **Optional: publish permissions.** Advertise `endpoints.permissions` if the app has assignable permissions. Report concrete leaf paths only; use `{app-id}` for instance-scoped paths; the IAM Admin UI generates wildcard grants.
10. **IP allowlist (recommended).** Only accept connections from GateDock.

### Rendering in the Web Console (locked in)

- `server-rendered` Pages load in a **full-bleed same-origin iframe** inside the Web Console viewport. Only the legacy app's outer header/nav chrome is hidden when docked.
- This covers full page-reload apps (content included per Page) and jQuery/AJAX SPAs with their own in-app tabs, loaded once and updated via AJAX. Both run untouched: PHP/HTML/CSS/jQuery work as-is with **zero style or JS collisions** with the Web Console's React.
- Same origin means the iframe shares the GateDock session cookie. Browser-side calls from that Page stay inside the signed-in user's permissions (RFC 01 Trust Model).
- An optional tiny JS snippet can sync the iframe's URL and Page title back to the Web Console.

## 8. `mounted` contract (short)

The UI Mode value is `mounted` because a mounted app is an ES module loaded with a browser `import()` that exports `mount(el, ctx)` and `unmount(el)`. The earlier name `federated` implied Webpack Module Federation, which GateDock does not use.

- `entry` points to a JavaScript bundle (ESM) that exports `mount(element, context)` and `unmount(element)`.
- `context` gives the mount prefix, current user identity, and a `navigate` helper. It does **not** carry grant lists; a mounted UI that needs permission details asks its backend or the IAM API.
- The bundle is served through `/apps/<id>/` so it is same-origin and audited.
- API calls go to `/apps/<id>/api/...` through the Gateway with the session cookie, so they stay bounded by the current user's permissions (RFC 01 Trust Model).
- No shared runtime or build-time coupling with the Web Console beyond this small contract. Core Docked Apps additionally share the Web Console's React singleton through an import map; external mounted apps may bundle their own React.

## 9. `api-only`

- Set `defaultUIMode` to `"api-only"`. No `nav`, no UI. Routes are proxied for scripts and other Docked Apps, with token auth and audit at the Gateway. Omitting `defaultUIMode` selects the `server-rendered` default, which creates the default sidebar entry.

## 10. Core Docked Apps

IAM Admin, App Inventory, the Audit Log Viewer, and API Docs ship inside the `gatedock` binary and use this same App Discovery contract and GateDock REST API, so they appear in navigation and permissions like any other Docked App and can be disabled or replaced (RFC 03 §5). Each Core Docked App advertises `defaultUIMode: mounted` and an `entry` bundle served by GateDock at `/apps/<id>/ui/<id>.js`.

## 11. OpenAPI Docs Orchestration

Docked Apps may advertise `endpoints.openapi` (e.g. `/openapi.json`) pointing at an **OpenAPI 3 JSON** document. GateDock:

1. Fetches the document during App Discovery refresh (startup, periodic poll, manual Refresh). The document may be a static JSON file or a dynamic handler. GateDock sends the optional discovery credential when the admin configured one and the URL is on the Docked App host.
2. Rewrites `servers` to the Gateway mount `[{"url":"/apps/<instance-id>"}]` so paths stay relative to that base. The rewritten document is cached with discovery (last-good kept if a later OpenAPI fetch fails).
3. Serves:
   - `GET /api/openapi` — catalog of Docked Apps and operations the signed-in caller may use
   - `GET /api/openapi/<id>.json` — the rewritten spec with paths/methods filtered to that caller
   - a merged `/openapi.json` view of the operations the caller may use, assembled from those rewritten specs
4. Filters with the same **`/Routes/...`** rules as the Gateway proxy: allow-only, default deny. An operation is shown only when a matching discovery `routes` entry exists and the caller's `/Routes/...` grants cover `requires` after `{app-id}` expansion (or the caller has any `/Routes/<app-id>/...` grant on the app when `requires` is null). Apps with no remaining operations are omitted from the catalog and return 403 for the per-app spec.
5. The Core Docked App **API Docs** lists allowed operations, links to the raw filtered spec, and offers a minimal same-origin "Try it" against `/apps/<id>/…` (session cookie). No heavy Swagger UI bundle is embedded.

YAML OpenAPI and OpenAPI 2 are out of scope for this version.

## 12. v0.2 / v0.3 / v0.4 / v0.5 roadmap (deferred)

- **Unified MCP Front Door (`/mcp`):** phase 1 shipped — `POST /mcp` aggregates native MCP tools with Bearer PAT/service auth, `/Routes/...` filter/enforce, and central audit (RFC 04). Still deferred: OpenAPI→tools fallback, MCP OAuth façade, live list-changed.
- **`search` sub-endpoint (future, post-v0.1):** a later App Discovery link `endpoints.search` will power a global `Cmd-K` search bar in the Web Console across Docked Apps. Deferred past v0.1.
