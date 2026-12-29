# Shared TCP listen-port checks for scripts/dev.sh and scripts/e2e.sh.
# Sourced, not executed. Compatible with bash 3.2 (macOS) and Linux.
# shellcheck shell=bash

# True when PID $1 is still running.
pid_alive() {
  local pid="$1"
  [[ -n "$pid" ]] && kill -0 "$pid" >/dev/null 2>&1
}

# True when $1 is $2 or a descendant of $2.
pid_is_self_or_descendant() {
  local child="$1"
  local ancestor="$2"
  local ppid
  local guard=0
  while [[ -n "$child" && "$child" != "0" && "$child" != "1" && "$guard" -lt 64 ]]; do
    if [[ "$child" == "$ancestor" ]]; then
      return 0
    fi
    ppid="$(ps -o ppid= -p "$child" 2>/dev/null | tr -d '[:space:]')"
    if [[ -z "$ppid" || "$ppid" == "$child" ]]; then
      return 1
    fi
    child="$ppid"
    guard=$((guard + 1))
  done
  return 1
}

# TCP port from an http(s) URL. Defaults to 80 / 443 when the URL omits a port.
url_tcp_port() {
  local url="$1"
  local hostport
  hostport="${url#*://}"
  hostport="${hostport%%/*}"
  case "$hostport" in
    \[*\]:*)
      printf '%s\n' "${hostport##*:}"
      ;;
    \[*\])
      case "$url" in
        https://*) printf '%s\n' "443" ;;
        *) printf '%s\n' "80" ;;
      esac
      ;;
    *:*)
      printf '%s\n' "${hostport##*:}"
      ;;
    *)
      case "$url" in
        https://*) printf '%s\n' "443" ;;
        *) printf '%s\n' "80" ;;
      esac
      ;;
  esac
}

# Connect to loopback on $1 (IPv4 and IPv6). Used when lsof/ss are unavailable.
_port_connectable() {
  local port="$1"
  if command -v nc >/dev/null 2>&1; then
    if nc -z 127.0.0.1 "$port" >/dev/null 2>&1; then
      return 0
    fi
    if nc -z ::1 "$port" >/dev/null 2>&1; then
      return 0
    fi
  fi
  if (echo >/dev/tcp/127.0.0.1/"$port") >/dev/null 2>&1; then
    return 0
  fi
  if (echo >/dev/tcp/::1/"$port") >/dev/null 2>&1; then
    return 0
  fi
  if command -v python3 >/dev/null 2>&1; then
    python3 - "$port" <<'PY' >/dev/null 2>&1
import socket, sys
port = int(sys.argv[1])
for family, host in ((socket.AF_INET, "127.0.0.1"), (socket.AF_INET6, "::1")):
    sock = socket.socket(family, socket.SOCK_STREAM)
    sock.settimeout(0.2)
    try:
        sock.connect((host, port))
    except Exception:
        pass
    else:
        sock.close()
        sys.exit(0)
    finally:
        sock.close()
sys.exit(1)
PY
    return $?
  fi
  return 1
}

# True when something is listening on TCP port $1 (IPv4 and/or IPv6, including
# loopback-only listeners such as editor port forwards).
port_in_use() {
  local port="$1"
  local out
  if command -v lsof >/dev/null 2>&1; then
    out="$(lsof -nP -iTCP:"$port" -sTCP:LISTEN 2>/dev/null || true)"
    if [[ -n "$out" ]]; then
      return 0
    fi
    # lsof can miss a listener owned by another user; still probe loopback.
  fi
  if command -v ss >/dev/null 2>&1; then
    out="$(ss -H -ltn sport = :"$port" 2>/dev/null || true)"
    if [[ -n "$out" ]]; then
      return 0
    fi
  fi
  _port_connectable "$port"
}

# Best-effort PIDs listening on TCP port $1, one per line.
port_listener_pids() {
  local port="$1"
  if command -v lsof >/dev/null 2>&1; then
    lsof -nP -t -iTCP:"$port" -sTCP:LISTEN 2>/dev/null | awk 'NF && !seen[$1]++ { print $1 }'
    return 0
  fi
  return 0
}

# Print listeners for TCP port $1 (lsof table, otherwise ss, otherwise a hint).
describe_port_listeners() {
  local port="$1"
  local out=""
  if command -v lsof >/dev/null 2>&1; then
    out="$(lsof -nP -iTCP:"$port" -sTCP:LISTEN 2>/dev/null || true)"
    if [[ -n "$out" ]]; then
      printf '%s\n' "$out"
      return 0
    fi
  fi
  if command -v ss >/dev/null 2>&1; then
    out="$(ss -ltnp sport = :"$port" 2>/dev/null || ss -H -ltn sport = :"$port" 2>/dev/null || true)"
    if [[ -n "$out" ]]; then
      printf '%s\n' "$out"
      return 0
    fi
  fi
  printf '%s\n' "(owning process unknown; install lsof to list PID and command)"
}

# True when a listener on port $1 is PID $2 or a descendant of $2.
# Without lsof, returns true when $2 is alive (caller still checks early exit).
port_owned_by_pid() {
  local port="$1"
  local pid="$2"
  local lp
  local found=0
  if ! command -v lsof >/dev/null 2>&1; then
    pid_alive "$pid"
    return $?
  fi
  while IFS= read -r lp; do
    [[ -z "$lp" ]] && continue
    found=1
    if pid_is_self_or_descendant "$lp" "$pid"; then
      return 0
    fi
  done <<EOF
$(port_listener_pids "$port")
EOF
  if [[ "$found" -eq 0 ]]; then
    return 1
  fi
  return 1
}

# Print a port-conflict error. $1 port, $2 role, $3 hint.
report_port_busy() {
  local port="$1"
  local role="$2"
  local hint="$3"
  echo "error: TCP port ${port} (${role}) is already in use." >&2
  echo "Listeners:" >&2
  describe_port_listeners "$port" >&2
  if [[ -n "$hint" ]]; then
    echo "$hint" >&2
  fi
  echo "Stop the process that owns the port, or stop a leftover ./scripts/dev.sh / ./scripts/e2e.sh run." >&2
  echo "Editor port-forwarding (for example Cursor forwarding 127.0.0.1:${port} and [::1]:${port}) also holds the port." >&2
}

# Check several ports. Args are triples: port role hint [port role hint ...]
# Returns 1 if any port is busy. Does not exit.
check_ports_free() {
  local busy=0
  while [[ $# -ge 3 ]]; do
    if port_in_use "$1"; then
      report_port_busy "$1" "$2" "$3"
      busy=1
    fi
    shift 3
  done
  if [[ "$busy" -eq 1 ]]; then
    return 1
  fi
  return 0
}

# Wait until $1 answers HTTP, $3 is still alive, and (when lsof is present)
# TCP port $4 is owned by $3 or a descendant. $5 tries (default 60), $6 delay.
wait_http_for_pid() {
  local url="$1"
  local name="$2"
  local pid="$3"
  local port="$4"
  local tries="${5:-60}"
  local delay="${6:-0.5}"
  local i=0
  while [[ "$i" -lt "$tries" ]]; do
    if [[ -n "$pid" ]] && ! pid_alive "$pid"; then
      echo "error: ${name} exited before becoming ready (pid ${pid})." >&2
      echo "It may have failed to bind TCP port ${port}, or another process already owns that port." >&2
      if port_in_use "$port"; then
        describe_port_listeners "$port" >&2
      fi
      return 1
    fi
    if curl -sf "$url" >/dev/null 2>&1; then
      if [[ -z "$pid" ]]; then
        return 0
      fi
      if command -v lsof >/dev/null 2>&1; then
        if port_owned_by_pid "$port" "$pid"; then
          return 0
        fi
        if port_in_use "$port" && ! port_owned_by_pid "$port" "$pid"; then
          echo "error: ${url} responded, but TCP port ${port} is not owned by the ${name} process this script started (pid ${pid})." >&2
          describe_port_listeners "$port" >&2
          return 1
        fi
      else
        # No lsof: require the started process to stay up after the first success
        # so a bind failure cannot hide behind someone else's server.
        sleep 0.2
        if pid_alive "$pid"; then
          return 0
        fi
        echo "error: ${name} exited after ${url} responded (pid ${pid}). Another process is likely answering on TCP port ${port}." >&2
        return 1
      fi
    fi
    sleep "$delay"
    i=$((i + 1))
  done
  echo "timed out waiting for ${name} at ${url}" >&2
  if [[ -n "$pid" ]] && ! pid_alive "$pid"; then
    echo "error: ${name} is no longer running (pid ${pid})." >&2
  fi
  return 1
}

# Stop leftover GateDock local-dev processes started by scripts/dev.sh.
# Matches specific command lines so unrelated editors are left alone.
sweep_dev_stack() {
  pkill -f './bin/calc-react' 2>/dev/null || true
  pkill -f './bin/calc-api' 2>/dev/null || true
  pkill -f './tmp/gatedock' 2>/dev/null || true
  pkill -f './gatedock --dev' 2>/dev/null || true
  pkill -f 'php -S 127.0.0.1:8092' 2>/dev/null || true
  pkill -f 'php -S localhost:8092' 2>/dev/null || true
}

# Stop leftover Playwright E2E processes started by scripts/e2e.sh.
sweep_e2e_stack() {
  pkill -f './bin/e2e-fixture' 2>/dev/null || true
  pkill -f './gatedock --config e2e/gatedock.yaml' 2>/dev/null || true
  pkill -f 'gatedock --config e2e/gatedock.yaml' 2>/dev/null || true
  pkill -f './gatedock --config e2e/gatedock-anon.yaml' 2>/dev/null || true
  pkill -f 'gatedock --config e2e/gatedock-anon.yaml' 2>/dev/null || true
}

# Working directory of PID $1, or empty when it cannot be read.
pid_cwd() {
  local pid="$1"
  local cwd=""
  if [[ -e "/proc/${pid}/cwd" ]]; then
    cwd="$(readlink "/proc/${pid}/cwd" 2>/dev/null || true)"
  fi
  if [[ -z "$cwd" ]] && command -v lsof >/dev/null 2>&1; then
    cwd="$(lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | awk '/^n/ { print substr($0, 2); exit }')"
  fi
  printf '%s\n' "$cwd"
}

# Stop listeners on Vite ports $1... only when the process belongs to this repo.
# Leaves unrelated listeners (editors, other projects) alone.
sweep_repo_vite_ports() {
  local port pid cmd cwd root
  if ! command -v lsof >/dev/null 2>&1; then
    return 0
  fi
  root="${ROOT:-}"
  for port in "$@"; do
    # PIDs are numeric; splitting is intentional.
    # shellcheck disable=SC2086
    for pid in $(port_listener_pids "$port"); do
      cmd="$(ps -o command= -p "$pid" 2>/dev/null || true)"
      cwd="$(pid_cwd "$pid")"
      if [[ -n "$root" && ( "$cwd" == "$root" || "$cwd" == "$root"/* || "$cmd" == *"$root"* ) ]]; then
        kill "$pid" 2>/dev/null || true
      fi
    done
  done
}
