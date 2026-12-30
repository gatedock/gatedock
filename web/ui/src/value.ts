import type { DataGridColumn, DataGridValue } from "./types";

export function resolveColumnValue<T>(column: DataGridColumn<T>, row: T): DataGridValue {
  const raw =
    typeof column.value === "function"
      ? column.value(row)
      : (row[column.value] as unknown);
  if (raw == null) return null;
  if (raw instanceof Date) return raw;
  if (typeof raw === "string" || typeof raw === "number" || typeof raw === "boolean") {
    return raw;
  }
  return String(raw);
}

export function formatColumnValue(value: unknown): string {
  if (value == null) return "";
  if (value instanceof Date) {
    return Number.isNaN(value.getTime()) ? "" : value.toISOString();
  }
  return String(value);
}

export function compareColumnValues(a: unknown, b: unknown): number {
  const left = a instanceof Date ? a.getTime() : a;
  const right = b instanceof Date ? b.getTime() : b;
  if (left == null && right == null) return 0;
  if (left == null) return -1;
  if (right == null) return 1;
  if (typeof left === "number" && typeof right === "number") return left - right;
  if (typeof left === "boolean" && typeof right === "boolean") {
    return Number(left) - Number(right);
  }
  return String(left).localeCompare(String(right), undefined, { numeric: true });
}
