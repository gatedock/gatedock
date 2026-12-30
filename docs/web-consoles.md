# Web Consoles

Web Consoles are admin-configured shells. Docked Apps never declare them. GateDock always ships the built-in embedded Console, stored as id `default` at prefix `/`. Admins can edit that record, remount the built-in Console at another prefix, replace `/` with a custom JS entrypoint, or register extra Consoles such as `/ops` and `/self-serv`.

Custom Mount Paths for Docked Apps are a separate concern and are not part of this guide.

## Configuration

Manage Consoles from **Admin → Web Consoles** (`/apps/inventory/consoles`) or the inventory admin API:

- `GET/POST /apps/inventory/api/consoles`
- `GET/PATCH/DELETE /apps/inventory/api/consoles/{id}`
- `GET /apps/inventory/api/nav-tags` — distinct navigation tags discovered across Docked Apps

Those routes use the same authorization as the other App Inventory admin APIs (`/Routes/inventory/...`). Create, update, and delete write `console.create`, `console.update`, and `console.delete` audit events.

Each Console stores:

| Field | Meaning |
|---|---|
| `id` | Lowercase slug with the same rules as a Docked App id. `default` is reserved for the built-in Console |
| `display_name` | Document title |
| `prefix` | Mount path. `/` or a path such as `/ops` |
| `entrypoint` | Same-origin JS/ESM module. Empty keeps the embedded Console shell |
| `css` | Optional same-origin stylesheet |
| `enabled` | Disabled Consoles are not served |
| `nav_tags` | Optional list of navigation tags. Empty means every Page the user is permitted to see |
| `allow_anonymous` | Default `false`. See below |

The built-in Console cannot be deleted. If no enabled Console claims `/`, GateDock still serves the built-in Console at the site root.

The Web Consoles page lists tags discovered from Docked Apps and still accepts a newly typed tag.

### Prefix rules

Reserved prefixes cannot be used: `/_gatedock`, `/auth`, `/api`, `/apps`, `/.well-known`, `/healthz`, `/login`, `/logged-out`, `/mcp`, `/console`, `/vendor`, `/assets`, `/favicon.svg`, `/gatedock-mark-light.svg`, `/gatedock-mark-dark.svg`.

Prefixes must not overlap. `/ops` and `/ops/night` conflict. `/` is the root Console and can coexist with more specific prefixes.

### Entrypoints

`entrypoint` and `css` must be same-origin relative paths such as `/apps/ops-ui/console.js`. Absolute URLs, protocol-relative URLs, and path traversal are rejected. A typical custom Console loads a module hosted by a Docked App and reached through the Gateway at `/apps/<id>/...`. That module request still goes through Gateway RBAC.

## Bootstrap contract

For a Console with an `entrypoint`, the Gateway serves a minimal HTML page at the prefix and at paths under that prefix:

- `<title>` from `display_name`
- optional `<link rel="stylesheet">` for `css`
- `window.gatedock` with `console`, `prefix`, `display_name`, `allow_anonymous`, and `builtin`
- `<script type="module">` for the entrypoint
- `<div id="root"></div>`

Example injection for the `/ops` Console:

```html
<script>window.gatedock={"console":"ops","prefix":"/ops","display_name":"Ops Console","allow_anonymous":false,"builtin":false};</script>
```

The built-in Console uses the embedded React shell. The Gateway injects the same `window.gatedock` object so that shell can run at `/` or at another prefix.

Console authors read `window.gatedock.console` and `window.gatedock.prefix`. They do not hardcode a Console id. The built-in Console and any custom module then call the existing APIs with that id:

- `/api/console/me?console=<id>`
- `/api/console/nav?console=<id>`
- `/api/console/pins?console=<id>`
- `/api/console?console=<id>`

A missing `console=` query uses `default`. An unknown or disabled id returns `400` with `{"error":"unknown console"}`. Console identification uses only that query parameter.

## Page URLs

Inside a Console mounted at a prefix, Page URLs in the address bar keep that prefix:

- `/` Console: `/apps/<id>/<rest>`
- `/ops` Console: `/ops/apps/<id>/<rest>` such as `/ops/apps/calc/history`

The built-in Console reads `window.gatedock.prefix` for nav links, `history` updates, reload, and back/forward. A document navigation to `<prefix>/apps/<id>/<rest>` serves that Console's HTML. The Console then loads the Page at the canonical `/apps/<id>/<rest>` route. Authorization stays `/Routes/<id>/<rest>`. App API, asset, iframe, and module requests keep using canonical `/apps/<id>/...`.

A copied `/ops/apps/<id>/...` link opens in the `/ops` Console. Login redirects keep the prefixed return path, so sign-in returns to the same Console and Page.

## Nav tags

Docked Apps tag navigation entries in `metadata.json`. See [RFC 02](specs/02-app-discovery.md). A Console with no `nav_tags` shows every Page the user is permitted to see. A Console with `nav_tags` shows only entries that carry at least one listed tag. Untagged entries stay hidden on that Console. RBAC is unchanged: every `/apps/<id>/` request is still authorized against the caller's grants. Sub-menus with no remaining visible children stay hidden.

Example: one Docked App exposes different Pages to an `ops` Console and a `self-serv` Console.

```json
{
  "name": "Service Desk",
  "navigation": [
    { "category": "Work", "label": "Queue", "path": "/queue", "tags": ["ops"] },
    { "category": "Work", "label": "My requests", "path": "/mine", "tags": ["self-serv"] },
    { "category": "Work", "label": "Help", "path": "/help" }
  ]
}
```

```json
{ "id": "ops", "prefix": "/ops", "nav_tags": ["ops"] }
{ "id": "self-serv", "prefix": "/self-serv", "nav_tags": ["self-serv"] }
```

`/ops` shows **Queue**. `/self-serv` shows **My requests**. The built-in Console with no `nav_tags` shows all three Pages the user can see. **Help** is untagged, so the tagged Consoles hide it.

## Anonymous access

`allow_anonymous` is per Console and defaults to `false`.

- **Off:** requesting that Console without a session redirects to login.
- **On:** a visitor without a session lands in that Console. Nav shows only Pages granted to the built-in Anonymous role. If none are granted, the built-in Console shows a landing state with **Sign in**. Deep links to Pages Anonymous cannot see redirect to login and return afterwards.

Anonymous access on one Console does not open another. Direct Docked App routes granted to Anonymous stay reachable without a session either way.
