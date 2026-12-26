# GateDock RFC 02 — App Discovery Spec

Status: **v0.4 (Locked)** · December 26, 2026 · v0.3 decisions remain in force; permission catalog paths use a single string, and Docked Apps write the \`{app-id}\` sentinel for instance scoping.

## Locked-in decisions in this RFC

- **Many-to-many navigation (Dec 22):** each Docked App contributes any number of nav items, each with a category; several Docked Apps can contribute pages under the same category; GateDock merges them into one sidebar and filters per user. See §3.
- **App-to-app dependencies (Dec 21):** Docked Apps may declare \`dependencies\`; the Console surfaces missing or unhealthy ones. See §5.
- **Preset roles (Dec 21–22):** Docked Apps may advertise \`presetRoles\`. See §6.
- **Multi-instance Docked Apps (Dec 22):** the same app can be docked more than once; GateDock owns each install's instance id. Optional \`nav_prefix\` and \`category_override\` on registration resolve menu collisions. See §1, §3.
- **Flat 2-level sidebar (Dec 22):** \`Category → Page\`. Docked Apps own their internal tabs, sub-views, and modals. See §3.
- **User-pinned quick-access shortcuts (Dec 22):** in the Console top bar, stored per user. See §3.
- **Full-bleed same-origin iframe for \`server-rendered\` apps (Dec 22):** legacy PHP/HTML/CSS/jQuery runs untouched. See §7.
- **Same-origin \`/apps/<id>/\` mounting (Dec 22):** for every Docked App's UI and API. See §4.
- **Cached App Discovery refresh (Dec 22):** startup + periodic poll + manual Refresh, plus live fetch for dynamic permission branches. See §1.
- **OpenAPI Docs Orchestration:** optional \`openapi_url\` in App Discovery; GateDock caches rewritten specs and serves \`/Routes/...\`-filtered \`/api/openapi\` (see §11).
- **Permission catalog (Dec 26):** permissions are a single normalized path (RFC 01 §2). Docked Apps report concrete leaf paths only — never wildcards — and omit a separate \`category\` key. Multiple Docked Apps may contribute leaves under the same top-level segment (e.g. \`/Floorplan/...\` or \`/Networking/...\`); the IAM Admin UI merges them into one tree, auto-generates \`/*\` grants at every branch, and may tag which Docked App instance(s) registered each leaf. See §2 and RFC 01 §4–§5.
- **Single-string grants and \`{app-id}\` sentinel (Dec 26, v0.4):** a grant is one path string with no separate \`app_id\` column (RFC 01 §2). Docked Apps do not need to know their installed instance id. Routes are always instance-scoped and declared as \`/Routes/{app-id}/...\`. Instance-scoped domain permissions include the sentinel (e.g. \`/Extensions/{app-id}/1001\`); org-wide domain permissions omit it (e.g. \`/Accounting/800101\`). GateDock expands \`{app-id}\` during App Discovery ingestion (\`routes[].requires\`, \`nav[].requiredPermission\`, \`presetRoles[].permissions\`), permission catalog ingestion, and IAM API queries made by a Docked App. The only allowed brace token in those inputs is the exact sentinel \`{app-id}\`; any other \`{...}\` or stray brace is rejected. After expansion, \`/Routes/...\` entries declared by a Docked App must resolve under \`/Routes/<app-id>/...\`. See §1–§2, §6 and RFC 01 §2, §4, §8.

## Summary

Every Docked App exposes a live HTTP endpoint that tells GateDock how to mount it: its UI Mode, navigation items, routes, health check, where to find its permission catalog, optional preset roles, and optional dependencies. There are no static manifest files. An admin adds the Docked App's base URL to the GateDock inventory, and GateDock reads App Discovery from there.

## 1. Admin workflow, instances, and refresh

1. The Docked App team deploys its App Discovery endpoint and gives the admin the base URL plus a trust credential (shared secret or mTLS client cert).
2. In the Console, an admin opens **Docked Apps → Add**, enters:
   - the base URL, an optional custom discovery path (default \`/.well-known/gatedock\`), and the credential;
   - the **instance id** — a unique slug chosen at registration (e.g. \`rc-east\`);
   - optional **\`nav_prefix\`** (e.g. \`"RC East"\` → \`Phones\` becomes \`RC East — Phones\`);
   - optional **\`category_override\`** (e.g. force all its items under \`"RingCentral (East)"\`, or fix a \`"Network"\` vs. \`"Networking"\` mismatch).
3. GateDock calls \`GET <base>/.well-known/gatedock\`, validates the response, shows a preview (name, UI Mode, nav items, routes, preset roles, dependencies), and the admin confirms.
4. GateDock stores the last good response in the inventory and wires routes and nav under the instance id.
5. If a refresh fails, GateDock keeps the last good response, marks the Docked App stale, and uses \`health\` for up/down status.

Discovery is authenticated (shared secret header such as \`X-GateDock-Discovery-Key\`, or mTLS) so the endpoint isn't exposed to anyone who can reach the Docked App.

### Multi-instance Docked Apps (locked in)

The same Docked App can be docked more than once. Example: an app that manages one RingCentral account (its own account number and API token in its backend). To manage a second account without rewriting the app for multiple accounts, run a second backend and dock it again.

- **GateDock owns the instance id.** The app's code never picks its public slug; the registration does. Two installs become \`rc-east\` and \`rc-west\`. The Docked App does not need to know that slug: wherever a permission should be scoped to the install, it writes \`{app-id}\`.
- This automatically separates routes (\`/apps/rc-east/\`, \`/apps/rc-west/\`) and instance-scoped permission paths (\`/Routes/rc-east/...\` vs \`/Routes/rc-west/...\`, \`/Extensions/rc-east/1001\` vs \`/Extensions/rc-west/1001\`), so access to one account can be granted without the other.
- Org-wide domain permissions omit the sentinel (e.g. \`/Accounting/800101\`, \`/Floorplan/MainCampus/BellBuilding/1st\`). Two different Docked Apps can share those grants, and an admin only grants them once.
- **\`nav_prefix\` and \`category_override\`** are two optional text fields that resolve label/category collisions. Leave both blank for a single install and the app's own labels show as-is. No drag-and-drop nav editor and no general override system in v0.1 (admin category overrides are deferred as unnecessary complexity for now).
- **Scripts and vendor secrets:** only the \`rc-east\` backend holds Account A's credentials. A script uses one GateDock token and points at \`/apps/rc-east/api/...\` or \`/apps/rc-west/api/...\`; GateDock enforces who may touch which account and logs every call centrally. The Docked App acts as an in-house facade that can normalize vendor APIs, add guardrails, and swap the vendor later without rewriting scripts.

### App Discovery refresh (locked in)

App Discovery is **cached in GateDock** and refreshed:

- on startup,
- by a periodic background poll (default every 5 minutes),
- by a manual **Refresh** button in the admin UI,
- plus a **live fetch** when an admin opens a dynamic permission branch (e.g. \`/Accounting\`, \`/Folders\`, \`/Extensions/rc-east\`) in the IAM UI, so newly created items appear immediately.

On each successful discovery or catalog ingest, GateDock expands \`{app-id}\` to the registered instance id, rejects any other brace token, and requires expanded \`/Routes/...\` permission paths to sit under \`/Routes/<app-id>/...\`.

## 2. Response format (v0.4)

The Docked App may report a suggested id, but the **instance id is assigned by GateDock at registration** and is what appears in URLs. Permission paths that need instance scoping use the sentinel \`{app-id}\`; GateDock expands it to that instance id. The Docked App does not embed the slug itself.

Example: an IPAM Docked App that contributes two pages under **Networking** and depends on nothing. Route permissions use \`{app-id}\`. Network leaves are org-wide and omit it, so another Docked App can contribute the same \`/Networking/...\` paths.

\`\`\`json
{
  "discoveryVersion": "0.1",
  "name": "IP Address Management",
  "version": "1.2.0",
  "uiMode": "mounted",
  "entry": "/ui/ipam.js",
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
  ],
  "routes": [
    { "path": "/networks*", "methods": ["GET"], "requires": "/Routes/{app-id}/Networks" },
    { "path": "/mac-pools*", "methods": ["GET"], "requires": "/Routes/{app-id}/MACPools" },
    { "path": "/api/*", "scripts": true }
  ],
  "health": { "path": "/healthz" },
  "permissionsEndpoint": "/.well-known/gatedock/permissions",
  "presetRoles": [
    {
      "name": "IPAM_Admin",
      "label": "IPAM Administrator",
      "permissions": ["/Routes/{app-id}/Networks", "/Routes/{app-id}/MACPools", "/Networking/600101", "/Networking/600102"]
    },
    {
      "name": "IPAM_Viewer",
      "label": "IPAM Read-Only",
      "permissions": ["/Routes/{app-id}/Networks", "/Routes/{app-id}/MACPools"]
    }
  ],
  "dependencies": []
}
\`\`\`

Example: an F5 Docked App that adds **Load Balancers** under the same **Networking** category.

\`\`\`json
{
  "discoveryVersion": "0.1",
  "name": "F5 Load Balancers",
  "version": "0.9.0",
  "uiMode": "server-rendered",
  "nav": [
    {
      "category": "Networking",
      "label": "Load Balancers",
      "path": "/load-balancers",
      "requiredPermission": "/Routes/{app-id}/LoadBalancers",
      "order": 30,
      "icon": "scale"
    }
  ],
  "routes": [
    { "path": "/*", "methods": ["GET", "POST"], "requires": "/Routes/{app-id}/LoadBalancers" }
  ],
  "health": { "path": "/healthz" },
  "permissionsEndpoint": "/.well-known/gatedock/permissions"
}
\`\`\`

Example: a VM deployment Docked App that calls the IPAM API.

\`\`\`json
{
  "discoveryVersion": "0.1",
  "name": "VM Deployment",
  "version": "0.3.0",
  "uiMode": "mounted",
  "entry": "/ui/vmdeploy.js",
  "nav": [
    {
      "category": "Compute",
      "label": "Virtual Machines",
      "path": "/vms",
      "requiredPermission": "/Routes/{app-id}/VMs"
    }
  ],
  "routes": [
    { "path": "/*", "requires": null },
    { "path": "/api/*", "scripts": true }
  ],
  "health": { "path": "/healthz" },
  "permissionsEndpoint": "/.well-known/gatedock/permissions",
  "dependencies": [
    { "app": "ipam", "optional": false, "reason": "Allocates an IP address for each new VM" }
  ]
}
\`\`\`

Example: a phones Docked App docked twice as \`rc-east\` and \`rc-west\`. Route and extension permissions include \`{app-id}\` so the two installs stay isolated. The app never writes \`rc-east\` or \`rc-west\` itself.

\`\`\`json
{
  "discoveryVersion": "0.1",
  "name": "Phones",
  "version": "1.0.0",
  "uiMode": "mounted",
  "entry": "/ui/phones.js",
  "nav": [
    {
      "category": "Phones",
      "label": "Users",
      "path": "/users",
      "requiredPermission": "/Routes/{app-id}/users"
    }
  ],
  "routes": [
    { "path": "/users*", "methods": ["GET"], "requires": "/Routes/{app-id}/users" }
  ],
  "health": { "path": "/healthz" },
  "permissionsEndpoint": "/.well-known/gatedock/permissions",
  "presetRoles": [
    {
      "name": "Phones_Admin",
      "label": "Phones Administrator",
      "permissions": ["/Routes/{app-id}/users", "/Extensions/{app-id}/1001", "/CallCenter/{app-id}/BillingQueue"]
    }
  ]
}
\`\`\`

After ingestion, \`rc-east\` resolves those paths to \`/Routes/rc-east/users\`, \`/Extensions/rc-east/1001\`, and \`/CallCenter/rc-east/BillingQueue\`. \`rc-west\` resolves them to \`/Routes/rc-west/users\`, \`/Extensions/rc-west/1001\`, and \`/CallCenter/rc-west/BillingQueue\`.

Permission catalog responses (\`permissionsEndpoint\`, RFC 01 §4) use a single \`path\` and concrete leaves only. IPAM and F5 can both contribute \`/Networking/...\` leaves; GateDock merges them in the IAM Admin UI. Route leaves use \`/Routes/{app-id}/...\`. Instance-scoped domain leaves include the sentinel. Org-wide domain leaves omit it.

Example: IPAM permission catalog.

\`\`\`json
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
\`\`\`

Example: live \`/Networking\` children from IPAM (concrete leaves only). These are org-wide, so they omit \`{app-id}\`.

\`\`\`json
{
  "permissions": [
    { "path": "/Networking/600101", "label": "Network 600101" },
    { "path": "/Networking/600102", "label": "Network 600102" }
  ]
}
\`\`\`

Example: F5 permission catalog, contributing under the same \`/Networking/...\` segment. Its route leaf uses \`{app-id}\`; \`/Networking/lb-edge-01\` is org-wide.

\`\`\`json
{
  "permissions": [
    { "path": "/Routes/{app-id}/LoadBalancers", "label": "Load Balancers" },
    { "path": "/Networking/lb-edge-01", "label": "lb-edge-01" }
  ]
}
\`\`\`

Example: phones permission catalog for a multi-instance install.

\`\`\`json
{
  "permissions": [
    { "path": "/Routes/{app-id}/users", "label": "Users" },
    { "path": "/Extensions/{app-id}/1001", "label": "Extension 1001" },
    { "path": "/CallCenter/{app-id}/BillingQueue", "label": "Billing queue" }
  ]
}
\`\`\`

The IAM Admin UI builds the tree from those leaves after sentinel expansion and offers \`/*\`, \`/Routes/*\`, \`/Routes/ipam/*\`, \`/Networking/*\`, \`/Extensions/rc-east/*\`, and the other branch wildcards. Docked Apps do not advertise those wildcards. URL patterns in \`routes[].path\` (for example \`/networks*\` or \`/*\`) are Gateway proxy matchers, separate from permission paths. \`nav[].category\` remains the sidebar heading and is unrelated to the permission path.

| Field | Required | Meaning |
|---|---|---|
| \`discoveryVersion\` | yes | Spec version the Docked App implements |
| \`id\` | no | Suggested slug only; GateDock assigns the instance id at registration |
| \`name\` | yes | Display name in the Console |
| \`version\` | no | Docked App version, shown in admin |
| \`uiMode\` | yes | \`mounted\`, \`server-rendered\`, or \`api-only\` |
| \`nav\` | no | Flat list of navigation items (see §3). Paths are relative to the Docked App. Omitted for \`api-only\`. Only human UI pages go here; API endpoints belong under routes/permissions |
| \`nav[].category\` | yes (per item) | Sidebar heading the item appears under, e.g. \`Networking\`. Items from different Docked Apps with the same category are merged |
| \`nav[].label\` | yes (per item) | Text shown in the sidebar |
| \`nav[].path\` | yes (per item) | Page path, relative to the Docked App |
| \`nav[].requiredPermission\` | no | \`/Routes/...\` grant the user needs to see this item, as a single path. Routes are always instance-scoped, so this is typically \`/Routes/{app-id}/...\`. GateDock expands \`{app-id}\` on ingestion. If omitted, the item is shown to anyone who can reach the Docked App |
| \`nav[].order\` | no | Sort order within the category (lower first); ties fall back to label |
| \`nav[].icon\` | no | Lucide icon name for the sidebar (kebab-case or PascalCase), e.g. \`network\`, \`calculator\`, \`shield\`, \`users\`, \`boxes\`, \`scroll-text\`. Unrecognized names fall back to a generic icon; the category rail uses the first known icon in the category |
| \`routes\` | yes | Paths (relative to the Docked App) the Gateway will proxy, with optional \`methods\`, \`requires\` (a \`/Routes/...\` grant as a single path, typically \`/Routes/{app-id}/...\`), and \`scripts\` flag for API routes. GateDock expands \`{app-id}\` on ingestion and requires the resolved path to sit under \`/Routes/<app-id>/...\` |
| \`health\` | no | Path the Gateway polls for up/down |
| \`permissionsEndpoint\` | no | Where the permission catalog lives. The catalog returns concrete leaf paths only, each as a single \`path\` with no separate \`category\` key and no separate \`app_id\` key (RFC 01 §4). Leaves may include the \`{app-id}\` sentinel |
| \`presetRoles\` | no | Optional preset roles: \`name\`, optional \`label\`, and default \`permissions\` as concrete path strings. Use \`{app-id}\` for instance-scoped paths; omit it for org-wide domain paths (see §6) |
| \`dependencies\` | no | Other Docked Apps this one calls: \`app\` (target instance id), optional \`optional\` (default false), optional \`reason\` (see §5) |
| \`entry\` | \`mounted\` only | URL of the React bundle to load into the Console |
| \`openapi_url\` | no | Optional OpenAPI 3 JSON document URL (absolute or relative to the Docked App base). GateDock fetches it with App Discovery, rewrites \`servers\` to \`/apps/<id>\`, caches it, and serves permission-filtered specs (see §11) |
| \`mcp_url\` | no | Optional Streamable HTTP MCP endpoint (absolute or relative). GateDock fetches \`tools/list\` during discovery refresh, caches tools, and aggregates them under Gateway \`POST /mcp\` with instance-prefixed names and \`/Routes/...\` RBAC (see RFC 04) |

Registration-only fields (set by the admin in GateDock, not advertised by the app): \`instance id\`, \`nav_prefix\`, \`category_override\`.

Validation: unknown fields are ignored (forward compatible); missing required fields or an unknown \`uiMode\` reject the refresh and keep the last good response. The error names the valid modes: \`mounted\`, \`server-rendered\`, and \`api-only\`. Permission strings in \`routes[].requires\`, \`nav[].requiredPermission\`, \`presetRoles[].permissions\`, and catalog \`path\` values may contain the exact sentinel \`{app-id}\`. Any other \`{...}\` token or stray \`{\` / \`}\` rejects the refresh or catalog fetch. After expansion, a \`/Routes/...\` permission declared by the Docked App must resolve under \`/Routes/<app-id>/...\`; a path that would claim another instance's route namespace is rejected.

## 3. Navigation (locked in)

Navigation is contributed by Docked Apps and is **many-to-many**, not one menu per Docked App. Categories (e.g. *Networking*) hold pages and the permission layer decides who sees what. In a typical legacy PHP portal each menu entry is a file in one app; in GateDock the entries can come from different Docked Apps.

**Flat 2-level sidebar: \`Category → Page\`.** Nested sub-menus are powerful but add complexity when designing pages; v0.1 uses the simpler two-level model, which fits the AWS-console idea. Docked Apps own their own internal tabs, sub-views, and dialogs, and browser tabs handle multi-tabbing. \`category\` is just a string, so a future \`"Networking / Wireless"\` convention would be backwards compatible.

How the sidebar is built:

1. Collect every \`nav\` item from every healthy Docked App instance in the inventory.
2. Apply per-instance registration settings: prepend \`nav_prefix\` to labels if set; replace \`category\` with \`category_override\` if set.
3. Group items by \`category\` name. IPAM's \`IP Networks\` and \`MAC Registration Pools\` land under **Networking** next to F5's \`Load Balancers\`.
4. Sort items within a category by \`order\`, then label; categories alphabetically unless an admin order is set.
5. Filter per user: drop each item whose \`requiredPermission\` the user lacks, then drop any category left with no visible items. \`requiredPermission\` is matched after \`{app-id}\` expansion (e.g. declared \`/Routes/{app-id}/LoadBalancers\` on instance \`f5\` becomes \`/Routes/f5/LoadBalancers\`).
6. Each item links to \`/apps/<id>/<path>\`.

Result for a Networking admin (illustrative):

\`\`\`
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
\`\`\`

A user with only \`/Routes/f5/LoadBalancers\` sees **Networking** with just \`Load Balancers\`.

**User-pinned quick-access shortcuts (locked in):** similar to AWS Console favorites. A user can pin any nav item they can see; pins appear in the Console top bar and are stored per user in SQLite, so the feature works across every Docked App. Pins to items the user later loses access to are hidden.

## 4. Routing (locked in)

- Every Docked App is mounted under **\`/apps/<id>/\`** on the GateDock host, where \`<id>\` is the GateDock-owned instance id. Same origin for everything means one TLS cert, one session cookie, no CORS, predictable URLs for scripts and future OpenAPI docs, clean multi-instance isolation, and simple audit attribution.
- \`/apps/<id>/…\` maps to the Docked App's own paths. Scripts and other Docked Apps use the same URLs with a bearer token.
- Only paths listed in \`routes\` are proxied. Anything else returns 404 at the Gateway.
- GateDock is also the **API gateway**: token auth, URL-level permissions, and central audit logging are all in the same front door; no separate gateway is needed.
- URL-level checks use the resolved \`/Routes/<app-id>/...\` grant. A Docked App declares \`requires\` with \`{app-id}\`; GateDock expands it and matches the caller's grants against the resolved path.

## 5. App-to-app dependencies (locked in)

- A Docked App may list \`dependencies\` on other Docked App instance ids.
- GateDock checks each dependency against the inventory and the target's health. The Console's Docked Apps admin view flags a Docked App whose required dependency is **not installed**, **stale**, or **unhealthy**.
- Dependencies are informational for operators: they don't install anything automatically and don't grant permissions. The calling Docked App still needs its own scoped service token and grants on the target (RFC 01 §6).
- A Docked App whose dependency is missing can still be added (shown as a warning), so Docked Apps can be added in any order.

## 6. Preset roles (locked in)

- \`presetRoles\` lets a Docked App ship ready-made roles, e.g. \`Billing_Admin\` with its default permissions.
- Presets are copied into GateDock's DB when the admin accepts them, namespaced by instance id. Admins assign them as-is, add permissions, or clone and customize them (RFC 01 §3).
- Preset \`permissions\` are single path strings. Instance-scoped entries use \`{app-id}\` (always for \`/Routes/...\`, and for domain paths that must stay per-install). Org-wide domain entries omit the sentinel so two apps can share the same grant.
- GateDock expands \`{app-id}\` when the preset is ingested. The accepted role stores resolved paths such as \`/Routes/ipam/Networks\` or \`/Extensions/rc-east/1001\`.
- Docked Apps advertise concrete leaves; an admin may later add IAM-generated wildcard grants such as \`/Routes/ipam/*\` or \`/*\` on the accepted role.

## 7. "Lightly adapted, not rewritten" — the \`server-rendered\` contract

A legacy HTML/PHP/jQuery app keeps its language, framework, pages, and data access. It changes only these things:

1. **Add App Discovery.** One small endpoint returning the JSON above. In PHP this can be a single file. Its \`nav\` lists the app's pages with their categories, so a category-and-page sidebar can be reproduced from what the app advertises.
2. **Stop doing its own login.** When GateDock identity headers are present, skip the app's login/session check and read \`X-GateDock-User\` instead. Keep the old login working only for direct access during transition, or disable it.
3. **Drop its own chrome when docked.** When \`X-GateDock-Embedded: 1\` is present, don't render the app's outer header, nav menu, login box, or footer. Render only the content. Typically one \`if\` around the header/footer includes.

   \`\`\`php
   <?php $gd = ($_SERVER['HTTP_X_GATEDOCK_EMBEDDED'] ?? '') === '1'; ?>
   <?php if (!$gd) include 'header.php'; ?>
   <!-- existing page content unchanged -->
   <?php if (!$gd) include 'footer.php'; ?>
   \`\`\`

4. **Make links and assets resolve under the mount prefix.** Pick one:
   - Add \`<base href="/apps/<id>/">\` and use relative URLs (\`accounts.php\`, \`css/app.css\`).
   - Or prefix root-relative URLs with the mount prefix from a config value.
   - Avoid absolute URLs pointing at the Docked App's own hostname.
5. **Redirects.** Use relative \`Location\` values, or let the Gateway rewrite upstream-host redirects to the mount prefix (Gateway does this by default).
6. **Cookies.** If the app uses its own session cookie for wizard or UI state, set its path to \`/apps/<id>/\`. It is never used for authentication.
7. **AJAX.** jQuery calls to relative URLs keep working because they stay on the GateDock origin and pass through the Gateway.
8. **Fine-grained checks.** If the app needs more than URL-level \`/Routes/...\` enforcement, point its permission checks at GateDock's IAM API (RFC 01 §8). Simple apps need no permission code at all. Grants are not forwarded in headers. The app may query with \`{app-id}\` in the path; GateDock expands it from the calling app's identity.
9. **Optional: publish permissions.** Add \`permissionsEndpoint\` if the app has assignable permissions. Report concrete leaf paths only; use \`{app-id}\` for instance-scoped paths; the IAM Admin UI generates wildcard grants.
10. **IP allowlist (recommended).** Only accept connections from GateDock.

### Rendering in the Console (locked in)

- \`server-rendered\` apps load in a **full-bleed same-origin iframe** inside the Console viewport. Only the legacy app's outer header/nav chrome is hidden when docked.
- This covers full page-reload apps (content included per page) and jQuery/AJAX SPAs with their own in-app tabs, loaded once and updated via AJAX. Both run untouched: PHP/HTML/CSS/jQuery work as-is with **zero style or JS collisions** with the Console's React.
- Same origin means the iframe shares the GateDock session cookie.
- An optional tiny JS snippet can sync the iframe's URL and page title back to the Console.

## 8. \`mounted\` contract (short)

The UI Mode value is \`mounted\` because a mounted app is an ES module loaded with a browser \`import()\` that exports \`mount(el, ctx)\` and \`unmount(el)\`. The earlier name \`federated\` implied Webpack Module Federation, which GateDock does not use.

- \`entry\` points to a JavaScript bundle (ESM) that exports \`mount(element, context)\` and \`unmount(element)\`.
- \`context\` gives the mount prefix, current user identity, and a \`navigate\` helper. It does **not** carry grant lists; a mounted UI that needs permission details asks its backend or the IAM API.
- The bundle is served through \`/apps/<id>/\` so it is same-origin and audited.
- API calls go to \`/apps/<id>/api/...\` through the Gateway with the session cookie.
- No shared runtime or build-time coupling with the Console beyond this small contract. Core Docked Apps additionally share the Console's React singleton through an import map; external mounted apps may bundle their own React.

## 9. \`api-only\`

- No \`nav\`, no UI. Routes are proxied for scripts and other Docked Apps, with token auth and audit at the Gateway.

## 10. Core Docked Apps

IAM Admin, App Inventory, the Audit Log Viewer, and API Docs ship inside the \`gatedock\` binary and use this same App Discovery contract and GateDock REST API, so they appear in navigation and permissions like any other Docked App and can be disabled or replaced (RFC 03 §5). Each Core Docked App advertises \`uiMode: mounted\` and an \`entry\` bundle served by GateDock at \`/apps/<id>/ui/<id>.js\`.

## 11. OpenAPI Docs Orchestration

Docked Apps may advertise \`openapi_url\` (e.g. \`/openapi.json\`) pointing at an **OpenAPI 3 JSON** document. GateDock:

1. Fetches the document during App Discovery refresh (startup, periodic poll, manual Refresh), using the same discovery credential when the URL is on the Docked App host.
2. Rewrites \`servers\` to the Gateway mount \`[{"url":"/apps/<instance-id>"}]\` so paths stay relative to that base. The rewritten document is cached with discovery (last-good kept if a later OpenAPI fetch fails).
3. Serves:
   - \`GET /api/openapi\` — catalog of Docked Apps and operations the signed-in caller may use
   - \`GET /api/openapi/<id>.json\` — the rewritten spec with paths/methods filtered to that caller
4. Filters with the same **\`/Routes/...\`** rules as the Gateway proxy: allow-only, default deny. An operation is shown only when a matching discovery \`routes\` entry exists and the caller's \`/Routes/...\` grants cover \`requires\` after \`{app-id}\` expansion (or the caller has any \`/Routes/<app-id>/...\` grant on the app when \`requires\` is null). Apps with no remaining operations are omitted from the catalog and return 403 for the per-app spec.
5. The Core Docked App **API Docs** lists allowed operations, links to the raw filtered spec, and offers a minimal same-origin "Try it" against \`/apps/<id>/…\` (session cookie). No heavy Swagger UI bundle is embedded.

YAML OpenAPI and OpenAPI 2 are out of scope for this version.

## 12. v0.2 / v0.3 / v0.4 roadmap (deferred)

- **Unified MCP Front Door (\`/mcp\`):** phase 1 shipped — \`POST /mcp\` aggregates native \`mcp_url\` tools with Bearer PAT/service auth, \`/Routes/...\` filter/enforce, and central audit (RFC 04). Still deferred: OpenAPI→tools fallback, MCP OAuth façade, live list-changed.
