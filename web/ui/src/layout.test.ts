import { describe, expect, it } from "vitest";
import {
  defaultLayout,
  ensureVisibleColumns,
  mergeColumnOrder,
  parseLayout,
} from "./layout";
import type { DataGridColumn } from "./types";

const columns: DataGridColumn<{ id: string }>[] = [
  { id: "a", header: "A", value: "id" },
  { id: "b", header: "B", value: "id", hidden: true },
  { id: "c", header: "C", value: "id" },
];

describe("layout persistence helpers", () => {
  it("parses saved visibility, order, and size", () => {
    const fallback = defaultLayout(columns);
    const parsed = parseLayout(
      {
        columnVisibility: { b: false },
        columnOrder: ["c", "a", "b"],
        columnSizing: { a: 220 },
        columnPinning: { left: ["a"], right: [] },
        sorting: [{ id: "c", desc: true }],
        pageSize: 25,
        filtersVisible: true,
      },
      fallback,
    );
    expect(parsed.columnVisibility).toEqual({ b: false });
    expect(parsed.columnOrder).toEqual(["c", "a", "b"]);
    expect(parsed.columnSizing).toEqual({ a: 220 });
    expect(parsed.filtersVisible).toBe(true);
    expect("pageSize" in parsed).toBe(false);
    expect("columnPinning" in parsed).toBe(false);
  });

  it("appends new columns that were not in the saved order", () => {
    expect(mergeColumnOrder(["b", "a"], ["a", "b", "c"])).toEqual(["b", "a", "c"]);
  });

  it("hides columns marked hidden by default", () => {
    expect(defaultLayout(columns).columnVisibility).toEqual({ b: false });
  });

  it("hides the filter row by default", () => {
    expect(defaultLayout(columns).filtersVisible).toBe(false);
  });

  it("ignores saved pinning and restores one visible column", () => {
    const fallback = defaultLayout(columns);
    const parsed = parseLayout(
      {
        columnVisibility: { a: false, b: false, c: false },
        columnPinning: { left: ["a"], right: ["c"] },
      },
      fallback,
    );
    expect("columnPinning" in parsed).toBe(false);
    expect(ensureVisibleColumns(parsed.columnVisibility, columns)).toEqual({
      a: true,
      b: false,
      c: false,
    });
  });
});
