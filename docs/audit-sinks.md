# Audit sinks (Alloy / SIEM)

GateDock always writes metadata-only audit events to SQLite (shown in the **Audit Log Viewer**). Optional JSON-lines sinks are **off by default** so local/dev stays quiet.

Events never include request or response bodies. Docked Apps may add context with the `X-GateDock-Audit-Note` response header.

## Configuration

Precedence: defaults → YAML (`--config` / `GATEDOCK_CONFIG`) → `GATEDOCK_*` env → CLI flags.

| Setting | Env | Meaning |
|---|---|---|
| `audit.file` | `GATEDOCK_AUDIT_FILE` | Append JSON lines to this path (for host/VM collectors) |
| `audit.stdout` | `GATEDOCK_AUDIT_STDOUT` | Emit JSON lines on stdout (for Docker/K8s log drivers) |
| `audit.retention_days` | `GATEDOCK_AUDIT_RETENTION_DAYS` | Prune SQLite rows older than N days (`0` = keep forever) |

Sink writes are buffered and non-blocking: a full buffer drops lines and logs a dropped count. SQLite insert failures are logged and never fail the proxied request.

### Log rotation for `audit.file`

- **Preferred:** rotate with rename + create a new file, then send **SIGHUP** to GateDock so it reopens the path.
- **Alternative:** `copytruncate` in logrotate (no SIGHUP). Documented so operators can choose either.

## JSON line shape (high level)

Flat SIEM-friendly fields include `timestamp`, `event_type` (`request` / `auth` / `iam`), `request_id`, `auth_type`, `channel` (`web`, `api`, `app`, `mcp`, or `system`), `console` (Web Console id, `direct`, or empty), `token_id` (id only, never the secret), `client_ip` / `source_ip`, `outcome` (`allow` / `deny` / `error`), optional `reason` (the Gateway reason code), `audit_note`, and nested `actor` for RFC 01 compatibility. `request_id` is also forwarded to Docked Apps as `X-GateDock-Request-ID` and `X-Request-Id`.

Control-plane events use `event_type=auth` (`login`, `login.failed`, `logout`, `auth.denied`) and `event_type=iam` (role/group/grant/token/app/console changes). Coverage, `app_id` values, and action names are listed in [audit.md](audit.md).

## Grafana Alloy — file tail

```alloy
local.file_match "gatedock_audit" {
  path_targets = [{
    __path__ = "/var/log/gatedock/audit.jsonl",
  }]
}

loki.source.file "gatedock_audit" {
  targets    = local.file_match.gatedock_audit.targets
  forward_to = [loki.write.default.receiver]
}

loki.write "default" {
  endpoint {
    url = "http://loki:3100/loki/api/v1/push"
  }
}
```

Run GateDock with `GATEDOCK_AUDIT_FILE=/var/log/gatedock/audit.jsonl`.

## Grafana Alloy — container stdout

Enable `GATEDOCK_AUDIT_STDOUT=true` and scrape container logs (for example `loki.source.docker` or `loki.source.kubernetes`). Each audit event is one JSON object per line on stdout, mixed with GateDock’s normal `log` lines—filter on `event_type` / `request_id` in Loki or the collector pipeline.
