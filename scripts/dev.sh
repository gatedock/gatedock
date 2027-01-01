#!/usr/bin/env bash
# Frictionless GateDock development: Gateway + Vite Console HMR
# + Core Docked Apps HMR. Dock extra apps with --app.
# See docs/dev-mode.md.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# shellcheck source=scripts/lib/ports.sh
. "$ROOT/scripts/lib/ports.sh"
# shellcheck source=scripts/lib/apps.sh
. "$ROOT/scripts/lib/apps.sh"
# shellcheck source=scripts/lib/npm.sh
. "$ROOT/scripts/lib/npm.sh"

MODE="local" # local | compose
USE_AIR=0
BACKEND="${GATEDOCK_DEV_BACKEND:-http://localhost:8080}"
CONSOLE_PORT="${GATEDOCK_CONSOLE_PORT:-5173}"
CORE_APPS_PORT="${GATEDOCK_CORE_APPS_PORT:-5175}"
# Absolute Vite origin so GateDock can advertise Core Docked App HMR entries.
CORE_APPS_DEV_URL="${GATEDOCK_CORE_APPS_DEV_URL:-http://localhost:${CORE_APPS_PORT}}"
COMPOSE_CMD="${COMPOSE_CMD:-}"
GATEWAY_LISTEN_PORT=8080
BACKEND_PORT="$(url_tcp_port "$BACKEND")"

PIDS=()
CLEANED=0
STARTED_STACK=0
CORE_APPS_VITE_PID=""
GATEWAY_PID=""
CONSOLE_PID=""

usage() {
  cat <<'EOF'
Usage: ./scripts/dev.sh [options]

  (default)     Start local Go Gateway, Core Docked Apps Vite, and Console Vite.
                Open http://localhost:5173 (admin / admin).
                Dock apps with --app (repeatable). Example apps:
                https://github.com/gatedock/example-docked-apps

  --compose     Start backend via docker/nerdctl compose; run Console Vite on the host.
  --air         Opt-in Go auto-reload with Air (.air.toml). Local mode only.
  --app <id>=<base-url>
                Register a Docked App after GateDock is healthy. Repeatable.
                Example: --app sandbox=http://localhost:9090
                Compose: the Gateway reaches host apps via host.lima.internal
                or host.docker.internal (the URL is used as given).
  -h, --help    Show this help.

Environment:
  GATEDOCK_DEV_BACKEND      Gateway URL for the Console proxy (default http://localhost:8080)
  GATEDOCK_CONSOLE_PORT     Console Vite port (default 5173)
  GATEDOCK_CORE_APPS_PORT   Core Docked Apps Vite port (default 5175)
  GATEDOCK_CORE_APPS_DEV_URL  Vite origin for Core Docked Apps HMR
  COMPOSE_CMD               Override compose binary (e.g. "nerdctl compose")
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --compose) MODE="compose"; shift ;;
    --air) USE_AIR=1; shift ;;
    --app)
      if [[ $# -lt 2 ]]; then
        echo "error: --app requires <id>=<base-url>" >&2
        usage >&2
        exit 1
      fi
      add_cli_app "$2" || exit 1
      shift 2
      ;;
    --app=*)
      add_cli_app "${1#--app=}" || exit 1
      shift
      ;;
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
  if [[ "$STARTED_STACK" -eq 0 ]]; then
    return
  fi
  log "Stopping background processes…"
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  # Best-effort sweep for children started without tracking, including leftover
  # E2E processes that share :8080.
  sweep_dev_stack
  sweep_e2e_stack
  # Vite processes for this repo (ports may still be held briefly).
  sweep_repo_vite_ports "$CONSOLE_PORT" "$CORE_APPS_PORT"
}
trap cleanup EXIT INT TERM

track() {
  PIDS+=("$1")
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

compose_gatedock_running() {
  local ids
  # COMPOSE_CMD is a command plus subcommand, e.g. "docker compose".
  # shellcheck disable=SC2086
  ids="$($COMPOSE_CMD ps -q gatedock 2>/dev/null || true)"
  [[ -n "$ids" ]]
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
  if [[ ! -f internal/core/ui/runtime/gatedock-ui.js ]]; then
    log "Building @gatedock/ui runtime into internal/core/ui/runtime (embed requirement)…"
    ensure_npm web/ui
    (cd web/ui && npm run build)
  fi
  if [[ ! -f internal/core/ui/iam.js ]]; then
    log "Building Core Docked Apps into internal/core/ui (embed requirement)…"
    ensure_npm web/core-apps
    (cd web/core-apps && npm run build)
  fi
}

start_console_vite() {
  # Console Vite resolves @gatedock/ui from web/ui/src. Install that package's
  # dependencies even when web/ui/dist has not been built.
  ensure_npm web/ui
  ensure_npm web/console
  log "Console Vite on http://localhost:${CONSOLE_PORT} (proxy → $BACKEND)"
  (
    cd web/console
    export GATEDOCK_DEV_BACKEND="$BACKEND"
    npm run dev -- --port "$CONSOLE_PORT" --strictPort
  ) &
  CONSOLE_PID=$!
  track "$CONSOLE_PID"
}

sweep_startup_leftovers() {
  sweep_dev_stack
  sweep_e2e_stack
  sweep_repo_vite_ports "$CONSOLE_PORT" "$CORE_APPS_PORT"
  sleep 0.3
}

require_local_ports_free() {
  local rc=0
  check_ports_free \
    "$GATEWAY_LISTEN_PORT" "GateDock Gateway" \
    "Local mode always binds :${GATEWAY_LISTEN_PORT}. GATEDOCK_DEV_BACKEND only changes the Console proxy URL." \
    || rc=1
  if [[ "$BACKEND_PORT" != "$GATEWAY_LISTEN_PORT" ]]; then
    check_ports_free \
      "$BACKEND_PORT" "GateDock Gateway (GATEDOCK_DEV_BACKEND)" \
      "Point GATEDOCK_DEV_BACKEND at a free Gateway URL, or free TCP port ${BACKEND_PORT}." \
      || rc=1
  fi
  check_ports_free \
    "$CONSOLE_PORT" "Console Vite" \
    "Override with GATEDOCK_CONSOLE_PORT." \
    "$CORE_APPS_PORT" "Core Docked Apps Vite" \
    "Override with GATEDOCK_CORE_APPS_PORT." \
    || rc=1
  return "$rc"
}

require_compose_ports_free() {
  check_ports_free \
    "$CONSOLE_PORT" "Console Vite" \
    "Override with GATEDOCK_CONSOLE_PORT."
  if port_in_use "$GATEWAY_LISTEN_PORT" || { [[ "$BACKEND_PORT" != "$GATEWAY_LISTEN_PORT" ]] && port_in_use "$BACKEND_PORT"; }; then
    if compose_gatedock_running; then
      log "Compose GateDock is already publishing the Gateway port; continuing."
    else
      if port_in_use "$GATEWAY_LISTEN_PORT"; then
        report_port_busy "$GATEWAY_LISTEN_PORT" "GateDock Gateway" \
          "Compose publishes :${GATEWAY_LISTEN_PORT}. Stop the listener, or tear down a leftover stack."
      fi
      if [[ "$BACKEND_PORT" != "$GATEWAY_LISTEN_PORT" ]] && port_in_use "$BACKEND_PORT"; then
        report_port_busy "$BACKEND_PORT" "GateDock Gateway (GATEDOCK_DEV_BACKEND)" \
          "Point GATEDOCK_DEV_BACKEND at the Compose Gateway, or free TCP port ${BACKEND_PORT}."
      fi
      exit 1
    fi
  fi
}

# --- compose mode: backend in containers, Vite on host ---
if [[ "$MODE" == "compose" ]]; then
  if [[ "$USE_AIR" -eq 1 ]]; then
    echo "--air is only supported in local mode" >&2
    exit 1
  fi
  detect_compose
  sweep_startup_leftovers
  require_compose_ports_free
  STARTED_STACK=1
  log "Starting stack with: $COMPOSE_CMD"
  $COMPOSE_CMD up --build -d
  wait_http_for_pid "$BACKEND/healthz" "GateDock" "" "$BACKEND_PORT" 60 0.5
  # Extra --app entries are registered from the host against the published
  # Gateway port. Use the base URL as given (host.lima.internal /
  # host.docker.internal when the Docked App runs on the host).
  register_startup_apps "$BACKEND"
  start_console_vite
  wait_http_for_pid "http://localhost:${CONSOLE_PORT}" "Console Vite" "$CONSOLE_PID" "$CONSOLE_PORT" 60 0.5
  cat <<EOF

GateDock (compose) is up.
  Console (HMR):  http://localhost:${CONSOLE_PORT}
  Gateway:        $BACKEND
  Sign in:        admin / admin

Docked Apps:
EOF
  print_startup_docked_apps "$BACKEND"
  cat <<EOF

Core Docked Apps UI HMR is not wired in compose mode
(those apps stay embedded).
For mounted live reload, use local mode: ./scripts/dev.sh
Host Docked Apps: pass --app with a URL the container can reach
(host.lima.internal or host.docker.internal).
Example apps: https://github.com/gatedock/example-docked-apps

Ctrl+C stops Vite; compose stack keeps running (use: $COMPOSE_CMD down).
EOF
  wait
  exit 0
fi

# --- local mode ---
ensure_console_embed
ensure_npm web/ui
ensure_npm web/core-apps

log "Building GateDock…"
mkdir -p bin tmp
go build -o gatedock ./cmd/gatedock

# Stop stale processes from a previous run of this script or scripts/e2e.sh
sweep_startup_leftovers
require_local_ports_free
STARTED_STACK=1

log "Starting Core Docked Apps Vite HMR on :${CORE_APPS_PORT}"
(
  cd web/core-apps
  export GATEDOCK_CORE_APPS_PORT="$CORE_APPS_PORT"
  npm run dev -- --port "$CORE_APPS_PORT" --strictPort
) &
CORE_APPS_VITE_PID=$!
track "$CORE_APPS_VITE_PID"

rm -f gatedock-dev.db gatedock-dev.db-wal gatedock-dev.db-shm

export GATEDOCK_CORE_APPS_DEV_URL="$CORE_APPS_DEV_URL"

if [[ "$USE_AIR" -eq 1 ]]; then
  if command -v air >/dev/null 2>&1; then
    log "Starting GateDock with Air (opt-in Go auto-reload)"
    air -c .air.toml &
    GATEWAY_PID=$!
    track "$GATEWAY_PID"
  else
    log "Air not on PATH; using go run github.com/air-verse/air@latest"
    go run github.com/air-verse/air@latest -c .air.toml &
    GATEWAY_PID=$!
    track "$GATEWAY_PID"
  fi
else
  log "Starting GateDock on :8080"
  GATEDOCK_CORE_APPS_DEV_URL="$CORE_APPS_DEV_URL" \
    ./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://localhost:8080 &
  GATEWAY_PID=$!
  track "$GATEWAY_PID"
fi

wait_http_for_pid "$BACKEND/healthz" "GateDock" "$GATEWAY_PID" "$GATEWAY_LISTEN_PORT"
wait_http_for_pid "http://localhost:${CORE_APPS_PORT}/src/apidocs/entry.tsx" "Core Docked Apps Vite" "$CORE_APPS_VITE_PID" "$CORE_APPS_PORT"
register_startup_apps "$BACKEND"

start_console_vite
wait_http_for_pid "http://localhost:${CONSOLE_PORT}" "Console Vite" "$CONSOLE_PID" "$CONSOLE_PORT"

cat <<EOF

GateDock dev mode is up.
  Console (HMR):     http://localhost:${CONSOLE_PORT}
  Core Apps (HMR):   http://localhost:${CORE_APPS_PORT}  (iam / inventory / audit / apidocs)
  Gateway:           $BACKEND
  Sign in:           admin / admin

Docked Apps:
EOF
print_startup_docked_apps "$BACKEND"
cat <<EOF

Use localhost (not 127.0.0.1) so the session cookie stays on one host.
Dock an app: ./scripts/dev.sh --app sandbox=http://localhost:9090
Example apps: https://github.com/gatedock/example-docked-apps
Optional Go reload: ./scripts/dev.sh --air   or   make dev AIR=1

Ctrl+C stops everything started by this script.
EOF

wait
