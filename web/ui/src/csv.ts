import type { DataGridColumn } from "./types";
import { formatColumnValue, resolveColumnValue } from "./value";

function csvNeutralize(value: string): string {
  if (value !== "" && /^[=+\-@\t\r]/.test(value)) {
    return `'${value}`;
  }
  return value;
}

function csvEscape(value: string): string {
  const neutralized = csvNeutralize(value);
  if (/[",\n\r]/.test(neutralized)) {
    return `"${neutralized.replace(/"/g, '""')}"`;
  }
  return neutralized;
}

export function cellCsvValue<T>(column: DataGridColumn<T>, row: T): string {
  return formatColumnValue(resolveColumnValue(column, row));
}

export function buildCsv<T>(
  columns: DataGridColumn<T>[],
  rows: T[],
): string {
  const header = columns.map((col) => csvEscape(col.header)).join(",");
  const lines = rows.map((row) =>
    columns.map((col) => csvEscape(cellCsvValue(col, row))).join(","),
  );
  return [header, ...lines].join("\n") + (rows.length ? "\n" : "\n");
}

export function downloadCsv(filename: string, csv: string): void {
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

export async function downloadCsvUrl(url: string, filename: string): Promise<void> {
  const res = await fetch(url, { credentials: "same-origin" });
  if (!res.ok) {
    throw new Error(`CSV export failed (${res.status})`);
  }
  const blob = await res.blob();
  const href = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = href;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(href);
}
