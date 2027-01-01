# Dev mode (Vite HMR)

GateDock ships as a single binary with an embedded Console. For day-to-day UI work, run the **Console from Vite** so React Fast Refresh works, and proxy API traffic to the Go Gateway.

Use **`localhost`** (not `127.0.0.1`) for every URL in this workflow. Session cookies are host-only; mixing the two hosts splits the cookie.

After adding, removing, disabling, or refreshing a Docked App, or after changing grants, group/role membership, or custom role inheritance, reload the Console. The sidebar is rebuilt from `/api/console/nav` on that full page load.

## Product terms

Prefer **Console**, **Gateway**, **Docked App**, **Core Docked App**, **App Discovery**, and **UI Mode** (`mounted`, `server-rendered`, `api-only`) when naming GateDock concepts. Ordinary technical wording (Vite modules, HMR, `node_modules`, Go modules) is fine.

## One command (recommended)

```bash
make dev
# same as: ./scripts/dev.sh
```

Dock an app that lives outside this repo (repeat `--app`). Example apps, including the sandbox on `:9090`, live in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps):

```bash
./scripts/dev.sh --app sandbox=http://localhost:9090
make dev ARGS='--app sandbox=http://localhost:9090'
./scripts/dev.sh --app wiki=http://localhost:9300
```

`--app` registers each Docked App with `POST /apps/inventory/api/apps` after GateDock is healthy, then refreshes it. Re-running with the same id updates the base URL and refreshes. The startup banner lists docked apps and health; an unreachable app is a warning and startup continues.

In `--compose` mode, registration runs on the host against the published Gateway port. Pass the base URL the **container** should use. For an app listening on the host, that is typically `http://host.lima.internal:<port>` (Lima / Rancher Desktop) or `http://host.docker.internal:<port>` (Docker Desktop).

This starts:

| Process | Address | Role |
|---|---|---|
| GateDock Gateway | `http://localhost:8080` | Auth, APIs, `/apps/<id>/` proxy |
| Console Vite | `http://localhost:5173` | Console source + HMR; proxies backend paths |
| Core Docked Apps Vite | `http://localhost:5175` | IAM / Inventory / Audit / API Docs HMR |

Open **[http://localhost:5173](http://localhost:5173)** and sign in with **`admin` / `admin`**.

Console Vite and Core Docked Apps Vite resolve `@gatedock/ui` from `web/ui/src`. A fresh clone does not need `web/ui/dist` for `./scripts/dev.sh`. Production builds still use the built package.

Optional Go auto-reload (Air, never required):

```bash
make dev AIR=1
# or: ./scripts/dev.sh --air
```

Requires [Air](https://github.com/air-verse/air) on `PATH`, or the script falls back to `go run github.com/air-verse/air@latest`.

## Console Vite proxy

`web/console/vite.config.ts` proxies these paths to the Gateway (default `http://localhost:8080`):

- `/api` — Console, auth, self-service IAM/PAT, OpenAPI
- `/apps` — Docked App UI + API, including Core Docked App admin APIs (iframes + mounted module fetch when the URL is relative)
- `/auth` — SAML SP login / metadata / ACS when SAML is enabled
- `/login` — server-rendered sign-in page
- `/logged-out` — server-rendered signed-out page (after Console logout)
- `/healthz`
- `/.well-known` — JWKS (and any other well-known routes)
- `/_gatedock` — opt-in Console helper script (`/_gatedock/gatedock.js`)
- `/console` — `@gatedock/ui` runtime ESM and package tarball

Override the target:

```bash
export GATEDOCK_DEV_BACKEND=http://localhost:8080
cd web/console && npm run dev
```

Login cookies, same-origin iframes (`server-rendered` Docked Apps), and mounted apps all stay on `:5173` through the proxy. Browser redirects (`/login`, `/`) are relative, so they do not bounce to `:8080`.

## Mounted Docked App live reload

Mounted Docked Apps load via dynamic `import()` of the Page module URL: `scriptModule` when the Page sets one, otherwise `defaultScriptModule`. A **relative** module URL (`/ui/<id>.js`) is served through the Gateway from a built bundle under `/apps/<id>/`. Vite’s absolute asset URLs would break if that file were a live Vite transform behind `/apps/<id>/`.

A Docked App can advertise an **absolute** module URL (for example a Vite origin on the host). The Console then imports that URL directly and HMR talks to the app’s Vite server. API calls still go through the Gateway (session cookie intact). See `calc-react` in [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps) for a mounted example that supports this.

**Watch-rebuild alternative** (no absolute module URL): rebuild the app’s bundle, keep the app serving it, and re-select the nav item in the Console after a rebuild.

## Core Docked Apps live reload (mounted)

IAM Admin, App Inventory, Audit Log Viewer, and API Docs use the same mounted `import()` contract as other mounted Docked Apps. Production binaries serve the embedded `/ui/<id>.js` bundles. Local `make dev` points discovery at Vite instead.

**Supported approach (local `make dev`):**

1. `web/core-apps` Vite serves source on `:5175` with CORS (`GATEDOCK_CORE_APPS_PORT` overrides the port). `server.origin` and `server.hmr` pin asset URLs and the HMR websocket to `localhost:5175`.
2. GateDock advertises an **absolute** `defaultScriptModule` for each Core Docked App when `GATEDOCK_CORE_APPS_DEV_URL` is set **and** the Gateway is running with `--dev` (default in `scripts/dev.sh`: `http://localhost:5175`, URLs such as `http://localhost:5175/src/iam/entry.tsx`).
3. The Console imports those URLs directly; HMR talks to `:5175` and re-renders the mounted Core App in place. Core API calls still go to `/apps/<id>/…` through the Gateway (session cookie intact).

Production binaries ignore `GATEDOCK_CORE_APPS_DEV_URL` unless `--dev` (or `GATEDOCK_DEV=true`) is set, so a stray env var cannot rewrite embedded `defaultScriptModule` values.

**Compose / container limitation:** Core Docked Apps stay the embedded `/ui/<id>.js` bundles. Use local mode for Core Docked Apps HMR.

**Watch-rebuild alternative** (no absolute module URL):

```bash
cd web/core-apps && npm run build
# restart GateDock (or rely on Air) so go:embed picks up internal/core/ui/*.js
# re-select the nav item in the Console after a rebuild
```

## Path A — Compose backend + Vite Console on the host

Useful when you want a container for Go/SQLite but HMR for the Console.

```bash
make dev-compose
# or: ./scripts/dev.sh --compose
# extra Docked Apps (URL as the container sees it):
# ./scripts/dev.sh --compose --app sandbox=http://host.lima.internal:9090
```

What it does:

1. Runs `docker compose` or `nerdctl compose` (`COMPOSE_CMD` overrides detection).
2. Waits for `http://localhost:8080/healthz`.
3. Starts Console Vite on `:5173` with `GATEDOCK_DEV_BACKEND=http://localhost:8080`.

Manual equivalent:

```bash
# Prefer whichever you use on the Mac (Rancher Desktop → nerdctl compose)
docker compose up --build
# or: nerdctl compose up --build

cd web/console
export GATEDOCK_DEV_BACKEND=http://localhost:8080
npm install && npm run dev
```

Open [http://localhost:5173](http://localhost:5173). Sign in **`admin` / `admin`**.

Ctrl+C stops Vite only; tear down the stack with `docker compose down` / `nerdctl compose down`.

## Path B — All local (Go on the host)

```bash
make dev
```

Or step by step:

```bash
# Once: embedable Console + Core Docked Apps (scripts/dev.sh does this)
make embed

# Terminal — Gateway
go build -o gatedock ./cmd/gatedock
GATEDOCK_CORE_APPS_DEV_URL=http://localhost:5175 \
  ./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://localhost:8080

# Terminal — Core Docked Apps Vite
cd web/core-apps && npm run dev   # :5175

# Terminal — Console Vite
cd web/console && GATEDOCK_DEV_BACKEND=http://localhost:8080 npm run dev

# Register Docked Apps with App Inventory, or restart with --app
```

## Optional Air (Go auto-reload)

| | |
|---|---|
| Config | [`.air.toml`](../.air.toml) |
| Enable | `make dev AIR=1` or `./scripts/dev.sh --air` |
| Required? | **No** — plain `go build` / `./gatedock` is enough |

Air rebuilds `./cmd/gatedock` into `./tmp/gatedock` and restarts with `--dev`. Console and Core Docked Apps UI reload still come from Vite, not Air. `scripts/dev.sh --air` exports `GATEDOCK_CORE_APPS_DEV_URL` so restarted Gateway processes keep the Core Docked Apps HMR entries.

## What to verify

1. **Login cookies** — sign in at `:5173`; `/api/console/me` succeeds; cookie host is `localhost`.
2. **Mounted Core Docked Apps** — open IAM Admin / App Inventory / Audit / API Docs; each mounts as a mounted React app (no iframe). Edit a file under `web/core-apps/src/` (for example `web/core-apps/src/apidocs/ApiDocsApp.tsx`) and confirm HMR updates without a full Gateway restart.
3. **External Docked App** — start the sandbox from [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps), run `./scripts/dev.sh --app sandbox=http://localhost:9090`, and confirm **Sandbox** Pages appear after a Console reload.

## Port conflicts

`scripts/dev.sh` exits before binding listeners when a required TCP port is already taken. Local mode needs Gateway `:8080` and Vite `:5173` / `:5175`. Compose mode needs the Gateway port and Console `:5173`. The error names the port and, when `lsof` is installed, the owning process and PID (including listeners bound only on `127.0.0.1` or `[::1]`).

Typical causes:

- A leftover `./scripts/dev.sh` or `./scripts/e2e.sh` run. Both scripts sweep each other's known processes (`./gatedock --dev`, `./bin/e2e-fixture`, `./gatedock --config e2e/gatedock.yaml`) on start and on cleanup. They do not kill unrelated apps such as an editor.
- Editor port-forwarding. Cursor and similar tools can forward `127.0.0.1:8080` and `[::1]:8080` from a remote environment. Health checks would otherwise succeed against that remote Gateway.
- Another local server on a Vite port. Override with `GATEDOCK_CONSOLE_PORT` or `GATEDOCK_CORE_APPS_PORT`.

Inspect a listener with `lsof -nP -iTCP:8080 -sTCP:LISTEN`. Stop that process, or disable the editor forward, then re-run `make dev`.

The script also fails if a process it started exits early (for example a bind error), and it waits until `/healthz` is served by that Gateway rather than by whatever already owned the port.

## Related

- Production-style local demo (no Vite): [`scripts/dev-up.sh`](../scripts/dev-up.sh) — same `--app` flag
- Example Docked Apps: [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps)
- Flags: [`README.md`](../README.md#configuration)
- Playwright E2E ports and teardown: [`docs/e2e.md`](e2e.md)
