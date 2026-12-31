import { describe, expect, it } from "vitest";
import { buildCsv } from "./csv";
import type { DataGridColumn } from "./types";

type Row = { name: string; note: string | null; when: Date | null };

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", value: "name" },
  { id: "note", header: "Note", value: "note" },
];

describe("buildCsv", () => {
  it("exports visible columns in the given order and escapes values", () => {
    const csv = buildCsv(
      [columns[1], columns[0]],
      [
        { name: "admin", note: 'said "hello", then left', when: null },
        { name: "pat", note: "ok", when: null },
      ],
    );
    expect(csv).toBe(
      'Note,Name\n"said ""hello"", then left",admin\nok,pat\n',
    );
  });

  it("neutralizes spreadsheet formula prefixes", () => {
    const csv = buildCsv(columns, [
      { name: "=HYPERLINK(\"x\")", note: "+1", when: null },
      { name: "-2", note: "@cmd", when: null },
    ]);
    expect(csv).toBe(
      'Name,Note\n"\'=HYPERLINK(""x"")",\'+1\n\'-2,\'@cmd\n',
    );
  });

  it("exports Dates as ISO and null as empty", () => {
    const csv = buildCsv(
      [
        { id: "when", header: "When", value: "when" },
        { id: "note", header: "Note", value: "note" },
      ],
      [{ name: "admin", note: null, when: new Date("2026-01-02T03:04:05.000Z") }],
    );
    expect(csv).toBe("When,Note\n2026-01-02T03:04:05.000Z,\n");
  });
});
