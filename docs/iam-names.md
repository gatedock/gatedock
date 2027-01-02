# Group and role names

GateDock stores IAM grants and memberships on Stripe-style principal IDs. Group **names** are labels for people and for IdP sync (`isMemberOf` and mapped OIDC/SAML group claims). Role **labels** use the same free-text rules. Custom role **names** are machine slugs.

## Custom role names

A custom role Name is a slug:

1. Lowercase letters, digits, dots, and dashes.
2. Must start with a letter.
3. At most **63** characters.
4. No leading, trailing, or doubled dots or dashes.
5. Colon is reserved as the namespace separator (`<app-id>:<roleId>`, `system:global-admin`) and cannot appear in a custom role Name.

The same slug rule applies to Docked App IDs, app-provided `roleId` values, and capability types. See [RFC 02](specs/02-app-discovery.md).

The built-in role slugs `anonymous`, `authenticated`, `global-admin`, and `app-admin` stay reserved.

## Group names and role labels

One free-text validator applies to group names, service account names, and role labels on IAM create, rename, and IdP group sync.

1. Surrounding whitespace is trimmed. Empty names are rejected. A name is **1–512** characters after trimming.
2. Maximum length is **512** characters.
3. Names are normalized to Unicode NFC.
4. Control characters (including newlines and tabs) and Unicode bidi or format characters (zero-width, RTL override, and similar) are rejected. Invisible Unicode is not allowed.
5. Every other printable character is allowed, including backslash, quotes, and symbols such as `' " < > & ; $ { }`. LDAP distinguished names with escaped commas and URNs are valid.
6. Names are unique per principal type, compared case-insensitively.
7. The built-in role labels `Anonymous`, `Authenticated`, `Global Administrator`, and `App Administrator` stay reserved. Custom role labels cannot use those names (or the matching `global-admin` and `app-admin` slugs).

The IAM API returns `400` with a clear error when a name fails these rules. Server-side validation is authoritative.

IAM Admin checks Name and Label as you type. Valid values show no helper text. An invalid value shows a short red message under the field, such as `Must be a lowercase slug`, `Must be lowercase`, `Can't contain a colon`, `Must be 63 characters or fewer`, `Contains a control or invisible character`, `Must be 512 characters or fewer`, or `Reserved name`. Uniqueness is checked by the server on submit; those errors use the same red field style.

Validation applies on create, rename, and sync only. Existing rows are left unchanged.

## IdP group sync

If a group name from the IdP fails validation, GateDock skips that group, writes a `group.sync.skip` audit event, and continues the login.

## Output escaping

Names are treated as untrusted text everywhere they are rendered or exported:

- The Web Console and Core Docked App UIs render names as React text.
- CSV export uses RFC 4180 quoting and prefixes cells that start with `=`, `+`, `-`, `@`, tab, or CR with `'`, so a name cannot run as a spreadsheet formula.
- SQL uses parameterized queries. `LIKE` filters escape `%`, `_`, and the escape character itself.
- Audit notes quote names. SIEM JSONL encodes every field, including names, as JSON.
- Group and role names are not placed in HTTP identity headers. The assertion JWT is JSON.
