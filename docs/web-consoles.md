# Web Consoles

Web Consoles are admin-configured shells. Docked Apps never declare them. GateDock always ships the built-in embedded Console, stored as id `default` at prefix `/`. Admins can edit that record, remount the built-in Console at another prefix, replace `/` with a custom JS entrypoint, or register extra Consoles such as `/ops` and `/selfserv`.

Custom Mount Paths for Docked Apps are a separate concern and are not part of this guide.

## Configuration

Manage Consoles from **Admin → Web Consoles** (`/apps/inventory/consoles`) or the inventory admin API:

- `GET/POST /apps/inventory/api/consoles`
- `GET/PATCH/DELETE /apps/inventory/api/consoles/{id}`

Those routes use the same authorization as the other App Inventory admin APIs (`/Routes/inventory/...`). Create, update, and delete write `console.create`, `console.update`, and `console.delete` audit events.

Each Console stores:

| Field | Meaning |
|---|---|
| `id` | Stable id. `default` is reserved for the built-in Console |
| `display_name` | Document title |
| `prefix` | Mount path. `/` or a path such as `/ops` |
| `entrypoint` | Same-origin JS/ESM module. Empty on the built-in Console keeps the embedded shell |
| `css` | Optional same-origin stylesheet |
| `enabled` | Disabled Consoles are not served |
| `nav_app_ids` | Optional allowlist of Docked App ids shown in that Console's nav |
| `allow_anonymous` | Default `false`. See below |

The built-in Console cannot be deleted. If no enabled Console claims `/`, GateDock still serves the built-in Console at the site root.

### Prefix rules

Reserved prefixes cannot be used: `/_gatedock`, `/auth`, `/api`, `/apps`, `/.well-known`, `/healthz`, `/login`, `/logged-out`, `/mcp`, `/console`, `/vendor`, `/assets`, `/favicon.svg`, `/gatedock-mark-light.svg`, `/gatedock-mark-dark.svg`.

Prefixes must not overlap. `/ops` and `/ops/night` conflict. `/` is the root Console and can coexist with more specific prefixes.

### Entrypoints

`entrypoint` and `css` must be same-origin relative paths such as `/apps/ops-ui/console.js`. Absolute URLs, protocol-relative URLs, and path traversal are rejected. A typical custom Console loads a module hosted by a Docked App and reached through the Gateway at `/apps/<id>/...`. That module request still goes through Gateway RBAC.

## Bootstrap contract

For a Console with an `entrypoint`, the Gateway serves a minimal HTML page at the prefix and at paths under that prefix:

- `<title>` from `display_name`
- optional `<link rel="stylesheet">` for `css`
- `window.__GATEDOCK_CONSOLE__` with `id`, `prefix`, `display_name`, `allow_anonymous`, `nav_app_ids`, and `builtin`
- `<script type="module">` for the entrypoint
- `<div id="root"></div>`

The built-in Console uses the embedded React shell. The Gateway injects the same `window.__GATEDOCK_CONSOLE__` object so that shell can run at `/` or at another prefix.

The Console talks to the existing APIs: `/api/console/me`, `/api/console/nav`, `/api/console/pins`, `/api/console`, and the rest of `/api/me`. Pass the Console id as `?console=<id>` or the `X-GateDock-Console` header so nav scoping and `allow_anonymous` resolve to the right Console. If neither is sent, the Gateway uses the Console mounted at `/`.

## Nav scoping

`nav_app_ids` only filters `/api/console/nav`. An empty list means no extra filter. RBAC is unchanged: every `/apps/<id>/` request is still authorized against the caller's grants. A Console can hide an app from its sidebar while a user who knows the URL can still open a Page they are allowed to see.

## Anonymous access

`allow_anonymous` is per Console and defaults to `false`.

- **Off:** requesting that Console without a session redirects to login.
- **On:** a visitor without a session lands in that Console. Nav shows only Pages granted to the built-in Anonymous role. If none are granted, the built-in Console shows a landing state with **Sign in**. Deep links to Pages Anonymous cannot see redirect to login and return afterwards.

Anonymous access on one Console does not open another. Direct Docked App routes granted to Anonymous stay reachable without a session either way.
