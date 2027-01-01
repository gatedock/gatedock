#!/usr/bin/env bash
# Build GateDock, start E2E fixture Docked Apps + ephemeral OIDC/SAML IdPs, run Playwright.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# shellcheck source=scripts/lib/ports.sh
. "$ROOT/scripts/lib/ports.sh"

RUN_DIR="$ROOT/e2e/run"
LOG_DIR="$RUN_DIR/logs"
PID_DIR="$RUN_DIR/pids"
mkdir -p "$RUN_DIR" "$LOG_DIR" "$PID_DIR"

BASE_URL="${E2E_BASE_URL:-http://localhost:8080}"
COMPOSE_FILE="$ROOT/e2e/docker-compose.yml"
# Same override as scripts/dev.sh (e.g. COMPOSE_CMD="nerdctl compose").
COMPOSE_CMD="${COMPOSE_CMD:-}"
GATEWAY_LISTEN_PORT=8080
BASE_PORT="$(url_tcp_port "$BASE_URL")"
DEX_PORT=5556
SAML_PORT=8088

detect_compose() {
  if [[ -n "$COMPOSE_CMD" ]]; then
    return 0
  fi
  # Prefer a reachable Docker daemon. `docker compose version` can succeed even
  # when the daemon is unavailable (Rancher Desktop often exposes nerdctl instead).
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    COMPOSE_CMD="docker compose"
  elif command -v nerdctl >/dev/null 2>&1; then
    COMPOSE_CMD="nerdctl compose"
  elif command -v docker >/dev/null 2>&1 && sudo docker info >/dev/null 2>&1; then
    COMPOSE_CMD="sudo docker compose"
  else
    echo "neither docker compose nor nerdctl found; set COMPOSE_CMD" >&2
    exit 1
  fi
}

compose() {
  detect_compose
  # COMPOSE_CMD is a command plus subcommand, e.g. "docker compose".
  # shellcheck disable=SC2086
  $COMPOSE_CMD -f "$COMPOSE_FILE" "$@"
}

wait_http() {
  local url="$1"
  local name="$2"
  local tries="${3:-60}"
  local n=0
  while [[ "$n" -lt "$tries" ]]; do
    if curl -sf "$url" >/dev/null 2>&1; then
      echo "$name is ready"
      return 0
    fi
    sleep 1
    n=$((n + 1))
  done
  echo "timed out waiting for $name ($url)" >&2
  return 1
}

stop_pidfile() {
  local file="$1"
  if [[ -f "$file" ]]; then
    local pid
    pid="$(cat "$file")"
    if kill -0 "$pid" >/dev/null 2>&1; then
      kill "$pid" >/dev/null 2>&1 || true
      wait "$pid" >/dev/null 2>&1 || true
    fi
    rm -f "$file"
  fi
}

cleanup() {
  stop_pidfile "$PID_DIR/gatedock.pid"
  stop_pidfile "$PID_DIR/gatedock-anon.pid"
  stop_pidfile "$PID_DIR/fixture-mounted.pid"
  stop_pidfile "$PID_DIR/fixture-ssr.pid"
  stop_pidfile "$PID_DIR/fixture-api.pid"
  stop_pidfile "$PID_DIR/fixture-store.pid"
  stop_pidfile "$PID_DIR/fixture-store-b.pid"
  stop_pidfile "$PID_DIR/fixture-files.pid"
  sweep_e2e_stack
  sweep_dev_stack
  if [[ "${E2E_KEEP_IDPS:-}" != "1" && -n "$COMPOSE_CMD" ]]; then
    compose down --remove-orphans >/dev/null 2>&1 || true
  fi
}

require_e2e_app_ports_free() {
  local rc=0
  check_ports_free \
    "$GATEWAY_LISTEN_PORT" "GateDock Gateway" \
    "scripts/e2e.sh starts the Gateway on :${GATEWAY_LISTEN_PORT} (same port as scripts/dev.sh)." \
    8081 "GateDock Gateway (anonymous Console)" \
    "scripts/e2e.sh starts a second Gateway on :8081 for anonymous Console tests." \
    || rc=1
  if [[ "$BASE_PORT" != "$GATEWAY_LISTEN_PORT" ]]; then
    check_ports_free \
      "$BASE_PORT" "GateDock Gateway (E2E_BASE_URL)" \
      "Point E2E_BASE_URL at a free Gateway URL, or free TCP port ${BASE_PORT}." \
      || rc=1
  fi
  check_ports_free \
    8091 "E2E fixture-mounted" \
    "scripts/e2e.sh starts fixture-mounted on :8091." \
    8092 "E2E fixture-ssr" \
    "scripts/e2e.sh starts fixture-ssr on :8092." \
    8093 "E2E fixture-api" \
    "scripts/e2e.sh starts fixture-api on :8093." \
    8094 "E2E fixture-store" \
    "scripts/e2e.sh starts fixture-store on :8094." \
    8095 "E2E fixture-files" \
    "scripts/e2e.sh starts fixture-files on :8095." \
    8096 "E2E fixture-store-b" \
    "scripts/e2e.sh starts fixture-store-b on :8096." \
    || rc=1
  return "$rc"
}

require_idp_port() {
  local port="$1"
  local role="$2"
  local url="$3"
  if ! port_in_use "$port"; then
    return 0
  fi
  if curl -sf "$url" >/dev/null 2>&1; then
    echo "${role} already answering on :${port}; reusing it."
    return 0
  fi
  report_port_busy "$port" "$role" \
    "Free TCP port ${port}, or stop a leftover IdP container (e2e/docker-compose.yml)."
  return 1
}

require_e2e_ports_free() {
  local rc=0
  require_e2e_app_ports_free || rc=1
  require_idp_port "$DEX_PORT" "Dex OIDC IdP" \
    "http://localhost:${DEX_PORT}/dex/.well-known/openid-configuration" || rc=1
  require_idp_port "$SAML_PORT" "SAML IdP" \
    "http://localhost:${SAML_PORT}/simplesaml/saml2/idp/metadata.php" || rc=1
  return "$rc"
}

if [[ "${E2E_NO_CLEANUP:-}" != "1" ]]; then
  trap cleanup EXIT
fi

detect_compose

# Stop leftovers from a previous E2E run or from scripts/dev.sh before binding.
stop_pidfile "$PID_DIR/gatedock.pid"
stop_pidfile "$PID_DIR/gatedock-anon.pid"
stop_pidfile "$PID_DIR/fixture-mounted.pid"
stop_pidfile "$PID_DIR/fixture-ssr.pid"
stop_pidfile "$PID_DIR/fixture-api.pid"
stop_pidfile "$PID_DIR/fixture-store.pid"
stop_pidfile "$PID_DIR/fixture-store-b.pid"
stop_pidfile "$PID_DIR/fixture-files.pid"
sweep_e2e_stack
sweep_dev_stack
sleep 0.3
require_e2e_ports_free

echo "Building Console, Core Docked Apps, and GateDock…"
if [[ "${E2E_SKIP_BUILD:-}" != "1" ]]; then
  (cd web/ui && npm ci && npm run build)
  (cd web/console && npm ci && npm run build)
  (cd web/core-apps && npm ci && npm run build)
  rm -rf cmd/gatedock/console
  mkdir -p cmd/gatedock/console
  cp -R web/console/dist/. cmd/gatedock/console/
  mkdir -p bin
  go build -o gatedock ./cmd/gatedock
fi
mkdir -p bin
go build -o bin/e2e-fixture ./e2e/fixtures

# Recheck immediately before bind: a long build can race with another listener.
require_e2e_ports_free

echo "Starting Dex and SAML IdP containers with: $COMPOSE_CMD"
compose up -d
wait_http "http://localhost:5556/dex/.well-known/openid-configuration" "Dex"
wait_http "http://localhost:8088/simplesaml/saml2/idp/metadata.php" "SAML IdP"

echo "Starting E2E fixture Docked Apps…"
./bin/e2e-fixture --mode mounted --listen :8091 --app-id fixture-mounted \
  --audience http://127.0.0.1:8091 --issuers "$BASE_URL,http://localhost:8081" \
  >"$LOG_DIR/fixture-mounted.log" 2>&1 &
echo $! >"$PID_DIR/fixture-mounted.pid"
./bin/e2e-fixture --mode server-rendered --listen :8092 --app-id fixture-ssr \
  --audience http://127.0.0.1:8092 --issuers "$BASE_URL,http://localhost:8081" \
  >"$LOG_DIR/fixture-ssr.log" 2>&1 &
echo $! >"$PID_DIR/fixture-ssr.pid"
./bin/e2e-fixture --mode api-only --listen :8093 --app-id fixture-api \
  --audience http://127.0.0.1:8093 --issuers "$BASE_URL,http://localhost:8081" \
  >"$LOG_DIR/fixture-api.log" 2>&1 &
echo $! >"$PID_DIR/fixture-api.pid"
./bin/e2e-fixture --mode api-only --listen :8094 --app-id fixture-store \
  --audience http://127.0.0.1:8094 --issuers "$BASE_URL,http://localhost:8081" \
  --provides object-store \
  >"$LOG_DIR/fixture-store.log" 2>&1 &
echo $! >"$PID_DIR/fixture-store.pid"
./bin/e2e-fixture --mode api-only --listen :8096 --app-id fixture-store-b \
  --audience http://127.0.0.1:8096 --issuers "$BASE_URL,http://localhost:8081" \
  --provides object-store \
  >"$LOG_DIR/fixture-store-b.log" 2>&1 &
echo $! >"$PID_DIR/fixture-store-b.pid"
./bin/e2e-fixture --mode api-only --listen :8095 --app-id fixture-files \
  --audience http://127.0.0.1:8095 --issuers "$BASE_URL,http://localhost:8081" \
  --requires object-store \
  >"$LOG_DIR/fixture-files.log" 2>&1 &
echo $! >"$PID_DIR/fixture-files.pid"

wait_http_for_pid "http://127.0.0.1:8091/healthz" "fixture-mounted" \
  "$(cat "$PID_DIR/fixture-mounted.pid")" 8091 60 1
echo "fixture-mounted is ready"
wait_http_for_pid "http://127.0.0.1:8092/healthz" "fixture-ssr" \
  "$(cat "$PID_DIR/fixture-ssr.pid")" 8092 60 1
echo "fixture-ssr is ready"
wait_http_for_pid "http://127.0.0.1:8093/healthz" "fixture-api" \
  "$(cat "$PID_DIR/fixture-api.pid")" 8093 60 1
echo "fixture-api is ready"
wait_http_for_pid "http://127.0.0.1:8094/healthz" "fixture-store" \
  "$(cat "$PID_DIR/fixture-store.pid")" 8094 60 1
echo "fixture-store is ready"
wait_http_for_pid "http://127.0.0.1:8095/healthz" "fixture-files" \
  "$(cat "$PID_DIR/fixture-files.pid")" 8095 60 1
echo "fixture-files is ready"
wait_http_for_pid "http://127.0.0.1:8096/healthz" "fixture-store-b" \
  "$(cat "$PID_DIR/fixture-store-b.pid")" 8096 60 1
echo "fixture-store-b is ready"

echo "Starting GateDock…"
rm -f "$RUN_DIR/gatedock.db" "$RUN_DIR/gatedock.db-shm" "$RUN_DIR/gatedock.db-wal"
./gatedock --config e2e/gatedock.yaml --listen :8080 --db "$RUN_DIR/gatedock.db" \
  --public-url "$BASE_URL" \
  >"$LOG_DIR/gatedock.log" 2>&1 &
echo $! >"$PID_DIR/gatedock.pid"
wait_http_for_pid "$BASE_URL/healthz" "GateDock" \
  "$(cat "$PID_DIR/gatedock.pid")" "$GATEWAY_LISTEN_PORT" 60 1
echo "GateDock is ready"

echo "Starting GateDock for anonymous Console tests…"
rm -f "$RUN_DIR/gatedock-anon.db" "$RUN_DIR/gatedock-anon.db-shm" "$RUN_DIR/gatedock-anon.db-wal"
./gatedock --config e2e/gatedock-anon.yaml --listen :8081 --db "$RUN_DIR/gatedock-anon.db" \
  --public-url "http://localhost:8081" \
  >"$LOG_DIR/gatedock-anon.log" 2>&1 &
echo $! >"$PID_DIR/gatedock-anon.pid"
wait_http_for_pid "http://localhost:8081/healthz" "GateDock anonymous Console" \
  "$(cat "$PID_DIR/gatedock-anon.pid")" 8081 60 1
echo "GateDock anonymous Console is ready"

echo "Registering Docked Apps and seeding the restricted user…"
COOKIE_JAR="$RUN_DIR/admin.cookies"
curl -sf -c "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}' \
  "$BASE_URL/api/auth/login" >/dev/null

register_app() {
  local id="$1" url="$2"
  curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
    -d "{\"id\":\"$id\",\"base_url\":\"$url\"}" \
    "$BASE_URL/apps/inventory/api/apps" >/dev/null
  curl -sf -b "$COOKIE_JAR" -X POST "$BASE_URL/apps/inventory/api/apps/$id/refresh" >/dev/null
}

register_app fixture-mounted "http://127.0.0.1:8091"
register_app fixture-ssr "http://127.0.0.1:8092"
register_app fixture-api "http://127.0.0.1:8093"
register_app fixture-store "http://127.0.0.1:8094"
register_app fixture-files "http://127.0.0.1:8095"

ANON_URL="http://localhost:8081"
ANON_COOKIE_JAR="$RUN_DIR/admin-anon.cookies"
curl -sf -c "$ANON_COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}' \
  "$ANON_URL/api/auth/login" >/dev/null
register_anon_app() {
  local id="$1" url="$2"
  curl -sf -b "$ANON_COOKIE_JAR" -H 'Content-Type: application/json' \
    -d "{\"id\":\"$id\",\"base_url\":\"$url\"}" \
    "$ANON_URL/apps/inventory/api/apps" >/dev/null
  curl -sf -b "$ANON_COOKIE_JAR" -X POST "$ANON_URL/apps/inventory/api/apps/$id/refresh" >/dev/null
}
register_anon_app fixture-mounted "http://127.0.0.1:8091"
register_anon_app fixture-ssr "http://127.0.0.1:8092"
register_anon_app fixture-api "http://127.0.0.1:8093"
curl -sf -b "$ANON_COOKIE_JAR" -H 'Content-Type: application/json' \
  -X PATCH -d '{"allow_anonymous":true}' \
  "$ANON_URL/apps/inventory/api/consoles/default" >/dev/null

USER_JSON="$(curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"username":"restricted","email":"restricted@example.com","display_name":"Restricted User","password":"restricted-e2e"}' \
  "$BASE_URL/apps/iam/api/users")"
USER_ID="$(printf '%s' "$USER_JSON" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')"
for path in /Routes/fixture-mounted/* /Routes/fixture-ssr/* /Routes/fixture-api/*; do
  curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
    -d "{\"principal_type\":\"user\",\"principal_id\":\"$USER_ID\",\"path\":\"$path\"}" \
    "$BASE_URL/apps/iam/api/grants" >/dev/null
done

echo "Installing Playwright dependencies…"
(cd e2e && npm ci && npx playwright install chromium)

echo "Running Playwright…"
(
  cd e2e
  if [[ "${E2E_HEADED:-}" == "1" ]]; then
    npx playwright test --headed "$@"
  elif [[ "${E2E_UI:-}" == "1" ]]; then
    npx playwright test --ui "$@"
  else
    npx playwright test "$@"
  fi
)
