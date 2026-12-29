# Shared UI (`@gatedock/ui`)

`web/ui` is the shared Web Console component package. It is **not** published to npm. The Gateway embeds two artifacts in the single binary:

| URL | Purpose |
|---|---|
| `/console/ui/v1/gatedock-ui.js` | Versioned ESM runtime. `v1` is a compatibility promise; breaking changes go to `v2`. |
| `/console/ui/gatedock-ui-<version>.tgz` | Package tarball for `npm install <url>` (types or a local bundle). |

React and react-dom stay external. The Console import map already supplies one React copy to mounted Docked Apps; `@gatedock/ui` uses that same map.

## DataGrid

Core Docked Apps use `DataGrid` for IAM, App Inventory, and Audit Log lists. Declare features on the grid; users do not get a row-height toggle.

| Prop | Default | Meaning |
|---|---|---|
| `gridId` | required | Stable layout key such as `iam.users` or `audit.events`. Saved per signed-in user. |
| `density` | `comfortable` | `compact` or `comfortable`. Set by the declaration. |
| `exportCsv` | off | `true` or `{ filename?, url? }`. The Export CSV button appears only when this is set. Client grids export visible columns in the current order, sort, and filter. Server grids pass `url` for a streaming download. |
| `features.columnChooser` | `true` | Show or hide columns. |
| `features.resize` | `true` | Resize columns. |
| `features.reorder` | `true` | Drag headers to reorder. |
| `features.pinning` | `true` | Pin columns left or right. |
| `features.filters` | `true` | Per-column filters. |
| `features.virtualize` | `true` | Virtualize long lists. |
| `features.sorting` | `true` | Click a header to sort. |
| `mode` | `client` | `client` for small lists; `server` for Audit Log paging, sort, and filter. |

**Reset columns** restores the declared visibility, order, widths, and pinning. Layouts save through `GET/PUT /api/me/prefs/{key}` after a debounce. `localStorage` is only a cache.

The Audit Log grid uses `density="compact"` and server CSV export at `/apps/audit/api/events.csv`. That export uses the same permission check as the audit read API and is itself audited.

## Mounted Docked Apps

Mark `@gatedock/ui` external, the same way React is shared with the Console:

```js
external: [
  "react",
  "react-dom",
  "react-dom/client",
  "react/jsx-runtime",
  "react/jsx-dev-runtime",
  "@gatedock/ui",
]
```

Install the tarball when the app needs types or wants to bundle the package itself:

```bash
npm install https://gatedock.example/console/ui/gatedock-ui-0.1.0.tgz
```
