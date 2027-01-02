# Playwright end-to-end tests

GateDock ships a Chromium Playwright suite under [`e2e/`](../e2e/) that drives the
real Gateway binary, self-contained fixture Docked Apps in [`e2e/fixtures/`](../e2e/fixtures/),
and ephemeral OIDC/SAML IdP containers.

Automated Shibboleth IdP coverage is out of scope; manual Shibboleth checks stay
in issue #35.

## Prerequisites

- Go and Node.js 22
- Docker with Compose, or `nerdctl` with Compose (Rancher Desktop), for the Dex and SimpleSAMLphp test IdP containers. `scripts/e2e.sh` prefers a reachable Docker daemon, then `nerdctl compose`. Override detection with `COMPOSE_CMD` (for example `COMPOSE_CMD="nerdctl compose"`), matching `scripts/dev.sh`.
- Network access to pull `ghcr.io/dexidp/dex` and `kristophjunge/test-saml-idp`

Test-only passwords, client secrets, and SP certificates live under `e2e/` and
must not be reused in production.

## Run locally

```bash
make e2e
```

Headed / UI debugging (starts the same stack, then Playwright):

```bash
make e2e E2E_HEADED=1
make e2e E2E_UI=1
```

Or from `e2e/` after the stack is already up (`E2E_NO_CLEANUP=1 make e2e`):

```bash
cd e2e
npx playwright test --headed
npx playwright test --ui
```

The specs use unique per-run role names, PAT names, and fixture operands, and
they revoke leftover tokens/roles in `finally` blocks. Re-running a test in
`--ui` mode against the same live SQLite DB is supported.

The suite is headless by default. Failures keep traces and screenshots
(`trace: 'retain-on-failure'`, `screenshot: 'only-on-failure'`). Open the HTML
report with `cd e2e && npx playwright show-report`.

Use **localhost** (not `127.0.0.1`) in the browser so the session cookie, OIDC
redirect URI, and SAML ACS stay on one host.

## Port conflicts and teardown

`scripts/e2e.sh` needs Gateway `:8080`, a second Gateway on `:8081` with
the default Console `allow_anonymous` enabled, fixtures `:8091`–`:8096`, Dex `:5556`, and
the SAML IdP `:8088`. The Gateway port is the same one `scripts/dev.sh` uses.
The script checks them before building or binding and
exits with the owning process when `lsof` is available, including loopback-only
listeners from editor port-forwarding.

On start and on exit it stops leftover E2E processes (`./bin/e2e-fixture`,
`./gatedock --config e2e/gatedock.yaml`) and leftover local-dev processes from
`scripts/dev.sh`. It does not kill unrelated listeners. Dex and SAML are reused
when those ports already answer the IdP discovery URLs; otherwise a busy IdP
port is an error.

Leave the stack up with `E2E_NO_CLEANUP=1`. Tear it down later by re-running
`./scripts/e2e.sh` (cleanup runs on exit) or by stopping the PIDs in
`e2e/run/pids/` and running compose down in `e2e/`. Keep IdP containers across
runs with `E2E_KEEP_IDPS=1`.

## What the suite covers

- Local login/logout, Dex OIDC redirect + callback, SAML HTTP-POST ACS
- Logged-out `/apps/...` browser visits redirect to login and return to the original Page
- Two browser tabs keep independent `/login?return=` destinations through local sign-in
- Chrome DevTools `/.well-known/appspecific/com.chrome.devtools.json` probes stay 404 and do not replace the saved return path
- Built-in Anonymous/Authenticated/Global Administrator/App Administrator roles, default signed-in Console, and
  per-console `allow_anonymous` signed-out Console / Sign-in `return` query path
- A second Web Console at `/ops` whose nav is scoped by the `ops` tag, including prefixed Page URLs and login return
- A Web Console Default Docked App: top-level `/desk/other.php` shows chrome with the iframe, an absolute `/desk/...` image loads, a link inside the iframe stays in the frame, and reload keeps the URL
- Built-in role inheritance: Authenticated inheriting a fixture role is visible
  to the restricted user after reload; Anonymous inheriting a role is reachable
  logged out when the default Web Console has `allow_anonymous` on
- Admin vs restricted browser contexts: sidebar grants, 403 on
  `/apps/{iam,inventory,audit}/api/*`, self-only `/api/me/tokens`
- Account Settings: user menu opens a read-only profile and Personal access tokens; create, revoke, and delete
- UI Modes: mounted Core Docked Apps + `fixture-mounted`, `fixture-ssr` iframe,
  `fixture-api` via PAT and API Docs
- Reloading a mounted Docked App Page URL keeps the Web Console with that Page selected
- IAM Admin grant persistence, Explore Permissions list/search/overlay/deep link, a limited IAM user who sees only allowed actions, All tokens list, and Audit Log Viewer notes (including IAM grant rows filtered by app id `iam`)
- Nasty group and role names render as plain text in Directory, dialogs, Who has, and Audit Log, and CSV export quotes or formula-neutralizes those names
- Disabled Docked App app-managed roles and App principal marked Disabled (`app disabled`), and App Inventory delete confirmation listing those roles and the `/Routes/<app-id>/` grant cleanup option
- Console nav after reload: remove a Docked App, add a grant, revoke a grant
- Console Page windows: modal overlay, two floating windows, drag, close with
  `{ changed }`, 403 inside a window, server-rendered `gatedock.js`
- User preferences: DataGrid column order and Console sidebar collapsed state
  persist across reload; the mounted fixture `ctx.preferences` helper stores a
  value in the app-id namespace

## CI

`.github/workflows/ci.yml` runs an `e2e` job on `ubuntu-latest`: build the
embedded binary and fixture server, start IdP containers, wait for health, run
`npx playwright test`, and upload the Playwright report/traces on failure.
