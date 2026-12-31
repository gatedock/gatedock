# Console Page windows (`openWindow`)

The Web Console owns one dialog and windowing system. Docked Apps only request
Pages; the Console hosts them as a **modal overlay** or a **floating window**.
Apps that never call the API never see windows.

Every window is an ordinary Page request through the Gateway (`/apps/<id>/...`),
so SSO, RBAC, and audit logging already apply. A denied route shows the Gateway
403 response inside the window. The main Page stays URL-addressable. Window
layout is not persisted: a reload restores the main Page only.

IAM Admin uses this overlay for Explore Permissions: each catalog row calls
`ctx.openWindow("/apps/iam/permissions?path=…", { modal: true })` so the
principals Page can also pop out or be opened as a deep link.

## Resolve and render

Given a route such as `/apps/<id>/records/123`, the Console looks up that app's
nav metadata and reuses the same Page renderer as the main content area:

- **`mounted`**: load the Page's ESM module (`scriptModule`, or `defaultScriptModule` when the Page omits it) into the window container and pass
  `ctx`. The same module may be mounted more than once at the same time (main
  Page plus one or more windows). Keep state on the mount element, avoid global
  singletons, and clean up in `unmount()`.
- **`server-rendered`**: point a same-origin iframe at the path through the
  Gateway (`embedded=1`).

If the current user cannot see the app in nav (for example a 403), the Console
still opens the route in an iframe so the Gateway denial is visible in the
window.

## Mounted apps

The Console adds these methods to the existing mount `context`:

```ts
ctx.openWindow(path, { size, modal }): Promise<{ changed: boolean }>
ctx.closeWindow({ changed })
ctx.setDirty(dirty?)
ctx.setTitle(title)
ctx.preferences.get(key)
ctx.preferences.set(key, value)
ctx.preferences.delete(key)
```

- `path` is a same-origin GateDock route, usually `/apps/<id>/...`.
- `size` is `small`, `medium` (default), `large`, or `full`.
- `modal: true` opens an overlay with a backdrop and focus trap. Esc and the
  browser Back button close it.
- The default is a floating, draggable, non-modal window. Click a window to
  bring it to the front. Esc closes the top window.
- Opening the same route again focuses the existing window.
- `openWindow` resolves when that window closes. Use `{ changed }` to refresh
  only the affected row.
- Call `closeWindow`, `setDirty`, and `setTitle` from a Page that is itself
  running inside a window. `setDirty()` marks unsaved changes; the Console
  prompts before the user closes a dirty window.
- The window chrome includes a pop-out button that opens the route as a real
  browser tab.
- `ctx.preferences` stores per-user JSON through `/api/me/preferences/<app-id>/<key>`.
  The helper fills in the calling App ID as the namespace. `console` and `grid`
  are reserved for GateDock. Namespace choice is a convention; the server does
  not enforce it. See [preferences.md](preferences.md).

On viewports at most 768px wide, windows and overlays render as full-screen
sheets.

## Server-rendered apps

Add one script tag. The Gateway does **not** rewrite HTML or inject this file:

```html
<script src="/_gatedock/gatedock.js"></script>
```

The helper talks to the Console with `postMessage` and checks
`event.origin === location.origin` on every message. The API matches mounted
apps:

```js
gatedock.openWindow("/apps/reports/records/123", { size: "large", modal: false })
  .then(function (result) {
    if (result.changed) refreshRow(123);
  });

gatedock.closeWindow({ changed: true });
gatedock.setDirty();
gatedock.setTitle("Record 123");
await gatedock.preferences.set("note", "hello");
```

When the Page is not inside the Console (for example a popped-out tab),
`openWindow` falls back to `window.open`.

### Optional `window.open` shim

Older Pages that already call `window.open` for same-origin `/apps/...` URLs
can opt in:

```html
<script src="/_gatedock/gatedock.js" data-shim-window-open></script>
```

Same-origin pop-ups then open as Console windows. Cross-origin URLs still use
the native `window.open`.

## Accessibility

Windows use `role="dialog"`. Modal overlays set `aria-modal="true"`, trap
keyboard focus, and return focus to the opener when they close. Each window is
labelled by its title.

## What this is not

- Window geometry is session UI only. It is not stored in the URL, preferences,
  or the database.
- The Gateway does not inject `gatedock.js` and does not add a new trust
  surface: authorization stays on the Page request.
