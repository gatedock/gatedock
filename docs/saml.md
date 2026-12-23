# SAML 2.0 Service Provider

GateDock terminates SAML 2.0 at the Gateway (crewjam/saml). Docked Apps never see IdP assertions; after ACS, GateDock creates the same opaque DB-backed session cookie used by local and OIDC login.

## Endpoints

| Path | Purpose |
|---|---|
| `GET /auth/saml/metadata` | SP metadata (`EntityDescriptor` / `SPSSODescriptor`) |
| `POST /auth/saml/acs` | Assertion Consumer Service (HTTP-POST binding) |
| `GET /auth/saml/login` | SP-initiated login (redirect/POST to IdP) |

ACS and metadata paths follow `saml.acs_url` and `saml.sp_metadata_url` (defaults above).

## Configuration

See [`config.example.yaml`](../config.example.yaml). Required when `saml.enabled: true`:

- IdP metadata: `metadata_file` **or** `metadata_url` (file wins if both set)
- `entity_id`, `acs_url`
- `cert_file` / `key_file` (PEM paths; also `GATEDOCK_SAML_CERT_FILE` / `GATEDOCK_SAML_KEY_FILE`)

Attribute mapping defaults target Shibboleth / eduPerson:

| Claim | Default attribute |
|---|---|
| username | `eduPersonPrincipalName` |
| email | `mail` |
| display name | `displayName` |
| groups | `isMemberOf` |
| affiliation | `eduPersonAffiliation` (also fed into group mapping) |

`group_mapping` remaps IdP values to GateDock group names. Unmapped values become group names as-is. On each login GateDock syncs membership in **IdP-mapped** groups only; direct admin grants stay.

First login auto-provisions the user (`is_local=false`, subject stored as `saml:<NameID>`). Existing local usernames are never taken over by SSO.

## Shibboleth / Temple registration notes

1. Generate an SP signing (and encryption) certificate; point `cert_file` / `key_file` at the PEM files.
2. Start GateDock with SAML enabled and download SP metadata from `/auth/saml/metadata`.
3. Register the SP with the IdP (InCommon / campus Shibboleth): Entity ID = `saml.entity_id`, ACS = `saml.acs_url` (HTTP-POST).
4. Release attributes: at least `eduPersonPrincipalName` (or your configured username attribute), plus `mail`, `displayName`, `isMemberOf`, and/or `eduPersonAffiliation` as needed.
5. Set `group_mapping` for affiliations such as `employee` → GateDock `Employee`, and for `isMemberOf` DNs if you want short group names.
6. Prefer `https` `public_url` with `cookie_secure: true` in production so the SAML request-tracking cookie can use `SameSite=None` on the ACS POST.

## Coexistence

Local auth, OIDC, and SAML can be enabled together. The login page shows SSO buttons when SAML/OIDC are enabled, and the local form only when `local_auth` is true.
