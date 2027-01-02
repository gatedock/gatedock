# IAM access levels

IAM Admin used to be all-or-nothing: a grant matching `/Routes/iam/*` opened the Core Docked App and every IAM write. Access is now verb-level. `/IAM/*` and `/*` still grant every IAM action. Wildcards work the same way as other permission paths, so `/IAM/Users/*` covers every Users verb.

Opening IAM Admin still requires a `/Routes/iam` grant that covers the Page and API URLs (`/Routes/iam/*` covers every IAM Admin route). The Gateway then checks the `/IAM/...` permission for each API call. The IAM Admin UI hides or disables actions the signed-in user cannot take; that is only a convenience.

## Permissions

### Directory

| Path | Allows |
|---|---|
| `/IAM/Directory/Read` | View users, groups, roles, and service accounts |

### Users

| Path | Allows |
|---|---|
| `/IAM/Users/Create` | Create a local user |
| `/IAM/Users/Edit` | Change name, email, and attributes |
| `/IAM/Users/Disable` | Enable or disable a user (`enabled` flag) |
| `/IAM/Users/Delete` | Delete a user |
| `/IAM/Users/ModifyGroups` | Add or remove a user's group memberships |
| `/IAM/Users/ModifyRoles` | Assign or unassign a user's roles |
| `/IAM/Users/ResetPassword` | Reset a password on a local account only |
| `/IAM/Users/Tokens/View` | List another user's personal access tokens |
| `/IAM/Users/Tokens/Revoke` | Revoke another user's personal access token |
| `/IAM/Users/Tokens/EditScopes` | Change another user's personal access token scopes |
| `/IAM/Users/Tokens/Delete` | Delete another user's personal access token |

### Groups

| Path | Allows |
|---|---|
| `/IAM/Groups/Create` | Create a group |
| `/IAM/Groups/Edit` | Change group name and description |
| `/IAM/Groups/Delete` | Delete a group |
| `/IAM/Groups/ModifyMembers` | Add or remove members of any group |
| `/IAM/Groups/<id>/ModifyMembers` | Add or remove members of one group (group owners) |
| `/IAM/Groups/ModifyRoles` | Assign or unassign a group's roles |

### Roles

| Path | Allows |
|---|---|
| `/IAM/Roles/Create` | Create a custom role |
| `/IAM/Roles/Edit` | Change a custom role's name, label, and description |
| `/IAM/Roles/Delete` | Delete a custom role |
| `/IAM/Roles/ModifyMembers` | Assign or unassign a role, including role inheritance |

### Grants

| Path | Allows |
|---|---|
| `/IAM/Grants/<path>` | Grant or revoke permissions under `<path>`. Example: `/IAM/Grants/Accounting/*` covers `/Accounting` and everything below it. `/IAM/Grants/*` covers every grant path. |

### Service accounts and tokens

| Path | Allows |
|---|---|
| `/IAM/ServiceAccounts/Create` | Create a service account |
| `/IAM/ServiceAccounts/Edit` | Change a service account's name, description, and enabled flag |
| `/IAM/ServiceAccounts/Delete` | Delete a service account |
| `/IAM/ServiceAccounts/ManageTokens` | Create tokens for a service account |
| `/IAM/Tokens/Read` | Read-only list of all tokens |
| `/IAM/Tokens/Revoke` | Revoke a token, and delete a token |
| `/IAM/Tokens/CreateSelf` | Create a personal access token for yourself |
| `/IAM/Tokens/Create` | Create a token for another user or an App principal |

`/IAM/*` and `/*` cover every token verb. `/IAM/Tokens/CreateSelf` is **not** granted by default. An operator can grant it to the built-in Authenticated role so every signed-in user can mint a personal access token. Signed-in users can always list, revoke, and delete their own tokens at `/api/me/tokens`, even without CreateSelf. Creating a token for another user or an App principal requires `/IAM/Tokens/Create`. Service account tokens stay under `/IAM/ServiceAccounts/ManageTokens`.

A token name is set at creation and cannot be renamed. Personal access token scopes cannot exceed the owner user's effective permissions. The Gateway rejects a wider scope at create time and still intersects scopes with owner grants at request time. Service account and app tokens have no scopes: they always use the principal's current effective permissions, evaluated live at request time. Creating those tokens with a non-empty `scopes` field is rejected with HTTP 400.

### System

| Path | Allows |
|---|---|
| `/IAM/SigningKeys/Manage` | View and rotate Gateway assertion signing keys |
| `/IAM/Audit/Read` | Read the Audit Log Viewer API |
| `/Gateway/Metadata/Read` | Scan every enabled Docked App's metadata, including `provides`, `requires`, and capability metadata |

These paths appear in the IAM Admin permission picker with the other built-in leaves. The picker also offers `/IAM/Grants/<path>` for each catalog path and `/IAM/Groups/<id>/ModifyMembers` for each group.

## Global Administrator

GateDock seeds a built-in, immutable system role `system:global-admin` (label **Global Administrator**, id `rol_system_global_admin`) that holds `/*`.

- The role cannot be renamed, deleted, or have its grants edited.
- It can be assigned to users, groups, and service accounts.
- No role may inherit Global Administrator, and Global Administrator cannot inherit another role.
- Anonymous and Authenticated stay computed and unassignable.

## App Administrator

GateDock seeds a built-in, immutable system role `system:app-admin` (label **App Administrator**, id `rol_system_app_admin`) with this grant set:

- `/Routes/inventory/*`
- `/Routes/iam/*`
- `/IAM/Directory/Read`
- `/IAM/Grants/Routes/*`
- `/IAM/Groups/Create`
- `/IAM/Groups/ModifyMembers`
- `/IAM/Groups/ModifyRoles`
- `/IAM/Users/ModifyGroups`
- `/IAM/Users/ModifyRoles`

The holder can dock and manage apps, open IAM Admin, pick users and groups, create groups, attach Docked App roles, and grant `/Routes/...` paths. `CanDelegate` and `CanHandOutPrincipal` still block `/IAM/*`, Global Administrator, and any grant the role cannot hand out. The role cannot be renamed, deleted, or have its grants edited. It can be assigned to users, groups, and service accounts. No role may inherit it, and it cannot inherit another role.

The bootstrap administrator is assigned Global Administrator. New installs no longer create a mutable custom role named `GateDock_Admin`. Existing databases keep any leftover `GateDock_Admin` custom role; startup assigns Global Administrator to the configured bootstrap username so that account keeps full access.

## Guardrails

The Gateway enforces these on every IAM write:

1. **No escalation.** ModifyRoles, ModifyMembers, and Grants can only hand out permissions the actor already holds, or permissions under the actor's `/IAM/Grants/<path>` scope.
2. **No self Disable or Delete.** Disable and Delete refuse to act on the signed-in user.
3. **Last Global Administrator.** GateDock never removes, disables, or deletes the last active Global Administrator. That includes unassigning the role, removing the principal from a group that is the only remaining path to the role, and deleting such a group.
4. **Denied writes are audited.** A denied IAM write emits an `iam.denied` audit event with outcome `deny`. The Gateway is the single audit writer.

## Related docs

- [Auth and IAM RFC](specs/01-auth-iam.md)
- [Personal access tokens](tokens.md)
- [Group and role names](iam-names.md)
- [Audit log](audit.md)
