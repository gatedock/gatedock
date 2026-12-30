# Web Consoles

Web Consoles are admin-configured shells. Docked Apps never declare them. GateDock always ships the built-in embedded Console, stored as id `default` at prefix `/`. Admins can edit that record, remount the built-in Console at another prefix, replace `/` with a custom JS entrypoint, or register extra Consoles such as `/ops` and `/self-serv`.

A Console Default Docked App (`fallback_app`) covers the main custom-mount-path use case for legacy URLs. Prefix stripping and a general Mount Path rewrite remain separate.

## Configuration

Manage Consoles from **Admin → Web Consoles** (`/apps/inventory/consoles`). Add and Edit open a dialog with Basics, Custom Implementation, Navigation Tags, and Navigation & legacy. The same records are available on the inventory admin API:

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
| `entrypoint` | Script Module in the admin dialog. JS module served through GateDock. Empty uses the built-in Console. Placeholder `/apps/my-console/console.js` |
| `css` | Stylesheet in the admin dialog. Optional stylesheet served through GateDock, loaded before the script module. Placeholder `/apps/my-console/theme.css` |
| `enabled` | Disabled Consoles are not served |
| `nav_tags_include` | Optional include list. Empty shows every permitted Page. Non-empty shows only entries that carry at least one listed tag |
| `nav_tags_exclude` | Optional exclude list. Hides entries that carry any listed tag. Exclude wins over include. A tag cannot be in both lists |
| `allow_anonymous` | Default `false`. See below |
| `fallback_app` | Default Docked App in the admin dialog. Optional Docked App id that serves any path under this Console's prefix that isn't a Console page |
| `raw_paths` | Direct Paths in the admin dialog. Optional path patterns served directly by the Default Docked App, without the Console frame. Sign-in, permissions, and audit still apply |

The built-in Console cannot be deleted. If no enabled Console claims `/`, GateDock still serves the built-in Console at the site root.

The Web Consoles page lists tags discovered from Docked Apps and still accepts a newly typed tag.

### Prefix rules

Reserved prefixes cannot be used: `/_gatedock`, `/auth`, `/api`, `/apps`, `/.well-known`, `/healthz`, `/login`, `/logged-out`, `/mcp`, `/console`, `/vendor`, `/assets`, `/favicon.svg`, `/gatedock-mark-light.svg`, `/gatedock-mark-dark.svg`.

Prefixes must not overlap. `/ops` and `/ops/night` conflict. `/` is the root Console and can coexist with more specific prefixes.

### Script Module and Stylesheet

`entrypoint` (Script Module) and `css` (Stylesheet) must be paths served by GateDock, like `/apps/my-console/console.js` and `/apps/my-console/theme.css`. Absolute URLs, protocol-relative URLs, and path traversal are rejected. A typical custom Console loads a module hosted by a Docked App and reached through the Gateway at `/apps/<id>/...`. That module request still goes through Gateway RBAC. The optional stylesheet is loaded before the script module.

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

## Legacy apps: Default Docked App

A Console can name a Default Docked App with `fallback_app`. That setting is for apps that still emit their own absolute paths, such as `/self-serv/other.php` and `/self-serv/images/logo.png`. The admin dialog labels this field **Default Docked App**: the Docked App that serves any path under this Console's prefix that isn't a Console page.

Under a Console prefix, a request is handled for the Default Docked App when all of these are true:

- `fallback_app` is set
- the path is under the Console prefix
- the path is not the Console bootstrap (`/self-serv` or `/self-serv/`)
- the path is not `<prefix>/apps/...`

The Gateway proxies the request to the Default Docked App with the full path intact. It does not strip the Console prefix. `/self-serv/other.php` is forwarded upstream as `/self-serv/other.php`. If the Docked App base URL includes a path such as `https://legacy.example.com/selfserv`, that base path is prepended, so the upstream request is `/selfserv/self-serv/other.php`. Authorization uses `/Routes/<fallback-app-id>/<path relative to the prefix>`, so that request is checked against `/Routes/<fallback-app-id>/other.php`. Audit records the Gateway-visible Console path. Identity headers, the assertion, and the usual proxy behavior apply. Same-host `Location` and `Set-Cookie` `Path` values have the base path stripped and stay under the Console prefix.

The built-in Console shows a Default Docked App page in a server-rendered iframe whose `src` is the same URL as the address bar. Custom Console modules should do the same.

### Chrome versus raw content

The Gateway uses the browser's fetch metadata to choose Console chrome or the raw proxied response:

| Request | Result |
|---|---|
| `GET` or `HEAD` with `Sec-Fetch-Dest: document` | Console chrome. The iframe loads the same URL |
| `Sec-Fetch-Dest: iframe` or `frame` | Raw proxied response. Links and redirects inside the frame stay in the frame |
| Any other dest, including `image`, `style`, `script`, or an empty dest from `fetch`/XHR | Raw |
| No `Sec-Fetch-Dest` header (`curl`, scripts, older browsers) | Raw |
| Top-level `POST` or another non-GET document request | Raw |
| Top-level `GET` for an obvious non-HTML extension | Raw |
| Path matches a Direct Paths (`raw_paths`) pattern | Raw |

Non-HTML extensions live in one Gateway list: `.pdf`, `.csv`, `.zip`, `.xlsx`, `.xls`, `.docx`, `.doc`, `.pptx`, `.ppt`, `.png`, `.jpg`, `.jpeg`, `.gif`, `.svg`, `.ico`, `.webp`, `.bmp`, `.css`, `.js`, `.mjs`, `.map`, `.json`, `.xml`, `.txt`, `.md`, `.woff`, `.woff2`, `.ttf`, `.eot`, `.otf`, `.mp3`, `.mp4`, `.webm`, `.wasm`.

Direct Paths (`raw_paths`) are served directly by the Default Docked App, without the Console frame. Sign-in, permissions, and audit still apply. Patterns match the full request path or the path relative to the prefix. A pattern may be an exact path, a `path.Match` glob such as `/download/*` or `*.csv`, or a prefix ending in `/*`.

The address bar stays on `/self-serv/other.php`, so reload and bookmarks reopen the same Console page. With no `fallback_app`, unknown paths under the prefix still serve the Console as before.

Anonymous visitors follow the Console `allow_anonymous` setting for chrome. Direct Paths and other raw Default Docked App requests follow that app's Anonymous grants, the same way direct Docked App routes do.

A copied `/self-serv/other.php` link opens that Console. Login redirects keep the return path.

This covers the main custom-mount-path use case: a legacy app can keep its public URLs under a Console prefix. Prefix stripping and a general Mount Path rewrite remain separate.

## Navigation tags

Docked Apps tag navigation entries in `metadata.json`. See [RFC 02](specs/02-app-discovery.md). `nav_tags_include` empty shows every Page the user is permitted to see. A non-empty include list shows only entries that carry at least one included tag; untagged entries stay hidden. `nav_tags_exclude` then removes any entry that carries any excluded tag, and exclude wins when a tag is listed in both filters. The same rules apply to nested sub-menu entries. Sub-menus with no remaining visible children stay hidden. RBAC is unchanged: every `/apps/<id>/` request is still authorized against the caller's grants.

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
{ "id": "ops", "prefix": "/ops", "nav_tags_include": ["ops"] }
{ "id": "self-serv", "prefix": "/self-serv", "nav_tags_include": ["self-serv"], "nav_tags_exclude": ["ops"] }
```

`/ops` shows **Queue**. `/self-serv` shows **My requests**. The built-in Console with empty include and exclude lists shows all three Pages the user can see. **Help** is untagged, so an include list hides it. A tag cannot appear in both lists.

## Anonymous access

`allow_anonymous` is per Console and defaults to `false`.

- **Off:** requesting that Console without a session redirects to login.
- **On:** a visitor without a session lands in that Console. Nav shows only Pages granted to the built-in Anonymous role. If none are granted, the built-in Console shows a landing state with **Sign in**. Deep links to Pages Anonymous cannot see redirect to login and return afterwards.

Anonymous access on one Console does not open another. Direct Docked App routes granted to Anonymous stay reachable without a session either way.
