# Audit log

The Gateway is the single writer of GateDock's audit log. Docked Apps do not insert audit rows. Proxied requests are recorded by the Gateway; Core Docked App mutations (IAM, App Inventory) and Gateway auth/session APIs are recorded by Gateway code in the same stream.

Events are metadata-only. Passwords, token values, discovery keys, OIDC codes, ID tokens, and SAML assertions are never written to `audit_note` or `detail`. Optional JSONL sinks are documented in [audit-sinks.md](audit-sinks.md).

## `app_id` filtering

The Audit Log Viewer App column filter matches the event `app_id` exactly. Other column filters are sent to the server. The time range defaults to the last 15 minutes. `GET /apps/audit/api/events` returns `{ events, next_cursor, total, total_capped }` and accepts `cursor` for the next keyset batch. Control-plane events use stable ids so those rows stay visible when filtering:

| `app_id` | Events |
|---|---|
| Docked App instance id (for example `calc-api` from [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps)) | Proxied `/apps/<id>/…` and MCP `tools/call` traffic for that app |
| `iam` | IAM Admin mutations and personal/admin API token mint/revoke |
| `inventory` | App Inventory add, remove, enable, disable, refresh, and discovery-key or metadata changes |
| `audit` | Reserved for the Audit Log Viewer Core Docked App (read-only; request rows use this id) |
| `auth` | Login, failed login, logout, SSO callback failures, and PAT/session authentication denials |
| `console` | Console pin and preference updates |
| `mcp` | MCP requests that are not attributed to a target Docked App |

`event_type=iam` mutation rows always set `app_id` to the Core Docked App (or `console` / `iam` for Gateway self-service APIs). They are not left empty.

## Control-plane event types

Successful mutations emit **one** `event_type=iam` row with a human-readable `audit_note`. The `path` field stores the action name below.

| Action (`path`) | `app_id` | Typical `audit_note` |
|---|---|---|
| `user.create` / `user.update` | `iam` | created / updated / disabled / enabled user |
| `group.create` / `group.delete` | `iam` | created / deleted group |
| `member.add` / `member.remove` | `iam` | added / removed user to/from group |
| `role.create` / `role.update` / `role.delete` | `iam` | created / updated / deleted role |
| `role.assign` / `role.unassign` | `iam` | assigned / unassigned role to/from user |
| `role.inherit` / `role.uninherit` | `iam` | role inherited / removed inheritance |
| `grant.create` / `grant.delete` | `iam` | granted / revoked permission path |
| `service_account.create` | `iam` | created service account |
| `token.create` / `token.revoke` | `iam` | created / revoked token (id and name only) |
| `app.create` / `app.delete` | `inventory` | registered / removed Docked App |
| `app.refresh` | `inventory` | refreshed Docked App |
| `app.enable` / `app.disable` | `inventory` | enabled / disabled Docked App |
| `app.update` / `app.discovery_key` | `inventory` | updated metadata or discovery key (key value omitted) |
| `pins.update` | `console` | updated Console pins |
| `preferences.update` | `console` | updated preferences in a namespace (keys only) |
| `prefs.update` | `console` | updated a per-user pref key (key only) |
| `audit.export` | `audit` | exported matching audit events as CSV |

## Auth lifecycle

| Action (`path`) | Result | Notes |
|---|---|---|
| `login` | allow | Local, OIDC, or SAML success |
| `login.failed` | deny | Local bad password, OIDC/SAML callback failure, disabled local auth |
| `logout` | allow | Session destroyed |
| `auth.denied` | deny | Missing, invalid, or revoked PAT/session on Gateway `/api/…` routes |

`/apps/<id>/` and `/mcp` authentication failures continue to write `event_type=request` rows with `decision=deny` and `deny_reason` (`unauthenticated`, `token_revoked`, or `missing_permission`). A `/apps/<id>/` denial for a missing path grant sets `audit_note` to `required /Routes/<id>/…`.

Anonymous `/apps/<id>/` requests use actor `anonymous` and `caller_type=anonymous`. Grants on the built-in Anonymous or Authenticated roles use the same `grant.create` / `grant.delete` notes as other principals. Inheritance changes on those roles use the same `role.inherit` / `role.uninherit` actions, for example `role "system:authenticated" (…) inherited "Helpdesk Tier 1" (…)`.

## Request events

Every allowed or denied `/apps/<id>/…` and `/mcp` call writes `event_type=request`. Docked Apps may set `X-GateDock-Audit-Note` for a human-readable summary. Core Docked App **mutations** skip the extra request row so the readable control-plane event is the single record of that change.
