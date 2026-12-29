#!/usr/bin/env bash
# Production-style local demo: embedded Console, no Vite. Dock apps with --app.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# shellcheck source=scripts/lib/apps.sh
. "$ROOT/scripts/lib/apps.sh"

GATEWAY="http://127.0.0.1:8080"

usage() {
  cat <<'EOF'
Usage: ./scripts/dev-up.sh [options]

  (default)     Build GateDock, start it, and register any --app entries.
                Open http://127.0.0.1:8080 (admin / admin).
                Example apps: https://github.com/gatedock/example-docked-apps

  --app <id>=<base-url>[,key=<discovery-key>]
                Register a Docked App after GateDock is healthy. Repeatable.
                Example: --app sandbox=http://localhost:9090
  -h, --help    Show this help.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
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

echo "Building @gatedock/ui…"
ensure_npm web/ui
(cd web/ui && npm run build)

echo "Building Core Docked Apps…"
ensure_npm web/core-apps
# Vite writes web/core-apps/dist, then build.mjs copies ui/*.js into
# internal/core/ui. Keep .gitkeep; do not touch Go sources.
rm -rf web/core-apps/dist
rm -f internal/core/ui/*.js internal/core/ui/*.css internal/core/ui/*.map
(cd web/core-apps && npm run build)

echo "Building GateDock…"
mkdir -p bin
# go build -o overwrites these binaries in place, so they stay fresh.
go build -o gatedock ./cmd/gatedock

pkill -f './gatedock --dev' 2>/dev/null || true
sleep 0.5

rm -f gatedock-dev.db gatedock-dev.db-wal gatedock-dev.db-shm
./gatedock --dev --listen :8080 --db gatedock-dev.db --public-url http://127.0.0.1:8080 &
GD_PID=$!

wait_http "$GATEWAY/healthz" "GateDock"
register_startup_apps "$GATEWAY"

echo ""
echo "GateDock is up at http://127.0.0.1:8080"
echo "Sign in: admin / admin"
echo "Docked Apps:"
print_startup_docked_apps "$GATEWAY"
echo "PID $GD_PID — stop with: kill $GD_PID"
wait "$GD_PID"
