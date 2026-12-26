# GateDock RFC 01 — Auth & IAM Model

Status: **v0.3 (Locked)** · December 26, 2026 · v0.2 decisions remain in force; permission paths, catalog leaves, and principal-graph cycle prevention are locked in below.

## Locked-in decisions in this RFC

- **SSO (Dec 21):** OIDC first, SAML 2.0 also supported, plus optional local accounts for small shops. On first SSO login GateDock auto-provisions the user and maps incoming IdP groups/affiliations (e.g. \`Employee\`) so the user gets the right access on day one.
- **Groups vs. Roles (Dec 21–22):** Groups are collections of users; Roles are named bundles of permissions stored in GateDock's DB and editable in the IAM Admin UI; Docked Apps may advertise preset roles; direct raw-permission grants to users or groups stay supported. See §3.
- **Principal hierarchy (Dec 26):** users, groups, roles, nested groups/roles, and direct grants at any level; PAT/token effective grants = owner's grants ∩ token scope. GateDock enforces a cycle-free principal graph (reject cycles on write; cap traversal depth). See §3.
- **App-to-app API calls (Dec 21–22):** through the Gateway with scoped service tokens. See §6.
- **Permission structure (Dec 22, refined Dec 26):** a permission is a single normalized path (the former category/type is the first path segment), path-only, allow-only (default deny); no separate static-file \`Resource\` permissions; built-in \`/Routes/...\` top-level segment for Gateway-enforced URL routes, plus custom/dynamic Docked App segments. Docked Apps report concrete leaf paths only; the IAM Admin UI auto-generates \`/*\` wildcard grants at every branch. See §2, §4, §5.
- **IAM Admin UI must-haves (Dec 22, refined Dec 26):** one unified permission tree built from concrete leaves, dual-listbox grant editing, greyed-out inherited grants with \`Inherited from …\` tooltips, and \`Who Has Permission\` reverse lookup. See §5.
- **Enforcement split (Dec 22):** the Gateway enforces URL-level \`/Routes/...\` grants; Docked Apps that need finer checks query GateDock's IAM API. Grant lists are **not** forwarded in headers. See §7–§8.
- **Sessions, tokens, last-mile identity, audit (Dec 22):** opaque DB-backed browser session cookie; scoped revocable bearer tokens; plain identity headers plus a 60-second audience-scoped signed assertion; metadata-only SIEM-ready JSON audit log with optional \`X-GateDock-Audit-Note\`. See §1, §7, §9.

## Summary

The Gateway is the single front door and the API gateway: it authenticates every caller (browser session, script token, or another Docked App's service token), enforces URL-level \`/Routes/...\` permissions, strips and re-injects trusted identity headers, writes the central audit record, and proxies to the Docked App. A Docked App that gets an authenticated request knows the caller was allowed to hit that URL. Apps that need fine-grained or row-level decisions ask GateDock's IAM API. Nobody implements OIDC or SAML inside a Docked App.

## 1. Unified front door: sessions and tokens

| Caller | Credential at the Gateway | How it gets there |
|---|---|---|
| Person in a browser (Console + iframes) | Opaque, DB-backed GateDock session cookie (\`HttpOnly\`, \`Secure\`, \`SameSite=Lax\`) | Gateway runs the OIDC or SAML login (or local login, if enabled) and creates a \`sessions\` row |
| Person's script / CLI | Personal Access Token (PAT), \`Authorization: Bearer gd_…\` | Created by the user in the Console, scoped, with an expiry |
| Automation / service | Service Token, same bearer format, owned by a service account | Created in IAM Admin, assigned its own Roles/Permissions |
| Another Docked App | Service Token issued to the calling Docked App | Created in IAM Admin, scoped to the target Docked App's API routes (see §6) |

Rules:

- **Opaque, not JWT, at the front door.** Deleting a session row or revoking a token cuts the caller off from every Docked App immediately — instant logout and instant offboarding, no waiting for a JWT to expire. Disabling a user is a kill switch for everything behind GateDock.
- **Browser session lifetimes:** configurable; default 12 h idle / 7 d max.
- **Tokens:** stored hashed (like passwords), shown once at creation, revocable immediately, \`last_used_at\` tracked. PATs default to a 90-day expiry (user-selectable, with a configurable maximum); service tokens have no default expiry but are revocable. Tokens are always scoped to specific permissions, never "admin everything".
- The Gateway terminates all of these. Docked Apps never see the IdP tokens, session cookie, or bearer token; the Gateway strips them before proxying.
- Every request — allowed or denied, browser, script, or app-to-app — produces one audit record (see §9).
- A PAT can be scoped narrower than its owner but never wider: effective grants = owner's grants ∩ token scope. The same rule applies to service tokens.

### Sign-in options (locked in)

| Option | Status |
|---|---|
| OIDC | First-class, the default for new installs |
| SAML 2.0 | Supported (many campus and enterprise apps still use SAML); SP wiring: [`docs/saml.md`](../saml.md) |
| Local accounts | Optional, for small shops without an IdP |

- **Auto-provisioning:** the first time a user signs in through SSO, GateDock creates their account from the IdP claims (subject, username, email, groups).
- **IdP group mapping:** incoming IdP groups/affiliations (e.g. \`Employee\`) map to GateDock Groups, and through them to Roles, so a new user lands with the right app access without a manual grant.

## 2. Permission model

A **permission** is identified by a single normalized **path**. A **grant** attaches a permission to a principal. The former category/type is the first path segment. Paths use a directory-path format; grants may use wildcards that the IAM Admin UI offers:

\`\`\`
/*                                          everything
/Routes/*                                   every Gateway-enforced URL route grant
/Routes/Billing/Admin                       one URL-route leaf
/Accounting/*                               every Accounting node
/Accounting/800101                          one account
/Networking/*                               every Networking node
/Networking/600101                          one network
/Floorplan/MainCampus/BellBuilding/1st      one floor
\`\`\`

Structure (locked in):

- **Single path string.** There is no separate \`category\` / \`type\` field. \`/Routes/Billing/Admin\`, \`/Accounting/800101\`, \`/Networking/600101\`, and \`/Floorplan/MainCampus/BellBuilding/1st\` are all permissions of the same shape.
- **Path-only.** No forced \`:read\` / \`:write\` suffix. A Docked App that wants to separate actions adds them as path segments (e.g. \`/Accounts/Edit\`, \`/Accounts/Delete\`), while pure resource lists like \`/Accounting/800101\` stay clean.
- **Allow-only, default deny.** Grants are additive; no matching grant means no access. Additive grants keep inheritance and the \`Inherited from …\` tooltips crystal clear.
- **Top-level path segments.** One built-in top-level segment, **\`/Routes/...\`**, is enforced by the Gateway at the URL level. Any Docked App can contribute **custom domain segments** through App Discovery / its permission catalog — e.g. \`/Accounting/...\`, \`/Networking/...\`, \`/Floorplan/...\`, \`/Folders/...\` — including live, dynamically generated lists from the app's backend. Multiple Docked Apps can contribute concrete leaves under the same top-level segment (e.g. \`/Floorplan/...\` or \`/Networking/...\`). The IAM Admin UI merges those leaves into one unified tree and may tag which Docked App instance registered each leaf.
- **Concrete leaves from Docked Apps; wildcards from the IAM Admin UI.** A Docked App's permission catalog reports concrete leaf paths only (never \`/*\` or \`/Networking/*\`). GateDock builds the directory tree from those leaves and automatically offers the \`/*\` wildcard grant at every branch tier (e.g. \`/*\`, \`/Floorplan/*\`, \`/Floorplan/MainCampus/*\`, \`/Floorplan/MainCampus/BellBuilding/*\`). See §4–§5.
- **No separate static-file \`Resource\` permissions.** The Gateway already blocks unauthenticated callers, and any authenticated user who can reach a Docked App can load its JS/CSS/images. In older portal apps these were nearly always granted as \`/<App>/*\` anyway.
- **Scoped to a Docked App instance.** Each installed Docked App gets a GateDock-owned instance id (RFC 02 §1), so \`rc-east\` and \`rc-west\` have separate permission namespaces (\`/rc-east/…\`, \`/rc-west/…\`) and one RingCentral account can be granted without the other. Stored as \`(app_id, path)\`; the IAM UI shows one unified tree and may tag the Docked App instance that registered each leaf.
- **Matching:** paths are case-sensitive, \`/\`-separated, no trailing slash; \`*\` matches the subtree only as the final segment (\`/Accounting/*\` covers \`/Accounting\` and everything below it); \`/*\` is the root grant. A \`/Routes/...\` grant is what the Gateway matches for URL-level checks.
- Principals: **user**, **group**, **role**, and **service account** (for automation and app-to-app calls).

## 3. Groups and Roles (locked in)

Groups and Roles are different things that happen to look alike in small apps:

| | Group | Role |
|---|---|---|
| Answers | *Who you are* | *What you can do* |
| Contains | Users, and nested groups | Permissions (grants), and nested roles |
| Examples | \`Employee\`, \`IT-Admins\`, \`Helpdesk\` | \`Billing_Admin\`, \`Helpdesk_Tier1\`, \`Billing_Viewer\` |
| Where created | Synced from the IdP (Shibboleth/LDAP) or created in GateDock's IAM UI | Stored in GateDock's DB; created and edited in the IAM UI |

The chain is flexible: users, groups, roles, nested groups/roles, and direct grants at any level.

\`\`\`
Users ──► Groups ──► Roles ──► Permissions
  │          │          │          ▲
  │          │          └──────────┤
  └──────────┴─────────────────────┘
     direct raw-permission grants (e.g. /Accounting/800101)
     nested groups and nested roles
\`\`\`

- **Groups** mirror org/people structure, so onboarding and offboarding follow the IdP. Groups are custom names created in the UI (or synced), with users added to them. A group may contain another group (nesting).
- **Roles live in GateDock's DB**, not in Docked App code. That lets an admin build cross-app roles such as \`Helpdesk_Tier1\` that bundle read access across several Docked Apps, and adjust them without a code deploy.
- **Preset roles from Docked Apps (optional):** a Docked App may advertise preset roles (e.g. \`Billing_Admin\` plus its default permissions) through App Discovery (\`presetRoles\`, see RFC 02 §6). In the IAM UI an admin can assign a preset role as-is, add extra permissions to it, or clone it into a custom role and edit the copy. Preset roles are namespaced by Docked App instance id (e.g. \`billing-east/Billing_Admin\`) so two installs of the same app stay separate. If a preset's default permissions change in a later App Discovery refresh, GateDock shows the diff to an admin rather than silently changing what people can do. A cloned role never follows later preset changes.
- **Roles are assigned to users or groups.** A role can also be granted to another role (nesting).
- **Direct raw-permission grants** (e.g. \`/Accounting/800101\`) to a user, a group, a role, or a service account remain supported for one-off exceptions.
- A user's **effective grants** = direct grants ∪ grants from their groups (including nested groups) ∪ grants from roles assigned to them or their groups (including nested roles).
- A PAT or service token can be scoped narrower than its owner but never wider: **effective grants = owner's grants ∩ token scope** (see §1).
- **Cycle-free principal graph.** GateDock rejects a write that would create a cycle (a group containing itself through nesting, a role assigned to itself through nesting, or any mixed loop). Traversal of nested groups and roles is depth-capped so evaluation always terminates even if stored data is later found to be inconsistent.
- Permission administration is itself self-service through the IAM Admin Core Docked App (§5).

## 4. Federated permission catalogs

Each Docked App owns its permission tree and publishes it live, so the IAM UI always shows what can actually be assigned.

- App Discovery returns \`permissionsEndpoint\` (e.g. \`/.well-known/gatedock/permissions\`).
- The endpoint returns concrete leaf paths only. Leaves include \`/Routes/...\` entries for Gateway-enforced URL routes as well as custom domain leaves. Nodes can be static (\`/Networking/600101\`) or generated live from the Docked App's own data (account numbers, departments, folders). Docked Apps never report wildcards such as \`/*\` or \`/Networking/*\`. A catalog entry may also be a branch pointer with \`childrenEndpoint\` for live loading; that pointer is not a wildcard, and the children it returns are concrete leaves.
- There is no separate \`category\` key alongside \`path\`. The first path segment is the type.
- GateDock caches catalogs and refreshes them with App Discovery (startup, periodic poll, manual Refresh). When an admin opens a **dynamic** branch in the IAM UI (e.g. \`/Accounting\`, \`/Folders\`), GateDock fetches it live from the Docked App so newly created items appear immediately (RFC 02 §1).
- Grants that point at nodes that no longer exist are kept but flagged as orphaned, not silently deleted.
- After GateDock collects the concrete leaves, the IAM Admin UI builds the directory tree and offers \`/*\` at every branch (§5). Multiple Docked Apps may contribute leaves under the same top-level segment; the UI merges them into one tree and may tag which Docked App instance registered each leaf.

Example response:

\`\`\`json
{
  "permissions": [
    {
      "path": "/Routes/Accounting/Invoices",
      "label": "Accounting invoices"
    },
    {
      "path": "/Accounting",
      "label": "Accounts",
      "childrenEndpoint": "/.well-known/gatedock/permissions/Accounting"
    }
  ]
}
\`\`\`

\`childrenEndpoint\` lets a branch with thousands of accounts load on demand instead of in one giant list. The children response is also concrete leaves only:

\`\`\`json
{
  "permissions": [
    { "path": "/Accounting/800101", "label": "Account 800101" },
    { "path": "/Accounting/800102", "label": "Account 800102" }
  ]
}
\`\`\`

From those leaves the IAM Admin UI offers grants such as \`/Accounting/*\`, \`/Routes/Accounting/*\`, and \`/*\`.

## 5. IAM Admin (Core Docked App)

Permission administration is itself a Docked App inside the portal. **IAM Admin** is a **Core Docked App**: bundled in the single \`gatedock\` binary/repo, like other core pieces shipped in the main repo, using the same App Discovery contract and GateDock REST API as any external Docked App. It works out of the box and can be disabled or replaced by a custom external Docked App if an org wires IAM into its own HR/provisioning system (RFC 03 §5).

Features:

- Manage users, groups, roles (including preset roles and clones), grants, PATs, service accounts, and Docked App service tokens.
- Map IdP groups to GateDock Groups and Roles.
- Delegated administration: a grant like \`/IAM/Grants/billing/*\` lets a billing-app owner manage that app's grants without being a global admin.
- Every IAM change is audited in the same central stream as requests (§9).
- Reject principal-graph writes that would create a cycle (§3).

IAM Admin UI must-haves:

- **Left pane** to pick what you're editing: a user directly, a role, a group, or an API service account.
- **One unified permission tree** built from the concrete leaves Docked Apps reported. Top-level segments such as \`/Routes\`, \`/Accounting\`, \`/Networking\`, and \`/Floorplan\` appear as branches. Leaves from several Docked Apps under the same top-level segment are merged; each leaf may be tagged with the Docked App instance that registered it.
- **Auto-generated wildcard grants** at every branch tier (\`/*\`, \`/Floorplan/*\`, \`/Floorplan/MainCampus/*\`, \`/Floorplan/MainCampus/BellBuilding/*\`), offered in the dual-listbox layout (available vs. granted). Docked Apps do not advertise those wildcards.
- **Greyed-out inherited grants** with an \`Inherited from …\` tooltip showing the group or role the permission came through. This is useful for debugging access.
- **\`Who Has Permission\`** reverse lookup for audits and troubleshooting.

## 6. App-to-app API calls (locked in)

Docked Apps can call and depend on each other's APIs. Example: a VM deployment Docked App asks an IPAM Docked App for an available address.

- **Always through the Gateway.** The calling Docked App sends \`Authorization: Bearer <service token>\` to the target's normal Gateway URL (\`/apps/ipam/api/...\`), never directly to the target's host.
- **Scoped service tokens.** Each calling Docked App gets its own service account and token, granted only what it needs (e.g. \`/Routes/IPAM/Subnets/allocate\`). Effective grants = service account grants ∩ token scope.
- **Same RBAC and central audit log** as browser and script traffic.
- **Originating-user correlation (optional):** when a call is made on behalf of a user, the caller may pass the incoming \`X-GateDock-Request-ID\`. The Gateway records it as \`parent_request_id\` so the audit log links the chain (user → VM app → IPAM app). The target app still authorizes against the *calling Docked App's* grants, not the user's, unless a Docked App deliberately adds its own on-behalf-of check.
- Dependencies are declared in App Discovery (\`dependencies\`, RFC 02 §5) so the Console can flag missing or unhealthy dependencies.

## 7. Last-mile identity: Gateway → Docked App

Docked Apps never see the browser cookie, the SAML/OIDC assertion, or the raw bearer token. Before proxying, the Gateway **strips any inbound \`X-GateDock-*\` headers** (so nobody can spoof them), verifies authentication and the URL-level \`/Routes/...\` permission, and injects clean identity:

| Header | Contents | For |
|---|---|---|
| \`X-GateDock-User\` | Stable username (app-to-app: the calling service account) | Legacy apps |
| \`X-GateDock-User-ID\` | Stable user id | Legacy apps |
| \`X-GateDock-Email\` | Email | Legacy apps |
| \`X-GateDock-Name\` | Display name | Legacy apps |
| \`X-GateDock-Caller-Type\` | \`user\`, \`pat\`, or \`service\` | Everyone |
| \`X-GateDock-Request-ID\` | Correlation id, also in the audit record | Everyone |
| \`X-GateDock-Assertion\` | 60-second signed JWT (Ed25519) with the same claims, \`aud\` = Docked App instance id; keys published at \`/.well-known/jwks.json\` | Modern / zero-trust apps |
| \`X-GateDock-Embedded\` | \`1\` when rendered inside the Console | Legacy apps dropping their chrome |

- **Both forms are sent.** A legacy PHP app on a private network can read \`$_SERVER['HTTP_X_GATEDOCK_USER']\` in one line, no crypto library needed. A modern app, or one on a shared network, verifies \`X-GateDock-Assertion\` so headers can never be forged or replayed against a different app.
- **No grants in headers.** GateDock does not forward grant lists on each request. That avoids header-size limits for power users with dozens of accounts or departments, and keeps the proxy simple.
- **Trust requirement:** plain headers are only trustworthy if Docked Apps are reachable **only** through the Gateway. Legacy apps enforce that with an IP allowlist (only GateDock) or a private network. The signed assertion gives apps that verify it protection even if the network rule is bypassed. Gateway↔App mTLS is optional v0.2 hardening.

Legacy PHP identity check:

\`\`\`php
<?php
$user = $_SERVER['HTTP_X_GATEDOCK_USER'] ?? null;
if (!$user) { http_response_code(401); exit; }
\`\`\`

## 8. Enforcement split and the IAM API

| Check | Where | Example |
|---|---|---|
| Authentication (session or token valid) | Gateway | Expired PAT → 401 |
| URL-level authorization (\`/Routes/...\`) | Gateway | Route \`/admin/*\` requires \`/Routes/Billing/Admin\` or \`/Routes/Billing/Admin/*\`; caller lacks it → 403 |
| Nav visibility | Gateway/Console | A nav item with \`requiredPermission\` the user lacks is hidden; empty sidebar categories are hidden (RFC 02 §3) |
| Central audit logging | Gateway | Every request recorded |
| Fine-grained business-object checks | Docked App, via the IAM API | Editing account 800101 requires \`/Accounting/800101\` or \`/Accounting/*\` |
| Filtering lists to what the user may see | Docked App, via the IAM API | Account stats only for granted accounts |

- **Simple apps** rely on URL-level \`/Routes/...\` enforcement with **zero in-app permission code**.
- **Apps needing fine-grained or row-level checks** query GateDock's **IAM API** for the user (and optional path prefix). They can check on each page load, or load the user's grants once and cache them in a local session variable.
- Integrating an existing app means pointing its permission checks at the IAM API instead of its own tables; apps that are simple enough need no rewrite.
- The Gateway can only enforce what App Discovery declares per route. Everything that depends on the data inside a request belongs to the Docked App.

IAM API (sketch):

\`\`\`
GET  /api/iam/users/{userId}/grants?app=<id>[&prefix=/Accounting]   → effective grants + where each was inherited from
POST /api/iam/check   { "userId": …, "app": "billing", "path": "/Accounting/800101" }  → { "allowed": true }
\`\`\`

The IAM API is reachable by Docked Apps on the internal network (service-authenticated) and is itself audited.

## 9. Central SIEM-ready audit log

Every web and API call through the Gateway writes one structured JSON audit event, easy to stream to Splunk / Elastic / syslog.

| Field | Contents |
|---|---|
| \`timestamp\` | When |
| \`request_id\` | Correlation id (also \`X-GateDock-Request-ID\`) |
| \`parent_request_id\` | For app-to-app chains (user → VM app → IPAM app) |
| \`actor\` | \`user_id\`, \`username\`, \`caller_type\` (\`user\` / \`pat\` / \`service\`), \`token_id\` |
| \`on_behalf_of\` | Originating user for app-to-app calls, when known |
| \`app_id\` | Docked App instance |
| \`method\`, \`path\` | What was called |
| \`status\` | HTTP status |
| \`decision\` | \`allow\` / \`deny\` |
| \`source_ip\` | Client IP |
| \`latency_ms\` | Duration |
| \`audit_note\` | Optional text from the Docked App's \`X-GateDock-Audit-Note\` response header, e.g. \`"Allocated 10.192.64.55 to web-04"\` |
| \`deny_reason\` | On denials: \`unauthenticated\`, \`missing_permission\`, or \`token_revoked\` |
| \`client_ip\` | Client address (also \`source_ip\`); \`auth_type\` mirrors \`caller_type\` |

- **Metadata only — no raw request/response bodies**, which can hold passwords or PII. The optional \`X-GateDock-Audit-Note\` gives rich context without that risk.
- **IAM and auth control-plane events** share the same stream (\`event_type=iam\` / \`event_type=auth\` for login, failed login, logout, grants, tokens, Docked App registration).
- Stored in SQLite (quiet default), with optional JSON lines to a file (\`GATEDOCK_AUDIT_FILE\`) and/or stdout (\`GATEDOCK_AUDIT_STDOUT\`) for Alloy/SIEM shipping. See \`docs/audit-sinks.md\`.
- \`request_id\` is forwarded to Docked Apps as \`X-GateDock-Request-ID\` and \`X-Request-Id\`.

## 10. v0.2 / v0.3 roadmap (deferred past v0.1)

- Short-lived minted tokens: an OAuth2 Client Credentials–style token-mint endpoint where a script or Docked App exchanges credentials for a ~5-minute, single-purpose token, with an optional on-behalf-of claim for app-to-app calls.
- Gateway↔App mTLS.
- Unified MCP front door (\`/mcp\`) — same RBAC and audit log for AI agents (RFC 02 §11).
