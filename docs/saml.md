# SAML 2.0 Service Provider

GateDock terminates SAML 2.0 at the Gateway (crewjam/saml). Docked Apps never see IdP assertions; after ACS, GateDock creates the same opaque DB-backed session cookie used by local and OIDC login.

## Endpoints

| Path | Purpose |
|---|---|
| `GET /auth/saml/metadata` | SP metadata (`EntityDescriptor` / `SPSSODescriptor`) |
| `POST /auth/saml/acs` | Assertion Consumer Service (HTTP-POST binding). On success the browser is sent to the HMAC-validated `RelayState` return path, or `/`. |
| `GET /auth/saml/login` | SP-initiated login (redirect/POST to IdP). Optional `return` is signed into `RelayState`. |

ACS and metadata paths follow `saml.acs_url` and `saml.sp_metadata_url` (defaults above). Pending SAML request IDs are stored in the database so any Gateway replica can finish ACS.

## Configuration

See [`config.example.yaml`](../config.example.yaml). Required when `saml.enabled: true`:

- IdP metadata: `metadata_file` **or** `metadata_url` (file wins if both set)
- `entity_id`, `acs_url`
- `cert_file` / `key_file` (PEM paths; also `GATEDOCK_SAML_CERT_FILE` / `GATEDOCK_SAML_KEY_FILE`)

Attribute mapping defaults target Shibboleth / eduPerson:

| Claim | Default attribute |
|---|---|
| user id (account link) | `eduPersonPrincipalName` (also matches OID `urn:oid:1.3.6.1.4.1.5923.1.1.1.6`) |
| username | `eduPersonPrincipalName` |
| email | `mail` |
| display name | `displayName` |
| groups | `isMemberOf` |
| affiliation | `eduPersonAffiliation` (also fed into group mapping) |

Account linking uses `saml:<user_id>` when that attribute is present. If it is missing, GateDock falls back to NameID only when the NameID format is persistent, unspecified, or otherwise non-transient. A transient NameID with no `user_id` attribute fails login (`deny_reason=missing_user_id`) and does not create a throwaway user.

`group_mapping` remaps IdP values to GateDock group names. Unmapped values become group names as-is. On each login GateDock syncs membership in **IdP-mapped** groups only; direct admin grants stay.

First login auto-provisions the user (`is_local=false`). Existing local usernames are never taken over by SSO.

## Shibboleth registration notes

1. Generate an SP signing (and encryption) certificate; point `cert_file` / `key_file` at the PEM files.
2. Start GateDock with SAML enabled and download SP metadata from `/auth/saml/metadata`.
3. Register the SP with the IdP (InCommon / campus Shibboleth): Entity ID = `saml.entity_id`, ACS = `saml.acs_url` (HTTP-POST).
4. Release attributes: at least `eduPersonPrincipalName` (or your configured `user_id` / username attribute), plus `mail`, `displayName`, `isMemberOf`, and/or `eduPersonAffiliation` as needed.
5. Set `group_mapping` for affiliations such as `employee` → GateDock `Employee`, and for `isMemberOf` DNs if you want short group names.
6. Prefer `https` `public_url` with `cookie_secure: true` in production so the SAML request-tracking cookie can use `SameSite=None` on the ACS POST.

### Shibboleth example

Keep the generic defaults unless your IdM team asks otherwise. For a university Shibboleth IdP, you may need to override affiliation, groups, and IdP metadata:

```yaml
saml:
  enabled: true
  metadata_url: "https://idp.example.edu/idp/shibboleth"      # prod; test: https://idp-test.example.edu/idp/shibboleth
  attributes:
    user_id: eduPersonPrincipalName   # OID urn:oid:1.3.6.1.4.1.5923.1.1.1.6
    username: eduPersonPrincipalName
    affiliation: eduPersonAffiliation # override if the IdP releases a different affiliation attribute
    groups: isMemberOf                # request explicitly if it is not in the IdP’s default release
```

Some IdPs use a transient NameID by default. Linking on `eduPersonPrincipalName` (`user_id`) avoids creating a new GateDock user on every login. Ask your IdM team to release ePPN, `mail`, `displayName`, the affiliation attribute you mapped, and `isMemberOf`.

## Logout

Sign-out clears the GateDock session cookie only (local logout). GateDock does **not** send a SAML LogoutRequest or handle IdP-initiated SLO; SLO is not planned (see closed [#32](https://github.com/gatedock/gatedock/issues/32)). After logout the Console lands on `/logged-out`, which explains that the organization's IdP session may still be active and links back to `/login`.

## Coexistence

Local auth, OIDC, and SAML can be enabled together. The login page shows SSO buttons when SAML/OIDC are enabled, and the local form only when `local_auth` is true. OIDC setup is documented in [`docs/oidc.md`](oidc.md).
