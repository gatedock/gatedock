# OpenID Connect (OIDC)

GateDock terminates OIDC at the Gateway (`coreos/go-oidc` + `golang.org/x/oauth2`). Docked Apps never see IdP tokens; after the callback, GateDock creates the same opaque DB-backed session cookie used by local and SAML login.

## Endpoints

| Path | Purpose |
|---|---|
| `GET /auth/oidc/login` | Start authorization-code login (PKCE + `state` + `nonce`) |
| `GET /auth/oidc/callback` | OAuth redirect URI (code exchange, ID token verify, session) |

Prefer `/auth/oidc/callback` as `redirect_url`.

## Flow

1. Browser hits `/auth/oidc/login`.
2. GateDock discovers the OP from `oidc.issuer`, generates PKCE (`S256`), `state`, and `nonce`, stores that handshake in the database, and redirects to the authorization endpoint. The `return` query path is carried inside an HMAC-signed `state` blob.
3. After consent, the OP redirects to `oidc.redirect_url` with `code` + `state`.
4. GateDock verifies `state`, exchanges the code (with PKCE verifier), verifies the ID token (issuer, audience, signature, `nonce`), maps claims, provisions/syncs the user, and sets the session cookie.
5. Browser is redirected to the validated `return` path, or `/` when none was supplied.

## Configuration

See [`config.example.yaml`](../config.example.yaml). Required when `oidc.enabled: true`:

- `issuer` — OP issuer URL (OIDC Discovery)
- `client_id`
- `redirect_url` — must match the URI registered at the OP (default path `/auth/oidc/callback`)
- `client_secret` — optional for public clients; prefer `GATEDOCK_OIDC_CLIENT_SECRET_FILE` in production

Claim mapping defaults:

| Claim | Default |
|---|---|
| user id (account link) | `sub` |
| email | `email` |
| display name | `name` |
| groups | `groups` |
| affiliation | `affiliation` (also fed into group mapping) |

Account linking uses `oidc:<issuer-host>:<user_id>`. If the configured `user_id` claim is missing, login fails (`deny_reason=missing_user_id`) and does not create a throwaway user.

Username is taken from `email`, then `preferred_username`, then the `user_id` value. `group_mapping` remaps IdP values to GateDock group names. Unmapped values become group names as-is. On each login GateDock syncs membership in **IdP-mapped** groups only; direct admin grants stay.

First login auto-provisions the user (`is_local=false`) via the same provisioner as SAML. Existing local usernames are never taken over by SSO.

Env overrides: `GATEDOCK_OIDC_ENABLED`, `GATEDOCK_OIDC_ISSUER`, `GATEDOCK_OIDC_CLIENT_ID`, `GATEDOCK_OIDC_REDIRECT_URL`, `GATEDOCK_OIDC_CLIENT_SECRET` / `_FILE`, `GATEDOCK_OIDC_CLAIM_USER_ID`, `GATEDOCK_OIDC_CLAIM_EMAIL`, `GATEDOCK_OIDC_CLAIM_NAME`, `GATEDOCK_OIDC_CLAIM_GROUPS`, `GATEDOCK_OIDC_CLAIM_AFFILIATION`.

## Shibboleth OIDC (OP plugin)

Campus Shibboleth IdPs can expose OIDC via the [Shibboleth IdP OIDC OP plugin](https://shibboleth.atlassian.net/wiki/spaces/IDPPLUGINS/pages/2911698960/OIDCOp). Register GateDock as a confidential client:

1. Set `oidc.issuer` to the OP issuer (often the IdP base URL or a dedicated OIDC issuer published by the plugin).
2. Register redirect URI `https://<gatedock-host>/auth/oidc/callback`.
3. Prefer linking on a stable claim (`sub` when the OP issues a pairwise/persistent subject, or map `claims.user_id` to ePPN / `eduPersonPrincipalName` if that is what the IdP releases over OIDC).
4. Request scopes / claims for email, display name, groups (`isMemberOf` or campus equivalent), and affiliation (confirm the OIDC claim names with your IdM team; some campuses release a SAML affiliation attribute other than `eduPersonAffiliation`).

Example sketch (claim names depend on the OP configuration):

```yaml
oidc:
  enabled: true
  issuer: "https://oidc.example.edu"
  client_id: gatedock
  redirect_url: "https://gatedock.example.edu/auth/oidc/callback"
  claims:
    user_id: sub   # or eduPersonPrincipalName if that is the stable claim
    email: email
    name: name
    groups: groups
    affiliation: affiliation
```

For campus SAML attribute names (ePPN, `isMemberOf`, and any affiliation attribute that is not `eduPersonAffiliation`), see [`docs/saml.md`](saml.md). Confirm the OIDC claim equivalents with your IdM team before going live.

## Local development notes

For manual testing against a real OP, run [Dex](https://dexidp.io/) or Keycloak locally and point `oidc.issuer` / `client_id` / `client_secret` / `redirect_url` at it. Do **not** add those services to the default `docker-compose.yml`; keep the default stack light. Unit tests use an in-process fake OP (`httptest`) with signed JWTs / JWKS.

## Running the binary against a dev IdP (no compose)

Verified Dec 24, 2026: an OIDC login with the `staff` test account succeeded against a local dev Shibboleth IdP v5 (with the OIDC OP plugin) at `https://idp.23f.dev`, with the GateDock binary run directly from environment variables.

The dev IdP setup itself lives outside this repo, in a separate devops repo.

```bash
# Load OIDC_ISSUER, OIDC_CLIENT_ID, OIDC_CLIENT_SECRET from the dev IdP's
# local, gitignored dev-credentials.txt. Never commit or paste these values.
export OIDC_ISSUER=https://idp.23f.dev/idp

GATEDOCK_DEV=true \
GATEDOCK_LISTEN=:8080 \
GATEDOCK_PUBLIC_URL=http://localhost:8080 \
GATEDOCK_DB=/tmp/gatedock-oidc-test.db \
GATEDOCK_OIDC_ENABLED=true \
GATEDOCK_OIDC_ISSUER="$OIDC_ISSUER" \
GATEDOCK_OIDC_CLIENT_ID="$OIDC_CLIENT_ID" \
GATEDOCK_OIDC_CLIENT_SECRET="$OIDC_CLIENT_SECRET" \
GATEDOCK_OIDC_REDIRECT_URL=http://localhost:8080/auth/oidc/callback \
SSL_CERT_FILE=/tmp/dev-root-ca.crt \
/tmp/gatedock-oidc-test
```

Then open <http://localhost:8080/auth/oidc/login>.

Notes:

- **Issuer:** on the Shibboleth OIDC OP plugin the issuer path is `/idp`; discovery is at `/idp/.well-known/openid-configuration`.
- **Dev CA:** `SSL_CERT_FILE` is read by Go's TLS stack, not by GateDock. Point it at the dev IdP's CA certificate so the Gateway's back-channel calls trust the IdP. It replaces the system trust roots for that process, so use it for development only. Alternatively, trust the dev CA in the macOS Keychain.
- **`localhost`, not `127.0.0.1`:** the browser, the session cookie, and the redirect URL must all use the same host.
- **Redirect URL:** `GATEDOCK_OIDC_REDIRECT_URL` must exactly match the redirect URI registered for the client at the IdP.
- **Dev mode:** `GATEDOCK_DEV=true` creates a local `admin` / `admin` user and enables local auth. Never use it in production.

## Coexistence

Local auth, OIDC, and SAML can be enabled together. The login page shows SSO buttons when SAML/OIDC are enabled, and the local form only when `local_auth` is true.

## Logout

Sign-out clears the GateDock session cookie only (local logout). GateDock does **not** perform OIDC RP-initiated logout or IdP single logout; SLO is not planned (see closed [#32](https://github.com/gatedock/gatedock/issues/32)). After logout the Console lands on `/logged-out`, which explains that the organization's IdP session may still be active and links back to `/login`.

## Audit

Successful logins emit `auth.login` with `method=oidc`. Failures emit `auth.login.failed` with `method=oidc` and a `deny_reason` when applicable (`missing_user_id`, `invalid_state`, `invalid_nonce`, `token_exchange`, …). Logout emits `auth.logout` for the local session end.
