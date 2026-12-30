import { describe, expect, it } from "vitest";
import {
  dateFilterBounds,
  dateFilterMatches,
  encodeRange,
  formatRangeLabel,
  resolveDateFilter,
} from "./dateFilter";

describe("dateFilter", () => {
  const spec = resolveDateFilter({ type: "date", default: "15m" });
  const now = new Date("2026-12-30T12:00:00.000Z");

  it("computes a sliding window for relative presets", () => {
    const bounds = dateFilterBounds("15m", spec, now);
    expect(bounds.since?.toISOString()).toBe("2026-12-30T11:45:00.000Z");
    expect(bounds.until).toBeUndefined();
  });

  it("matches Date values against the active window", () => {
    expect(dateFilterMatches(new Date("2026-12-30T11:50:00.000Z"), "15m", spec, now)).toBe(true);
    expect(dateFilterMatches(new Date("2026-12-30T11:00:00.000Z"), "15m", spec, now)).toBe(false);
    expect(dateFilterMatches(new Date("2026-12-30T11:00:00.000Z"), "all", spec, now)).toBe(true);
  });

  it("formats a same-day range compactly", () => {
    expect(formatRangeLabel(encodeRange("2026-12-29T14:00", "2026-12-29T15:30"))).toBe(
      "Dec 29 14:00 – 15:30",
    );
  });
});
