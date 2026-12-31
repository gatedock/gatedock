import {
  DndContext,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core";
import {
  SortableContext,
  arrayMove,
  horizontalListSortingStrategy,
  useSortable,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import {
  flexRender,
  getCoreRowModel,
  getFilteredRowModel,
  getSortedRowModel,
  useReactTable,
  type ColumnDef,
  type ColumnFiltersState,
  type Header,
  type SortingState,
  type VisibilityState,
} from "@tanstack/react-table";
import { useVirtualizer } from "@tanstack/react-virtual";
import {
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type MouseEvent,
  type PointerEvent as ReactPointerEvent,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import { buildCsv, downloadCsv, downloadCsvUrl } from "./csv";
import { DateFilter } from "./DateFilter";
import {
  activeDateColumn,
  dateFilterIsActive,
  dateFilterLabel,
  dateFilterMatches,
  dateFilterQuery,
  defaultFilterMap,
  filterDefault,
  isDateFilter,
  resolveDateFilter,
} from "./dateRange";
import {
  columnFilterMatches,
  isSelectFilter,
  normalizeSelectOptions,
  selectOptionsForColumn,
  withSelectedSelectOption,
} from "./filter";
import {
  defaultLayout,
  ensureVisibleColumns,
  mergeColumnOrder,
  parseLayout,
  readCachedLayout,
} from "./layout";
import { loadGridLayout, saveGridLayout } from "./prefs";
import { fixedPositionForViewportPoint, gridOverlayRoot } from "./overlay";
import { ensureGridStyles } from "./styles";
import {
  compareColumnValues,
  formatColumnValue,
  resolveColumnValue,
} from "./value";
import {
  DEFAULT_FEATURES,
  DEFAULT_MAX_HEIGHT,
  type DataGridColumn,
  type DataGridExportCsv,
  type DataGridLayout,
  type DataGridProps,
  type DataGridSelectOption,
  type DataGridServerQuery,
  type DataGridSort,
} from "./types";

const SAVE_DEBOUNCE_MS = 400;
const SELECT_COLUMN_ID = "gd-select";

function renderSelectFilterOptions(options: DataGridSelectOption[]) {
  const ungrouped = options.filter((option) => !option.group);
  const groups: string[] = [];
  const byGroup = new Map<string, DataGridSelectOption[]>();
  for (const option of options) {
    if (!option.group) continue;
    const list = byGroup.get(option.group);
    if (list) {
      list.push(option);
      continue;
    }
    groups.push(option.group);
    byGroup.set(option.group, [option]);
  }
  return (
    <>
      {ungrouped.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
      {groups.map((group) => (
        <optgroup key={group} label={group}>
          {(byGroup.get(group) ?? []).map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </optgroup>
      ))}
    </>
  );
}

function FilterIcon() {
  return (
    <svg
      className="gd-grid-filter-icon"
      viewBox="0 0 24 24"
      width="12"
      height="12"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3" />
    </svg>
  );
}

function cssMaxHeight(maxHeight: number | string | undefined): string {
  if (typeof maxHeight === "number" && Number.isFinite(maxHeight)) {
    return `${maxHeight}px`;
  }
  if (typeof maxHeight === "string" && maxHeight.trim()) return maxHeight;
  return DEFAULT_MAX_HEIGHT;
}

function resolveFeatures(features: DataGridProps<unknown>["features"]) {
  return { ...DEFAULT_FEATURES, ...features };
}

function exportEnabled(exportCsv: DataGridExportCsv | undefined): boolean {
  return Boolean(exportCsv);
}

function exportFilename(
  exportCsv: DataGridExportCsv | undefined,
  gridId: string,
): string {
  if (exportCsv && typeof exportCsv === "object" && exportCsv.filename) {
    return exportCsv.filename;
  }
  return `${gridId.replace(/\./g, "-")}.csv`;
}

function exportUrl(exportCsv: DataGridExportCsv | undefined): string | undefined {
  if (exportCsv && typeof exportCsv === "object") return exportCsv.url;
  return undefined;
}

function isInteractiveTarget(target: EventTarget | null): boolean {
  return target instanceof Element
    ? Boolean(target.closest("button, a, input, select, textarea, label"))
    : false;
}

const LONG_PRESS_MS = 500;

function SortableHeader<T>({
  header,
  reorder,
  menuEnabled,
  onOpenMenu,
  children,
}: {
  header: Header<T, unknown>;
  reorder: boolean;
  menuEnabled: boolean;
  onOpenMenu: (cell: HTMLElement, x: number, y: number) => void;
  children: ReactNode;
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id: header.column.id, disabled: !reorder });
  const pressTimer = useRef<number | null>(null);
  const pressOrigin = useRef<{ x: number; y: number } | null>(null);
  const openedByPress = useRef(false);
  const style: CSSProperties = {
    width: header.getSize(),
    transform: CSS.Translate.toString(transform),
    transition,
    opacity: isDragging ? 0.7 : 1,
  };

  function clearPress() {
    if (pressTimer.current != null) window.clearTimeout(pressTimer.current);
    pressTimer.current = null;
    pressOrigin.current = null;
  }

  return (
    <th
      ref={setNodeRef}
      style={style}
      tabIndex={menuEnabled ? 0 : undefined}
      title={menuEnabled ? "Right-click for table options" : undefined}
      onKeyDown={(event) => {
        if (!menuEnabled) return;
        if ((event.key === "F10" && event.shiftKey) || event.key === "ContextMenu") {
          event.preventDefault();
          const rect = event.currentTarget.getBoundingClientRect();
          onOpenMenu(event.currentTarget, rect.left, rect.bottom);
        }
      }}
      onPointerDown={(event: ReactPointerEvent<HTMLTableCellElement>) => {
        if (!menuEnabled || event.pointerType === "mouse") return;
        const cell = event.currentTarget;
        pressOrigin.current = { x: event.clientX, y: event.clientY };
        pressTimer.current = window.setTimeout(() => {
          openedByPress.current = true;
          onOpenMenu(cell, event.clientX, event.clientY);
          clearPress();
        }, LONG_PRESS_MS);
      }}
      onPointerMove={(event) => {
        const origin = pressOrigin.current;
        if (!origin) return;
        if (Math.abs(event.clientX - origin.x) > 8 || Math.abs(event.clientY - origin.y) > 8) {
          clearPress();
        }
      }}
      onPointerUp={clearPress}
      onPointerCancel={clearPress}
      onClickCapture={(event) => {
        if (!openedByPress.current) return;
        event.preventDefault();
        event.stopPropagation();
        openedByPress.current = false;
      }}
    >
      {reorder ? (
        <button
          type="button"
          className="gd-grid-drag"
          aria-label={`Reorder ${String(header.column.columnDef.header ?? header.column.id)}`}
          {...attributes}
          {...listeners}
        >
          ⋮⋮
        </button>
      ) : null}
      {children}
    </th>
  );
}

function SelectAllCheckbox({
  view,
}: {
  view: {
    current: {
      visibleIds: string[];
      selected: Set<string>;
      onChange?: (ids: string[]) => void;
    };
  };
}) {
  const ref = useRef<HTMLInputElement>(null);
  const visibleIds = view.current.visibleIds;
  const selectedVisible = visibleIds.filter((id) => view.current.selected.has(id)).length;
  const all = visibleIds.length > 0 && selectedVisible === visibleIds.length;
  const some = selectedVisible > 0 && !all;
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = some;
  }, [some]);
  return (
    <input
      ref={ref}
      type="checkbox"
      aria-label="Select all visible rows"
      checked={all}
      onClick={(event) => event.stopPropagation()}
      onChange={() => {
        const next = new Set(view.current.selected);
        if (all) {
          for (const id of view.current.visibleIds) next.delete(id);
        } else {
          for (const id of view.current.visibleIds) next.add(id);
        }
        view.current.onChange?.([...next]);
      }}
    />
  );
}

export function DataGrid<T>({
  gridId,
  columns,
  rows,
  rowKey,
  onRowClick,
  rowClassName,
  selectable = false,
  selectedIds,
  onSelectedIdsChange,
  density = "comfortable",
  exportCsv,
  features: featuresProp,
  mode = "client",
  server,
  toolbar,
  empty,
  maxHeight,
}: DataGridProps<T>) {
  const features = resolveFeatures(featuresProp);
  const rootRef = useRef<HTMLDivElement>(null);
  const scrollRef = useRef<HTMLDivElement>(null);
  const menuReturnRef = useRef<HTMLElement | null>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const menuHintId = `gd-grid-menu-hint-${gridId.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
  const columnKey = columns.map((col) => `${col.id}:${col.hidden ? 1 : 0}`).join("|");
  const selectLoadKey = columns
    .map((col) =>
      isSelectFilter(col) && col.filter.loadOptions
        ? `${col.id}:${col.filter.optionsKey ?? ""}`
        : "",
    )
    .join("|");
  const columnsRef = useRef(columns);
  columnsRef.current = columns;
  const defaults = useMemo(() => defaultLayout(columns), [columnKey]);
  const [layout, setLayout] = useState<DataGridLayout>(() => {
    const cached = parseLayout(readCachedLayout(gridId), defaults);
    return {
      ...cached,
      columnVisibility: ensureVisibleColumns(
        {
          ...defaults.columnVisibility,
          ...cached.columnVisibility,
        },
        columns,
      ),
    };
  });
  const [ready, setReady] = useState(false);
  const [chooserOpen, setChooserOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [menuPos, setMenuPos] = useState({ top: 0, left: 0 });
  const [menuCss, setMenuCss] = useState({ top: 0, left: 0 });
  const [clientFilters, setClientFilters] = useState<ColumnFiltersState>(() =>
    Object.entries(defaultFilterMap(columns)).map(([id, value]) => ({ id, value })),
  );
  const [headerRowHeight, setHeaderRowHeight] = useState(0);
  const [loadedSelectOptions, setLoadedSelectOptions] = useState<
    Record<string, DataGridSelectOption[]>
  >({});
  const headerRowRef = useRef<HTMLTableRowElement>(null);
  const saveTimer = useRef<number | null>(null);
  const skipSave = useRef(true);

  useLayoutEffect(() => {
    ensureGridStyles(rootRef.current);
  }, []);

  useEffect(() => {
    const loaders = columnsRef.current.filter(
      (col) => isSelectFilter(col) && col.filter.loadOptions,
    );
    if (loaders.length === 0) return;
    let cancelled = false;
    void Promise.all(
      loaders.map(async (col) => {
        if (!isSelectFilter(col) || !col.filter.loadOptions) {
          return [col.id, [] as DataGridSelectOption[]] as const;
        }
        const raw = await col.filter.loadOptions();
        return [col.id, normalizeSelectOptions(raw)] as const;
      }),
    )
      .then((entries) => {
        if (cancelled) return;
        setLoadedSelectOptions((prev) => {
          const next = { ...prev };
          for (const [id, options] of entries) next[id] = options;
          return next;
        });
      })
      .catch(() => {
        // Keep the last successful options if a reload fails.
      });
    return () => {
      cancelled = true;
    };
  }, [selectLoadKey]);

  useEffect(() => {
    let cancelled = false;
    skipSave.current = true;
    void loadGridLayout(gridId, defaults).then((next) => {
      if (cancelled) return;
      setLayout({
        ...next,
        columnVisibility: ensureVisibleColumns(
          {
            ...defaults.columnVisibility,
            ...next.columnVisibility,
          },
          columnsRef.current,
        ),
        columnOrder: mergeColumnOrder(
          next.columnOrder,
          columnsRef.current.map((col) => col.id),
        ),
      });
      setReady(true);
      queueMicrotask(() => {
        skipSave.current = false;
      });
    });
    return () => {
      cancelled = true;
    };
  }, [gridId, defaults, columnKey]);

  useEffect(() => {
    if (!ready || skipSave.current) return;
    if (saveTimer.current) window.clearTimeout(saveTimer.current);
    saveTimer.current = window.setTimeout(() => {
      void saveGridLayout(gridId, layout);
    }, SAVE_DEBOUNCE_MS);
    return () => {
      if (saveTimer.current) window.clearTimeout(saveTimer.current);
    };
  }, [gridId, layout, ready]);

  const columnMap = useMemo(() => {
    const map = new Map<string, DataGridColumn<T>>();
    for (const col of columns) map.set(col.id, col);
    return map;
  }, [columns]);

  const selectedSet = useMemo(() => new Set(selectedIds ?? []), [selectedIds]);
  const selectView = useRef({
    visibleIds: [] as string[],
    selected: selectedSet,
    onChange: onSelectedIdsChange,
  });

  const defs = useMemo<ColumnDef<T>[]>(
    () => {
      const dataDefs: ColumnDef<T>[] = columns.map((col) => ({
        id: col.id,
        accessorFn: (row: T) => resolveColumnValue(col, row),
        header: col.header,
        cell: ({ row }) =>
          col.cell
            ? col.cell(row.original)
            : formatColumnValue(resolveColumnValue(col, row.original)),
        sortingFn: (left, right, columnId) =>
          compareColumnValues(left.getValue(columnId), right.getValue(columnId)),
        filterFn: (row, columnId, filterValue) => {
          const raw = String(filterValue ?? "");
          if (typeof col.filter === "object" && col.filter.type === "date") {
            return dateFilterMatches(
              resolveColumnValue(col, row.original),
              raw,
              resolveDateFilter(col.filter),
              new Date(),
            );
          }
          return columnFilterMatches(
            formatColumnValue(row.getValue(columnId)),
            raw,
            isSelectFilter(col),
          );
        },
        enableSorting: features.sorting && col.sortable !== false,
        enableColumnFilter: features.filters && col.filterable !== false,
        enableHiding: true,
        enableResizing: features.resize,
        size: layout.columnSizing[col.id] ?? col.width ?? 160,
        minSize: 60,
      }));
      if (!selectable) return dataDefs;
      const selectDef: ColumnDef<T> = {
        id: SELECT_COLUMN_ID,
        header: () => <SelectAllCheckbox view={selectView} />,
        cell: ({ row }) => {
          const id = rowKey(row.original, row.index);
          const checked = selectView.current.selected.has(id);
          return (
            <input
              type="checkbox"
              aria-label={`Select row ${id}`}
              checked={checked}
              onClick={(event) => event.stopPropagation()}
              onChange={(event) => {
                const next = new Set(selectView.current.selected);
                if (event.target.checked) next.add(id);
                else next.delete(id);
                selectView.current.onChange?.([...next]);
              }}
            />
          );
        },
        enableSorting: false,
        enableColumnFilter: false,
        enableHiding: false,
        enableResizing: false,
        size: 36,
        minSize: 36,
        maxSize: 36,
      };
      return [selectDef, ...dataDefs];
    },
    [columns, features.filters, features.resize, features.sorting, layout.columnSizing, rowKey, selectable],
  );

  const sorting: SortingState =
    mode === "server"
      ? server?.sorting
        ? [{ id: server.sorting.id, desc: server.sorting.desc }]
        : []
      : layout.sorting;

  const visibility: VisibilityState = layout.columnVisibility;
  const table = useReactTable({
    data: rows,
    columns: defs,
    state: {
      sorting,
      columnVisibility: visibility,
      columnOrder: selectable
        ? [SELECT_COLUMN_ID, ...layout.columnOrder.filter((id) => id !== SELECT_COLUMN_ID)]
        : layout.columnOrder,
      columnSizing: layout.columnSizing,
      columnFilters: mode === "client" ? clientFilters : [],
    },
    onSortingChange: (updater) => {
      const next = typeof updater === "function" ? updater(sorting) : updater;
      const first = next[0];
      const sort: DataGridSort | null = first
        ? { id: first.id, desc: first.desc }
        : null;
      if (mode === "server" && server) {
        server.onChange(serverQuery(sort, server.filters));
        return;
      }
      setLayout((prev) => ({ ...prev, sorting: next }));
    },
    onColumnVisibilityChange: (updater) => {
      setLayout((prev) => {
        const next =
          typeof updater === "function"
            ? updater(prev.columnVisibility)
            : updater;
        return {
          ...prev,
          columnVisibility: ensureVisibleColumns(next, columnsRef.current),
        };
      });
    },
    onColumnOrderChange: (updater) => {
      setLayout((prev) => ({
        ...prev,
        columnOrder:
          typeof updater === "function" ? updater(prev.columnOrder) : updater,
      }));
    },
    onColumnSizingChange: (updater) => {
      setLayout((prev) => ({
        ...prev,
        columnSizing:
          typeof updater === "function" ? updater(prev.columnSizing) : updater,
      }));
    },
    onColumnFiltersChange: setClientFilters,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: mode === "client" ? getSortedRowModel() : undefined,
    getFilteredRowModel: mode === "client" ? getFilteredRowModel() : undefined,
    manualSorting: mode === "server",
    manualFiltering: mode === "server",
    manualPagination: mode === "server",
    columnResizeMode: "onChange",
    enableColumnResizing: features.resize,
    enableSorting: features.sorting,
    enableFilters: features.filters,
    enableHiding: features.columnChooser,
  });

  const visibleRows = table.getRowModel().rows;
  selectView.current = {
    visibleIds: visibleRows.map((row) => rowKey(row.original, row.index)),
    selected: selectedSet,
    onChange: onSelectedIdsChange,
  };
  const rowHeight = density === "compact" ? 32 : 44;
  const virtualize = features.virtualize && visibleRows.length > 20;
  const virtualizer = useVirtualizer({
    count: visibleRows.length,
    getScrollElement: () => scrollRef.current,
    estimateSize: () => rowHeight,
    overscan: 8,
    enabled: virtualize,
  });

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
  );

  function onDragEnd(event: DragEndEvent) {
    if (!features.reorder) return;
    const { active, over } = event;
    if (!over || active.id === over.id) return;
    setLayout((prev) => {
      const order = mergeColumnOrder(
        prev.columnOrder,
        columns.map((col) => col.id),
      );
      const oldIndex = order.indexOf(String(active.id));
      const newIndex = order.indexOf(String(over.id));
      if (oldIndex < 0 || newIndex < 0) return prev;
      return { ...prev, columnOrder: arrayMove(order, oldIndex, newIndex) };
    });
  }

  function serverQuery(
    sorting: DataGridSort | null,
    filters: Record<string, string>,
  ): DataGridServerQuery {
    const dateCol = activeDateColumn(columns);
    const next: DataGridServerQuery = { sorting, filters };
    if (dateCol && isDateFilter(dateCol)) {
      const bounds = dateFilterQuery(
        filters[dateCol.id] ?? filterDefault(dateCol),
        resolveDateFilter(dateCol.filter),
        new Date(),
      );
      if (bounds.since) next.since = bounds.since;
      if (bounds.until) next.until = bounds.until;
    }
    return next;
  }

  function emitServerQuery(next: DataGridServerQuery) {
    server?.onChange(next);
  }

  function restoredFilters(): Record<string, string> {
    return defaultFilterMap(columns);
  }

  function resetFiltersToDefaults() {
    const defaultsMap = restoredFilters();
    if (mode === "server" && server) {
      emitServerQuery(serverQuery(server.sorting, defaultsMap));
      return;
    }
    setClientFilters(
      Object.entries(defaultsMap).map(([id, value]) => ({ id, value })),
    );
  }

  function setFiltersVisible(visible: boolean) {
    setLayout((prev) => ({ ...prev, filtersVisible: visible }));
    if (!visible) resetFiltersToDefaults();
  }

  function resetColumns() {
    setLayout((prev) => ({
      ...defaults,
      sorting: prev.sorting,
      filtersVisible: prev.filtersVisible,
    }));
    resetFiltersToDefaults();
  }

  function visibleExportColumns(): DataGridColumn<T>[] {
    return table
      .getVisibleLeafColumns()
      .map((col) => columnMap.get(col.id))
      .filter((col): col is DataGridColumn<T> => Boolean(col));
  }

  function declaredExportColumns(): DataGridColumn<T>[] {
    return table
      .getAllLeafColumns()
      .map((col) => columnMap.get(col.id))
      .filter((col): col is DataGridColumn<T> => Boolean(col));
  }

  async function onExport() {
    const filename = exportFilename(exportCsv, gridId);
    const url = exportUrl(exportCsv);
    const cols = mode === "server" && url ? declaredExportColumns() : visibleExportColumns();
    if (mode === "server" && url) {
      const q = new URLSearchParams();
      q.set("columns", cols.map((col) => col.id).join(","));
      const sort = server?.sorting;
      if (sort) {
        q.set("sort", sort.id);
        q.set("order", sort.desc ? "desc" : "asc");
      }
      for (const [key, value] of Object.entries(server?.filters ?? {})) {
        if (!value) continue;
        const col = columnMap.get(key);
        if (col && isDateFilter(col)) continue;
        q.set(key, value);
      }
      const dateCol = activeDateColumn(columns);
      if (dateCol && isDateFilter(dateCol)) {
        const bounds = dateFilterQuery(
          server?.filters[dateCol.id] ?? filterDefault(dateCol),
          resolveDateFilter(dateCol.filter),
          new Date(),
        );
        if (bounds.since) q.set("since", bounds.since);
        if (bounds.until) q.set("until", bounds.until);
      } else {
        if (server?.since) q.set("since", server.since);
        if (server?.until) q.set("until", server.until);
      }
      const join = url.includes("?") ? "&" : "?";
      await downloadCsvUrl(`${url}${join}${q.toString()}`, filename);
      return;
    }
    const exportRows =
      mode === "client" ? visibleRows.map((row) => row.original) : rows;
    downloadCsv(filename, buildCsv(cols, exportRows));
  }

  function onFilterChange(columnId: string, value: string) {
    if (mode === "server" && server) {
      emitServerQuery(
        serverQuery(server.sorting, { ...server.filters, [columnId]: value }),
      );
      return;
    }
    table.getColumn(columnId)?.setFilterValue(value || undefined);
  }

  function filterValue(columnId: string): string {
    const col = columnMap.get(columnId);
    const fallback = col ? filterDefault(col) : "";
    if (mode === "server") {
      const current = server?.filters[columnId];
      return current == null || current === "" ? fallback : current;
    }
    const value = table.getColumn(columnId)?.getFilterValue();
    return typeof value === "string" && value ? value : fallback;
  }

  const showReset =
    features.columnChooser ||
    features.resize ||
    features.reorder;
  const showMenu =
    showReset || features.columnChooser || features.filters || exportEnabled(exportCsv);
  const filtersVisible = features.filters && layout.filtersVisible;
  const dateColumn = activeDateColumn(columns);
  const dateIndicator =
    dateColumn &&
    isDateFilter(dateColumn) &&
    !filtersVisible &&
    dateFilterIsActive(filterValue(dateColumn.id), resolveDateFilter(dateColumn.filter))
      ? dateFilterLabel(filterValue(dateColumn.id), resolveDateFilter(dateColumn.filter))
      : "";
  const showHeader = Boolean(toolbar) || Boolean(dateIndicator);

  function closeMenu() {
    setMenuOpen(false);
    setChooserOpen(false);
  }

  function openMenuAt(x: number, y: number, origin?: HTMLElement | null) {
    if (origin) menuReturnRef.current = origin;
    setMenuPos({ top: y, left: x });
    const anchor = rootRef.current;
    setMenuCss(anchor ? fixedPositionForViewportPoint(anchor, x, y) : { top: y, left: x });
    setMenuOpen(true);
  }

  function menuItems(): HTMLElement[] {
    if (!menuRef.current) return [];
    return Array.from(
      menuRef.current.querySelectorAll<HTMLElement>(
        '[role="menuitem"], .gd-grid-chip',
      ),
    );
  }

  useLayoutEffect(() => {
    if (!menuOpen || !menuRef.current) return;
    const menu = menuRef.current;
    const rect = menu.getBoundingClientRect();
    const pad = 8;
    let left = menuPos.left;
    let top = menuPos.top;
    if (left + rect.width > window.innerWidth - pad) {
      left = Math.max(pad, window.innerWidth - rect.width - pad);
    }
    if (top + rect.height > window.innerHeight - pad) {
      top = Math.max(pad, window.innerHeight - rect.height - pad);
    }
    if (left < pad) left = pad;
    if (top < pad) top = pad;
    if (left !== menuPos.left || top !== menuPos.top) {
      setMenuPos({ top, left });
      return;
    }
    const css = fixedPositionForViewportPoint(menu, left, top);
    if (css.left !== menuCss.left || css.top !== menuCss.top) {
      setMenuCss(css);
    }
  }, [menuOpen, chooserOpen, menuPos.left, menuPos.top, menuCss.left, menuCss.top]);

  useEffect(() => {
    if (!menuOpen) return;
    menuRef.current?.querySelector<HTMLElement>('[role="menuitem"]')?.focus();
  }, [menuOpen]);

  useEffect(() => {
    if (!menuOpen) return;
    function onPointerDown(event: PointerEvent) {
      const path = event.composedPath();
      if (menuRef.current && path.includes(menuRef.current)) return;
      closeMenu();
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        event.preventDefault();
        closeMenu();
        menuReturnRef.current?.focus();
        return;
      }
      if (!menuRef.current) return;
      const items = menuItems();
      if (items.length === 0) return;
      const root = menuRef.current.getRootNode();
      const active =
        root instanceof ShadowRoot || root instanceof Document
          ? root.activeElement
          : document.activeElement;
      const index = items.findIndex((item) => item === active);
      if (event.key === "ArrowDown") {
        event.preventDefault();
        items[(index + 1 + items.length) % items.length]?.focus();
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        items[(index - 1 + items.length) % items.length]?.focus();
      } else if (event.key === "Home") {
        event.preventDefault();
        items[0]?.focus();
      } else if (event.key === "End") {
        event.preventDefault();
        items[items.length - 1]?.focus();
      } else if (event.key === "ArrowRight" && active instanceof HTMLElement) {
        if (active.getAttribute("aria-haspopup") === "true") {
          event.preventDefault();
          setChooserOpen(true);
          queueMicrotask(() => {
            menuRef.current?.querySelector<HTMLElement>(".gd-grid-chip")?.focus();
          });
        } else if (active.classList.contains("gd-grid-chip")) {
          event.preventDefault();
          items[(index + 1 + items.length) % items.length]?.focus();
        }
      } else if (event.key === "ArrowLeft") {
        event.preventDefault();
        if (active instanceof HTMLElement && active.classList.contains("gd-grid-chip")) {
          items[(index - 1 + items.length) % items.length]?.focus();
        } else {
          setChooserOpen(false);
        }
      }
    }
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [menuOpen]);
  const headers = table.getHeaderGroups()[0]?.headers ?? [];

  useLayoutEffect(() => {
    const row = headerRowRef.current;
    if (!row) return;
    const update = () => setHeaderRowHeight(row.offsetHeight);
    update();
    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(update);
    observer.observe(row);
    return () => observer.disconnect();
  }, [density, columnKey, layout.columnSizing, features.reorder, features.filters, filtersVisible]);

  const serverRef = useRef(server);
  serverRef.current = server;

  useEffect(() => {
    if (mode !== "server") return;
    const el = scrollRef.current;
    if (!el) return;
    const maybeLoadMore = () => {
      const current = serverRef.current;
      if (!current || !current.hasMore || current.loading || current.error) return;
      const remaining = el.scrollHeight - el.scrollTop - el.clientHeight;
      if (remaining <= el.clientHeight) current.onLoadMore();
    };
    el.addEventListener("scroll", maybeLoadMore);
    maybeLoadMore();
    return () => el.removeEventListener("scroll", maybeLoadMore);
  }, [mode, rows.length, server?.hasMore, server?.loading, server?.error]);

  function showingLabel(): string {
    const shown = rows.length.toLocaleString("en-US");
    if (mode !== "server" || server?.total == null) return `Showing ${shown}`;
    const total = server.total.toLocaleString("en-US");
    return server.totalCapped
      ? `Showing ${shown} of ${total}+`
      : `Showing ${shown} of ${total}`;
  }

  function renderBodyRow(index: number) {
    const row = visibleRows[index];
    if (!row) return null;
    const original = row.original;
    const extra = rowClassName?.(original);
    const clickable = Boolean(onRowClick);
    const className = [clickable ? "clickable" : "", extra]
      .filter(Boolean)
      .join(" ");
    return (
      <tr
        key={rowKey(original, index)}
        className={className || undefined}
        onClick={
          onRowClick
            ? (event: MouseEvent<HTMLTableRowElement>) => {
                if (isInteractiveTarget(event.target)) return;
                onRowClick(original);
              }
            : undefined
        }
      >
        {row.getVisibleCells().map((cell) => (
          <td key={cell.id} style={{ width: cell.column.getSize() }}>
            {flexRender(cell.column.columnDef.cell, cell.getContext())}
          </td>
        ))}
      </tr>
    );
  }

  const virtualItems = virtualize ? virtualizer.getVirtualItems() : [];
  const paddingTop = virtualize && virtualItems.length ? virtualItems[0].start : 0;
  const paddingBottom =
    virtualize && virtualItems.length
      ? virtualizer.getTotalSize() - virtualItems[virtualItems.length - 1].end
      : 0;

  return (
    <div
      ref={rootRef}
      className={`gd-grid gd-grid-${density}`}
      data-grid-id={gridId}
    >
      {showMenu ? (
        <span id={menuHintId} className="gd-sr-only">
          Press Shift+F10 for table options
        </span>
      ) : null}
      {showHeader ? (
        <div className="gd-grid-header">
          {toolbar ? <div className="gd-grid-toolbar">{toolbar}</div> : <span />}
          {dateIndicator ? (
            <span className="gd-grid-date-indicator">{dateIndicator}</span>
          ) : null}
        </div>
      ) : null}
      {menuOpen && rootRef.current
        ? createPortal(
        <div
          ref={menuRef}
          className="gd-grid-menu"
          role="menu"
          aria-label="Grid actions"
          style={{ top: menuCss.top, left: menuCss.left }}
        >
          {features.columnChooser ? (
            <button
              type="button"
              role="menuitem"
              aria-haspopup="true"
              aria-expanded={chooserOpen}
              onClick={() => setChooserOpen((open) => !open)}
            >
              Columns
            </button>
          ) : null}
          {features.columnChooser && chooserOpen ? (
            <div className="gd-grid-chooser" role="group" aria-label="Visible columns">
              {table.getAllLeafColumns().map((column) => {
                const def = columnMap.get(column.id);
                if (!def) return null;
                const visible = column.getIsVisible();
                const lastVisible =
                  visible && table.getVisibleLeafColumns().length <= 1;
                return (
                  <button
                    key={column.id}
                    type="button"
                    className="gd-grid-chip"
                    aria-pressed={visible}
                    aria-disabled={lastVisible || undefined}
                    aria-label={
                      visible ? `Hide column ${def.header}` : `Show column ${def.header}`
                    }
                    title={
                      lastVisible
                        ? "At least one column must stay visible"
                        : undefined
                    }
                    onClick={() => {
                      if (lastVisible) return;
                      column.toggleVisibility(!visible);
                    }}
                    onKeyDown={(event) => {
                      if (
                        lastVisible &&
                        (event.key === " " || event.key === "Enter")
                      ) {
                        event.preventDefault();
                      }
                    }}
                  >
                    <svg
                      className="gd-grid-chip-check"
                      viewBox="0 0 16 16"
                      width="10"
                      height="10"
                      aria-hidden="true"
                    >
                      <path
                        d="M3.5 8.5 6.5 11.5 12.5 4.5"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                      />
                    </svg>
                    {def.header}
                  </button>
                );
              })}
            </div>
          ) : null}
          {features.filters ? (
            <button
              type="button"
              role="menuitem"
              onClick={() => {
                setFiltersVisible(!layout.filtersVisible);
                closeMenu();
              }}
            >
              {layout.filtersVisible ? "Hide filters" : "Show filters"}
            </button>
          ) : null}
          {showReset ? (
            <button
              type="button"
              role="menuitem"
              onClick={() => {
                resetColumns();
                closeMenu();
              }}
            >
              Reset columns
            </button>
          ) : null}
          {exportEnabled(exportCsv) ? (
            <button
              type="button"
              role="menuitem"
              onClick={() => {
                closeMenu();
                void onExport();
              }}
            >
              Export CSV
            </button>
          ) : null}
        </div>,
            gridOverlayRoot(rootRef.current),
          )
        : null}
      <div
        ref={scrollRef}
        className={`gd-table-wrap${virtualize ? " gd-grid-virtual" : ""}`}
        style={
          {
            maxHeight: cssMaxHeight(maxHeight),
            "--gd-grid-header-row-height": `${headerRowHeight}px`,
          } as CSSProperties
        }
      >
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragEnd={onDragEnd}
        >
          <table className="gd-table">
            <thead>
              <tr
                ref={headerRowRef}
                aria-haspopup={showMenu ? "menu" : undefined}
                aria-describedby={showMenu ? menuHintId : undefined}
                title={showMenu ? "Right-click for table options" : undefined}
                onContextMenu={(event) => {
                  if (!showMenu) return;
                  event.preventDefault();
                  const cell =
                    event.target instanceof Element
                      ? event.target.closest("th")
                      : null;
                  const origin =
                    cell instanceof HTMLElement
                      ? cell
                      : headerRowRef.current?.querySelector("th");
                  openMenuAt(
                    event.clientX,
                    event.clientY,
                    origin instanceof HTMLElement ? origin : null,
                  );
                }}
              >
                <SortableContext
                  items={headers.map((header) => header.column.id)}
                  strategy={horizontalListSortingStrategy}
                >
                  {headers.map((header) => {
                    const def = columnMap.get(header.column.id);
                    const sorted = header.column.getIsSorted();
                    return (
                      <SortableHeader
                        key={header.id}
                        header={header}
                        reorder={features.reorder && header.column.id !== SELECT_COLUMN_ID}
                        menuEnabled={showMenu}
                        onOpenMenu={(cell, x, y) => openMenuAt(x, y, cell)}
                      >
                        <span
                          className={
                            header.column.getCanSort() ? "gd-grid-sortable" : undefined
                          }
                          onClick={
                            header.column.getCanSort()
                              ? header.column.getToggleSortingHandler()
                              : undefined
                          }
                        >
                          {flexRender(
                            header.column.columnDef.header,
                            header.getContext(),
                          )}
                          {sorted === "asc" ? " ↑" : sorted === "desc" ? " ↓" : ""}
                        </span>
                        {features.resize && header.column.getCanResize() ? (
                          <span
                            className="gd-grid-resizer"
                            onMouseDown={header.getResizeHandler()}
                            onTouchStart={header.getResizeHandler()}
                            onClick={(event) => event.stopPropagation()}
                          />
                        ) : null}
                        {def ? null : null}
                      </SortableHeader>
                    );
                  })}
                </SortableContext>
              </tr>
              {filtersVisible ? (
                <tr className="gd-grid-filter-row">
                  {headers.map((header) => {
                    const def = columnMap.get(header.column.id);
                    const label = `Filter ${def?.header ?? header.column.id}`;
                    return (
                      <th key={`${header.id}-filter`}>
                        {header.column.getCanFilter() && def ? (
                          isDateFilter(def) ? (
                            <DateFilter
                              label={label}
                              value={filterValue(header.column.id)}
                              filter={def.filter}
                              onChange={(next) => onFilterChange(header.column.id, next)}
                            />
                          ) : isSelectFilter(def) ? (
                            <select
                              aria-label={label}
                              value={filterValue(header.column.id)}
                              onChange={(event) =>
                                onFilterChange(header.column.id, event.target.value)
                              }
                            >
                              <option value="">Any</option>
                              {renderSelectFilterOptions(
                                withSelectedSelectOption(
                                  selectOptionsForColumn(
                                    def,
                                    rows,
                                    mode,
                                    isSelectFilter(def) && def.filter.loadOptions
                                      ? loadedSelectOptions[def.id]
                                      : undefined,
                                  ),
                                  filterValue(header.column.id),
                                ),
                              )}
                            </select>
                          ) : (
                            <span className="gd-grid-filter">
                              <FilterIcon />
                              <input
                                aria-label={label}
                                value={filterValue(header.column.id)}
                                onChange={(event) =>
                                  onFilterChange(header.column.id, event.target.value)
                                }
                              />
                            </span>
                          )
                        ) : null}
                      </th>
                    );
                  })}
                </tr>
              ) : null}
            </thead>
            <tbody>
              {visibleRows.length === 0 && !(mode === "server" && server?.loading) ? (
                <tr className="gd-grid-empty-row">
                  <td colSpan={Math.max(1, headers.length)}>
                    <div className="gd-grid-empty">{empty ?? "No matching rows"}</div>
                  </td>
                </tr>
              ) : visibleRows.length === 0 ? null : virtualize ? (
                <>
                  {paddingTop > 0 ? (
                    <tr>
                      <td
                        colSpan={headers.length}
                        style={{ height: paddingTop, padding: 0, border: 0 }}
                      />
                    </tr>
                  ) : null}
                  {virtualItems.map((item) => renderBodyRow(item.index))}
                  {paddingBottom > 0 ? (
                    <tr>
                      <td
                        colSpan={headers.length}
                        style={{ height: paddingBottom, padding: 0, border: 0 }}
                      />
                    </tr>
                  ) : null}
                </>
              ) : (
                visibleRows.map((_, index) => renderBodyRow(index))
              )}
              {mode === "server" && server?.loading ? (
                <tr className="gd-grid-status-row">
                  <td colSpan={Math.max(1, headers.length)}>Loading more…</td>
                </tr>
              ) : null}
              {mode === "server" && server?.error ? (
                <tr className="gd-grid-status-row">
                  <td colSpan={Math.max(1, headers.length)}>
                    <span>{server.error}</span>{" "}
                    <button
                      type="button"
                      className="gd-btn"
                      onClick={() => (server.onRetry ?? server.onLoadMore)()}
                    >
                      Retry
                    </button>
                  </td>
                </tr>
              ) : null}
              {mode === "server" &&
              server &&
              !server.hasMore &&
              !server.loading &&
              !server.error &&
              visibleRows.length > 0 ? (
                <tr className="gd-grid-status-row">
                  <td colSpan={Math.max(1, headers.length)}>End of results</td>
                </tr>
              ) : null}
            </tbody>
          </table>
        </DndContext>
      </div>
      {mode === "server" ? (
        <div className="gd-grid-status">{showingLabel()}</div>
      ) : null}
    </div>
  );
}
