# Audit log

The Gateway is the single writer of GateDock's audit log. Docked Apps do not insert audit rows. Proxied requests are recorded by the Gateway; Core Docked App mutations (IAM, App Inventory) and Gateway auth/session APIs are recorded by Gateway code in the same stream.

Events are metadata-only. Passwords, token values, OIDC codes, ID tokens, and SAML assertions are never written to `audit_note` or `detail`. Optional JSONL sinks are documented in [audit-sinks.md](audit-sinks.md).

## `app_id` filtering

The Audit Log Viewer App column filter matches the event `app_id` exactly. Default visible columns start with Time, then Channel, Console, Principal Type, Principal, and IP. The Principal column shows `actor_username`. Principal Type shows a badge derived from `caller_type` (User, Service Account, Anonymous, or App) and uses a select filter whose options come from `GET /apps/audit/api/events/facets?field=caller_type`. `user` and `pat` both display as User; the User option filters `caller_type=user,pat`. Channel shows how the request reached the Gateway (`web`, `api`, `app`, `mcp`, or `system`) and uses a select filter from `GET /apps/audit/api/events/facets?field=channel`. Console shows the Web Console id for web-channel events, or `direct` when no console matched; it uses a select filter from `GET /apps/audit/api/events/facets?field=console`. IP shows `source_ip`. Token (`token_id`), On behalf of (`on_behalf_of`), and Type (`event_type`) are available from Columns and start hidden. Principal and IP filters are text contains matches on the server (`actor_username` / `principal`, `source_ip` / `ip`). Method uses an exact select filter whose options come from `GET /apps/audit/api/events/facets?field=method`. That endpoint honors the current time window and other active filters, and returns `{ field, values }` of distinct non-empty methods. Status uses a class select (`status_class=2xx|3xx|4xx|5xx`); the existing `status` query param still matches a status code substring. Other column filters are sent to the server. The Time column uses a date filter that defaults to the last 15 minutes. The toolbar has Refresh and an Auto refresh switch. `GET /apps/audit/api/events` returns `{ events, next_cursor, total, total_capped }` and accepts `cursor` for the next keyset batch. CSV export uses the same query filters and writes clear headers, including Principal, Principal type, Channel, Console, IP, Token, On behalf of, and Type. Auth and other control-plane events record the real HTTP method of the request; events with no HTTP request leave `method` empty. Event kind stays in `event_type`. Control-plane events use stable ids so those rows stay visible when filtering:

| `app_id` | Events |
|---|---|
| App ID (for example `calc-api` from [gatedock/example-docked-apps](https://github.com/gatedock/example-docked-apps)) | Proxied `/apps/<id>/…` and MCP `tools/call` traffic for that app |
| `iam` | IAM Admin mutations and personal/admin API token mint/revoke |
| `inventory` | App Inventory add, remove, enable, disable, refresh, metadata changes, and Web Console create/update/delete |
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
| `group.sync.skip` | `auth` | skipped invalid IdP group name |
| `member.add` / `member.remove` | `iam` | added / removed user to/from group |
| `role.create` / `role.update` / `role.delete` | `iam` | created / updated / deleted role |
| `role.assign` / `role.unassign` | `iam` | assigned / unassigned role to/from user |
| `role.inherit` / `role.uninherit` | `iam` | role inherited / removed inheritance |
| `grant.create` / `grant.delete` | `iam` | granted / revoked permission path |
| `service_account.create` / `service_account.update` | `iam` | created / updated / disabled / enabled service account |
| `token.create` / `token.revoke` / `token.delete` / `token.scopes_update` / `token.list` | `iam` | created / revoked / deleted token, updated a personal access token's scopes, or listed another user's tokens. Revoke and delete detail stores the token id, name, prefix, owner, and actor. `token.scopes_update` records the old and new scopes. An admin action on another user's token also records the target user. Revoke keeps the token row and marks it unusable. Delete removes the row, including an active token. Token values are never logged. |
| `app.create` / `app.delete` | `inventory` | registered / removed Docked App. Delete also writes `grant.delete` for each removed `/Routes/<app-id>/` grant, and `role.delete` / `grant.delete` / `role.unassign` / `role.uninherit` for app-managed roles removed with the app |
| `app.refresh` | `inventory` | refreshed Docked App |
| `app.enable` / `app.disable` | `inventory` | enabled / disabled Docked App |
| `app.update` | `inventory` | updated metadata |
| `console.create` / `console.update` / `console.delete` | `inventory` | created / updated / deleted Web Console |
| `pins.update` | `console` | updated Console pins |
| `preferences.update` | `console` | updated or deleted a preference (namespace and key only) |
| `audit.export` | `audit` | exported matching audit events as CSV |
| `assertion.prepublish` / `assertion.rotate` / `assertion.retire` | `iam` | pre-published, rotated, or retired a Gateway assertion signing key |

## Auth lifecycle

| Action (`path`) | Result | Notes |
|---|---|---|
| `login` | allow | Local, OIDC, or SAML success |
| `login.failed` | deny | Local bad password, OIDC/SAML callback failure, disabled local auth |
| `logout` | allow | Session destroyed |
| `auth.denied` | deny | Missing, invalid, or revoked PAT/session on Gateway `/api/…` routes |

`/apps/<id>/` and `/mcp` authentication failures write `event_type=request` rows with `outcome=deny`. Gateway deny and error notes start with a stable reason code.

## Outcome

Audit rows use `outcome` instead of `decision`. `deny_reason` is gone; the reason lives in `audit_note`.

| Outcome | Meaning | Who writes the Note |
|---|---|---|
| `allow` | The Gateway forwarded the request and the app answered with a status below 500, including the app's own 4xx. | The app, optionally, via `X-GateDock-Audit-Note`. If that header is absent and the status is 400 or higher, the Gateway fills the note from the upstream reason phrase, or from `http.StatusText` when the status line has no phrase. Statuses below 400 are not filled. |
| `deny` | The Gateway refused access. The request never reached the app. | The Gateway, always, starting with a reason code |
| `error` | The app returned 5xx, or the Gateway could not complete the request. | The app via `X-GateDock-Audit-Note` for app 5xx, with the same status-phrase fill when the header is absent. The Gateway writes a reason code for its own failures. |

Gateway reason codes:

- deny: `unauthenticated`, `missing_permission`, `token_revoked`, `session_expired`, `unknown_app`, `bad_path`, `unknown_tool`, `app_unavailable`, `bad_request`
- error: `upstream_unreachable`, `upstream_timeout`, `upstream_bad_response`

A note is the code alone, or `code: detail`. SIEM JSON may also include `reason` with just the code. App notes stay free text, sanitized and length-limited.

Anonymous `/apps/<id>/` requests use actor `anonymous` and `caller_type=anonymous`. Requests authenticated with a personal access token record the token owner as the principal: `actor_user_id` and `actor_username` are the user or service account, and `caller_type` is `pat` or `service`. Grants on the built-in Anonymous or Authenticated roles use the same `grant.create` / `grant.delete` notes as other principals. Inheritance changes on those roles use the same `role.inherit` / `role.uninherit` actions, for example `role "system:authenticated" (…) inherited "Helpdesk Tier 1" (…)`.

## `channel`

Every event records `channel`, derived only from facts the Gateway already validated.

| Value | When |
|---|---|
| `web` | Session-cookie browser requests, including Web Console documents, prefixed Page URLs, Default Docked App traffic, mounted Docked App fetches, and Core Docked App APIs. |
| `api` | Personal access token and script calls, including user and service-account tokens. |
| `app` | App principal calls, including on-behalf-of. App tokens are not minted yet; `owner_type=app` maps to this channel. |
| `mcp` | The `/mcp` endpoint. |
| `system` | Gateway-initiated events such as signing-key rotation. |

## `console`

Web-channel events also record `console`. Non-web channels leave it empty. The value is a Web Console id, or `direct` when none matched. Matching uses the request path first: an enabled Web Console whose prefix matches, including the root `/` console bootstrap and Default Docked App paths. If the path does not match, a same-origin `Referer` is used: the URL is parsed, `Host` must equal the request host, and the same path rules apply. Otherwise the value is `direct`. Referer is trusted here on purpose because this field is informational only; nothing authorizes on it. The `?console=` query is not used for audit. `/api/console*` and `/api/me*` follow the same path-then-Referer rule. Login success uses the return path from the validated local login body, signed OIDC state, or signed SAML RelayState, with path matching only (no Referer).

## Request events

Every forwarded, denied, or failed `/apps/<id>/…` and `/mcp` call writes `event_type=request`. Docked Apps may set `X-GateDock-Audit-Note` for a human-readable summary. If the app sends no note and the response status is 400 or higher, the Gateway fills the note from the reply reason. Core Docked App **mutations** skip the extra request row so the readable control-plane event is the single record of that change.
