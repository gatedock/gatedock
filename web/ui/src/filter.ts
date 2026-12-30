import type {
  DataGridColumn,
  DataGridSelectOption,
} from "./types";
import { formatColumnValue, resolveColumnValue } from "./value";

export function isSelectFilter<T>(
  column: DataGridColumn<T>,
): column is DataGridColumn<T> & {
  filter: { type: "select"; options?: Array<string | DataGridSelectOption>; default?: string };
} {
  return typeof column.filter === "object" && column.filter.type === "select";
}

export function normalizeSelectOptions(
  options: Array<string | DataGridSelectOption> | undefined,
): DataGridSelectOption[] {
  if (!options) return [];
  return options.map((option) =>
    typeof option === "string" ? { value: option, label: option } : option,
  );
}

export function derivedSelectOptions<T>(
  column: DataGridColumn<T>,
  rows: T[],
): DataGridSelectOption[] {
  const seen = new Set<string>();
  for (const row of rows) {
    const text = formatColumnValue(resolveColumnValue(column, row));
    if (text) seen.add(text);
  }
  return [...seen]
    .sort((left, right) => left.localeCompare(right, undefined, { numeric: true }))
    .map((value) => ({ value, label: value }));
}

export function selectOptionsForColumn<T>(
  column: DataGridColumn<T>,
  rows: T[],
  mode: "client" | "server",
): DataGridSelectOption[] {
  if (!isSelectFilter(column)) return [];
  if (column.filter.options) return normalizeSelectOptions(column.filter.options);
  if (mode === "client") return derivedSelectOptions(column, rows);
  return [];
}

export function columnFilterMatches(
  cellText: string,
  filterValue: string,
  select: boolean,
): boolean {
  if (!filterValue) return true;
  if (select) return cellText === filterValue;
  return cellText.toLowerCase().includes(filterValue.toLowerCase());
}
