# Assertion signing keys

The Gateway signs every `X-GateDock-Assertion` with an Ed25519 key and publishes public keys at `/.well-known/jwks.json`. Assertions live about 60 seconds. Docked Apps choose the verification key by `kid`. Claim names are listed in [RFC 01 §7](specs/01-auth-iam.md): JWT/OIDC names where one fits (`sub`, `preferred_username`, `email`, `name`, `iss`, `aud`, `exp`, `iat`, `jti`), and `gd_`-prefixed names for GateDock-specific claims (`gd_caller_type`, `gd_principal_type`, `gd_authenticated`, `gd_purpose`).

## JWKS

`/.well-known/jwks.json` can publish up to three keys, each with its own `kid`:

| Role | When it appears | Used to sign |
|---|---|---|
| current | always | yes |
| next | during the pre-publish window before a scheduled switch | no |
| previous | for a short grace period after a scheduled switch | no |

Apps must look up the JWT `kid` in the cached JWKS. If the `kid` is unknown, refetch the JWKS once and retry. Pinning a single public key is safe only when that key never rotates.

A future JOSE profile can add a post-quantum ML-DSA key alongside Ed25519 in this same multi-key JWKS once library support matures. Apps that select keys by `kid` and `alg` will keep working.

## Scheduled rotation

When the Gateway generates keys itself, it rotates them automatically:

| Setting | Default | Env |
|---|---|---|
| Rotate every | 90 days | `GATEDOCK_ASSERTION_ROTATE_EVERY` / `assertion_rotate_every` |
| Pre-publish next key | 24 hours before the switch | `GATEDOCK_ASSERTION_PREPUBLISH` / `assertion_prepublish` |
| Keep previous key | 5 minutes after the switch | `GATEDOCK_ASSERTION_GRACE` / `assertion_grace` |

The pre-publish window is longer than a typical app JWKS cache so verifiers already have the next key when the Gateway starts signing with it. The previous key stays published for a few minutes because in-flight assertions expire in about 60 seconds.

Every Gateway replica reads and writes the same key set in `gateway_meta` (`assertion_keyset`). Updates use compare-and-swap so two pods cannot both rotate. Pods pick up changes by polling on the existing `policy_poll` interval. No Redis or other coordinator is required.

## Emergency rotation

IAM Admin includes a **Signing keys** tab. **Rotate signing key now** asks for confirmation, generates a new current key, and drops the old key immediately. The same action is `POST /apps/iam/api/assertion-keys/rotate`. Apps fail closed until they refetch the JWKS on the next unknown `kid`.

Scheduled pre-publish, switch, retire, and emergency rotation each write an audit event (`assertion.prepublish`, `assertion.rotate`, `assertion.retire`).

## Key storage

Prefer a mounted secret file.

| Variable | Meaning |
|---|---|
| `GATEDOCK_ASSERTION_KEY` / `GATEDOCK_ASSERTION_KEY_FILE` | Operator-managed Ed25519 private key (PEM or base64). Pins that key and **disables automatic rotation**. Replicas must mount the same secret. |
| `GATEDOCK_KEY_ENCRYPTION_KEY` / `GATEDOCK_KEY_ENCRYPTION_KEY_FILE` | Key-encryption key for assertion keys stored in the database. Accepts 32 raw bytes, base64, hex, or a passphrase (SHA-256). |

When no operator key is set, GateDock generates keys and stores them in the database so restarts and additional pods reuse the same set. Set a key-encryption key so a database dump alone cannot forge assertions. Without a KEK, GateDock logs a startup warning and stores the keys unencrypted.

OIDC `state` and SAML RelayState use a separate HMAC key stored beside the assertion key set, so scheduled signing-key rotation does not invalidate in-flight logins.

## App handling

1. Fetch `/.well-known/jwks.json` and cache it.
2. Verify the assertion with the JWK whose `kid` matches the token header.
3. On an unknown `kid`, refetch the JWKS and retry once.
4. After an emergency rotation, verification fails until that refetch succeeds.
