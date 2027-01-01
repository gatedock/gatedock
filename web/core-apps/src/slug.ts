/** Maximum machine identifier length. */
export const MAX_SLUG_LEN = 63;

/** Shared slug form for App IDs, role IDs, capability types, and custom role names. */
export const SLUG_PATTERN = /^[a-z][a-z0-9]*([.-][a-z0-9]+)*$/;

export const RESERVED_APP_IDS = ["iam", "inventory", "audit", "apidocs", "system", "console", "auth", "mcp"] as const;

export const SLUG_ERROR = {
  tooLong: "Must be 63 characters or fewer",
  colon: "Can't contain a colon",
  uppercase: "Must be lowercase",
  start: "Must start with a letter",
  edge: "Can't start or end with a dot or dash",
  doubled: "Can't contain consecutive dots or dashes",
  slug: "Must be a lowercase slug",
  reserved: "Reserved App ID",
} as const;

/** Client-side slug check. Empty values stay quiet so required-field handling can run on submit. */
export function validateSlug(value: string): string | null {
  const trimmed = value.trim();
  if (!trimmed) return null;
  if (trimmed.length > MAX_SLUG_LEN) return SLUG_ERROR.tooLong;
  if (trimmed.includes(":")) return SLUG_ERROR.colon;
  if (/[A-Z]/.test(trimmed)) return SLUG_ERROR.uppercase;
  if (!/^[a-z]/.test(trimmed)) return SLUG_ERROR.start;
  if (/^[.-]|[.-]$/.test(trimmed)) return SLUG_ERROR.edge;
  if (/[.-]{2}/.test(trimmed)) return SLUG_ERROR.doubled;
  if (!SLUG_PATTERN.test(trimmed)) return SLUG_ERROR.slug;
  return null;
}

export function isReservedAppId(id: string): boolean {
  return (RESERVED_APP_IDS as readonly string[]).includes(id.trim());
}

/** App ID check used by the dock dialog. */
export function validateAppId(value: string): string | null {
  const slugError = validateSlug(value);
  if (slugError) return slugError;
  if (value.trim() && isReservedAppId(value)) return SLUG_ERROR.reserved;
  return null;
}
