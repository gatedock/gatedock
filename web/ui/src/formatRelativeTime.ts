const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;
const MONTH_MS = 30 * DAY_MS;
const YEAR_MS = 365 * DAY_MS;

export type RelativeTimeUnit = Intl.RelativeTimeFormatUnit;

function parseDate(value: string | Date): Date | null {
  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

function pickUnit(absMs: number): { unit: RelativeTimeUnit; size: number } {
  if (absMs < 45_000) return { unit: "second", size: 1000 };
  if (absMs < 45 * MINUTE_MS) return { unit: "minute", size: MINUTE_MS };
  if (absMs < 22 * HOUR_MS) return { unit: "hour", size: HOUR_MS };
  if (absMs < 45 * DAY_MS) return { unit: "day", size: DAY_MS };
  if (absMs < 18 * MONTH_MS) return { unit: "month", size: MONTH_MS };
  return { unit: "year", size: YEAR_MS };
}

/** Friendly relative time such as "just now", "30 days ago", or "in 6 months". */
export function formatRelativeTime(value: string | Date, now: Date = new Date()): string {
  const date = parseDate(value);
  if (!date) return typeof value === "string" ? value : "";
  const delta = date.getTime() - now.getTime();
  const absMs = Math.abs(delta);
  if (absMs < 45_000) return "just now";
  const { unit, size } = pickUnit(absMs);
  const amount = Math.round(delta / size);
  return new Intl.RelativeTimeFormat(undefined, { numeric: "always" }).format(amount, unit);
}

/** Exact local timestamp with seconds and a time zone name, for title tooltips. */
export function formatExactTimestamp(value: string | Date): string {
  const date = parseDate(value);
  if (!date) return typeof value === "string" ? value : "";
  return new Intl.DateTimeFormat(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
    second: "2-digit",
    timeZoneName: "short",
  }).format(date);
}

export function tokenStatus(token: {
  revoked_at?: string | null;
  expires_at?: string | null;
}, now: Date = new Date()): "Active" | "Revoked" | "Expired" {
  if (token.revoked_at) return "Revoked";
  if (token.expires_at) {
    const expires = parseDate(token.expires_at);
    if (expires && expires.getTime() <= now.getTime()) return "Expired";
  }
  return "Active";
}

export function formatCreatedPhrase(createdAt: string, now: Date = new Date()): string {
  return `Created ${formatRelativeTime(createdAt, now)}`;
}

export function formatExpiryPhrase(expiresAt?: string | null, now: Date = new Date()): string {
  if (!expiresAt) return "Never expires";
  const date = parseDate(expiresAt);
  if (!date) return expiresAt;
  if (date.getTime() <= now.getTime()) return `Expired ${formatRelativeTime(date, now)}`;
  return `Expires ${formatRelativeTime(date, now)}`;
}

export function formatLastUsedPhrase(lastUsedAt?: string | null, now: Date = new Date()): string {
  if (!lastUsedAt) return "Never used";
  return `Last used ${formatRelativeTime(lastUsedAt, now)}`;
}

export function formatScopesChangedPhrase(scopesUpdatedAt: string, now: Date = new Date()): string {
  return `Scopes changed ${formatRelativeTime(scopesUpdatedAt, now)}`;
}

export function formatTokenMetaLine(
  token: {
    created_at: string;
    expires_at?: string | null;
    last_used_at?: string | null;
  },
  now: Date = new Date(),
): string {
  return [
    formatCreatedPhrase(token.created_at, now),
    formatExpiryPhrase(token.expires_at, now),
    formatLastUsedPhrase(token.last_used_at, now),
  ].join(" · ");
}
