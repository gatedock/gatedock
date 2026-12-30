import { describe, expect, it } from "vitest";
import type { DataGridColumn } from "./types";
import {
  compareColumnValues,
  formatColumnValue,
  resolveColumnValue,
} from "./value";

type Row = {
  name: string;
  count: number;
  when: Date;
  note: string | null;
};

describe("column values", () => {
  it("reads a field name or a function", () => {
    const row: Row = {
      name: "admin",
      count: 2,
      when: new Date("2026-01-02T03:04:05.000Z"),
      note: null,
    };
    const name: DataGridColumn<Row> = { id: "name", header: "Name", value: "name" };
    const count: DataGridColumn<Row> = {
      id: "count",
      header: "Count",
      value: (r) => r.count,
    };
    expect(resolveColumnValue(name, row)).toBe("admin");
    expect(resolveColumnValue(count, row)).toBe(2);
    expect(resolveColumnValue({ id: "note", header: "Note", value: "note" }, row)).toBeNull();
  });

  it("formats null as empty and Dates as ISO", () => {
    expect(formatColumnValue(null)).toBe("");
    expect(formatColumnValue(12)).toBe("12");
    expect(formatColumnValue(new Date("2026-01-02T03:04:05.000Z"))).toBe(
      "2026-01-02T03:04:05.000Z",
    );
  });

  it("sorts numbers and Dates by their typed values", () => {
    expect(compareColumnValues(9, 10)).toBeLessThan(0);
    expect(
      compareColumnValues(
        new Date("2026-01-01T00:00:00.000Z"),
        new Date("2026-01-02T00:00:00.000Z"),
      ),
    ).toBeLessThan(0);
  });
});
