# GateDock RFC 01 — Auth & IAM Model

Status: **v0.5 (Locked)** · December 27, 2026 · v0.4 permission rules remain in force (single-string path grants, `{app-id}` sentinel, allow-only default deny). This revision locks the Trust Model for Docked Apps, browser UI, and app-to-app calls, and the two-kind role model (app-provided roles and custom roles).

## Locked-in decisions in this RFC

- **SSO (Dec 21):** OIDC first, SAML 2.0 also supported, plus optional local accounts for small shops. On first SSO login GateDock auto-provisions the user and maps incoming IdP groups/affiliations (e.g. `Employee`) so the user gets the right access on day one.
- **Groups vs. Roles (Dec 21–22, refined Dec 27):** Groups answer *who* people are (org, team, and IdP membership). Roles answer *what* a job function can do (reusable permission bundles). There are two kinds of roles: **app-provided (bundled) roles**, declared by a Docked App and live-synced as immutable IAM objects scoped to that instance, and **custom roles**, created and edited by IAM Admins. Direct raw-permission grants to users or groups stay supported. See §3.
- **Principal hierarchy (Dec 26, refined Dec 27):** users, groups, roles, nested groups/roles, and direct grants at any level; PAT effective grants = owner's grants ∩ token scope; service account and app tokens inherit the principal's current effective permissions with no per-token scopes. GateDock enforces a cycle-free `principal_members` DAG (reject cycles on write; cap traversal depth). A custom role may inherit one or more app-provided roles or other custom roles through that DAG, and may also hold additional direct grants. Inheritance is purely additive. See §3.
- **Trust Model (Dec 27):** Docked Apps are trusted, vetted internal apps. Browser UI stays inside the signed-in user's permissions. Backends never see the user's raw session cookie or PAT. User-initiated app-to-app calls use delegated OBO tokens; background workflows use service account tokens that inherit that account's grants. See Trust Model and §6.
- **App-to-app API calls (Dec 21–22, refined Dec 27):** through the Gateway. User-initiated calls use delegated on-behalf-of (OBO) tokens bounded by the user's permissions. Non-user workflows use service account tokens created for that workflow. See §6.
- **Permission structure (Dec 22, refined Dec 26):** a permission is a single normalized path (the former category/type is the first path segment), path-only, allow-only (default deny); no separate static-file `Resource` permissions; built-in `/Routes/...` top-level segment for Gateway-enforced URL routes, plus custom/dynamic Docked App segments. Docked Apps report concrete leaf paths only; the IAM Admin UI auto-generates `/*` wildcard grants at every branch. See §2, §4, §5.
- **Single-string grants and `{app-id}` sentinel (Dec 26, v0.4):** a grant is stored and evaluated as one normalized path string. There is no separate `category` column and no separate `app_id` column. Docked Apps write the sentinel `{app-id}` wherever a permission should be scoped to the installed instance; GateDock expands it during App Discovery ingestion, permission catalog ingestion, and IAM API queries made by a Docked App. Literal `{` and `}` are forbidden in resolved permission paths. Org-wide domain paths omit the sentinel so two Docked Apps can share one grant. See §2, §4, §8 and RFC 02 §1–§2.
- **IAM Admin UI must-haves (Dec 22, refined Dec 26):** one unified permission tree built from concrete leaves, dual-listbox grant editing, greyed-out inherited grants with `Inherited from …` tooltips, and `Explore Permissions` to browse every assignable permission and open who holds it. See §5.
- **Enforcement split (Dec 22):** the Gateway enforces URL-level `/Routes/...` grants; Docked Apps that need finer checks query GateDock's IAM API. Grant lists are **not** forwarded in headers. See §7–§8.
- **Sessions, tokens, last-mile identity, audit (Dec 22):** opaque DB-backed browser session cookie; scoped revocable bearer tokens; plain identity headers plus a 60-second audience-scoped signed assertion; metadata-only SIEM-ready JSON audit log with optional `X-GateDock-Audit-Note`. See §1, §7, §9.

## Summary

The Gateway is the single front door and the API gateway: it authenticates every caller (browser session, script token, delegated OBO token, or service account token), enforces URL-level `/Routes/...` permissions, strips and re-injects trusted identity headers, writes the central audit record, and proxies to the Docked App. A Docked App that gets an authenticated request knows the caller was allowed to hit that URL. Apps that need fine-grained or row-level decisions ask GateDock's IAM API. Nobody implements OIDC or SAML inside a Docked App.

## Trust Model

Docked Apps are **trusted, vetted internal apps**. An admin reviews and registers each one before it is docked. Trust still keeps a clear boundary between the browser UI and backend services.

**Frontend (browser UI).** `mounted` React apps and same-origin `server-rendered` iframes run in the signed-in user's browser session. Client-side actions, and browser-side API calls from one Docked App Page to another Docked App, go through the Gateway with that session. Those calls stay bounded by **the current user's permissions**. A Page cannot pick up extra grants by running in the Web Console.

**Backend (app-to-app).** Docked App backends never see the user's raw session cookie or PAT. The Gateway strips those credentials before proxying (see §1, §7).

- **User-initiated app-to-app calls** route through the Gateway using **delegated on-behalf-of (OBO) tokens**. The call stays within the originating user's permissions, which avoids confused-deputy escalation: a trusted backend cannot use its own broader grants to do something the user could not do.
- **Non-user workflows** (background jobs, scheduled tasks, system automations) use **service account tokens** created for that workflow. Those tokens inherit the service account's current grants.

Every one of these calls is linked in the central audit log (see §6, §9).

**Blast radius:** Compromised or malicious code in a Docked App can take any action the signed-in user is permitted to take, but it cannot escalate beyond that user’s permissions.

## 1. Unified front door: sessions and tokens

| Caller | Credential at the Gateway | How it gets there |
|---|---|---|
| Person in a browser (Web Console + iframes) | Opaque, DB-backed GateDock session cookie (`HttpOnly`, `Secure`, `SameSite=Lax`) | Gateway runs the OIDC or SAML login (or local login, if enabled) and creates a `sessions` row |
| Person's script / CLI | Personal Access Token (PAT), `Authorization: Bearer gd_…` | Created by the user in Web Console Account Settings, scoped, with an expiry |
| Automation / service | Service Token, same bearer format, owned by a service account | Created in IAM Admin for that workflow; inherits the service account's current Roles/Permissions |
| Another Docked App, user-initiated | Delegated OBO token | Gateway issues a short-lived token bound to the originating user and the target Docked App (see §6) |
| Another Docked App, background workflow | Service Token issued to that workflow's service account | Created in IAM Admin; inherits the service account's current grants (see §6) |
| Signed-out visitor | No session cookie and no Bearer token | Allowed only when the built-in Anonymous role grants the route |

Rules:

- **Opaque, not JWT, at the front door.** Deleting a session row or revoking a token cuts the caller off from every Docked App immediately — instant logout and instant offboarding, no waiting for a JWT to expire. Disabling a user is a kill switch for everything behind GateDock.
- **Browser session lifetimes:** configurable; default 12 h idle / 7 d max.
- **Tokens:** stored hashed (like passwords), shown once at creation, revocable immediately, `last_used_at` tracked. Token create UIs default to 30 days and also offer Never. Omitting `expires_in_days` or passing `null` stores a NULL `expires_at`, which never expires. Tokens remain revocable. Personal access tokens may be scoped to specific permissions, never wider than the owner. Service account and app tokens have no per-token scopes and always carry the principal's current effective permissions. Token scopes, when used, are the same single path strings as grants.
- The Gateway terminates all of these. Docked Apps never see the IdP tokens, session cookie, PAT, OBO token, or service token; the Gateway strips them before proxying.
- Every request — allowed or denied, browser, script, or app-to-app — produces one audit record (see §9).
- A PAT can be scoped narrower than its owner but never wider: effective grants = owner's grants ∩ token scope. Service account and app tokens inherit the principal's current effective permissions and ignore stored scopes. An OBO token is bounded by the originating user's grants ∩ token scope.

### Sign-in options (locked in)

| Option | Status |
|---|---|
| OIDC | First-class, the default for new installs |
| SAML 2.0 | Supported (many campus and enterprise apps still use SAML); SP wiring: [`docs/saml.md`](../saml.md) |
| Local accounts | Optional, for small shops without an IdP |

- **Auto-provisioning:** the first time a user signs in through SSO, GateDock creates their account from the IdP claims (subject, username, email, groups).
- **IdP group mapping:** incoming IdP groups/affiliations (e.g. `Employee`) map to GateDock Groups, and through them to Roles, so a new user lands with the right app access without a manual grant.

## 2. Permission model

A **permission** is identified by a single normalized **path**. A **grant** attaches that path to a principal. The former category/type is the first path segment. Paths use a directory-path format; grants may use wildcards that the IAM Admin UI offers.

Stored and evaluated grants are always resolved paths (no braces):

```
/*                                          everything
/Routes/*                                   every Gateway-enforced URL route grant
/Routes/rc-east/users                       one URL-route leaf on the rc-east instance
/Routes/rc-west/users                       the same route on rc-west, granted separately
/Accounting/*                               every Accounting node
/Accounting/800101                          one account (org-wide; shared across apps)
/Networking/*                               every Networking node
/Networking/600101                          one network
/Floorplan/MainCampus/BellBuilding/1st      one floor (org-wide; shared across apps)
/Extensions/rc-east/1001                    one extension on rc-east
/CallCenter/rc-west/BillingQueue            one call-center queue on rc-west
```

Docked Apps do not need to know their installed App ID. Wherever a permission should be scoped to that specific install, the app writes the sentinel `{app-id}` in the path. GateDock expands it to the registered App ID before storing or matching:

| Kind | Declared by the Docked App | After GateDock expands `{app-id}` |
|---|---|---|
| URL route (always instance-scoped) | `/Routes/{app-id}/users` | `/Routes/rc-east/users` and `/Routes/rc-west/users` |
| Instance-scoped domain permission | `/Extensions/{app-id}/1001` | `/Extensions/rc-east/1001` vs `/Extensions/rc-west/1001` |
| Instance-scoped domain permission | `/CallCenter/{app-id}/BillingQueue` | `/CallCenter/rc-east/BillingQueue` vs `/CallCenter/rc-west/BillingQueue` |
| Org-wide shared domain permission | `/Accounting/800101` | `/Accounting/800101` (unchanged) |
| Org-wide shared domain permission | `/Floorplan/MainCampus/BellBuilding/1st` | `/Floorplan/MainCampus/BellBuilding/1st` (unchanged) |

Structure (locked in):

- **Single path string.** There is no separate `category` / `type` field and no separate `app_id` field. `/Routes/rc-east/users`, `/Accounting/800101`, `/Networking/600101`, `/Floorplan/MainCampus/BellBuilding/1st`, and `/Extensions/rc-east/1001` are all permissions of the same shape. One wildcard matcher handles every grant uniformly.
- **Path-only.** No forced `:read` / `:write` suffix. A Docked App that wants to separate actions adds them as path segments (e.g. `/Accounts/Edit`, `/Accounts/Delete`), while pure resource lists like `/Accounting/800101` stay clean.
- **Allow-only, default deny.** Grants are additive; no matching grant means no access. Additive grants keep inheritance and the `Inherited from …` tooltips crystal clear.
- **Top-level path segments.** One built-in top-level segment, **`/Routes/...`**, is enforced by the Gateway at the URL level. Any Docked App can contribute **custom domain segments** through App Discovery / its permission catalog — e.g. `/Accounting/...`, `/Networking/...`, `/Floorplan/...`, `/Folders/...`, `/Extensions/...`, `/CallCenter/...` — including live, dynamically generated lists from the app's backend. Multiple Docked Apps can contribute concrete leaves under the same top-level segment (e.g. `/Floorplan/...` or `/Networking/...`). The IAM Admin UI merges those leaves into one unified tree and may tag which Docked App instance(s) registered each leaf.
- **Concrete leaves from Docked Apps; wildcards from the IAM Admin UI.** A Docked App's permission catalog reports concrete leaf paths only (never `/*` or `/Networking/*`). GateDock builds the directory tree from those leaves and automatically offers the `/*` wildcard grant at every branch tier (e.g. `/*`, `/Floorplan/*`, `/Floorplan/MainCampus/*`, `/Floorplan/MainCampus/BellBuilding/*`, `/Routes/rc-east/*`). See §4–§5.
- **No separate static-file `Resource` permissions.** The Gateway already blocks unauthenticated callers, and any authenticated user who can reach a Docked App can load its JS/CSS/images. In older portal apps these were nearly always granted as `/<App>/*` anyway.
- **Instance scoping lives in the path.** Each installed Docked App gets a GateDock-owned App ID (RFC 02 §1). Routes are always instance-scoped: `/Routes/{app-id}/...` expands to `/Routes/rc-east/...` and `/Routes/rc-west/...`, so one RingCentral account can be granted without the other. Domain permissions that must stay isolated per install also include `{app-id}` (e.g. `/Extensions/{app-id}/1001`). Domain permissions that are org-wide omit the sentinel (e.g. `/Accounting/800101`, `/Floorplan/MainCampus/BellBuilding/1st`), so two different Docked Apps can share those grants and an admin only grants them once.
- **Where `{app-id}` is expanded.** GateDock replaces the sentinel with the calling or declaring Docked App's App ID during:
  - App Discovery ingestion, by replacing `{app-id}` across the whole raw metadata document before parsing;
  - IAM API queries made by a Docked App, so an app can query with `/Extensions/{app-id}/1001` and GateDock resolves `{app-id}` from the calling app's identity or token.
- **Suggested permissions are catalog entries.** Permissions declared in Docked App metadata, including `/Routes/...` paths for another App ID, are suggestions for the IAM picker. They grant nothing until an admin assigns them.
- **Braces rule.** Literal `{` and `}` characters are forbidden in resolved permission path strings. The only allowed brace token in App Discovery, catalog, or IAM API input is the exact sentinel `{app-id}`. Any other `{...}` or stray brace is rejected with a validation error at discovery or request time. After expansion, stored grants, token scopes, and matcher input contain no braces.
- **Matching:** paths are case-sensitive, `/`-separated, no trailing slash; `*` matches the subtree only as the final segment (`/Accounting/*` covers `/Accounting` and everything below it); `/*` is the root grant. A `/Routes/...` grant is what the Gateway matches for URL-level checks. Matching always runs on resolved paths.
- Principals: **user**, **group**, **role**, and **service account** (for automation and background app-to-app workflows).

## 3. Groups and Roles (locked in)

**Groups** are strictly for *who* people are: org, team, and IdP membership. **Roles** are strictly for *what* a job function can do: reusable permission bundles. The two look alike in small apps and stay separate in GateDock.

| | Group | Role |
|---|---|---|
| Answers | *Who you are* | *What you can do* |
| Contains | Users, and nested groups | Permissions (grants), and nested roles |
| Examples | `Employee`, `IT-Admins`, `Helpdesk` | `voip:admin`, `helpdesk-tier-1`, `ipam:viewer` |
| Where created | Synced from the IdP (Shibboleth/LDAP) or created in GateDock's IAM UI | App-provided roles are live-synced from a Docked App; custom roles are created and edited in the IAM Admin UI |

The chain is flexible: users, groups, roles, nested groups/roles, and direct grants at any level. Membership and inheritance are edges in the cycle-free `principal_members` DAG.

```
Users ──► Groups ──► Roles ──► Permissions
  │          │          │          ▲
  │          │          └──────────┤
  └──────────┴─────────────────────┘
     direct raw-permission grants (e.g. /Accounting/800101)
     nested groups and nested roles (custom role → app-provided role)
```

- **Groups** mirror org/people structure, so onboarding and offboarding follow the IdP. Groups are custom names created in the UI (or synced), with users added to them. A group may contain another group (nesting). A group does not hold a permission catalog of its own beyond direct grants used as one-off exceptions.
- **Name rules**: group names and role labels are free text (trim, NFC, 512 characters, printable characters including backslash and quotes, no control or bidi/format characters, case-insensitive uniqueness per type). Custom role **names** are machine slugs. See [iam-names.md](../iam-names.md).
- **Roles** are reusable job-function bundles. GateDock stores every role in its DB. There are two kinds.

### App-provided (bundled) roles

A Docked App may declare bundled roles through the optional top-level `roles` key on `metadata.json` (inline JSON; RFC 02 §2.6 and §6). Each advertised role lists a `roleId`, display name, optional description, and a `permissions` array of single path strings.

- **Immutable in the IAM Admin UI.** An admin cannot rename an app-provided role, edit its grants, or attach extra grants to it. The Docked App is the source of truth for that bundle.
- **Live-synced** whenever GateDock refreshes that app's metadata (startup, periodic poll, or manual Refresh). An app upgrade that adds a new permission to e.g. `VoIP Admin` propagates automatically to every principal that holds or inherits that role.
- **Scoped by App ID** so two Docked Apps declaring `"Admin"` or `"Viewer"` never collide. GateDock records `managed_by: <app-id>` and a scoped identifier `<app-id>:<roleId>` alongside the display name. Example: instance `voip` advertising roleId `admin` becomes `voip:admin` with display name `VoIP Admin`. Instance `ipam` advertising roleId `viewer` becomes `ipam:viewer`. Two installs of the same app stay separate (`rc-east:admin` vs `rc-west:admin`).
- Advertised `permissions` use the same `{app-id}` sentinel rules as the permission catalog. GateDock expands the sentinel on ingestion, so `voip:admin` stores resolved paths such as `/Routes/voip/Admin`.
- An app-provided role may be assigned directly to a user, a group, or a service account, and a custom role may inherit it.
- Principals use an `enabled` flag that defaults to true. Users and service accounts can be enabled or disabled from IAM Admin. A principal is active only when `principals.enabled` is true.
- While the providing Docked App is disabled, its app-managed roles are inactive: PolicySnapshot excludes their grants, and IAM Admin marks the roles Disabled (`app disabled`). Direct grants on other principals are unchanged. Re-enabling restores the roles automatically. Deleting the app removes those roles, their grants, and assignments or inheritance edges that point at them.
- An App principal is active only when `principals.enabled` and `docked_apps.enabled` are both true. While a Docked App is disabled, its App principal is inactive in PolicySnapshot. Direct grants on that principal and grants it inherits through memberships are excluded, so the app's PAT authorizes nothing. IAM Admin marks the App principal Disabled (`app disabled`). Stored `principals.enabled` stays true, and re-enabling the Docked App restores access.

### Custom roles

IAM Admins create and edit **custom roles** in GateDock's IAM Admin UI. A custom role is the place to compose job functions that span Docked Apps, and to adjust access without a code deploy.

- A custom role **inherits** one or more app-provided roles, or other custom roles, through the existing `principal_members` DAG. Examples: `CustomRole → AppRole`, and `helpdesk-tier-1 → [ipam:viewer, voip:viewer, audit:viewer]`.
- A custom role may also hold **additional direct permission grants**.
- Because GateDock is allow-only, inheritance is **purely additive**. Inheriting `voip:admin` grants everything that role currently holds, plus any extra grants on the custom role.
- Custom roles are assigned to users, groups, or service accounts the same way as app-provided roles.

### Built-in system roles

GateDock always seeds four system roles:

| Role | ID | Slug | Grants |
|---|---|---|---|
| Anonymous | `rol_system_anonymous` | `system:anonymous` | Empty by default. Computed membership for signed-out requests. |
| Authenticated | `rol_system_authenticated` | `system:authenticated` | Empty by default. Computed membership for every signed-in user and service account. |
| Global Administrator | `rol_system_global_admin` | `system:global-admin` | `/*`. Assigned to the bootstrap administrator. |
| App Administrator | `rol_system_app_admin` | `system:app-admin` | `/Routes/inventory/*`, `/Routes/iam/*`, `/IAM/Directory/Read`, `/IAM/Grants/Routes/*`, `/IAM/Groups/Create`, `/IAM/Groups/ModifyMembers`, `/IAM/Groups/ModifyRoles`, `/IAM/Users/ModifyGroups`, `/IAM/Users/ModifyRoles`. |

Anonymous and Authenticated are labelled built-in in IAM Admin, start with no grants, and cannot be renamed, deleted, or assigned. Membership is computed in PolicySnapshot and is never stored as `principal_edges`. Global Administrator holds `/*`, cannot be renamed, deleted, or have its grants edited, and can be assigned to users, groups, and service accounts. App Administrator is seeded the same way: built-in, system-managed, immutable grants, assignable, and not inheritable. Its grants let a holder dock and manage apps in App Inventory and hand out Docked App access (`/Routes/<app>/...` grants and app roles such as `<app-id>:<roleId>`) directly or through groups they create, using the existing `CanDelegate` and `CanHandOutPrincipal` checks. App Administrator cannot create, edit, or delete roles, manage signing keys, create or delete users, reset passwords, administer tokens, grant `/IAM/*`, or assign Global Administrator. The bootstrap administrator receives Global Administrator. See [IAM access levels](../iam-access-levels.md).

- **Anonymous** applies to requests with no session cookie and no Bearer token. Present but invalid credentials do not fall through to Anonymous.
- **Authenticated** applies to every signed-in user and every service account.
- Signed-in callers also receive Anonymous grants.
- IAM Admins may grant or revoke permissions on either role, and may let either role **inherit** custom or app-provided roles. Those outgoing inheritance edges are stored like normal role inheritance. Effective grants then include the inherited roles' grants, using the existing cycle-safe walk.
- No role may inherit Anonymous, Authenticated, Global Administrator, or App Administrator. That keeps computed assignment blocked and guarantees built-in roles cannot sit in a cycle. Global Administrator and App Administrator themselves cannot inherit another role.
- Explain / Explore describe direct built-in grants as `via built-in role Authenticated` or `via built-in role Anonymous`. When a built-in role inherits another role, the chain continues, for example `via built-in role Authenticated → role Helpdesk`.
- Adding a grant or inheritance link on Anonymous makes those permissions public to signed-out visitors. IAM Admin warns and asks for confirmation before that write.

Unauthenticated `/apps/<id>/` requests are allowed only when Anonymous grants the route. Otherwise the Gateway keeps the previous deny: `401` for `/apps/`, and a login redirect for the Console.

Each Web Console has an `allow_anonymous` setting (default `false`). When false, that Web Console requires sign-in. When true, a visitor without a session lands in that Web Console and the nav shows only Pages granted to Anonymous. If none are granted, the Web Console shows a landing state with **Sign in**. The top-right identity menu is replaced by **Sign in**, which opens `/login` and returns to the current page. Return paths must be same-origin relative URLs. Deep links to Pages Anonymous cannot see redirect to login and back. Direct Docked App routes granted to Anonymous stay reachable without a session regardless of this setting. Core Docked App APIs stay login-gated for anonymous callers. See [Web Consoles](../web-consoles.md).

### Assignment, effective grants, and the principal DAG

- **Roles are assigned to users or groups.** A role can also inherit another role (nesting) through `principal_members`.
- **Direct raw-permission grants** (e.g. `/Accounting/800101`) to a user, a group, a custom role, or a service account remain supported for one-off exceptions. App-provided roles receive grants only from App Discovery live-sync.
- A user's **effective grants** = direct grants ∪ grants from their groups (including nested groups) ∪ grants from roles assigned to them or their groups (including nested roles, so a custom role contributes the grants of every app-provided or custom role it inherits).
- A PAT or OBO token can be scoped narrower than its owner but never wider: **effective grants = owner's grants ∩ token scope** (see §1). For an OBO token the owner is the originating user. A service account or app token uses the principal's current effective permissions with no scope intersection.
- **Cycle-free principal graph.** GateDock rejects a write that would create a cycle in the `principal_members` DAG (a group containing itself through nesting, a role inheriting itself through nesting, or any mixed loop). Traversal of nested groups and roles is depth-capped so evaluation always terminates even if stored data is later found to be inconsistent.
- Permission administration is itself self-service through the IAM Admin Core Docked App (§5).

## 4. Federated permission catalogs

Each Docked App owns its permission tree and publishes it over HTTP `GET`, so the IAM UI always shows what can actually be assigned.

- App Discovery uses the top-level `permissions` key on `metadata.json`. The catalog is inline JSON in that one document (RFC 02 §2). A static file server and a dynamic app both satisfy that contract.
- The catalog returns concrete leaf paths only. Leaves include `/Routes/...` entries for Gateway-enforced URL routes as well as custom domain leaves. Nodes can be listed in the metadata document (`/Networking/600101`) or generated from the Docked App's own data (account numbers, departments, folders, extensions). Docked Apps never report wildcards such as `/*` or `/Networking/*`.
- There is no separate `category` key and no separate `app_id` key alongside `path`. The first path segment is the type. Instance scoping, when needed, is the `{app-id}` sentinel inside the path.
- Route leaves in the catalog use `/Routes/{app-id}/...`. A simple app may advertise one concrete route leaf covering its whole UI; the IAM Admin UI still offers `/Routes/<app-id>/*`. Instance-scoped domain leaves use `{app-id}` in the path (e.g. `/Extensions/{app-id}/1001`). Org-wide domain leaves omit the sentinel (e.g. `/Accounting/800101`).
- GateDock expands `{app-id}` on catalog ingestion and rejects any other brace token. Catalog leaves, including `/Routes/...` paths for another App ID, are only catalog entries and grant nothing until an admin assigns them.
- GateDock caches catalogs and refreshes them with App Discovery (startup, periodic poll, manual Refresh). Every leaf is listed inline in `metadata.json`.
- Grants that point at nodes that no longer exist are kept, not silently deleted.
- Disabling a Docked App does not change direct grants on other principals. That app's app-managed roles and its own App principal become inactive in PolicySnapshot, so the app's PAT authorizes nothing until the app is re-enabled.
- Deleting a Docked App always removes its app-managed roles, their grants, and memberships or inheritance edges that point at them. The delete confirmation lists those roles and how many principals are assigned to or inherit them.
- The delete confirmation also offers **Also delete N grants under /Routes/\<app-id\>/**, checked by default. That option removes direct grants whose path is exactly `/Routes/<app-id>` or starts with `/Routes/<app-id>/`. `/Routes/ipam` does not match `/Routes/ipam2`. Domain grants such as `/Accounting/800101` and wildcards such as `/*` or `/Accounting/*` stay.
- After GateDock collects the concrete leaves and expands sentinels, the IAM Admin UI builds the directory tree and offers `/*` at every branch (§5). Multiple Docked Apps may contribute leaves under the same top-level segment; the UI merges them into one tree and may tag which Docked App instance(s) registered each leaf. An org-wide leaf such as `/Accounting/800101` appears once even when two apps registered it.

Example catalog response as declared by an Accounting Docked App (sentinel still present):

```json
{
  "permissions": [
    "/Routes/{app-id}/Invoices",
    "/Accounting/800101",
    "/Accounting/800102"
  ]
}
```

Account leaves are org-wide, so they omit `{app-id}`.

Example catalog response from a multi-instance phones Docked App. Route and extension leaves include the sentinel; GateDock expands them per install:

```json
{
  "permissions": [
    "/Routes/{app-id}/users",
    "/Extensions/{app-id}/1001",
    "/CallCenter/{app-id}/BillingQueue"
  ]
}
```

After ingestion for instance `rc-east`, those leaves are stored as `/Routes/rc-east/users`, `/Extensions/rc-east/1001`, and `/CallCenter/rc-east/BillingQueue`. The same catalog on `rc-west` becomes `/Routes/rc-west/users`, `/Extensions/rc-west/1001`, and `/CallCenter/rc-west/BillingQueue`.

From those leaves the IAM Admin UI offers grants such as `/Accounting/*`, `/Routes/rc-east/*`, `/Extensions/rc-east/*`, and `/*`.

## 5. IAM Admin (Core Docked App)

Permission administration is itself a Docked App inside the portal. **IAM Admin** is a **Core Docked App**: bundled in the single `gatedock` binary/repo, like other core pieces shipped in the main repo, using the same App Discovery contract and GateDock REST API as any external Docked App. It works out of the box and can be disabled or replaced by a custom external Docked App if an org wires IAM into its own HR/provisioning system (RFC 03 §5).

Features:

- Manage users, groups, custom roles, app-provided roles (view, assign, and inherit), built-in Anonymous and Authenticated roles (view, edit grants, and manage outgoing inheritance), the built-in Global Administrator role (view and assign), the built-in App Administrator role (view and assign), PATs, service accounts, OBO issuance policy, and Docked App service tokens. App-provided roles are shown as immutable and `managed_by` their Docked App instance. Anonymous and Authenticated cannot be renamed, deleted, or assigned, and no role may inherit them. Global Administrator and App Administrator cannot be renamed, deleted, or have their grants edited. Adding a grant or inheritance on Anonymous requires confirmation because those permissions become public.
- Verb-level IAM permissions (`/IAM/Users/Create`, `/IAM/Directory/Read`, and the rest of the list in [IAM access levels](../iam-access-levels.md)) replace all-or-nothing IAM admin. `/IAM/*` and `/*` remain full access.
- Map IdP groups to GateDock Groups and Roles.
- Delegated administration: a grant like `/IAM/Grants/billing/*` lets a billing-app owner manage that app's grants without being a global admin.
- Every IAM change is audited in the same central stream as requests (§9).
- Reject principal-graph writes that would create a cycle (§3).

IAM Admin UI must-haves:

- **Left pane** to pick what you're editing: a user directly, a role, a group, or an API service account.
- **One unified permission tree** built from the concrete leaves Docked Apps reported, after `{app-id}` expansion. Top-level segments such as `/Routes`, `/Accounting`, `/Networking`, `/Floorplan`, and `/Extensions` appear as branches. Leaves from several Docked Apps under the same top-level segment are merged; each leaf may be tagged with the Docked App instance(s) that registered it. Org-wide leaves such as `/Accounting/800101` appear once. Instance-scoped leaves such as `/Routes/rc-east/users` and `/Routes/rc-west/users` appear as separate nodes.
- **Auto-generated wildcard grants** at every branch tier (`/*`, `/Floorplan/*`, `/Floorplan/MainCampus/*`, `/Floorplan/MainCampus/BellBuilding/*`, `/Routes/rc-east/*`), offered in the dual-listbox layout (available vs. granted). Docked Apps do not advertise those wildcards.
- **Greyed-out inherited grants** with an `Inherited from …` tooltip showing the group or role the permission came through, including grants that arrived because a custom role inherits an app-provided role. This is useful for debugging access.
- **`Explore Permissions`** lists every assignable permission (core plus Docked App catalogs), grouped by category/path, with search. Each row opens a routable principals Page (`/apps/iam/permissions?path=…`) in the Console modal overlay, showing which Users, Groups, Roles, and Service Accounts hold that permission and how (direct grant, wildcard grant, group membership, role, or custom role inheritance) using the same `Explain` evaluation as the permission simulator.

## 6. App-to-app API calls (locked in)

Docked Apps can call and depend on each other's APIs. Example: a VM deployment Docked App asks an IPAM Docked App for an available address.

This section follows the Trust Model above.

- **Always through the Gateway.** The calling Docked App sends a bearer token to the target's normal Gateway URL (`/apps/ipam/api/...`), never directly to the target's host.
- **User-initiated calls use delegated OBO tokens.** When a backend call is made because a signed-in user asked for it, the Gateway issues a short-lived OBO token bound to that user and the target Docked App. Effective grants = originating user's grants ∩ token scope. The target authorizes the call as that user. The calling app's own service-account grants are not added on top, so a trusted backend cannot escalate past the user.
- **Non-user workflows use service account tokens.** Background jobs, scheduled tasks, and system automations use a service account created for that workflow, granted only what the workflow needs (e.g. `/Routes/ipam/Subnets/allocate`). Effective grants = the service account's current grants.
- **Same RBAC and central audit log** as browser and script traffic.
- **Originating-user correlation:** user-initiated chains pass the incoming `X-GateDock-Request-ID`. The Gateway records it as `parent_request_id` and sets `on_behalf_of` so the audit log links the chain (user → VM app → IPAM app).
- Capabilities are declared in App Discovery (`provides` / `requires`, RFC 02 §5). Any number of Docked Apps may provide the same type. Docking or enabling an additional provider succeeds, and the API response includes `warnings` that name the overlapping types and existing providers. Apps look up every enabled provider of a type. Choosing among providers for Gateway-routed capabilities is left to #148 and #155. A hard require is met when at least one enabled, healthy provider exists. A new dock or enable is blocked when no such provider remains; the app is not registered or enabled. An already-docked app is marked degraded and returns 503 on its routes only when no enabled, healthy provider of a required type remains, and it recovers when any provider of that type comes back.

## 7. Last-mile identity: Gateway → Docked App

Docked Apps never see the browser cookie, the SAML/OIDC assertion, or the raw bearer token. Before proxying, the Gateway **strips any inbound `X-GateDock-*` headers** (so nobody can spoof them), verifies authentication and the URL-level `/Routes/...` permission, and injects clean identity:

| Header | Contents | For |
|---|---|---|
| `X-GateDock-User` | Stable username (OBO: the originating user; background app-to-app: the calling service account; anonymous: `anonymous`) | Legacy apps |
| `X-GateDock-User-ID` | Stable user id (`anonymous` when signed out) | Legacy apps |
| `X-GateDock-Email` | Email (empty when signed out) | Legacy apps |
| `X-GateDock-Name` | Display name (`Anonymous` when signed out) | Legacy apps |
| `X-GateDock-Caller-Type` | `user`, `pat`, `obo`, `service`, or `anonymous` | Everyone |
| `X-GateDock-Authenticated` | `true` for a signed-in caller, `false` for anonymous | Everyone |
| `X-GateDock-Request-ID` | Correlation id, also in the audit record | Everyone |
| `X-GateDock-Assertion` | 60-second signed JWT (Ed25519). `aud` = `[App ID, normalized registered base URL]`. Claim names follow JWT/OIDC where a standard claim fits; GateDock-specific claims use the `gd_` prefix. Keys published at `/.well-known/jwks.json` (current, and during rotation next/previous, each with its own `kid`) | Modern / zero-trust apps |
| `X-GateDock-Embedded` | `1` when rendered inside the Web Console | Legacy apps dropping their chrome |

- **Both forms are sent.** A legacy PHP app on a private network can read `$_SERVER['HTTP_X_GATEDOCK_USER']` in one line, no crypto library needed. A modern app, or one on a shared network, verifies `X-GateDock-Assertion` so headers can never be forged or replayed against a different app.
- **No grants in headers.** GateDock does not forward grant lists on each request. That avoids header-size limits for power users with dozens of accounts or departments, and keeps the proxy simple.
- **Trust requirement:** plain headers are only trustworthy if Docked Apps are reachable **only** through the Gateway. Legacy apps enforce that with an IP allowlist (only GateDock) or a private network. The signed assertion gives apps that verify it protection even if the network rule is bypassed. Gateway↔App mTLS is optional v0.2 hardening.
- **OBO identity:** on a user-initiated app-to-app call, last-mile headers identify the originating user and set `X-GateDock-Caller-Type: obo`. The calling Docked App instance is recorded in the audit event.

Assertion JWT claims (`X-GateDock-Assertion`):

Use a registered JWT claim or an OIDC standard claim when one fits. Every GateDock-specific claim uses the `gd_` prefix so it cannot collide with a future standard claim. Pre-1.0, this is the only wire format: no aliases and no dual-emit of the former names (`uid`, `username`, `request_id`, `caller_type`, `principal_type`, `authenticated`, `purpose`).

| Claim | Meaning |
|---|---|
| `iss` | Gateway issuer URL |
| `aud` | App ID and normalized registered base URL |
| `exp` / `iat` | About 60 seconds lifetime |
| `jti` | Unique assertion id; also the Gateway request id for this hop (`X-GateDock-Request-ID`). There is no separate `request_id` claim. |
| `sub` | Principal ID (`usr_…`, `sa_…`, or an app principal). Omitted for anonymous callers and for Gateway discovery assertions. |
| `preferred_username` | Stable username (OIDC). Anonymous: `anonymous`. |
| `email` | Email (OIDC). Omitted when empty, including anonymous callers. |
| `name` | Display name (OIDC). Anonymous: `Anonymous`. |
| `gd_caller_type` | How this request authenticated: `user`, `pat`, `obo`, `service`, `anonymous`, or `gateway` (discovery). |
| `gd_principal_type` | IAM principal kind of `sub`: `user`, `service_account`, or `app`. Anonymous uses `anonymous`. Omitted on discovery assertions. |
| `gd_authenticated` | `true` for a signed-in caller, `false` for anonymous and discovery. |
| `gd_purpose` | Present on Gateway discovery assertions (`discovery`). Omitted on user assertions. |

`gd_caller_type` and `gd_principal_type` answer different questions. `gd_principal_type` is who the principal is in IAM. `gd_caller_type` is how this hop authenticated. They often match (`user`/`user`), and they differ when they should: a personal access token has `gd_caller_type=pat` and `gd_principal_type=user`; a delegated app-to-app call has `gd_caller_type=obo` and `gd_principal_type=user`; a Gateway discovery fetch has `gd_caller_type=gateway` and no principal. Audit and SIEM JSON keep their own `caller_type` field; that schema is separate from the assertion JWT.

Example user assertion payload:

```json
{
  "sub": "usr_01hxyz",
  "preferred_username": "admin",
  "email": "admin@localhost",
  "name": "Administrator",
  "gd_caller_type": "user",
  "gd_principal_type": "user",
  "gd_authenticated": true,
  "iss": "https://gatedock.example",
  "aud": ["php-demo", "http://php-demo:8088"],
  "exp": 1798862952,
  "iat": 1798862892,
  "jti": "d377reqidexample"
}
```

Example anonymous assertion payload (`sub` and empty `email` omitted):

```json
{
  "preferred_username": "anonymous",
  "name": "Anonymous",
  "gd_caller_type": "anonymous",
  "gd_principal_type": "anonymous",
  "gd_authenticated": false,
  "iss": "https://gatedock.example",
  "aud": ["php-demo", "http://php-demo:8088"],
  "exp": 1798862952,
  "iat": 1798862892,
  "jti": "anonreqidexample"
}
```

Legacy PHP identity check:

```php
<?php
$user = $_SERVER['HTTP_X_GATEDOCK_USER'] ?? null;
if (!$user) { http_response_code(401); exit; }
```

## 8. Enforcement split and the IAM API

| Check | Where | Example |
|---|---|---|
| Authentication (session or token valid) | Gateway | Expired PAT → 401 |
| URL-level authorization (`/Routes/...`) | Gateway | `/apps/billing/admin/users` requires a grant matching `/Routes/billing/admin/users`; caller lacks it → 403 |
| Nav visibility | Gateway / Web Console | A Page is hidden unless the user holds `/Routes/<id>/<page path>`. Optional `requiredPermission` is an additional grant. Empty sidebar categories are hidden. Pages of a down Docked App stay visible to users who have access, rendered greyed out and disabled, with a title tooltip saying the app is down (RFC 02 §3) |
| Central audit logging | Gateway | Every request recorded |
| Fine-grained business-object checks | Docked App, via the IAM API | Editing account 800101 requires `/Accounting/800101` or `/Accounting/*` |
| Filtering lists to what the user may see | Docked App, via the IAM API | Account stats only for granted accounts |

- **Simple apps** rely on URL-level `/Routes/...` enforcement with **zero in-app permission code**.
- **Apps needing fine-grained or row-level checks** query GateDock's **IAM API** for the user (and optional path prefix). They can check on each page load, or load the user's grants once and cache them in a local session variable.
- A Docked App may pass `{app-id}` in an IAM API path or prefix. GateDock expands the sentinel from the calling app's identity or token, then matches the resolved path. Org-wide checks such as `/Accounting/800101` omit the sentinel.
- Integrating an existing app means pointing its permission checks at the IAM API instead of its own tables; apps that are simple enough need no rewrite.
- The Gateway can only enforce what App Discovery declares per route. Everything that depends on the data inside a request belongs to the Docked App.

IAM API (sketch):

```
GET  /api/iam/users/{userId}/grants[?prefix=/Accounting]   → effective grants + where each was inherited from
GET  /api/iam/users/{userId}/grants?prefix=/Extensions/{app-id}   → GateDock expands {app-id} from the calling Docked App
POST /api/iam/check   { "userId": …, "path": "/Accounting/800101" }  → { "allowed": true }
POST /api/iam/check   { "userId": …, "path": "/Extensions/{app-id}/1001" }  → GateDock expands {app-id} from the calling Docked App, then checks
```

The IAM API is reachable by signed-in callers and is itself audited. A caller may query only their own identity (`me` or their `userId`) unless they have `/IAM/Directory/Read` (or `/IAM/*` or `/*`). Request paths follow the braces rule in §2: the only allowed brace token is `{app-id}`. URL templates such as `{userId}` in the IAM API route itself are unrelated to permission paths. Core Docked App admin APIs live under `/apps/iam/api/*`, `/apps/inventory/api/*`, and `/apps/audit/api/*` and inherit Gateway `/Routes/<app-id>/*` enforcement. Signed-in users manage their own PATs at `/api/me/tokens`. Creating a PAT for yourself requires `/IAM/Tokens/CreateSelf`. Creating a PAT for another user or an App principal requires `/IAM/Tokens/Create`. Service account tokens require `/IAM/ServiceAccounts/ManageTokens`.

## 9. Central SIEM-ready audit log

Every web and API call through the Gateway writes one structured JSON audit event, easy to stream to Splunk / Elastic / syslog.

| Field | Contents |
|---|---|
| `timestamp` | When |
| `request_id` | Correlation id (also `X-GateDock-Request-ID`) |
| `parent_request_id` | For app-to-app chains (user → VM app → IPAM app) |
| `actor` | `user_id`, `username`, `caller_type` (`user` / `pat` / `obo` / `service`), `token_id` |
| `on_behalf_of` | Originating user for user-initiated app-to-app calls |
| `app_id` | Docked App instance |
| `method`, `path` | What was called |
| `status` | HTTP status |
| `outcome` | `allow` / `deny` / `error` |
| `source_ip` | Client IP |
| `latency_ms` | Duration |
| `audit_note` | App note from `X-GateDock-Audit-Note`, a filled status reason for app responses of 400 or higher, or a Gateway note that starts with a reason code. |
| `client_ip` | Client address (also `source_ip`); `auth_type` mirrors `caller_type` |
| `channel` | How the request reached the Gateway: `web`, `api`, `app`, `mcp`, or `system` |
| `console` | Best-effort Web Console id for web-channel events, `direct` when unmatched, or empty for other channels |

- **Metadata only — no raw request/response bodies**, which can hold passwords or PII. The optional `X-GateDock-Audit-Note` gives rich context without that risk.
- **IAM and auth control-plane events** share the same stream (`event_type=iam` / `event_type=auth` for login, failed login, logout, grants, tokens, Docked App registration).
- Stored in SQLite (quiet default), with optional JSON lines to a file (`GATEDOCK_AUDIT_FILE`) and/or stdout (`GATEDOCK_AUDIT_STDOUT`) for Alloy/SIEM shipping. See `docs/audit-sinks.md`.
- `request_id` is forwarded to Docked Apps as `X-GateDock-Request-ID` and `X-Request-Id`.

The audit field `app_id` records which Docked App instance handled the request. It is request metadata, separate from grant storage. User-initiated app-to-app events also record the calling Docked App and `on_behalf_of`.

## 10. v0.2 / v0.3 / v0.4 / v0.5 roadmap (deferred past v0.1)

- Gateway↔App mTLS.
- Unified MCP front door (`/mcp`) — same RBAC and audit log for AI agents (RFC 02 §11).
- Exact OBO token-mint wire format (lifetime, audience binding, exchange endpoint) can be specified in implementation docs; the Trust Model and §6 already lock the authorization rule: user-initiated calls stay inside the user's permissions.
