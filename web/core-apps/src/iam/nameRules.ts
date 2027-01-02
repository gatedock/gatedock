import { RESERVED_APP_IDS, validateSlug } from "../slug.ts";

/** Maximum IAM principal name or label length, in Unicode characters. */
export const MAX_PRINCIPAL_NAME_LEN = 512;

/** GateDock-owned ids whose `<id>:` prefix is reserved for app-provided or built-in roles. */
export { RESERVED_APP_IDS };

const RESERVED_ROLE_NAMES = new Set([
  "anonymous",
  "authenticated",
  "global administrator",
  "global-admin",
  "app administrator",
  "app-admin",
  "system:anonymous",
  "system:authenticated",
  "system:global-admin",
  "system:app-admin",
]);

export type PrincipalNameKind = "principal" | "custom-role" | "role-label";

export type ValidatePrincipalNameOptions = {
  kind?: PrincipalNameKind;
  appIds?: string[];
};

export const NAME_ERROR = {
  tooLong: "Must be 512 characters or fewer",
  control: "Contains a control or invisible character",
  reserved: "Reserved name",
  reservedPrefix: "Can't start with a reserved app prefix",
} as const;

function isAllowedCodePoint(cp: number): boolean {
  if (cp === 0x20) return true;
  if (cp < 0x20 || (cp >= 0x7f && cp <= 0x9f)) return false;
  const ch = String.fromCodePoint(cp);
  if (/\p{C}/u.test(ch)) return false;
  if (/\p{Zl}|\p{Zp}/u.test(ch)) return false;
  return /[\p{L}\p{M}\p{N}\p{P}\p{S}]/u.test(ch);
}

function reservedAppPrefix(name: string, appIds: string[]): boolean {
  const colon = name.indexOf(":");
  if (colon <= 0) return false;
  const prefix = name.slice(0, colon);
  const ids = [...RESERVED_APP_IDS, ...appIds];
  return ids.some((id) => id.toLowerCase() === prefix.toLowerCase());
}

/**
 * Client-side IAM name/label check. Returns a short reason when invalid, or
 * null when the value is empty or valid. Empty is left to the required-field
 * disable on Create/Save. Uniqueness is left to the server.
 */
export function validatePrincipalName(value: string, options: ValidatePrincipalNameOptions = {}): string | null {
  const trimmed = value.trim();
  if (!trimmed) return null;
  const kind = options.kind ?? "principal";
  if (kind === "custom-role") {
    const slugError = validateSlug(trimmed);
    if (slugError) return slugError;
    if (RESERVED_ROLE_NAMES.has(trimmed.toLowerCase())) return NAME_ERROR.reserved;
    if (reservedAppPrefix(trimmed, options.appIds ?? [])) return NAME_ERROR.reservedPrefix;
    return null;
  }
  const normalized = trimmed.normalize("NFC");
  if ([...normalized].length > MAX_PRINCIPAL_NAME_LEN) return NAME_ERROR.tooLong;
  for (const ch of normalized) {
    const cp = ch.codePointAt(0);
    if (cp === undefined || !isAllowedCodePoint(cp)) return NAME_ERROR.control;
  }
  if (kind === "role-label") {
    if (RESERVED_ROLE_NAMES.has(normalized.toLowerCase())) return NAME_ERROR.reserved;
  }
  return null;
}

/** Map a server name error onto the same short red field messages. */
export function nameErrorFromServer(message: string, kind: PrincipalNameKind = "principal"): string {
  const text = message.replace(/^role label:\s*/i, "").trim();
  const lower = text.toLowerCase();
  if (lower.includes("control or invisible")) return NAME_ERROR.control;
  if (lower.includes("at most 512") || lower.includes("512 characters")) return NAME_ERROR.tooLong;
  if (lower.includes("63 characters")) return "Must be 63 characters or fewer";
  if (lower.includes("colon")) return "Can't contain a colon";
  if (lower.includes("must be lowercase") && !lower.includes("slug")) return "Must be lowercase";
  if (lower.includes("lowercase slug") || lower.includes("role name must")) return "Must be a lowercase slug";
  if (lower.includes("reserved") && (lower.includes("prefix") || lower.includes("<app-id>"))) {
    return NAME_ERROR.reservedPrefix;
  }
  if (lower.includes("reserved")) return NAME_ERROR.reserved;
  if (lower.includes("already used") || lower.includes("already exists")) {
    if (kind === "custom-role" || kind === "role-label" || lower.includes("role")) {
      return "A role with this name already exists";
    }
    if (lower.includes("group")) return "A group with this name already exists";
    if (lower.includes("service account")) return "A service account with this name already exists";
    return text;
  }
  return text;
}

/** True when a server error is about a Name or Label field. */
export function isNameServerError(message: string): boolean {
  const lower = message.toLowerCase();
  return (
    lower.includes("name") ||
    lower.includes("label") ||
    lower.includes("control or invisible") ||
    lower.includes("512") ||
    lower.includes("reserved") ||
    lower.includes("already used") ||
    lower.includes("already exists") ||
    lower.includes("slug") ||
    lower.includes("colon") ||
    lower.includes("63")
  );
}

export function serverErrorTargetsLabel(message: string): boolean {
  return /^role label:/i.test(message.trim());
}
