# Shared Docked App registration for scripts/dev.sh and scripts/dev-up.sh.
# Sourced, not executed. Compatible with bash 3.2 (macOS) and Linux.
# shellcheck shell=bash

# Repeatable --app values, stored as "id<TAB>url<TAB>key" lines.
GATEDOCK_CLI_APPS="${GATEDOCK_CLI_APPS:-}"

# Core Docked App instance ids reserved by GateDock.
_gatedock_reserved_app_id() {
  case "$1" in
    iam|inventory|audit|apidocs) return 0 ;;
    *) return 1 ;;
  esac
}

# True when $1 is a GateDock instance id: lowercase slug, starts with a letter,
# no "__" (MCP public tool names split on the first "__").
valid_app_id() {
  local id="$1"
  [[ "$id" =~ ^[a-z][a-z0-9-]*$ ]] || return 1
  [[ "$id" != *"__"* ]] || return 1
  if _gatedock_reserved_app_id "$id"; then
    return 1
  fi
  return 0
}

# True when $1 is an http:// or https:// URL with a host.
valid_app_base_url() {
  local url="$1"
  case "$url" in
    http://?*|https://?*) ;;
    *) return 1 ;;
  esac
  # Reject whitespace and obvious junk.
  [[ "$url" != *[[:space:]]* ]] || return 1
  return 0
}

# Parse --app <id>=<url>[,key=<discovery-key>]. Prints "id<TAB>url<TAB>key".
# Returns 1 and writes a message to stderr on bad input.
parse_app_flag() {
  local spec="$1"
  local id url key rest
  if [[ "$spec" != *=* ]]; then
    echo "error: --app expects <id>=<base-url> (got: ${spec})" >&2
    return 1
  fi
  id="${spec%%=*}"
  rest="${spec#*=}"
  key=""
  url="$rest"
  case "$rest" in
    *,key=*)
      url="${rest%,key=*}"
      key="${rest##*,key=}"
      ;;
  esac
  if [[ -z "$id" || -z "$url" ]]; then
    echo "error: --app expects <id>=<base-url> (got: ${spec})" >&2
    return 1
  fi
  if ! valid_app_id "$id"; then
    echo "error: invalid Docked App id '${id}' (use a lowercase slug such as sandbox or rc-east; reserved: iam, inventory, audit, apidocs)" >&2
    return 1
  fi
  if ! valid_app_base_url "$url"; then
    echo "error: invalid Docked App base URL '${url}' (must be http:// or https://)" >&2
    return 1
  fi
  printf '%s\t%s\t%s\n' "$id" "$url" "$key"
}

# Append a parsed --app spec to GATEDOCK_CLI_APPS. Fail fast on bad input.
add_cli_app() {
  local parsed
  parsed="$(parse_app_flag "$1")" || return 1
  if [[ -n "$GATEDOCK_CLI_APPS" ]]; then
    GATEDOCK_CLI_APPS="${GATEDOCK_CLI_APPS}
${parsed}"
  else
    GATEDOCK_CLI_APPS="$parsed"
  fi
}

json_escape() {
  local s="$1"
  s="${s//\\/\\\\}"
  s="${s//\"/\\\"}"
  printf '%s' "$s"
}

# Login as the --dev admin. $1 gateway base URL, $2 cookie jar path.
gatedock_dev_login() {
  local base="$1"
  local jar="$2"
  curl -sf -c "$jar" -H 'Content-Type: application/json' \
    -d '{"username":"admin","password":"admin"}' \
    "$base/api/auth/login" >/dev/null
}

# Register or update one Docked App, then refresh. Warns and returns 0 if the
# app is unreachable so startup can continue.
# $1 gateway base, $2 cookie jar, $3 id, $4 app base URL, $5 optional discovery key.
register_docked_app() {
  local base="$1"
  local jar="$2"
  local id="$3"
  local url="$4"
  local key="${5:-}"
  local payload http_code existing
  local id_esc url_esc key_esc

  id_esc="$(json_escape "$id")"
  url_esc="$(json_escape "$url")"
  if [[ -n "$key" ]]; then
    key_esc="$(json_escape "$key")"
    payload="{\"id\":\"${id_esc}\",\"base_url\":\"${url_esc}\",\"discovery_key\":\"${key_esc}\"}"
  else
    payload="{\"id\":\"${id_esc}\",\"base_url\":\"${url_esc}\"}"
  fi

  existing="$(curl -s -o /dev/null -w '%{http_code}' -b "$jar" \
    "$base/apps/inventory/api/apps/${id}")"
  if [[ "$existing" == "200" ]]; then
    if [[ -n "$key" ]]; then
      payload="{\"base_url\":\"${url_esc}\",\"discovery_key\":\"$(json_escape "$key")\"}"
    else
      payload="{\"base_url\":\"${url_esc}\"}"
    fi
    http_code="$(curl -s -o /dev/null -w '%{http_code}' -b "$jar" \
      -H 'Content-Type: application/json' -X PATCH \
      -d "$payload" \
      "$base/apps/inventory/api/apps/${id}")"
    if [[ "$http_code" != "200" ]]; then
      echo "warning: could not update Docked App ${id} (HTTP ${http_code})" >&2
    fi
  else
    http_code="$(curl -s -o /dev/null -w '%{http_code}' -b "$jar" \
      -H 'Content-Type: application/json' \
      -d "$payload" \
      "$base/apps/inventory/api/apps")"
    if [[ "$http_code" != "200" ]]; then
      # Race or leftover row: try PATCH, then continue.
      if [[ -n "$key" ]]; then
        payload="{\"base_url\":\"${url_esc}\",\"discovery_key\":\"$(json_escape "$key")\"}"
      else
        payload="{\"base_url\":\"${url_esc}\"}"
      fi
      http_code="$(curl -s -o /dev/null -w '%{http_code}' -b "$jar" \
        -H 'Content-Type: application/json' -X PATCH \
        -d "$payload" \
        "$base/apps/inventory/api/apps/${id}")"
      if [[ "$http_code" != "200" ]]; then
        echo "warning: could not register Docked App ${id} at ${url} (HTTP ${http_code})" >&2
        return 0
      fi
    fi
  fi

  http_code="$(curl -s -o /dev/null -w '%{http_code}' -b "$jar" -X POST \
    "$base/apps/inventory/api/apps/${id}/refresh")"
  if [[ "$http_code" != "200" ]]; then
    echo "warning: Docked App ${id} (${url}) is unreachable or failed refresh (HTTP ${http_code})" >&2
  fi
  return 0
}

# Register every --app entry. $1 gateway base, $2 cookie jar.
register_cli_apps() {
  local base="$1"
  local jar="$2"
  local id url key
  [[ -n "$GATEDOCK_CLI_APPS" ]] || return 0
  while IFS=$'\t' read -r id url key; do
    [[ -z "$id" ]] && continue
    echo "Registering Docked App ${id} at ${url}"
    register_docked_app "$base" "$jar" "$id" "$url" "$key"
  done <<EOF
$GATEDOCK_CLI_APPS
EOF
}

# Print non-core Docked Apps with health. $1 gateway base, $2 cookie jar.
print_docked_apps() {
  local base="$1"
  local jar="$2"
  local json
  json="$(curl -sf -b "$jar" "$base/apps/inventory/api/apps" || true)"
  if [[ -z "$json" ]]; then
    echo "  (could not list Docked Apps)"
    return 0
  fi
  if command -v python3 >/dev/null 2>&1; then
    python3 -c '
import json, sys
apps = json.loads(sys.argv[1])
rows = [a for a in apps if not a.get("core")]
if not rows:
    print("  (none)")
    sys.exit(0)
for a in rows:
    health = "healthy" if a.get("healthy") else "unhealthy"
    msg = a.get("health_message") or ""
    extra = (" — " + msg) if msg and not a.get("healthy") else ""
    print("  %-16s %-40s %s%s" % (a.get("id",""), a.get("base_url",""), health, extra))
' "$json"
    return 0
  fi
  if command -v jq >/dev/null 2>&1; then
    printf '%s\n' "$json" | jq -r '
      [.[] | select(.core != true)] |
      if length == 0 then "  (none)"
      else .[] | "  \(.id)\t\(.base_url)\t\(if .healthy then "healthy" else "unhealthy" end)"
      end
    '
    return 0
  fi
  echo "  (install python3 or jq to list Docked App health)"
}

# Login, register calculators (optional) and --app entries.
# $1 gateway base
# $2 register examples? 1 or 0
# Remaining args when registering examples: react_url php_url api_url discovery_key
register_startup_apps() {
  local base="$1"
  local with_examples="$2"
  local jar
  jar="$(mktemp)"
  if ! gatedock_dev_login "$base" "$jar"; then
    echo "warning: could not sign in as admin to register Docked Apps" >&2
    rm -f "$jar"
    return 0
  fi
  if [[ "$with_examples" == "1" ]]; then
    local react_url="$3"
    local php_url="$4"
    local api_url="$5"
    local disc_key="$6"
    echo "Registering calculator Docked Apps against $base"
    register_docked_app "$base" "$jar" "calc-react" "$react_url" "$disc_key"
    register_docked_app "$base" "$jar" "calc-php" "$php_url" "$disc_key"
    register_docked_app "$base" "$jar" "calc-api" "$api_url" "$disc_key"
  fi
  register_cli_apps "$base" "$jar"
  rm -f "$jar"
}

# Login and print non-core Docked Apps with health. $1 gateway base.
print_startup_docked_apps() {
  local base="$1"
  local jar
  jar="$(mktemp)"
  if ! gatedock_dev_login "$base" "$jar"; then
    echo "  (could not sign in to list Docked Apps)"
    rm -f "$jar"
    return 0
  fi
  print_docked_apps "$base" "$jar"
  rm -f "$jar"
}
