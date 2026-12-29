import { describe, expect, it } from "vitest";
import { defaultLayout, mergeColumnOrder, parseLayout } from "./layout";
import type { DataGridColumn } from "./types";

const columns: DataGridColumn<{ id: string }>[] = [
  { id: "a", header: "A", cell: (r) => r.id },
  { id: "b", header: "B", cell: (r) => r.id },
  { id: "c", header: "C", cell: (r) => r.id },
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
      },
      fallback,
    );
    expect(parsed.columnVisibility).toEqual({ b: false });
    expect(parsed.columnOrder).toEqual(["c", "a", "b"]);
    expect(parsed.columnSizing).toEqual({ a: 220 });
    expect(parsed.pageSize).toBe(25);
  });

  it("appends new columns that were not in the saved order", () => {
    expect(mergeColumnOrder(["b", "a"], ["a", "b", "c"])).toEqual(["b", "a", "c"]);
  });
});
