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
  /** Per-column filter inputs. Default true. */
  filters?: boolean;
  /** Virtualize body rows. Default true. */
  virtualize?: boolean;
  /** Click a header to sort. Default true. */
  sorting?: boolean;
};

export type DataGridValue = string | number | boolean | Date | null;

export type DataGridSelectOption = {
  value: string;
  label: string;
  /** Optional `<optgroup>` label. Options that share a group render together. */
  group?: string;
};

/** Sync or async source for select-filter options. */
export type DataGridSelectOptionsLoader = () =>
  | Array<string | DataGridSelectOption>
  | Promise<Array<string | DataGridSelectOption>>;

export type DataGridDatePreset = {
  id: string;
  label: string;
  /** Relative window ending now. Omit for All. */
  ms?: number;
};

export type DataGridDateFilter = {
  type: "date";
  /** Defaults to Last 5m, Last 15m, Last 1h, Last 24h, Last 7d, and All. */
  presets?: DataGridDatePreset[];
  /** When false, the Select Date Range… option is omitted. Default true. */
  range?: boolean;
  /** Applied initially and restored when the filter row is hidden. */
  default?: string;
};

export type DataGridColumnFilter =
  | "text"
  | {
      type: "text";
      default?: string;
    }
  | {
      type: "select";
      /**
       * Explicit options. Required in server mode unless `loadOptions` is set.
       * Client mode derives distinct values when both are omitted.
       * Parent-supplied arrays can change over time as external data loads.
       */
      options?: Array<string | DataGridSelectOption>;
      /**
       * Load options from an external or async source. The grid reloads when
       * `optionsKey` changes. Takes precedence over `options` once loaded.
       */
      loadOptions?: DataGridSelectOptionsLoader;
      /** Reload `loadOptions` when this value changes, e.g. a time window. */
      optionsKey?: string;
      default?: string;
    }
  | DataGridDateFilter;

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
  /** Text contains-match by default. Select filters match exactly. Date filters use presets or a range. */
  filter?: DataGridColumnFilter;
};

export type DataGridServerQuery = {
  sorting: DataGridSort | null;
  filters: Record<string, string>;
  /** Inclusive lower bound from the active date filter, as RFC 3339. */
  since?: string;
  /** Inclusive upper bound from a date range, as RFC 3339. */
  until?: string;
};

export type DataGridServerState = DataGridServerQuery & {
  /** True when another batch is available. */
  hasMore: boolean;
  loading: boolean;
  error?: string | null;
  /** Matching row count when the server can provide it cheaply. */
  total?: number;
  /** True when `total` is a cap such as 10,000+. */
  totalCapped?: boolean;
};

export type DataGridServerHandlers = {
  onChange: (next: DataGridServerQuery) => void;
  onLoadMore: () => void;
  onRetry?: () => void;
};

export type DataGridLayout = {
  columnVisibility: Record<string, boolean>;
  columnOrder: string[];
  columnSizing: Record<string, number>;
  sorting: DataGridSort[];
  /** Whether the filter row is shown. Default false. */
  filtersVisible: boolean;
};

export type DataGridProps<T> = {
  /** Stable id used to save this user's layout, e.g. `iam.users`. */
  gridId: string;
  columns: DataGridColumn<T>[];
  rows: T[];
  rowKey: (row: T, index: number) => string;
  onRowClick?: (row: T) => void;
  rowClassName?: (row: T) => string | undefined;
  /**
   * Show a checkbox column. Off by default. Selection is controlled by
   * `selectedIds` and `onSelectedIdsChange`, and it survives filter changes.
   * The header checkbox selects or clears only the rows currently visible.
   */
  selectable?: boolean;
  /** Selected `rowKey` values. Used only when `selectable` is true. */
  selectedIds?: readonly string[];
  /** Called with the next selected ids. Used only when `selectable` is true. */
  onSelectedIdsChange?: (ids: string[]) => void;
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
  /**
   * Server-mode batch size. The grid asks for the next batch through
   * `server.onLoadMore`; the app owns the fetch. Default 200.
   */
  batchSize?: number;
  /** Extra controls rendered in the grid toolbar, e.g. Refresh. */
  toolbar?: ReactNode;
  empty?: ReactNode;
  /** Max height of the scrollable grid body. Default `70vh`. */
  maxHeight?: number | string;
};

export const DEFAULT_MAX_HEIGHT = "70vh";

export const DEFAULT_BATCH_SIZE = 200;

export const DEFAULT_FEATURES: Required<DataGridFeatures> = {
  columnChooser: true,
  resize: true,
  reorder: true,
  filters: true,
  virtualize: true,
  sorting: true,
};
