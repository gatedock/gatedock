#!/usr/bin/env bash
# Frictionless GateDock development: Gateway + calculators + Vite Console HMR
# + Core Docked Apps HMR.
# See docs/dev-mode.md.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

MODE="local" # local | compose
USE_AIR=0
BACKEND="${GATEDOCK_DEV_BACKEND:-http://localhost:8080}"
CONSOLE_PORT="${GATEDOCK_CONSOLE_PORT:-5173}"
CALC_REACT_PORT="${GATEDOCK_CALC_REACT_PORT:-5174}"
CORE_APPS_PORT="${GATEDOCK_CORE_APPS_PORT:-5175}"
# Absolute mounted entry so Console can HMR calc-react via its Vite server.
MOUNTED_ENTRY="${GATEDOCK_MOUNTED_ENTRY:-http://localhost:${CALC_REACT_PORT}/src/gatedock-entry.tsx}"
# Absolute Vite origin so GateDock can advertise Core Docked App HMR entries.
CORE_APPS_DEV_URL="${GATEDOCK_CORE_APPS_DEV_URL:-http://localhost:${CORE_APPS_PORT}}"
DISCOVERY_KEY="${GATEDOCK_DISCOVERY_KEY:-dev-secret}"
COMPOSE_CMD="${COMPOSE_CMD:-}"

PIDS=()
CLEANED=0

usage() {
  cat <<'EOF'
Usage: ./scripts/dev.sh [options]

  (default)     Start local Go Gateway, calculator Docked Apps, calc-react Vite,
                Core Docked Apps Vite, and Console Vite.
                Open http://localhost:5173 (admin / admin).

  --compose     Start backend via docker/nerdctl compose; run Console Vite on the host.
  --air         Opt-in Go auto-reload with Air (.air.toml). Local mode only.
  -h, --help    Show this help.

Environment:
  GATEDOCK_DEV_BACKEND      Gateway URL for the Console proxy (default http://localhost:8080)
  GATEDOCK_CONSOLE_PORT     Console Vite port (default 5173)
  GATEDOCK_CALC_REACT_PORT  calc-react Vite port (default 5174)
  GATEDOCK_CORE_APPS_PORT   Core Docked Apps Vite port (default 5175)
  GATEDOCK_MOUNTED_ENTRY    Absolute ESM entry for calc-react HMR
  GATEDOCK_CORE_APPS_DEV_URL  Vite origin for Core Docked Apps HMR
  COMPOSE_CMD               Override compose binary (e.g. "nerdctl compose")
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --compose) MODE="compose"; shift ;;
    --air) USE_AIR=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 1 ;;
  esac
done

log() { printf '==> %s\n' "$*"; }

cleanup() {
  if [[ "$CLEANED" -eq 1 ]]; then
    return
  fi
  CLEANED=1
  log "Stopping background processes…"
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  # Best-effort sweep for children started without tracking
  pkill -f './bin/calc-react' 2>/dev/null || true
  pkill -f './bin/calc-api' 2>/dev/null || true
  pkill -f './tmp/gatedock' 2>/dev/null || true
  pkill -f './gatedock --dev' 2>/dev/null || true
  pkill -f 'php -S 127.0.0.1:8092' 2>/dev/null || true
  pkill -f 'php -S localhost:8092' 2>/dev/null || true
  # Vite processes for this repo (ports may still be held briefly).
  # Avoid GNU-only `xargs -r` — macOS / BSD xargs has no -r.
  if command -v lsof >/dev/null 2>&1; then
    for port in "$CONSOLE_PORT" "$CALC_REACT_PORT" "$CORE_APPS_PORT"; do
      pids="$(lsof -tiTCP:"$port" -sTCP:LISTEN 2>/dev/null || true)"
      if [[ -n "$pids" ]]; then
        # shellcheck disable=SC2086
        kill $pids 2>/dev/null || true
      fi
    done
  fi
}
trap cleanup EXIT INT TERM

track() {
  PIDS+=("$1")
}

wait_http() {
  local url="$1"
  local name="$2"
  local tries="${3:-60}"
  local i=0
  while (( i < tries )); do
    if curl -sf "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.5
    i=$((i + 1))
  done
  echo "timed out waiting for $name at $url" >&2
  return 1
}

ensure_npm() {
  local dir="$1"
  if [[ ! -d "$dir/node_modules" ]]; then
    log "npm install in $dir"
    (cd "$dir" && npm install)
  fi
}

detect_compose() {
  if [[ -n "$COMPOSE_CMD" ]]; then
    return 0
  fi
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    COMPOSE_CMD="docker compose"
  elif command -v nerdctl >/dev/null 2>&1; then
    COMPOSE_CMD="nerdctl compose"
  else
    echo "neither docker compose nor nerdctl found; set COMPOSE_CMD" >&2
    exit 1
  fi
}

ensure_console_embed() {
  # go:embed requires cmd/gatedock/console and internal/core/ui bundles.
  if [[ ! -f cmd/gatedock/console/index.html ]]; then
    log "Building Console into cmd/gatedock/console (embed requirement)…"
    ensure_npm web/console
    (cd web/console && npm run build)
    rm -rf cmd/gatedock/console
    mkdir -p cmd/gatedock/console
    cp -R web/console/dist/. cmd/gatedock/console/
  fi
  if [[ ! -f internal/core/ui/iam.js ]]; then
    log "Building Core Docked Apps into internal/core/ui (embed requirement)…"
    ensure_npm web/core-apps
    (cd web/core-apps && npm run build)
  fi
}

register_apps() {
  local base="$1"
  local react_url="$2"
  local php_url="$3"
  local api_url="$4"
  local jar
  jar="$(mktemp)"
  log "Registering calculator Docked Apps against $base"
  curl -sf -c "$jar" -H 'Content-Type: application/json' \
    -d '{"username":"admin","password":"admin"}' \
    "$base/api/auth/login" >/dev/null
  curl -sf -b "$jar" -H 'Content-Type: application/json' \
    -d "{\"id\":\"calc-react\",\"base_url\":\"$react_url\",\"discovery_key\":\"$DISCOVERY_KEY\"}" \
    "$base/apps/inventory/api/apps" >/dev/null || true
  curl -sf -b "$jar" -H 'Content-Type: application/json' \
    -d "{\"id\":\"calc-php\",\"base_url\":\"$php_url\",\"discovery_key\":\"$DISCOVERY_KEY\"}" \
    "$base/apps/inventory/api/apps" >/dev/null || true
  curl -sf -b "$jar" -H 'Content-Type: application/json' \
    -d "{\"id\":\"calc-api\",\"base_url\":\"$api_url\",\"discovery_key\":\"$DISCOVERY_KEY\"}" \
    "$base/apps/inventory/api/apps" >/dev/null || true
  curl -sf -b "$jar" -X POST "$base/apps/inventory/api/apps/calc-react/refresh" >/dev/null || true
  curl -sf -b "$jar" -X POST "$base/apps/inventory/api/apps/calc-php/refresh" >/dev/null || true
  curl -sf -b "$jar" -X POST "$base/apps/inventory/api/apps/calc-api/refresh" >/dev/null || true
  rm -f "$jar"
}

start_console_vite() {
  ensure_npm web/console
  log "Console Vite on http://localhost:${CONSOLE_PORT} (proxy → $BACKEND)"
  (
    cd web/console
    export GATEDOCK_DEV_BACKEND="$BACKEND"
    npm run dev -- --port "$CONSOLE_PORT" --strictPort
  ) &
  track $!
}

# --- compose mode: backend in containers, Vite on host ---
if [[ "$MODE" == "compose" ]]; then
  if [[ "$USE_AIR" -eq 1 ]]; then
    echo "--air is only supported in local mode" >&2
    exit 1
  fi
  detect_compose
  log "Starting stack with: $COMPOSE_CMD"
  log "Note: nerdctl compose ignores depends_on condition: service_healthy;"
  log "      docker-compose.yml bootstrap already waits on /healthz explicitly."
  $COMPOSE_CMD up --build -d
  wait_http "$BACKEND/healthz" "GateDock"
  start_console_vite
  cat <<EOF

GateDock (compose) is up.
  Console (HMR):  http://localhost:${CONSOLE_PORT}
  Gateway:        $BACKEND
  Sign in:        admin / admin

calc-react and Core Docked Apps UI HMR are not wired in compose mode
(those apps stay container-built / embedded).
For mounted live reload, use local mode: ./scripts/dev.sh

Ctrl+C stops Vite; compose stack keeps running (use: $COMPOSE_CMD down).
EOF
  wait
  exit 0
fi

# --- local mode ---
ensure_console_embed
ensure_npm examples/calc-react
ensure_npm web/core-apps

if [[ ! -f examples/calc-react/dist/ui/calc-react.js ]]; then
  log "Building calc-react (initial dist for Go static server)…"
  (cd examples/calc-react && npm run build)
fi

log "Building GateDock + calculator binaries…"
mkdir -p bin tmp
go build -o gatedock ./cmd/gatedock
# Each example is its own Go module (not part of the root module).
(cd examples/calc-react && go build -o ../../bin/calc-react ./server)
(cd examples/calc-api && go build -o ../../bin/calc-api .)

# Stop stale processes from a previous run
pkill -f './bin/calc-react' 2>/dev/null || true
pkill -f './bin/calc-api' 2>/dev/null || true
pkill -f './gatedock --dev' 2>/dev/null || true
pkill -f './tmp/gatedock' 2>/dev/null || true
pkill -f 'php -S 127.0.0.1:8092' 2>/dev/null || true
pkill -f 'php -S localhost:8092' 2>/dev/null || true
sleep 0.3

log "Starting calc-react Go API/discovery on :8091 (mounted entry → Vite)"
GATEDOCK_MOUNTED_ENTRY="$MOUNTED_ENTRY" \
  ./bin/calc-react --listen :8091 --discovery-key "$DISCOVERY_KEY" --static examples/calc-react/dist &
track $!

log "Starting calc-react Vite HMR on :${CALC_REACT_PORT}"
(
  cd examples/calc-react
  export GATEDOCK_CALC_REACT_PORT="$CALC_REACT_PORT"
  npm run dev -- --port "$CALC_REACT_PORT" --strictPort
) &
track $!

log "Starting Core Docked Apps Vite HMR on :${CORE_APPS_PORT}"
(
  cd web/core-apps
  export GATEDOCK_CORE_APPS_PORT="$CORE_APPS_PORT"
  npm run dev -- --port "$CORE_APPS_PORT" --strictPort
) &
track $!

log "Starting calc-api on :8093"
./bin/calc-api --listen :8093 --discovery-key "$DISCOVERY_KEY" &
track $!

if command -v php >/dev/null 2>&1; then
  log "Starting calc-php on :8092"
  (cd examples/calc-php && GATEDOCK_DISCOVERY_KEY="$DISCOVERY_KEY" php -S localhost:8092 router.php) &
  track $!
else
  log "warning: php not found — calc-php skipped (install php-cli or use compose)"
fi

rm -f gatedock-dev.db gatedock-dev.db-wal gatedock-dev.db-shm

export GATEDOCK_CORE_APPS_DEV_URL="$CORE_APPS_DEV_URL"

if [[ "$USE_AIR" -eq 1 ]]; then
  if command -v air >/dev/null 2>&1; then
    log "Starting GateDock with Air (opt-in Go auto-reload)"
    air -c .air.toml &
    track $!
  else
    log "Air not on PATH; using go run github.com/air-verse/air@latest"
    go run github.com/air-verse/air@latest -c .air.toml &
    track $!
  fi
else
  log "Starting GateDock on :8080"
  GATEDOCK_CORE_APPS_DEV_URL="$CORE_APPS_DEV_URL" \
    ./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://localhost:8080 &
  track $!
fi

wait_http "$BACKEND/healthz" "GateDock"
wait_http "http://localhost:${CORE_APPS_PORT}/src/apidocs/entry.tsx" "Core Docked Apps Vite"
register_apps "$BACKEND" \
  "http://localhost:8091" \
  "http://localhost:8092" \
  "http://localhost:8093"

start_console_vite

cat <<EOF

GateDock dev mode is up.
  Console (HMR):     http://localhost:${CONSOLE_PORT}
  calc-react (HMR):  http://localhost:${CALC_REACT_PORT}  (mounted entry loaded by Console)
  Core Apps (HMR):   http://localhost:${CORE_APPS_PORT}  (iam / inventory / audit / apidocs)
  Gateway:           $BACKEND
  Sign in:           admin / admin

Use localhost (not 127.0.0.1) so the session cookie stays on one host.
Optional Go reload: ./scripts/dev.sh --air   or   make dev AIR=1

Ctrl+C stops everything started by this script.
EOF

wait
