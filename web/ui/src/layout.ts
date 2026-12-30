import {
  DEFAULT_PAGE_SIZE,
  type DataGridColumn,
  type DataGridLayout,
  type DataGridSort,
} from "./types";

export function defaultLayout<T>(columns: DataGridColumn<T>[]): DataGridLayout {
  const columnVisibility: Record<string, boolean> = {};
  for (const col of columns) {
    if (col.hidden) columnVisibility[col.id] = false;
  }
  return {
    columnVisibility,
    columnOrder: columns.map((col) => col.id),
    columnSizing: {},
    columnPinning: { left: [], right: [] },
    sorting: [],
    pageSize: DEFAULT_PAGE_SIZE,
  };
}

function asStringArray(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter((item): item is string => typeof item === "string");
}

function asVisibility(value: unknown): Record<string, boolean> {
  if (!value || typeof value !== "object") return {};
  const out: Record<string, boolean> = {};
  for (const [key, flag] of Object.entries(value as Record<string, unknown>)) {
    if (typeof flag === "boolean") out[key] = flag;
  }
  return out;
}

function asSizing(value: unknown): Record<string, number> {
  if (!value || typeof value !== "object") return {};
  const out: Record<string, number> = {};
  for (const [key, size] of Object.entries(value as Record<string, unknown>)) {
    if (typeof size === "number" && Number.isFinite(size) && size > 0) {
      out[key] = size;
    }
  }
  return out;
}

function asSorting(value: unknown): DataGridSort[] {
  if (!Array.isArray(value)) return [];
  const out: DataGridSort[] = [];
  for (const item of value) {
    if (!item || typeof item !== "object") continue;
    const rec = item as { id?: unknown; desc?: unknown };
    if (typeof rec.id === "string") {
      out.push({ id: rec.id, desc: Boolean(rec.desc) });
    }
  }
  return out;
}

export function parseLayout(raw: unknown, fallback: DataGridLayout): DataGridLayout {
  if (!raw || typeof raw !== "object") return fallback;
  const rec = raw as Record<string, unknown>;
  const pinning =
    rec.columnPinning && typeof rec.columnPinning === "object"
      ? (rec.columnPinning as { left?: unknown; right?: unknown })
      : {};
  const pageSize =
    typeof rec.pageSize === "number" && rec.pageSize > 0
      ? Math.min(500, Math.floor(rec.pageSize))
      : fallback.pageSize;
  const order = asStringArray(rec.columnOrder);
  return {
    columnVisibility: asVisibility(rec.columnVisibility),
    columnOrder: order.length ? order : fallback.columnOrder,
    columnSizing: asSizing(rec.columnSizing),
    columnPinning: {
      left: asStringArray(pinning.left),
      right: asStringArray(pinning.right),
    },
    sorting: asSorting(rec.sorting),
    pageSize,
  };
}

export function mergeColumnOrder(saved: string[], currentIds: string[]): string[] {
  const known = new Set(currentIds);
  const next = saved.filter((id) => known.has(id));
  for (const id of currentIds) {
    if (!next.includes(id)) next.push(id);
  }
  return next;
}

export function cacheKey(gridId: string): string {
  return `gatedock.grid.${gridId}`;
}

export function readCachedLayout(gridId: string): unknown {
  try {
    const raw = localStorage.getItem(cacheKey(gridId));
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export function writeCachedLayout(gridId: string, layout: DataGridLayout): void {
  try {
    localStorage.setItem(cacheKey(gridId), JSON.stringify(layout));
  } catch {
    /* ignore quota / private mode */
  }
}
