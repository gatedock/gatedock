import { describe, expect, it } from "vitest";
import {
  columnFilterMatches,
  derivedSelectOptions,
  selectOptionsForColumn,
} from "./filter";
import type { DataGridColumn } from "./types";

type Row = { status: string; name: string };

const status: DataGridColumn<Row> = {
  id: "status",
  header: "Status",
  value: "status",
  filter: { type: "select" },
};

describe("select filter helpers", () => {
  it("derives distinct sorted options from column values", () => {
    expect(
      derivedSelectOptions(status, [
        { status: "disabled", name: "pat" },
        { status: "active", name: "admin" },
        { status: "active", name: "lee" },
        { status: "", name: "blank" },
      ]),
    ).toEqual([
      { value: "active", label: "active" },
      { value: "disabled", label: "disabled" },
    ]);
  });

  it("uses explicit options in server mode and derived options in client mode", () => {
    const rows = [{ status: "active", name: "admin" }];
    expect(selectOptionsForColumn(status, rows, "client")).toEqual([
      { value: "active", label: "active" },
    ]);
    expect(selectOptionsForColumn(status, rows, "server")).toEqual([]);
    expect(
      selectOptionsForColumn(
        {
          ...status,
          filter: { type: "select", options: ["deny", { value: "allow", label: "Allow" }] },
        },
        rows,
        "server",
      ),
    ).toEqual([
      { value: "deny", label: "deny" },
      { value: "allow", label: "Allow" },
    ]);
  });

  it("matches select filters exactly and text filters by contains", () => {
    expect(columnFilterMatches("active", "act", false)).toBe(true);
    expect(columnFilterMatches("active", "act", true)).toBe(false);
    expect(columnFilterMatches("active", "active", true)).toBe(true);
    expect(columnFilterMatches("active", "", true)).toBe(true);
  });
});
