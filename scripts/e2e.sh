#!/usr/bin/env bash
# Build GateDock, start example Docked Apps + ephemeral OIDC/SAML IdPs, run Playwright.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

RUN_DIR="$ROOT/e2e/run"
LOG_DIR="$RUN_DIR/logs"
PID_DIR="$RUN_DIR/pids"
mkdir -p "$RUN_DIR" "$LOG_DIR" "$PID_DIR"

BASE_URL="${E2E_BASE_URL:-http://localhost:8080}"
COMPOSE_FILE="$ROOT/e2e/docker-compose.yml"
# Same override as scripts/dev.sh (e.g. COMPOSE_CMD="nerdctl compose").
COMPOSE_CMD="${COMPOSE_CMD:-}"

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
  local i
  for i in $(seq 1 "$tries"); do
    if curl -sf "$url" >/dev/null 2>&1; then
      echo "$name is ready"
      return 0
    fi
    sleep 1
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
  stop_pidfile "$PID_DIR/calc-react.pid"
  stop_pidfile "$PID_DIR/calc-api.pid"
  stop_pidfile "$PID_DIR/calc-php.pid"
  if [[ "${E2E_KEEP_IDPS:-}" != "1" ]]; then
    compose down --remove-orphans >/dev/null 2>&1 || true
  fi
}

if [[ "${E2E_NO_CLEANUP:-}" != "1" ]]; then
  trap cleanup EXIT
fi

echo "Building Console, Core Docked Apps, and GateDock…"
if [[ "${E2E_SKIP_BUILD:-}" != "1" ]]; then
  (cd web/console && npm ci && npm run build)
  (cd web/core-apps && npm ci && npm run build)
  rm -rf cmd/gatedock/console
  mkdir -p cmd/gatedock/console
  cp -R web/console/dist/. cmd/gatedock/console/
  (cd examples/calc-react && npm ci && npm run build)
  mkdir -p bin
  go build -o gatedock ./cmd/gatedock
  (cd examples/calc-react && go build -o ../../bin/calc-react ./server)
  (cd examples/calc-api && go build -o ../../bin/calc-api .)
fi

if ! command -v php >/dev/null 2>&1; then
  echo "php is required to run calc-php for E2E (install php-cli)" >&2
  exit 1
fi

detect_compose
echo "Starting Dex and SAML IdP containers with: $COMPOSE_CMD"
compose up -d
wait_http "http://localhost:5556/dex/.well-known/openid-configuration" "Dex"
wait_http "http://localhost:8088/simplesaml/saml2/idp/metadata.php" "SAML IdP"

echo "Starting example Docked Apps…"
./bin/calc-react --listen :8091 --discovery-key dev-secret --static examples/calc-react/dist \
  >"$LOG_DIR/calc-react.log" 2>&1 &
echo $! >"$PID_DIR/calc-react.pid"
./bin/calc-api --listen :8093 --discovery-key dev-secret \
  >"$LOG_DIR/calc-api.log" 2>&1 &
echo $! >"$PID_DIR/calc-api.pid"
(
  cd examples/calc-php
  GATEDOCK_DISCOVERY_KEY=dev-secret php -S 127.0.0.1:8092 router.php
) >"$LOG_DIR/calc-php.log" 2>&1 &
echo $! >"$PID_DIR/calc-php.pid"

wait_http "http://127.0.0.1:8091/healthz" "calc-react"
wait_http "http://127.0.0.1:8092/healthz" "calc-php"
wait_http "http://127.0.0.1:8093/healthz" "calc-api"

echo "Starting GateDock…"
rm -f "$RUN_DIR/gatedock.db" "$RUN_DIR/gatedock.db-shm" "$RUN_DIR/gatedock.db-wal"
./gatedock --config e2e/gatedock.yaml --listen :8080 --db "$RUN_DIR/gatedock.db" \
  --public-url "$BASE_URL" \
  >"$LOG_DIR/gatedock.log" 2>&1 &
echo $! >"$PID_DIR/gatedock.pid"
wait_http "$BASE_URL/healthz" "GateDock"

echo "Registering Docked Apps and seeding the restricted user…"
COOKIE_JAR="$RUN_DIR/admin.cookies"
curl -sf -c "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}' \
  "$BASE_URL/api/auth/login" >/dev/null

register_app() {
  local id="$1" url="$2"
  curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
    -d "{\"id\":\"$id\",\"base_url\":\"$url\",\"discovery_key\":\"dev-secret\"}" \
    "$BASE_URL/apps/inventory/api/apps" >/dev/null
  curl -sf -b "$COOKIE_JAR" -X POST "$BASE_URL/apps/inventory/api/apps/$id/refresh" >/dev/null
}

register_app calc-react "http://127.0.0.1:8091"
register_app calc-php "http://127.0.0.1:8092"
register_app calc-api "http://127.0.0.1:8093"

USER_JSON="$(curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"username":"restricted","email":"restricted@example.com","display_name":"Restricted User","password":"restricted-e2e"}' \
  "$BASE_URL/apps/iam/api/users")"
USER_ID="$(printf '%s' "$USER_JSON" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')"
for path in /Routes/calc-react/Calc /Routes/calc-php/Calc /Routes/calc-api/Calc; do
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
