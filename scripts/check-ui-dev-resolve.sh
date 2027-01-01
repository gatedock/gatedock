#!/usr/bin/env bash
# Start Console and Core Docked Apps Vite without web/ui/dist, request the
# modules that import @gatedock/ui, then stop the servers. Always exits.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

CONSOLE_PORT="${GATEDOCK_UI_RESOLVE_CONSOLE_PORT:-5199}"
CORE_PORT="${GATEDOCK_UI_RESOLVE_CORE_PORT:-5198}"
LOG_DIR="$(mktemp -d)"
PIDS=()

cleanup() {
  local pid
  for pid in "${PIDS[@]:-}"; do
    if [[ -z "$pid" ]]; then
      continue
    fi
    kill -TERM -- "-$pid" 2>/dev/null || true
    kill -TERM "$pid" 2>/dev/null || true
  done
  local i
  for i in $(seq 1 20); do
    local alive=0
    for pid in "${PIDS[@]:-}"; do
      if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
        alive=1
      fi
    done
    if [[ "$alive" -eq 0 ]]; then
      break
    fi
    sleep 0.1
  done
  for pid in "${PIDS[@]:-}"; do
    if [[ -n "$pid" ]]; then
      kill -KILL -- "-$pid" 2>/dev/null || true
      kill -KILL "$pid" 2>/dev/null || true
      wait "$pid" 2>/dev/null || true
    fi
  done
  rm -rf "$LOG_DIR"
}
trap cleanup EXIT INT TERM

rm -rf web/ui/dist

start_vite() {
  local dir="$1"
  local port="$2"
  local log="$3"
  # New session so cleanup can kill Vite and its children as one group.
  setsid bash -c 'cd "$1" && exec npx vite --host 127.0.0.1 --port "$2" --strictPort' _ "$dir" "$port" >"$log" 2>&1 &
  PIDS+=("$!")
}

poll_ok() {
  local url="$1"
  local label="$2"
  local log="$3"
  local expect_source="${4:-}"
  local body="$LOG_DIR/body"
  local code=""
  local i
  for i in $(seq 1 40); do
    code="$(curl -sS --connect-timeout 1 --max-time 5 -o "$body" -w '%{http_code}' "$url" 2>/dev/null || true)"
    if [[ "$code" == "200" ]]; then
      if grep -q 'Failed to resolve entry for package "@gatedock/ui"' "$body" "$log"; then
        echo "$label resolved with the missing @gatedock/ui entry error" >&2
        cat "$log" >&2 || true
        exit 1
      fi
      if [[ -n "$expect_source" ]] && ! grep -q 'web/ui/src/index.ts' "$body"; then
        echo "$label did not resolve @gatedock/ui from web/ui/src" >&2
        head -c 400 "$body" >&2 || true
        exit 1
      fi
      echo "$label HTTP 200"
      return 0
    fi
    sleep 0.5
  done
  echo "$label did not return HTTP 200 (last status: ${code:-none})" >&2
  cat "$log" >&2 || true
  exit 1
}

start_vite web/console "$CONSOLE_PORT" "$LOG_DIR/console.log"
poll_ok "http://127.0.0.1:${CONSOLE_PORT}/src/components/AccountSettings.tsx" "Account Settings" "$LOG_DIR/console.log" source

start_vite web/core-apps "$CORE_PORT" "$LOG_DIR/core.log"
poll_ok "http://127.0.0.1:${CORE_PORT}/src/iam/entry.tsx" "Core Docked Apps IAM entry" "$LOG_DIR/core.log"
# The IAM entry loads IamApp; TokensTab is the module that imports @gatedock/ui.
poll_ok "http://127.0.0.1:${CORE_PORT}/src/iam/TokensTab.tsx" "Core Docked Apps IAM tokens" "$LOG_DIR/core.log" source
poll_ok "http://127.0.0.1:${CORE_PORT}/src/iam/PrincipalTokensSection.tsx" "Core Docked Apps principal tokens" "$LOG_DIR/core.log" source

echo "Console and Core Docked Apps Vite resolve @gatedock/ui from source without web/ui/dist."
