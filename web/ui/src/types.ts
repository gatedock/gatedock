import type { ReactNode } from "react";

export type DataGridDensity = "compact" | "comfortable";

export type DataGridSort = {
  id: string;
  desc: boolean;
};

export type DataGridExportCsv =
  | boolean
  | {
      filename?: string;
      /** Server-mode grids download matching rows from this URL. */
      url?: string;
    };

export type DataGridFeatures = {
  /** Column show/hide chooser. Default true. */
  columnChooser?: boolean;
  /** Drag-to-resize column widths. Default true. */
  resize?: boolean;
  /** Drag-to-reorder columns. Default true. */
  reorder?: boolean;
  /** Pin columns left or right. Default true. */
  pinning?: boolean;
  /** Per-column filter inputs. Default true. */
  filters?: boolean;
  /** Virtualize body rows. Default true. */
  virtualize?: boolean;
  /** Click a header to sort. Default true. */
  sorting?: boolean;
};

export type DataGridValue = string | number | boolean | Date | null;

export type DataGridColumn<T> = {
  id: string;
  header: string;
  /** Field name or function used for sort, filter, CSV, and default cell text. */
  value: keyof T | ((row: T) => DataGridValue);
  /** Custom cell renderer. Defaults to rendering `value` as text. */
  cell?: (row: T) => ReactNode;
  width?: number;
  /** Default true. Grid-level `features.sorting: false` wins. */
  sortable?: boolean;
  /** Default true. Grid-level `features.filters: false` wins. */
  filterable?: boolean;
  /** Hidden by default. The user can show it from Columns. Saved prefs override this. */
  hidden?: boolean;
};

export type DataGridServerState = {
  total: number;
  pageIndex: number;
  pageSize: number;
  sorting: DataGridSort | null;
  filters: Record<string, string>;
};

export type DataGridServerHandlers = {
  onChange: (next: DataGridServerState) => void;
};

export type DataGridLayout = {
  columnVisibility: Record<string, boolean>;
  columnOrder: string[];
  columnSizing: Record<string, number>;
  columnPinning: { left: string[]; right: string[] };
  sorting: DataGridSort[];
  pageSize: number;
};

export type DataGridProps<T> = {
  /** Stable id used to save this user's layout, e.g. `iam.users`. */
  gridId: string;
  columns: DataGridColumn<T>[];
  rows: T[];
  rowKey: (row: T, index: number) => string;
  onRowClick?: (row: T) => void;
  rowClassName?: (row: T) => string | undefined;
  /** Row padding set by the grid declaration. Default `comfortable`. */
  density?: DataGridDensity;
  /**
   * Show an Export button. `true` exports in the browser.
   * Pass `{ url }` on a server-mode grid to download from a streaming endpoint.
   */
  exportCsv?: DataGridExportCsv;
  features?: DataGridFeatures;
  mode?: "client" | "server";
  server?: DataGridServerState & DataGridServerHandlers;
  /** Extra controls rendered in the grid toolbar, e.g. a time-range picker. */
  toolbar?: ReactNode;
  empty?: ReactNode;
};

export const DEFAULT_PAGE_SIZE = 50;

export const DEFAULT_FEATURES: Required<DataGridFeatures> = {
  columnChooser: true,
  resize: true,
  reorder: true,
  pinning: true,
  filters: true,
  virtualize: true,
  sorting: true,
};
