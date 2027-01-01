# Tokens

GateDock stores tokens hashed and shows the raw value once at creation. Token values are never written to logs or audit notes.

## Personal access tokens

Signed-in users manage their own personal access tokens from **Account Settings** in the Web Console user menu.

Account Settings shows the signed-in user's avatar (initials) and name. The name is read-only.

The **Personal access tokens** section lists that user's tokens, including revoked ones. Users can always revoke or delete their own tokens. An active token shows icon buttons for **Edit scopes**, **Revoke token**, and **Delete token**. A revoked or expired token shows only **Delete token**. The create control is a small Plus icon button at the right end of the section header. It appears only when the user holds `/IAM/Tokens/CreateSelf` (or `/IAM/*` or `/*`).

Create takes a name, a description, and an expiry. The name cannot be changed later. There is no rename API. Scopes are optional and limited to the user's own effective permissions. An unscoped personal access token uses the owner's current grants. A scoped token is the intersection of those grants and the token scopes, evaluated at request time.

`PATCH /api/me/tokens/{id}` updates a personal access token's scopes in place. The token value does not change. The body is `{ "scopes": [{ "path": "..." }] }`. An empty `scopes` array makes the token unscoped. The Gateway rejects a newly added scope the caller's live grants do not cover with HTTP 403. An already-present scope that the owner no longer covers can stay on the token; the request-time cap still gives that scope no effect. `GET /api/me/tokens` returns each scope as `{ "path", "covered" }`, where `covered` is whether the owner's live grants currently cover that path. Revoked or expired tokens cannot change scopes. Another user's token returns HTTP 404. The Gateway records `scopes_updated_at` and writes a `token.scopes_update` audit event with the old and new scopes. There is no scope history. Service account and app tokens stay inherit-only and are not editable.

After create, Account Settings shows the raw token once in a highlighted panel. The value is in a monospace read-only field with a **Copy token** button. The panel says: "Copy this token now. You won't be able to see it again."

Account Settings and the principal Tokens sections use the same `TokenCreate` component and the same `TokenList` cards. `TokenList` renders the section heading and, when create is allowed, a Plus icon button with the accessible name and tooltip **Create token**. `TokenCreate` includes the form, the **Expires in** select, and the shown-once result panel. The `kind` prop is the only difference: a user PAT shows the scopes selector, and a service account or app token shows "This token always has the same permissions as this service account." or "This token always has the same permissions as this app." The create form puts **Name** and **Description** on one row, with Name at 30% width and Description at 70%, each with a small bold label above its input, and stacks those fields on narrow screens. The create form's **Expires in** select offers 1 day, 7 days, 30 days, 365 days, Never, and Custom…. The default is 30 days. Custom… asks for **Custom expiry days** of at least 1. Never stores a NULL `expires_at`. Token lists show **Never expires** for those tokens. Account Settings opens the shared Manage grants dialog in scopes mode to pick personal access token scopes. The Add dropdown offers only permissions covered by the signed-in user's live effective grants, with wildcards honored.

Account Settings, the principal Tokens sections, and All tokens list tokens with the shared `TokenList` of compact two-row cards. The first row shows the name, description, prefix, status, and actions. The second row shows relative times such as **Created just now · Never expires · Never used**. Hover a relative time to see the exact local timestamp. An active card shows a Ban icon button labeled **Revoke token** and a red Trash2 icon button labeled **Delete token**. Delete asks "Delete this token? It cannot be recovered." and removes the token in one step, including an active token. Revoke asks for confirmation first: title "Revoke token?", body "<token name> stops working immediately. This can't be undone.", with Revoke and Cancel. Revoke keeps the row visible. After revoke, **Revoke token** is hidden and **Delete token** remains. Account Settings and principal Tokens cards do not show the principal. All tokens passes `showPrincipal` so those cards also show the principal type and name. User PAT cards pass `scopes` and show the selected scope paths as small monospace chips below the dates. The chips wrap. A scope the owner no longer covers uses a red chip with the tooltip "You no longer have this permission, so this scope has no effect." An active user PAT card shows a Pencil icon button labeled **Edit scopes**, which opens the same Manage grants dialog in scopes mode. Revoked or expired tokens do not show Edit scopes. In that dialog the same uncovered scope is a red row with that note. The user can remove it, and it is not offered again in the Add dropdown. After a scope change the card shows **Scopes changed** and a relative time. Service account and app cards do not show scopes and cannot edit them.

## Expiry

`POST /api/me/tokens` and `POST /apps/iam/api/tokens` accept `expires_in_days`. Omit the field or pass `null` to create a token that never expires. A positive integer sets that many days from creation. Zero or a negative value is rejected with HTTP 400. There is no maximum lifetime cap.

The Gateway stores a NULL `expires_at` for never-expiring tokens and treats NULL as never expiring. `token.create` audit detail records `expires_at` as the timestamp or `never`.

## Service account and app tokens

IAM Admin **Service Account** and **App** principal edit dialogs have a **Tokens** section to list, create, revoke, and delete tokens for that principal. Those cards do not repeat the principal name.

These tokens have no per-token scopes. They always carry exactly the principal's current effective permissions. The Gateway evaluates those grants live through the PolicySnapshot at request time, so adding or removing a grant takes effect immediately without reissuing the token.

Creating a service account or app token with a non-empty `scopes` field is rejected with HTTP 400. Empty or omitted `scopes` is accepted. Existing rows that still store `scopes_json` are treated as inherit: stored scopes are ignored.

The create form does not offer a scope picker. Helper text states that the token always has the same permissions as the service account or app. The same **Expires in** select is used here, including Never. After create, the same shown-once panel and **Copy token** button appear in the principal Tokens section.

## Revoke and delete

- **Revoke** marks the token unusable and keeps the row, including `revoked_at`. Audit action: `token.revoke`. The audit detail stores the token id, name, prefix, owner, and actor.
- **Delete** removes the token row. An active token can be deleted directly, without revoking it first. A deleted token cannot be listed or restored. Audit action: `token.delete`. The audit detail stores the token id, name, prefix, owner, and actor, so the trail remains after the row is gone. Personal access tokens can be deleted by their owner. IAM Admin revoke and delete on All tokens and on service account or app tokens use `/IAM/Tokens/Revoke`.

The Gateway records `last_used_at` when a token authenticates, at most about once a minute per token.

IAM Admin **All tokens** lists the same two-row cards, with the principal type and name on the first row. A **Principal type** select and a search box filter by principal name or token prefix. Filtering runs in the browser after the full list loads. The page never creates tokens.

## Permissions

| Path | Allows |
|---|---|
| `/IAM/Tokens/CreateSelf` | Create a personal access token for yourself |
| `/IAM/Tokens/Create` | Create a token for another user or an App principal |
| `/IAM/ServiceAccounts/ManageTokens` | Create tokens for a service account |
| `/IAM/Tokens/Read` | List all tokens |
| `/IAM/Tokens/Revoke` | Revoke a token, and delete a token, in IAM Admin All tokens and in service account or app Tokens |
| `/IAM/Users/Tokens/View` | List another user's personal access tokens in the user edit dialog |
| `/IAM/Users/Tokens/Revoke` | Revoke another user's personal access token |
| `/IAM/Users/Tokens/EditScopes` | Change another user's personal access token scopes, within that user's live grants |
| `/IAM/Users/Tokens/Delete` | Delete another user's personal access token |

`/IAM/*` and `/*` cover every verb. `/IAM/Tokens/CreateSelf` is not granted by default. An operator can grant `/IAM/Tokens/CreateSelf` to the built-in Authenticated role if every signed-in user should mint personal access tokens.

Denied token writes emit `iam.denied`.

## IAM Admin

- Service Account and App principal edit dialogs have a **Tokens** section to list, create, revoke, and delete tokens for that principal.
- The user edit dialog shows that user's personal access tokens when the caller holds `/IAM/Users/Tokens/View`. The section uses the same token cards and does not create tokens. Revoke, Edit scopes, and Delete each require `/IAM/Users/Tokens/Revoke`, `/IAM/Users/Tokens/EditScopes`, or `/IAM/Users/Tokens/Delete`. The APIs are `GET /apps/iam/api/users/{id}/tokens`, `POST .../tokens/{tokenId}/revoke`, `PATCH .../tokens/{tokenId}`, and `DELETE .../tokens/{tokenId}`. A caller without View gets HTTP 403. These routes return HTTP 404 for a service account or app id, and for a token that is not that user's personal access token. Admin scope edits use the token owner's live grants, with the same covered and uncovered rules as the owner's own edits. Each admin action is audited with the actor and the target user.
- **All tokens** lists every token as a card, with principal type and name, and can revoke or delete when the caller holds `/IAM/Tokens/Revoke`.
