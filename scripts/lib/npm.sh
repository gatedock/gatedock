# Shared npm dependency install for scripts/dev.sh and scripts/dev-up.sh.
# Sourced, not executed. Compatible with bash 3.2 (macOS) and Linux.
# shellcheck shell=bash

# Install npm deps only when node_modules is missing or lock/manifest is newer.
ensure_npm() {
  local dir="$1"
  if [[ ! -d "$dir/node_modules" || "$dir/package.json" -nt "$dir/node_modules" || ( -f "$dir/package-lock.json" && "$dir/package-lock.json" -nt "$dir/node_modules" ) ]]; then
    if declare -F log >/dev/null; then
      log "npm install in $dir"
    else
      echo "Installing npm dependencies in $dir…"
    fi
    (cd "$dir" && npm install)
    touch "$dir/node_modules"
  fi
}
