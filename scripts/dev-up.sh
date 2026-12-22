#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [[ ! -f web/console/dist/index.html ]]; then
  echo "Building Console…"
  (cd web/console && npm install && npm run build)
fi
rm -rf cmd/gatedock/console
mkdir -p cmd/gatedock/console
cp -R web/console/dist/. cmd/gatedock/console/

echo "Building binaries…"
mkdir -p bin
go build -o gatedock ./cmd/gatedock
go build -o bin/ipam ./examples/ipam
go build -o bin/f5 ./examples/f5

pkill -f './bin/ipam' 2>/dev/null || true
pkill -f './bin/f5' 2>/dev/null || true
pkill -f './gatedock --dev' 2>/dev/null || true
sleep 0.5

./bin/ipam --listen :8091 --discovery-key dev-secret --gateway http://127.0.0.1:8080 &
./bin/f5 --listen :8092 --discovery-key dev-secret &
sleep 0.5

rm -f gatedock-dev.db gatedock-dev.db-wal gatedock-dev.db-shm
./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://127.0.0.1:8080 &
GD_PID=$!
sleep 1

echo "Registering demo Docked Apps…"
COOKIE_JAR=$(mktemp)
curl -sf -c "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}' \
  http://127.0.0.1:8080/api/auth/login >/dev/null

curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"id":"ipam","base_url":"http://127.0.0.1:8091","discovery_key":"dev-secret"}' \
  http://127.0.0.1:8080/api/admin/apps >/dev/null || true
curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"id":"f5","base_url":"http://127.0.0.1:8092","discovery_key":"dev-secret"}' \
  http://127.0.0.1:8080/api/admin/apps >/dev/null || true

# Optional second IPAM instance with nav_prefix
curl -sf -b "$COOKIE_JAR" -H 'Content-Type: application/json' \
  -d '{"id":"ipam-east","base_url":"http://127.0.0.1:8091","discovery_key":"dev-secret","nav_prefix":"East"}' \
  http://127.0.0.1:8080/api/admin/apps >/dev/null || true

curl -sf -b "$COOKIE_JAR" -X POST http://127.0.0.1:8080/api/admin/apps/ipam/refresh >/dev/null || true
curl -sf -b "$COOKIE_JAR" -X POST http://127.0.0.1:8080/api/admin/apps/f5/refresh >/dev/null || true
curl -sf -b "$COOKIE_JAR" -X POST http://127.0.0.1:8080/api/admin/apps/ipam-east/refresh >/dev/null || true

echo ""
echo "GateDock is up at http://127.0.0.1:8080"
echo "Sign in: admin / admin"
echo "PID $GD_PID — stop with: kill $GD_PID; pkill -f './bin/ipam'; pkill -f './bin/f5'"
wait "$GD_PID"
