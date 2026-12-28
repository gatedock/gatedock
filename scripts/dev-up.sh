#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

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

echo "Building calc-react UI…"
ensure_npm examples/calc-react
rm -rf examples/calc-react/dist
(cd examples/calc-react && npm run build)

echo "Building GateDock + calculator Docked Apps…"
mkdir -p bin
# go build -o overwrites these binaries in place, so they stay fresh.
go build -o gatedock ./cmd/gatedock
# Each example is its own Go module (not part of the root module).
(cd examples/calc-react && go build -o ../../bin/calc-react ./server)
(cd examples/calc-api && go build -o ../../bin/calc-api .)

pkill -f './bin/calc-react' 2>/dev/null || true
pkill -f './bin/calc-api' 2>/dev/null || true
pkill -f 'php -S .*8092' 2>/dev/null || true
pkill -f './gatedock --dev' 2>/dev/null || true
sleep 0.5

./bin/calc-react --listen :8091 --discovery-key dev-secret --static examples/calc-react/dist &
./bin/calc-api --listen :8093 --discovery-key dev-secret &
if command -v php >/dev/null 2>&1; then
  (cd examples/calc-php && GATEDOCK_DISCOVERY_KEY=dev-secret php -S 127.0.0.1:8092 router.php) &
else
  echo "warning: php not found — start calc-php via docker compose or install php-cli"
fi
sleep 0.5

rm -f gatedock-dev.db gatedock-dev.db-wal gatedock-dev.db-shm
./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://127.0.0.1:8080 &
GD_PID=$!
sleep 1

echo "Registering calculator Docked Apps…"
COOKIE_JAR=$(mktemp)
curl -sf -c "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}' \
  http://127.0.0.1:8080/api/auth/login >/dev/null

curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"id":"calc-react","base_url":"http://127.0.0.1:8091","discovery_key":"dev-secret"}' \
  http://127.0.0.1:8080/apps/inventory/api/apps >/dev/null || true
curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"id":"calc-php","base_url":"http://127.0.0.1:8092","discovery_key":"dev-secret"}' \
  http://127.0.0.1:8080/apps/inventory/api/apps >/dev/null || true
curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"id":"calc-api","base_url":"http://127.0.0.1:8093","discovery_key":"dev-secret"}' \
  http://127.0.0.1:8080/apps/inventory/api/apps >/dev/null || true

curl -sf -b "$COOKIE_JAR" -X POST http://127.0.0.1:8080/apps/inventory/api/apps/calc-react/refresh >/dev/null || true
curl -sf -b "$COOKIE_JAR" -X POST http://127.0.0.1:8080/apps/inventory/api/apps/calc-php/refresh >/dev/null || true
curl -sf -b "$COOKIE_JAR" -X POST http://127.0.0.1:8080/apps/inventory/api/apps/calc-api/refresh >/dev/null || true

echo ""
echo "GateDock is up at http://127.0.0.1:8080"
echo "Sign in: admin / admin"
echo "PID $GD_PID — stop with: kill $GD_PID; pkill -f './bin/calc-react'; pkill -f './bin/calc-api'; pkill -f 'php -S .*8092'"
wait "$GD_PID"
