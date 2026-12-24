# Dev mode (Vite HMR)

GateDock ships as a single binary with an embedded Console. For day-to-day UI work, run the **Console from Vite** so React Fast Refresh works, and proxy API traffic to the Go Gateway.

Use **`localhost`** (not `127.0.0.1`) for every URL in this workflow. Session cookies are host-only; mixing the two hosts splits the cookie.

## Product terms

Prefer **Console**, **Gateway**, **Docked App**, **Core Docked App**, **App Discovery**, and **UI Mode** (`federated`, `server-rendered`, `api-only`) when naming GateDock concepts. Ordinary technical wording (Vite modules, HMR, `node_modules`, Go modules) is fine.

## One command (recommended)

```bash
make dev
# same as: ./scripts/dev.sh
```

This starts:

| Process | Address | Role |
|---|---|---|
| GateDock Gateway | `http://localhost:8080` | Auth, APIs, `/apps/<id>/` proxy |
| Console Vite | `http://localhost:5173` | Console source + HMR; proxies backend paths |
| calc-react Vite | `http://localhost:5174` | Federated Docked App HMR |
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

- `/api` — Console, auth, IAM, admin REST, OpenAPI
- `/apps` — Docked App UI + API (iframes + federated entry fetch when relative)
- `/auth` — SAML SP login / metadata / ACS when SAML is enabled
- `/login` — server-rendered sign-in page
- `/logged-out` — server-rendered signed-out page (after Console logout)
- `/healthz`
- `/.well-known` — JWKS (and any other well-known routes)

Override the target:

```bash
export GATEDOCK_DEV_BACKEND=http://localhost:8080
cd web/console && npm run dev
```

Login cookies, same-origin iframes (`server-rendered` Docked Apps), and federated mounts all stay on `:5173` through the proxy. Browser redirects (`/login`, `/`) are relative, so they do not bounce to `:8080`.

## calc-react live reload (federated)

Federated Docked Apps load via dynamic `import()` of an ESM entry. A **relative** entry (`/ui/calc-react.js`) is served through the Gateway from a built `dist/`. Vite’s absolute asset URLs would break if that file were a live Vite transform behind `/apps/<id>/`.

**Supported approach (local `make dev`):**

1. calc-react Vite serves source on `:5174` with CORS.
2. The calc-react Go server advertises an **absolute** entry when `GATEDOCK_FEDERATED_ENTRY` is set (default in `scripts/dev.sh`: `http://localhost:5174/src/gatedock-entry.tsx`).
3. The Console imports that URL directly; HMR talks to `:5174`. API calls still go to `/apps/calc-react/api/…` through the Gateway (session cookie intact).

**Compose / container limitation:** with calc-react only inside Compose, the entry stays the built relative `/ui/calc-react.js`. Edit → rebuild the image (or run calc-react on the host as in local mode). Absolute-entry HMR from a host Vite while the Gateway runs in a container is possible but awkward on Rancher/nerdctl networking; local mode is the path of least friction.

**Watch-rebuild alternative** (no absolute entry):

```bash
cd examples/calc-react && npx vite build --watch
# keep calc-react Go serving examples/calc-react/dist
# re-select the nav item in the Console after a rebuild
```

## Path A — Compose backend + Vite Console on the host

Useful when you want containers for Go/SQLite/calculators but HMR for the Console.

```bash
make dev-compose
# or: ./scripts/dev.sh --compose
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
# Once: embedable Console + calc-react dist (scripts/dev.sh does this)
cd web/console && npm install && npm run build
mkdir -p ../../cmd/gatedock/console && cp -R dist/. ../../cmd/gatedock/console/
cd ../../examples/calc-react && npm install && npm run build

# Terminal — calculators
(cd examples/calc-react && go build -o ../../bin/calc-react ./server)
(cd examples/calc-api && go build -o ../../bin/calc-api .)
GATEDOCK_FEDERATED_ENTRY=http://localhost:5174/src/gatedock-entry.tsx \
  ./bin/calc-react --listen :8091 --discovery-key dev-secret --static examples/calc-react/dist &
./bin/calc-api --listen :8093 --discovery-key dev-secret &
(cd examples/calc-php && GATEDOCK_DISCOVERY_KEY=dev-secret php -S localhost:8092 router.php) &

# Terminal — Gateway
go build -o gatedock ./cmd/gatedock
./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://localhost:8080

# Terminal — calc-react Vite
cd examples/calc-react && npm run dev   # :5174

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

Air rebuilds `./cmd/gatedock` into `./tmp/gatedock` and restarts with `--dev`. Console UI reload still comes from Vite, not Air.

## What to verify

1. **Login cookies** — sign in at `:5173`; `/api/console/me` succeeds; cookie host is `localhost`.
2. **Iframed Core Docked Apps** — open IAM Admin / App Inventory / Audit (and calc-php); iframe `src` stays on `:5173` via `/apps/…`.
3. **Federated calc-react** — React Calculator mounts; add numbers; audit note appears. Edit `examples/calc-react/src/App.tsx` and confirm HMR updates without a full Gateway restart.

## Related

- Production-style local demo (no Vite): [`scripts/dev-up.sh`](../scripts/dev-up.sh)
- Flags: [`README.md`](../README.md#configuration)
