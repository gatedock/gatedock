import { describe, expect, it } from "vitest";
import {
  formatExactTimestamp,
  formatExpiryPhrase,
  formatRelativeTime,
  formatTokenMetaLine,
  tokenStatus,
} from "./formatRelativeTime";

const NOW = new Date("2027-01-31T14:10:53.000Z");

describe("formatRelativeTime", () => {
  it("formats just now, past days, and future months", () => {
    expect(formatRelativeTime(NOW, NOW)).toBe("just now");
    expect(formatRelativeTime(new Date(NOW.getTime() - 30 * 24 * 60 * 60 * 1000), NOW)).toBe("30 days ago");
    expect(formatRelativeTime(new Date(NOW.getTime() + 180 * 24 * 60 * 60 * 1000), NOW)).toBe("in 6 months");
    expect(formatRelativeTime(new Date(NOW.getTime() - 3 * 60 * 60 * 1000), NOW)).toBe("3 hours ago");
  });

  it("builds token meta lines and status", () => {
    expect(formatExpiryPhrase(null, NOW)).toBe("Never expires");
    expect(formatExpiryPhrase(new Date(NOW.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString(), NOW)).toBe(
      "Expired 2 days ago",
    );
    expect(
      formatTokenMetaLine(
        {
          created_at: new Date(NOW.getTime() - 30 * 24 * 60 * 60 * 1000).toISOString(),
          expires_at: new Date(NOW.getTime() + 180 * 24 * 60 * 60 * 1000).toISOString(),
          last_used_at: new Date(NOW.getTime() - 3 * 60 * 60 * 1000).toISOString(),
        },
        NOW,
      ),
    ).toBe("Created 30 days ago · Expires in 6 months · Last used 3 hours ago");
    expect(
      formatTokenMetaLine(
        {
          created_at: new Date(NOW.getTime() - 30 * 24 * 60 * 60 * 1000).toISOString(),
          expires_at: null,
        },
        NOW,
      ),
    ).toBe("Created 30 days ago · Never expires · Never used");
    expect(tokenStatus({ expires_at: new Date(NOW.getTime() - 1000).toISOString() }, NOW)).toBe("Expired");
    expect(tokenStatus({ revoked_at: NOW.toISOString(), expires_at: null }, NOW)).toBe("Revoked");
  });

  it("formats an exact local timestamp with seconds and a zone name", () => {
    const exact = formatExactTimestamp("2027-01-01T14:10:53.429633Z");
    expect(exact).toMatch(/2027/);
    expect(exact).toMatch(/:53/);
    expect(exact).toMatch(/[A-Z]{2,5}|GMT[+-]\d/);
  });
});
