# Personal access tokens

Signed-in users manage their own personal access tokens from **Account Settings** in the Web Console user menu. The Gateway stores tokens hashed and shows the raw value once at creation. Token values are never written to logs or audit notes.

## Account Settings

Account Settings shows the signed-in user's avatar (initials) and name. The name is read-only.

The **Personal access tokens** section lists that user's tokens, including revoked ones. Users can always revoke or delete their own tokens. The create button appears only when the user holds `/IAM/Tokens/CreateSelf` (or `/IAM/*` or `/*`).

Create takes a name and a description. The name cannot be changed later. There is no rename API. Scopes are limited to the user's own effective permissions.

## Revoke and delete

- **Revoke** marks the token unusable and keeps the row, including `revoked_at`. Audit action: `token.revoke`.
- **Delete** removes the token row. A deleted token cannot be listed or restored. Audit action: `token.delete`.

IAM Admin **All tokens** can revoke with `/IAM/Tokens/Revoke`. It never creates tokens.

## Permissions

| Path | Allows |
|---|---|
| `/IAM/Tokens/CreateSelf` | Create a personal access token for yourself |
| `/IAM/Tokens/Create` | Create a token for another user or an App principal |
| `/IAM/ServiceAccounts/ManageTokens` | Create tokens for a service account |
| `/IAM/Tokens/Read` | List all tokens |
| `/IAM/Tokens/Revoke` | Revoke a token |

`/IAM/*` and `/*` cover every verb. `/IAM/Tokens/CreateSelf` is not granted by default. An operator can grant `/IAM/Tokens/CreateSelf` to the built-in Authenticated role if every signed-in user should mint personal access tokens.

Denied token writes emit `iam.denied`.

## IAM Admin

- Service Account and App principal edit dialogs have a **Tokens** section to list, create, and revoke tokens for that principal.
- **All tokens** is a read-only list across owners, with revoke when the caller holds `/IAM/Tokens/Revoke`.
