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
| `exportCsv` | off | `true` or `{ filename?, url? }`. **Export CSV** appears in the grid actions menu only when this is set. Client grids export visible columns in the current order, sort, and filter. Server grids pass `url` for a streaming download and include every declared column, including columns hidden in the grid. |
| `features.columnChooser` | `true` | Show or hide columns. |
| `features.resize` | `true` | Resize columns. |
| `features.reorder` | `true` | Drag headers to reorder. |
| `features.filters` | `true` | Per-column filters. The filter row starts hidden. |
| `features.virtualize` | `true` | Virtualize long lists. |
| `features.sorting` | `true` | Click a header to sort. |
| `mode` | `client` | `client` for small lists; `server` for Audit Log sort, filter, and infinite scroll. |
| `maxHeight` | `70vh` | Scrollport height. The header and visible filter row stay frozen inside it. |
| `batchSize` | `200` | Server-mode batch size. The app fetches; the grid calls `onLoadMore`. |
| `toolbar` | | Extra controls in the grid header. Audit Log puts Refresh and Auto refresh here. |

Each column declares `id`, `header`, and `value`. `value` is a field name or a function returning `string | number | boolean | Date | null`. Sorting, filtering, and CSV always use `value`. Numbers and Dates stay typed so they sort correctly. Dates display and export as ISO. `null` shows as empty. When `cell` is omitted, the grid renders `value` as text. `sortable` and `filterable` default to true; turning the matching grid-level `features` flag off wins. `width` is the default column width. `hidden` only sets the default visibility; the user can show the column from Columns, and saved prefs override it.

`filter` defaults to a text contains match. Pass `{ type: "select", options? }` for an exact-match dropdown whose first choice is **Any**. Client grids derive distinct sorted options when `options` is omitted. Server grids must pass explicit `options` or `loadOptions`. `loadOptions` may return options or a Promise of options, and the grid reloads them when `optionsKey` changes. Parent-supplied `options` can also change over time. Pass `{ type: "date", presets?, range?, default? }` for a date dropdown. The default presets are Last 5m, Last 15m, Last 1h, Last 24h, Last 7d, and All. The last choice is **Select Date Range…**, which opens a dialog with Start and End. After Apply, the select shows a compact range such as `Dec 29 14:00 – 15:30`. Client grids match the column Date. Server grids pass `since` and `until` on `onChange` and recompute relative windows on each query. Text, select, and date filters can set `default`. That value is applied initially and restored when the filter row is hidden. While the filter row is hidden, a non-All date filter shows a small header indicator such as `Last 15m`.

Column visibility, **Show filters** / **Hide filters**, **Reset columns**, and **Export CSV** live in a menu that opens by right-clicking the column header row. Header cells stay focusable. **Shift+F10** or the **ContextMenu** key on a focused header cell opens the same menu at that cell. Focus moves into the menu and returns to the cell when the menu closes. A long-press of about 500 ms on a header cell opens the menu on touch devices. The header row uses `aria-haspopup="menu"` and is described by visually hidden text, “Press Shift+F10 for table options”. Header cells use the tooltip “Right-click for table options”. **Columns** opens a wrapping group of chips. Each chip is a toggle: a visible column uses the Console accent and a check mark; a hidden column is muted grey. At least one column stays visible. **Show filters** appears only when `features.filters` is on. Hiding the filter row restores filter defaults. `filtersVisible` is saved with the rest of the layout. Items for features that are turned off are omitted; if no items remain, the header menu is disabled. **Reset columns** restores the declared visibility, order, and widths. Layouts save through `GET/PUT /api/me/preferences/grid/{gridId}` after a debounce. `localStorage` is only a cache. Older saved pinning keys are ignored.

When filters match no rows, the grid keeps its header and filter row and shows **No matching rows**. Users can edit the filter inputs to change or clear the filters. The header menu stays available.

Server mode loads the next batch when the user scrolls within about one viewport of the end. Pass `{ sorting, filters, hasMore, loading, error, total?, totalCapped?, onChange, onLoadMore, onRetry? }`. `onChange` fires when sort or filters change and should reset to the first batch. The grid shows **Loading more…**, **End of results**, and an error row with **Retry**. It also shows **Showing 1,200**, plus **of N** or **of 10,000+** when the server returns a cheap or capped total. Client mode still loads every row, virtualizes, and does not page.

The Audit Log grid uses `density="compact"` and server CSV export at `/apps/audit/api/events.csv`. `GET /apps/audit/api/events` returns `{ events, next_cursor, total, total_capped }`. Pass `cursor` with the same filter and sort params to fetch the next keyset batch. Per-column filters are sent to the server so they search every matching event. Default visible columns start with Time, then Channel, Principal Type, Principal, and IP. Principal Type shows a type badge. Token, On behalf of, and Type start hidden and can be shown from Columns. Principal and IP use text filters. Principal Type, Channel, Outcome, App, Method, and Status use select filters. Method options load from `GET /apps/audit/api/events/facets?field=method` and refresh when the time filter changes. Status options are 2xx, 3xx, 4xx, and 5xx. Time uses the date filter and defaults to the last 15 minutes. The toolbar has a **Refresh** button and an **Auto refresh** switch. That export uses the same permission check as the audit read API and is itself audited. CSV still streams every matching row, including hidden columns, with headers such as Principal, IP, Token, and On behalf of.

## Badge

`Badge` is a compact pill with a small font, rounded corners, a tinted background, and a stronger text color. Tones are `success`, `danger`, `warning`, `info`, and `neutral`. The success tone matches the GET method badge on gatedock.org, using Console colors.

```tsx
import { Badge } from "@gatedock/ui";

<Badge tone="success">allow</Badge>
```

Keep the column `value` as the raw field so sort, filter, and CSV stay plain. Render the badge from `cell`. Audit Log Outcome uses success for `allow`, danger for `deny`, and warning for `error`. Status uses a badge of the HTTP code: 2xx success, 3xx info, 4xx warning, 5xx danger. Method uses the same pill, with GET as success. IAM role Kind, Directory Enabled, and App Inventory Health use the same component. A disabled Docked App shows a neutral `disabled` Health badge instead of `healthy` or `down`.

`TokenShownOnce` is the highlighted panel used after Account Settings, service account, and app token create. It shows the raw token in a monospace read-only field, a **Copy token** icon button, and the line "Copy this token now. You won't be able to see it again."

`TokenListCard` is the compact two-row card used in Account Settings, principal Tokens dialogs, and All tokens. `TokenList` renders that card list with icon buttons: Pencil for **Edit scopes** on an active user PAT, Ban for **Revoke token** while the token is active, and a red Trash2 for **Delete token**. Revoke opens the shared confirm dialog titled "Revoke token?" with the body "<token name> stops working immediately. This can't be undone." and Revoke and Cancel buttons. Delete asks the same confirmation on every page and can remove an active token. Pass `showPrincipal` on All tokens so the card shows the principal type and name. Account Settings and principal Tokens dialogs leave `showPrincipal` off. Pass `scopes` on a user PAT card to show the selected scope paths as small monospace chips below the dates. A scope with `covered: false` uses a red chip and the tooltip "You no longer have this permission, so this scope has no effect." `TokenList` also renders the section heading and, when create is allowed, a small Plus icon button at the right end of that heading. The button's accessible name and tooltip are **Create token**. `TokenCreate` is the shared create-token component. It includes the form and the shown-once result panel. **Name** and **Description** sit on one row, with Name at 30% width and Description at 70%, each with a small bold label above its input, and they stack on narrow screens. The form includes the **Expires in** select. The `kind` prop is the only difference between call sites: `user` shows the personal access token scopes selector, which opens `ManageGrantsDialog` in scopes mode, and `service_account` or `app` shows "This token always has the same permissions as this service account." or "This token always has the same permissions as this app." `ManageGrantsDialog` is the shared IAM grants dialog. Pass `mode="scopes"` to edit PAT scopes. In that mode the Add dropdown offers only permissions covered by the current user's live effective grants, with wildcards honored. A scope the API marks `covered: false` is a red row with the note "You no longer have this permission, so this scope has no effect." The user can remove it, and it is not offered again in the Add dropdown. Grants mode keeps the existing IAM grant admin behavior. `TokenButton` is the shared token text button. `formatRelativeTime` and `RelativeTime` render token dates as phrases such as **just now**, **30 days ago**, and **in 6 months**, with the exact local timestamp in `title`.

`IconButton` is the shared square action button. Its `label` is the accessible name and the tooltip. Row actions use Lucide icons. App Inventory row actions are equal-size icon buttons: **View metadata**, **Refresh metadata**, **Edit Docked App**, and **Remove Docked App**. **View metadata** opens a dialog with the last stored metadata document as pretty-printed JSON, plus the Metadata URL, last fetch time, and ETag when one was stored. Core Docked Apps show **Built-In** as the Metadata URL. For those apps the preview and **Copy** rewrite internal module origins to a stable `core://` URL (for example `core://apidocs/entry.tsx`) so the dialog does not show the Vite HMR origin or the embedded `/ui/<id>.js` path. Discovery and serving still use the real URLs. Regular Docked Apps are shown unchanged. **Copy** copies the JSON. **Refresh** re-fetches and updates the dialog in place, including a fetch or validation error. **Add Docked App** and the per-row **Edit Docked App** icon open the same style of dialog used for Web Consoles. **General** holds App ID, Base URL, and Enabled. **Advanced** holds Metadata URL and **Nav Link Label Override**. Enter saves only when the form is valid. Esc and Cancel close the dialog. Saving a new enabled Docked App, or enabling one, that provides a capability type another enabled app already provides opens a confirmation that names each overlapping type and the apps that already provide it. Cancel docks or enables nothing. Confirm goes ahead.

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
