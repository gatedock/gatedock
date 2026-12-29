#!/usr/bin/env bash
# Production-style local demo: embedded Console, calculator Docked Apps, no Vite.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# shellcheck source=scripts/lib/apps.sh
. "$ROOT/scripts/lib/apps.sh"

NO_EXAMPLES=0
DISCOVERY_KEY="${GATEDOCK_DISCOVERY_KEY:-dev-secret}"
GATEWAY="http://127.0.0.1:8080"

usage() {
  cat <<'EOF'
Usage: ./scripts/dev-up.sh [options]

  (default)     Build GateDock + calculator Docked Apps, start them, and register
                the calculators. Open http://127.0.0.1:8080 (admin / admin).

  --app <id>=<base-url>[,key=<discovery-key>]
                Register a Docked App after GateDock is healthy. Repeatable.
                Example: --app sandbox=http://localhost:9090
  --no-examples Skip building, starting, and registering the in-repo calculators.
  -h, --help    Show this help.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --no-examples) NO_EXAMPLES=1; shift ;;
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

# Install npm deps only when node_modules is missing or lock/manifest is newer.
# Compatible with macOS bash 3.2 and Linux bash.
ensure_npm() {
  local dir="$1"
  if [[ ! -d "$dir/node_modules" || "$dir/package.json" -nt "$dir/node_modules" || ( -f "$dir/package-lock.json" && "$dir/package-lock.json" -nt "$dir/node_modules" ) ]]; then
    echo "Installing npm dependencies in $dir…"
    (cd "$dir" && npm install)
    touch "$dir/node_modules"
  fi
}

wait_http() {
  local url="$1"
  local name="$2"
  local tries="${3:-60}"
  local n=0
  while [[ "$n" -lt "$tries" ]]; do
    if curl -sf "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.5
    n=$((n + 1))
  done
  echo "timed out waiting for ${name} at ${url}" >&2
  return 1
}

echo "Building Console…"
ensure_npm web/console
rm -rf web/console/dist
(cd web/console && npm run build)
rm -rf cmd/gatedock/console
mkdir -p cmd/gatedock/console
cp -R web/console/dist/. cmd/gatedock/console/

echo "Building Core Docked Apps…"
ensure_npm web/core-apps
# Vite writes web/core-apps/dist, then build.mjs copies ui/*.js into
# internal/core/ui. Keep .gitkeep; do not touch Go sources.
rm -rf web/core-apps/dist
rm -f internal/core/ui/*.js internal/core/ui/*.css internal/core/ui/*.map
(cd web/core-apps && npm run build)

if [[ "$NO_EXAMPLES" -eq 0 ]]; then
  echo "Building calc-react UI…"
  ensure_npm examples/calc-react
  rm -rf examples/calc-react/dist
  (cd examples/calc-react && npm run build)
fi

echo "Building GateDock…"
mkdir -p bin
# go build -o overwrites these binaries in place, so they stay fresh.
go build -o gatedock ./cmd/gatedock
if [[ "$NO_EXAMPLES" -eq 0 ]]; then
  echo "Building calculator Docked Apps…"
  # Each example is its own Go module (not part of the root module).
  (cd examples/calc-react && go build -o ../../bin/calc-react ./server)
  (cd examples/calc-api && go build -o ../../bin/calc-api .)
fi

pkill -f './bin/calc-react' 2>/dev/null || true
pkill -f './bin/calc-api' 2>/dev/null || true
pkill -f 'php -S .*8092' 2>/dev/null || true
pkill -f './gatedock --dev' 2>/dev/null || true
sleep 0.5

if [[ "$NO_EXAMPLES" -eq 0 ]]; then
  ./bin/calc-react --listen :8091 --discovery-key "$DISCOVERY_KEY" --static examples/calc-react/dist &
  ./bin/calc-api --listen :8093 --discovery-key "$DISCOVERY_KEY" &
  if command -v php >/dev/null 2>&1; then
    (cd examples/calc-php && GATEDOCK_DISCOVERY_KEY="$DISCOVERY_KEY" php -S 127.0.0.1:8092 router.php) &
  else
    echo "warning: php not found — start calc-php via docker compose or install php-cli"
  fi
  sleep 0.5
fi

rm -f gatedock-dev.db gatedock-dev.db-wal gatedock-dev.db-shm
./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://127.0.0.1:8080 &
GD_PID=$!

wait_http "$GATEWAY/healthz" "GateDock"
if [[ "$NO_EXAMPLES" -eq 0 ]]; then
  wait_http "http://127.0.0.1:8091/healthz" "calc-react" || true
  wait_http "http://127.0.0.1:8093/healthz" "calc-api" || true
  if command -v php >/dev/null 2>&1; then
    wait_http "http://127.0.0.1:8092/healthz" "calc-php" || true
  fi
  register_startup_apps "$GATEWAY" 1 \
    "http://127.0.0.1:8091" \
    "http://127.0.0.1:8092" \
    "http://127.0.0.1:8093" \
    "$DISCOVERY_KEY"
else
  register_startup_apps "$GATEWAY" 0
fi

echo ""
echo "GateDock is up at http://127.0.0.1:8080"
echo "Sign in: admin / admin"
echo "Docked Apps:"
print_startup_docked_apps "$GATEWAY"
if [[ "$NO_EXAMPLES" -eq 1 ]]; then
  echo "PID $GD_PID — stop with: kill $GD_PID"
else
  echo "PID $GD_PID — stop with: kill $GD_PID; pkill -f './bin/calc-react'; pkill -f './bin/calc-api'; pkill -f 'php -S .*8092'"
fi
wait "$GD_PID"
