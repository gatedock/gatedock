# Group and role names

GateDock stores IAM grants and memberships on Stripe-style principal IDs. Group and role **names** are labels for people and for IdP sync (`isMemberOf` and mapped OIDC/SAML group claims). Names never appear in permission paths.

## Rules

One validator applies on IAM create and rename, app-provided role sync, and IdP group sync.

1. Surrounding whitespace is trimmed. Empty names are rejected.
2. Maximum length is **512** characters.
3. Names are normalized to Unicode NFC.
4. Control characters (including newlines and tabs) and Unicode bidi or format characters (zero-width, RTL override, and similar) are rejected.
5. Every other printable character is allowed, including backslash, quotes, and symbols such as `' " < > & ; $ { }`. LDAP distinguished names with escaped commas and URNs are valid.
6. Names are unique per principal type, compared case-insensitively.
7. The `<app-id>:` prefix is reserved for app-provided roles. Custom roles cannot use a name whose prefix matches an existing Docked App id or a reserved id (`iam`, `inventory`, `audit`, `apidocs`, `system`, `console`, `auth`, `mcp`).
8. The built-in role names `Anonymous`, `Authenticated`, and `Global Administrator` stay reserved.

The IAM API returns `400` with a clear error when a name fails these rules. IAM Admin shows the rules on the Add and Edit dialogs.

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
