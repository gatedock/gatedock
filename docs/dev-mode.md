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

Dock an app that lives outside this repo (repeat `--app`):

```bash
./scripts/dev.sh --app sandbox=http://localhost:9090
make dev ARGS='--app sandbox=http://localhost:9090'
# Optional App Discovery key:
./scripts/dev.sh --app wiki=http://localhost:9300,key=dev-secret
```

Skip the in-repo calculators (useful when those examples live in another repo):

```bash
./scripts/dev.sh --no-examples --app sandbox=http://localhost:9090
```

`--app` registers each Docked App with `POST /apps/inventory/api/apps` after GateDock is healthy, then refreshes it. Re-running with the same id updates the base URL and refreshes. The startup banner lists docked apps and health; an unreachable app is a warning and startup continues.

In `--compose` mode, registration runs on the host against the published Gateway port. Pass the base URL the **container** should use. For an app listening on the host, that is typically `http://host.lima.internal:<port>` (Lima / Rancher Desktop) or `http://host.docker.internal:<port>` (Docker Desktop).

This starts:

| Process | Address | Role |
|---|---|---|
| GateDock Gateway | `http://localhost:8080` | Auth, APIs, `/apps/<id>/` proxy |
| Console Vite | `http://localhost:5173` | Console source + HMR; proxies backend paths |
| calc-react Vite | `http://localhost:5174` | Mounted Docked App HMR |
| Core Docked Apps Vite | `http://localhost:5175` | IAM / Inventory / Audit / API Docs HMR |
| calc-react Go | `:8091` | Discovery + `POST /api/add` |
| calc-php / calc-api | `:8092` / `:8093` | Other demo Docked Apps |

Open **[http://localhost:5173](http://localhost:5173)** and sign in with **`admin` / `admin`**.

Optional Go auto-reload (Air, never required):

```bash
make dev AIR=1
# or: ./scripts/dev.sh --air
```

Requires [Air](https://github.com/air-verse/air) on `PATH`, or the script falls back to `go run github.com/air-verse/air@latest`.

## Console Vite proxy

`web/console/vite.config.ts` proxies these paths to the Gateway (default `http://localhost:8080`):

- `/api` — Console, auth, self-service IAM/PAT, OpenAPI
- `/apps` — Docked App UI + API, including Core Docked App admin APIs (iframes + mounted entry fetch when relative)
- `/auth` — SAML SP login / metadata / ACS when SAML is enabled
- `/login` — server-rendered sign-in page
- `/logged-out` — server-rendered signed-out page (after Console logout)
- `/healthz`
- `/.well-known` — JWKS (and any other well-known routes)
- `/_gatedock` — opt-in Console helper script (`/_gatedock/gatedock.js`)

Override the target:

```bash
export GATEDOCK_DEV_BACKEND=http://localhost:8080
cd web/console && npm run dev
```

Login cookies, same-origin iframes (`server-rendered` Docked Apps), and mounted apps all stay on `:5173` through the proxy. Browser redirects (`/login`, `/`) are relative, so they do not bounce to `:8080`.

## calc-react live reload (mounted)

Mounted Docked Apps load via dynamic `import()` of an ESM entry. A **relative** entry (`/ui/calc-react.js`) is served through the Gateway from a built `dist/`. Vite’s absolute asset URLs would break if that file were a live Vite transform behind `/apps/<id>/`.

**Supported approach (local `make dev`):**

1. calc-react Vite serves source on `:5174` with CORS. `server.origin` and `server.hmr` pin asset URLs and the HMR websocket to `localhost:5174`.
2. The calc-react Go server advertises an **absolute** entry when `GATEDOCK_MOUNTED_ENTRY` is set (default in `scripts/dev.sh`: `http://localhost:5174/src/gatedock-entry.tsx`).
3. The Console imports that URL directly; HMR talks to `:5174` and re-renders the mounted calculator in place. API calls still go to `/apps/calc-react/api/…` through the Gateway (session cookie intact).

**Compose / container limitation:** with calc-react only inside Compose, the entry stays the built relative `/ui/calc-react.js`. Edit → rebuild the image (or run calc-react on the host as in local mode). Absolute-entry HMR from a host Vite while the Gateway runs in a container is possible but awkward on Rancher/nerdctl networking; local mode is the path of least friction.

**Watch-rebuild alternative** (no absolute entry):

```bash
cd examples/calc-react && npx vite build --watch
# keep calc-react Go serving examples/calc-react/dist
# re-select the nav item in the Console after a rebuild
```

## Core Docked Apps live reload (mounted)

IAM Admin, App Inventory, Audit Log Viewer, and API Docs use the same mounted `import()` contract as calc-react. Production binaries serve the embedded `/ui/<id>.js` bundles. Local `make dev` points discovery at Vite instead.

**Supported approach (local `make dev`):**

1. `web/core-apps` Vite serves source on `:5175` with CORS (`GATEDOCK_CORE_APPS_PORT` overrides the port). `server.origin` and `server.hmr` pin asset URLs and the HMR websocket to `localhost:5175`.
2. GateDock advertises an **absolute** entry for each Core Docked App when `GATEDOCK_CORE_APPS_DEV_URL` is set **and** the Gateway is running with `--dev` (default in `scripts/dev.sh`: `http://localhost:5175`, entries such as `http://localhost:5175/src/iam/entry.tsx`).
3. The Console imports those URLs directly; HMR talks to `:5175` and re-renders the mounted Core App in place. Core API calls still go to `/apps/<id>/…` through the Gateway (session cookie intact).

Production binaries ignore `GATEDOCK_CORE_APPS_DEV_URL` unless `--dev` (or `GATEDOCK_DEV=true`) is set, so a stray env var cannot rewrite embedded entries.

**Compose / container limitation:** Core Docked Apps stay the embedded `/ui/<id>.js` bundles. Use local mode for Core Docked Apps HMR.

**Watch-rebuild alternative** (no absolute entry):

```bash
cd web/core-apps && npm run build
# restart GateDock (or rely on Air) so go:embed picks up internal/core/ui/*.js
# re-select the nav item in the Console after a rebuild
```

## Path A — Compose backend + Vite Console on the host

Useful when you want containers for Go/SQLite/calculators but HMR for the Console.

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

# nerdctl compose quirk: it ignores depends_on condition: service_healthy.
# GateDock's bootstrap service already waits on /healthz in a loop — do not
# rely on Compose health conditions alone when using nerdctl.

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
# Once: embedable Console + Core Docked Apps + calc-react dist (scripts/dev.sh does this)
make embed
cd examples/calc-react && npm install && npm run build

# Terminal — calculators
(cd examples/calc-react && go build -o ../../bin/calc-react ./server)
(cd examples/calc-api && go build -o ../../bin/calc-api .)
GATEDOCK_MOUNTED_ENTRY=http://localhost:5174/src/gatedock-entry.tsx \
  ./bin/calc-react --listen :8091 --discovery-key dev-secret --static examples/calc-react/dist &
./bin/calc-api --listen :8093 --discovery-key dev-secret &
(cd examples/calc-php && GATEDOCK_DISCOVERY_KEY=dev-secret php -S localhost:8092 router.php) &

# Terminal — Gateway
go build -o gatedock ./cmd/gatedock
GATEDOCK_CORE_APPS_DEV_URL=http://localhost:5175 \
  ./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://localhost:8080

# Terminal — calc-react Vite
cd examples/calc-react && npm run dev   # :5174

# Terminal — Core Docked Apps Vite
cd web/core-apps && npm run dev   # :5175

# Terminal — Console Vite
cd web/console && GATEDOCK_DEV_BACKEND=http://localhost:8080 npm run dev

# Register Docked Apps (or use App Inventory in the Console), then refresh calc-react
```

## Optional Air (Go auto-reload)

| | |
|---|---|
| Config | [`.air.toml`](../.air.toml) |
| Enable | `make dev AIR=1` or `./scripts/dev.sh --air` |
| Required? | **No** — plain `go build` / `./gatedock` is enough |

Air rebuilds `./cmd/gatedock` into `./tmp/gatedock` and restarts with `--dev`. Console, calc-react, and Core Docked Apps UI reload still come from Vite, not Air. `scripts/dev.sh --air` exports `GATEDOCK_CORE_APPS_DEV_URL` so restarted Gateway processes keep the Core Docked Apps HMR entries.

## What to verify

1. **Login cookies** — sign in at `:5173`; `/api/console/me` succeeds; cookie host is `localhost`.
2. **Mounted Core Docked Apps** — open IAM Admin / App Inventory / Audit / API Docs; each mounts as a mounted React app (no iframe). calc-php still uses a same-origin iframe. Edit a file under `web/core-apps/src/` (for example `web/core-apps/src/apidocs/ApiDocsApp.tsx`) and confirm HMR updates without a full Gateway restart.
3. **Mounted calc-react** — React Calculator mounts; add numbers; audit note appears. Edit `examples/calc-react/src/App.tsx` and confirm HMR updates without a full Gateway restart.

## Port conflicts

`scripts/dev.sh` exits before binding listeners when a required TCP port is already taken. Local mode needs Gateway `:8080`, calculators `:8091`–`:8093`, and Vite `:5173`–`:5175`. Compose mode needs the Gateway port and Console `:5173`. The error names the port and, when `lsof` is installed, the owning process and PID (including listeners bound only on `127.0.0.1` or `[::1]`).

Typical causes:

- A leftover `./scripts/dev.sh` or `./scripts/e2e.sh` run. Both scripts sweep each other's known processes (`./gatedock --dev`, `./bin/calc-*`, `./bin/e2e-fixture`, `./gatedock --config e2e/gatedock.yaml`) on start and on cleanup. They do not kill unrelated apps such as an editor.
- Editor port-forwarding. Cursor and similar tools can forward `127.0.0.1:8080` and `[::1]:8080` from a remote environment. Health checks would otherwise succeed against that remote Gateway.
- Another local server on a Vite port. Override with `GATEDOCK_CONSOLE_PORT`, `GATEDOCK_CALC_REACT_PORT`, or `GATEDOCK_CORE_APPS_PORT`.

Inspect a listener with `lsof -nP -iTCP:8080 -sTCP:LISTEN`. Stop that process, or disable the editor forward, then re-run `make dev`.

The script also fails if a process it started exits early (for example a bind error), and it waits until `/healthz` is served by that Gateway rather than by whatever already owned the port.

## Related

- Production-style local demo (no Vite): [`scripts/dev-up.sh`](../scripts/dev-up.sh) — same `--app` and `--no-examples` flags
- Flags: [`README.md`](../README.md#configuration)
- Playwright E2E ports and teardown: [`docs/e2e.md`](e2e.md)
