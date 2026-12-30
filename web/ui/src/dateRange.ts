import type { DataGridColumn, DataGridDateFilter, DataGridDatePreset, DataGridValue } from "./types";

export const DEFAULT_DATE_PRESETS: DataGridDatePreset[] = [
  { id: "5m", label: "Last 5m", ms: 5 * 60 * 1000 },
  { id: "15m", label: "Last 15m", ms: 15 * 60 * 1000 },
  { id: "1h", label: "Last 1h", ms: 60 * 60 * 1000 },
  { id: "24h", label: "Last 24h", ms: 24 * 60 * 60 * 1000 },
  { id: "7d", label: "Last 7d", ms: 7 * 24 * 60 * 60 * 1000 },
  { id: "all", label: "All" },
];

export const RANGE_OPTION = "__range__";

export type ResolvedDateFilter = {
  presets: DataGridDatePreset[];
  range: boolean;
  defaultValue: string;
};

export function isDateFilter<T>(
  column: DataGridColumn<T>,
): column is DataGridColumn<T> & { filter: DataGridDateFilter } {
  return typeof column.filter === "object" && column.filter.type === "date";
}

export function resolveDateFilter(filter: DataGridDateFilter | undefined): ResolvedDateFilter {
  return {
    presets: filter?.presets?.length ? filter.presets : DEFAULT_DATE_PRESETS,
    range: filter?.range !== false,
    defaultValue: filter?.default ?? "",
  };
}

export function filterDefault<T>(column: DataGridColumn<T>): string {
  if (!column.filter || typeof column.filter === "string") return "";
  return column.filter.default ?? "";
}

export function defaultFilterMap<T>(columns: DataGridColumn<T>[]): Record<string, string> {
  const out: Record<string, string> = {};
  for (const column of columns) {
    const value = filterDefault(column);
    if (value) out[column.id] = value;
  }
  return out;
}

export function isRangeValue(value: string): boolean {
  return value.startsWith("range:");
}

export function encodeRange(start: string, end: string): string {
  return `range:${start}/${end}`;
}

export function decodeRange(value: string): { start: string; end: string } | null {
  if (!isRangeValue(value)) return null;
  const body = value.slice("range:".length);
  const split = body.indexOf("/");
  if (split < 0) return null;
  return { start: body.slice(0, split), end: body.slice(split + 1) };
}

function parseLocal(value: string): Date | null {
  if (!value) return null;
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? null : parsed;
}

export function dateFilterBounds(
  value: string,
  spec: ResolvedDateFilter,
  now: Date,
): { since?: Date; until?: Date; error?: string } {
  const current = value || spec.defaultValue;
  if (!current || current === "all") return {};
  const range = decodeRange(current);
  if (range) {
    const since = range.start ? parseLocal(range.start) : null;
    const until = range.end ? parseLocal(range.end) : null;
    if (range.start && !since) return { error: "Invalid start time" };
    if (range.end && !until) return { error: "Invalid end time" };
    if (since && until && since.getTime() > until.getTime()) {
      return { error: "Start time must be before or equal to end time" };
    }
    return { since: since ?? undefined, until: until ?? undefined };
  }
  const preset = spec.presets.find((item) => item.id === current);
  if (!preset || preset.id === "all" || !preset.ms) return {};
  return { since: new Date(now.getTime() - preset.ms) };
}

export function dateFilterQuery(
  value: string,
  spec: ResolvedDateFilter,
  now: Date,
): { since?: string; until?: string } {
  const bounds = dateFilterBounds(value, spec, now);
  return {
    since: bounds.since?.toISOString(),
    until: bounds.until?.toISOString(),
  };
}

function cellDate(value: DataGridValue): Date | null {
  if (value instanceof Date) return Number.isNaN(value.getTime()) ? null : value;
  if (typeof value === "string" || typeof value === "number") {
    const parsed = new Date(value);
    return Number.isNaN(parsed.getTime()) ? null : parsed;
  }
  return null;
}

export function dateFilterMatches(
  cell: DataGridValue,
  value: string,
  spec: ResolvedDateFilter,
  now: Date,
): boolean {
  const bounds = dateFilterBounds(value, spec, now);
  if (bounds.error) return false;
  if (!bounds.since && !bounds.until) return true;
  const date = cellDate(cell);
  if (!date) return false;
  if (bounds.since && date.getTime() < bounds.since.getTime()) return false;
  if (bounds.until && date.getTime() > bounds.until.getTime()) return false;
  return true;
}

function formatStamp(value: string): string {
  const date = parseLocal(value);
  if (!date) return value;
  const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const hh = String(date.getHours()).padStart(2, "0");
  const mm = String(date.getMinutes()).padStart(2, "0");
  return `${months[date.getMonth()]} ${date.getDate()} ${hh}:${mm}`;
}

export function formatRangeLabel(value: string): string {
  const range = decodeRange(value);
  if (!range) return value;
  const start = range.start ? formatStamp(range.start) : "";
  const end = range.end ? formatStamp(range.end) : "";
  if (start && end) {
    const startDate = parseLocal(range.start);
    const endDate = parseLocal(range.end);
    if (
      startDate &&
      endDate &&
      startDate.getFullYear() === endDate.getFullYear() &&
      startDate.getMonth() === endDate.getMonth() &&
      startDate.getDate() === endDate.getDate()
    ) {
      const hh = String(endDate.getHours()).padStart(2, "0");
      const mm = String(endDate.getMinutes()).padStart(2, "0");
      return `${start} – ${hh}:${mm}`;
    }
    return `${start} – ${end}`;
  }
  return start || end || "Range";
}

export function dateFilterLabel(value: string, spec: ResolvedDateFilter): string {
  const current = value || spec.defaultValue;
  if (isRangeValue(current)) return formatRangeLabel(current);
  return spec.presets.find((item) => item.id === current)?.label ?? current;
}

export function dateFilterIsActive(value: string, spec: ResolvedDateFilter): boolean {
  const current = value || spec.defaultValue;
  return Boolean(current) && current !== "all";
}

export function activeDateColumn<T>(columns: DataGridColumn<T>[]): DataGridColumn<T> | undefined {
  return columns.find((column) => isDateFilter(column));
}
