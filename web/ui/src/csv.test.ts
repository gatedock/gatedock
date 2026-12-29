import { describe, expect, it } from "vitest";
import { buildCsv } from "./csv";
import type { DataGridColumn } from "./types";

type Row = { name: string; note: string };

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", cell: (r) => r.name, accessor: (r) => r.name },
  { id: "note", header: "Note", cell: (r) => r.note, accessor: (r) => r.note },
];

describe("buildCsv", () => {
  it("exports visible columns in the given order and escapes values", () => {
    const csv = buildCsv(
      [columns[1], columns[0]],
      [
        { name: "admin", note: 'said "hello", then left' },
        { name: "pat", note: "ok" },
      ],
    );
    expect(csv).toBe(
      'Note,Name\n"said ""hello"", then left",admin\nok,pat\n',
    );
  });
});
