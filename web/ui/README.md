# @gatedock/ui

Shared Web Console UI components. `DataGrid` is a headless TanStack Table + Virtual grid styled with the Console's plain CSS. `Badge` is the shared status pill. `IconButton` is a square icon button whose `label` is both the accessible name and the tooltip. Dialog headers use an icon-only Close control with the Lucide `X` mark, `aria-label="Close"`, and a Close tooltip. `TokenShownOnce` is the highlighted panel that shows a newly minted token once, with a monospace read-only field and a **Copy token** button. `TokenListCard` is the compact two-row token card. `TokenList` renders that card list with icon buttons for Edit scopes, Revoke token, and Delete token, and the shared delete confirmation. Revoke opens the shared confirm dialog before the token is revoked. `canRevoke` and `canDelete` gate those two buttons separately. Pass `heading` to show the section title, and `canCreate` with `onCreate` to put a Plus icon button at the right end of that heading. The button's accessible name and tooltip are **Create token**. `showPrincipal` adds the principal type and name. `scopes` shows a user PAT's selected scope paths as small monospace chips. `TokenCreate` is the shared create-token component: form with the **Expires in** select, and the shown-once result panel. `kind="user"` shows the scopes selector. `kind="service_account"` or `kind="app"` shows the inherit-permissions line. `TokenButton` is the shared token text button. `formatRelativeTime` formats timestamps with `Intl.RelativeTimeFormat`.

Row actions use `IconButton` with [Lucide](https://lucide.dev/icons/) icons. Import each icon by name from `lucide-react` so the bundle keeps only the icons it uses. React stays on the Console import map; Lucide must use that same React copy.

```tsx
import { IconButton } from "@gatedock/ui";
import { Pencil } from "lucide-react";

<IconButton label="Edit Docked App">
  <Pencil size={16} aria-hidden="true" />
</IconButton>
```

Dev servers resolve the `development` and `source` export conditions to `src/index.ts`, so Console Vite and Core Docked Apps Vite do not need a prebuilt `dist`. Production builds use `dist/gatedock-ui.js`.

This package is **not** published to npm. The Gateway serves:

- Runtime ESM: `/console/ui/v1/gatedock-ui.js` (`v1` is the compatibility line; breaking changes go to `v2`)
- Package tarball: `/console/ui/gatedock-ui-<version>.tgz`

React and react-dom stay external, using the same Console import map that mounted Docked Apps already use.

## DataGrid props

| Prop | Default | Meaning |
|---|---|---|
| `gridId` | required | Stable layout key, e.g. `iam.users`. Saved per signed-in user. |
| `columns` | required | `{ id, header, value, cell?, width?, sortable?, filterable?, hidden?, filter? }` |
| `rows` | required | Loaded rows. Server mode appends batches; client mode passes the full list. |
| `rowKey` | required | Stable row id. |
| `onRowClick` | | Row click handler. Clicks on buttons and inputs are ignored. |
| `selectable` | `false` | Checkbox column. Header checkbox selects or clears the currently visible rows. |
| `selectedIds` | | Controlled selected `rowKey` values. Selection survives filter changes. |
| `onSelectedIdsChange` | | Receives the next selected ids. |
| `rowClassName` | | Extra `<tr>` class, e.g. `gd-selected`. |
| `density` | `comfortable` | `compact` or `comfortable`. Set by the grid declaration; users cannot toggle it. |
| `exportCsv` | off | `true` or `{ filename?, url? }`. Adds **Export CSV** to the grid actions menu only when set. Client grids export visible columns in the current order, sort, and filter. Server grids with `url` download from that streaming endpoint and include every declared column, including hidden ones. |
| `features.columnChooser` | `true` | Show/hide columns. |
| `features.resize` | `true` | Drag column edges to resize. |
| `features.reorder` | `true` | Drag headers to reorder. |
| `features.filters` | `true` | Per-column filter inputs. Hidden until **Show filters**. |
| `features.virtualize` | `true` | Virtualize long lists. |
| `features.sorting` | `true` | Click a header to sort. |
| `mode` | `client` | `client` sorts and filters in the browser. `server` sorts, filters, and infinite-scrolls through `server`. |
| `server` | | `{ sorting, filters, hasMore, loading, error?, total?, totalCapped?, onChange, onLoadMore, onRetry? }` |
| `batchSize` | `200` | Documented server batch size. The app fetches; the grid calls `onLoadMore`. |
| `maxHeight` | `70vh` | Scrollport height with a frozen header and filter row. |
| `toolbar` | | Extra controls in the grid header, such as Refresh. |

Each column needs `id`, `header`, and `value`. `value` is a field name or a function that returns `string | number | boolean | Date | null`. Sorting, filtering, and CSV always use `value`, so numbers and Dates keep their types. Dates display and export as ISO. `null` shows as empty. Omit `cell` to render `value` as text. `sortable` and `filterable` default to true; a grid-level `features` flag that is off wins. `width` sets the default column width. `hidden` hides the column by default; the user can show it from Columns, and saved prefs override that default. `filter: { type: "select", options? }` uses an exact-match dropdown with **Any** as the first choice. `filter: { type: "date", presets?, range?, default? }` uses date presets and an optional **Select Date Range…** dialog. Filters can set `default`. Hiding the filter row restores those defaults.

Column visibility, **Show filters** / **Hide filters**, **Reset columns**, and **Export CSV** open from a right-click on the column header row. Header cells stay focusable. Shift+F10 or the ContextMenu key on a focused header cell opens the same menu; focus moves into the menu and returns to the cell on close. A long-press of about 500 ms opens it on touch. The header row has `aria-haspopup="menu"` and visually hidden shortcut text. **Columns** shows each column as a toggle chip. Visible chips use the Console accent and a check mark; hidden chips are muted grey. The last visible column cannot be hidden. Arrow keys move through the menu, Space or Enter toggles a chip, and Esc closes it and returns focus to the header cell. It closes on outside click and stays inside the viewport. Items for disabled features are hidden; if none remain, the header menu is omitted.

Layouts (visibility, widths, order, sort, filter-row visibility) save to `PUT /api/me/preferences/grid/{gridId}` after a short debounce. `localStorage` is only a cache. Older saved pinning keys are ignored. **Reset columns** restores the declared defaults.

When no rows match, the header and filter row stay visible. The body shows **No matching rows**. Users can edit the filter inputs to change or clear the filters.

Server-mode authors load the first batch themselves, then append when `onLoadMore` fires. Reset the list in `onChange`. Show `loading` and `error` from the fetch; `onRetry` reloads the failed batch.

## Badge

```tsx
import { Badge } from "@gatedock/ui";

<Badge tone="success">GET</Badge>
```

Tones: `success`, `danger`, `warning`, `info`, `neutral`. Use `cell` for the badge and keep `value` as the raw field.

## Use from a mounted Docked App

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

The Console import map resolves `@gatedock/ui` to `/console/ui/v1/gatedock-ui.js`.

Install the tarball when you need types or a local bundle:

```bash
npm install https://<gatedock-host>/console/ui/gatedock-ui-0.1.0.tgz
```
