# User preferences

GateDock stores per-user JSON preferences in one table, `user_preferences`
(`user_id`, `namespace`, `key`, `value_json`, `updated_at`). Deleting a user
cascades to those rows.

## API

All routes require a signed-in user. Values are isolated per user. Namespace
and key must match `^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`. A value may be at most
32 KiB of JSON. Writes emit a `preferences.update` audit event whose note
includes the namespace and key.

| Method | Path | Result |
|---|---|---|
| `GET` | `/api/me/preferences/<namespace>` | `{ "preferences": [ ... ] }` for that namespace |
| `GET` | `/api/me/preferences/<namespace>/<key>` | one preference, or 404 |
| `PUT` | `/api/me/preferences/<namespace>/<key>` | store the JSON request body as the value |
| `DELETE` | `/api/me/preferences/<namespace>/<key>` | remove the value |

## Namespaces

| Namespace | Owner | Examples |
|---|---|---|
| `console` | GateDock Web Console | `sidebar_collapsed`, `sidebar_width`, `sidebar_menus` |
| `grid` | Shared DataGrid layouts | `iam.principals`, `audit.events` |
| `<app-id>` | That Docked App | any key the app chooses |

`console` and `grid` are reserved for GateDock. A Docked App that wants
per-user prefs through the Gateway uses its own App ID as the namespace. That
is a convention, not a server check: Docked Apps are trusted, and the Gateway
does not reject other namespaces.

## Mounted and server-rendered helpers

Mounted Pages receive `ctx.preferences.get(key)`, `ctx.preferences.set(key, value)`,
and `ctx.preferences.delete(key)`. The helper fills in the calling app's App ID
as the namespace.

Server-rendered Pages that load `/_gatedock/gatedock.js` get the same methods on
`gatedock.preferences`. The helper reads the App ID from the `/apps/<id>/` path.

API-only apps have no browser context, so they do not get this helper. They can
still call `/api/me/preferences/<namespace>/<key>` with the user's session or
token if they need to.

See [windows.md](windows.md) for the rest of the mounted and `gatedock.js`
contract, and the [Docking Protocol](specs/02-app-discovery.md) for the
namespace convention.
