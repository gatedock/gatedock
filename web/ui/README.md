# @gatedock/ui

Shared Web Console UI components. The first component is `DataGrid`, a headless TanStack Table + Virtual grid styled with the Console's plain CSS.

This package is **not** published to npm. The Gateway serves:

- Runtime ESM: `/console/ui/v1/gatedock-ui.js` (`v1` is the compatibility line; breaking changes go to `v2`)
- Package tarball: `/console/ui/gatedock-ui-<version>.tgz`

React and react-dom stay external, using the same Console import map that mounted Docked Apps already use.

## DataGrid props

| Prop | Default | Meaning |
|---|---|---|
| `gridId` | required | Stable layout key, e.g. `iam.users`. Saved per signed-in user. |
| `columns` | required | `{ id, header, value, cell?, width?, sortable?, filterable?, hidden? }` |
| `rows` | required | Current page (server mode) or the full list (client mode). |
| `rowKey` | required | Stable row id. |
| `onRowClick` | | Row click handler. Clicks on buttons and inputs are ignored. |
| `rowClassName` | | Extra `<tr>` class, e.g. `gd-selected`. |
| `density` | `comfortable` | `compact` or `comfortable`. Set by the grid declaration; users cannot toggle it. |
| `exportCsv` | off | `true` or `{ filename?, url? }`. Adds **Export CSV** to the grid actions menu only when set. Client grids export visible columns in the current order, sort, and filter. Server grids with `url` download from that streaming endpoint. |
| `features.columnChooser` | `true` | Show/hide columns. |
| `features.resize` | `true` | Drag column edges to resize. |
| `features.reorder` | `true` | Drag headers to reorder. |
| `features.pinning` | `true` | Pin columns left or right from the column chooser. |
| `features.filters` | `true` | Per-column filter inputs. |
| `features.virtualize` | `true` | Virtualize long lists. |
| `features.sorting` | `true` | Click a header to sort. |
| `mode` | `client` | `client` sorts and filters in the browser. `server` pages, sorts, and filters through `server`. |
| `server` | | `{ total, pageIndex, pageSize, sorting, filters, onChange }` for server mode. |
| `toolbar` | | Extra controls in the grid header, such as a time-range picker. |

Each column needs `id`, `header`, and `value`. `value` is a field name or a function that returns `string | number | boolean | Date | null`. Sorting, filtering, and CSV always use `value`, so numbers and Dates keep their types. Dates display and export as ISO. `null` shows as empty. Omit `cell` to render `value` as text. `sortable` and `filterable` default to true; a grid-level `features` flag that is off wins. `width` sets the default column width. `hidden` hides the column by default; the user can show it from Columns, and saved prefs override that default.

Column visibility, **Reset columns**, and **Export CSV** are in a **⋯** menu at the top-right of the grid header. Right-click the column header row to open the same menu. The menu is keyboard accessible: Enter or Space opens it, arrow keys move, and Esc closes it. It closes on outside click and stays inside the viewport. Items for disabled features are hidden; if none remain, the **⋯** button is omitted.

Layouts (visibility, widths, order, pinning, sort, page size) save to `PUT /api/me/prefs/{gridId}` after a short debounce. `localStorage` is only a cache. **Reset columns** restores the declared defaults.

When no rows match, the header and filter row stay visible. The body shows **No matching rows**. Users can edit the filter inputs to change or clear the filters.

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
