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
  type KeyboardEvent as ReactKeyboardEvent,
  type MouseEvent,
  type ReactNode,
} from "react";
import { buildCsv, cellCsvValue, downloadCsv, downloadCsvUrl } from "./csv";
import {
  defaultLayout,
  mergeColumnOrder,
  parseLayout,
  readCachedLayout,
} from "./layout";
import { loadGridLayout, saveGridLayout } from "./prefs";
import { ensureGridStyles } from "./styles";
import {
  DEFAULT_FEATURES,
  DEFAULT_PAGE_SIZE,
  type DataGridColumn,
  type DataGridExportCsv,
  type DataGridLayout,
  type DataGridProps,
  type DataGridSort,
} from "./types";

const SAVE_DEBOUNCE_MS = 400;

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

function SortableHeader<T>({
  header,
  reorder,
  children,
}: {
  header: Header<T, unknown>;
  reorder: boolean;
  children: ReactNode;
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } =
    useSortable({ id: header.column.id, disabled: !reorder });
  const pinned = header.column.getIsPinned();
  const style: CSSProperties = {
    width: header.getSize(),
    transform: CSS.Translate.toString(transform),
    transition,
    opacity: isDragging ? 0.7 : 1,
  };
  return (
    <th
      ref={setNodeRef}
      style={style}
      className={
        pinned === "left"
          ? "gd-grid-pin-left"
          : pinned === "right"
            ? "gd-grid-pin-right"
            : undefined
      }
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

export function DataGrid<T>({
  gridId,
  columns,
  rows,
  rowKey,
  onRowClick,
  rowClassName,
  density = "comfortable",
  exportCsv,
  features: featuresProp,
  mode = "client",
  server,
  toolbar,
  empty,
}: DataGridProps<T>) {
  const features = resolveFeatures(featuresProp);
  const rootRef = useRef<HTMLDivElement>(null);
  const scrollRef = useRef<HTMLDivElement>(null);
  const moreBtnRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const defaults = useMemo(() => defaultLayout(columns), [columns]);
  const [layout, setLayout] = useState<DataGridLayout>(() =>
    parseLayout(readCachedLayout(gridId), defaults),
  );
  const [ready, setReady] = useState(false);
  const [chooserOpen, setChooserOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [menuPos, setMenuPos] = useState({ top: 0, left: 0 });
  const [clientFilters, setClientFilters] = useState<ColumnFiltersState>([]);
  const saveTimer = useRef<number | null>(null);
  const skipSave = useRef(true);

  useLayoutEffect(() => {
    ensureGridStyles(rootRef.current);
  }, []);

  useEffect(() => {
    let cancelled = false;
    skipSave.current = true;
    void loadGridLayout(gridId, defaults).then((next) => {
      if (cancelled) return;
      setLayout({
        ...next,
        columnOrder: mergeColumnOrder(
          next.columnOrder,
          columns.map((col) => col.id),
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
  }, [gridId, defaults, columns]);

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

  const defs = useMemo<ColumnDef<T>[]>(
    () =>
      columns.map((col) => ({
        id: col.id,
        accessorFn: (row: T) =>
          col.accessor ? col.accessor(row) : cellCsvValue(col, row),
        header: col.header,
        cell: ({ row }) => col.cell(row.original),
        enableSorting: features.sorting && col.enableSorting !== false,
        enableColumnFilter: features.filters && col.enableFilter !== false,
        enableHiding: col.enableHiding !== false,
        enableResizing: features.resize,
        size: layout.columnSizing[col.id] ?? col.size ?? 160,
        minSize: col.minSize ?? 60,
      })),
    [columns, features.filters, features.resize, features.sorting, layout.columnSizing],
  );

  const sorting: SortingState =
    mode === "server"
      ? server?.sorting
        ? [{ id: server.sorting.id, desc: server.sorting.desc }]
        : []
      : layout.sorting;

  const visibility: VisibilityState = layout.columnVisibility;
  const pageSize = mode === "server" ? (server?.pageSize ?? layout.pageSize) : layout.pageSize;
  const pageIndex = mode === "server" ? (server?.pageIndex ?? 0) : 0;

  const table = useReactTable({
    data: rows,
    columns: defs,
    state: {
      sorting,
      columnVisibility: visibility,
      columnOrder: layout.columnOrder,
      columnSizing: layout.columnSizing,
      columnPinning: layout.columnPinning,
      columnFilters: mode === "client" ? clientFilters : [],
    },
    onSortingChange: (updater) => {
      const next = typeof updater === "function" ? updater(sorting) : updater;
      const first = next[0];
      const sort: DataGridSort | null = first
        ? { id: first.id, desc: first.desc }
        : null;
      if (mode === "server" && server) {
        server.onChange({
          total: server.total,
          pageIndex: 0,
          pageSize,
          sorting: sort,
          filters: server.filters,
        });
        return;
      }
      setLayout((prev) => ({ ...prev, sorting: next }));
    },
    onColumnVisibilityChange: (updater) => {
      setLayout((prev) => ({
        ...prev,
        columnVisibility:
          typeof updater === "function"
            ? updater(prev.columnVisibility)
            : updater,
      }));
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
    onColumnPinningChange: (updater) => {
      setLayout((prev) => ({
        ...prev,
        columnPinning:
          typeof updater === "function"
            ? (updater(prev.columnPinning) as DataGridLayout["columnPinning"])
            : (updater as DataGridLayout["columnPinning"]),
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
    enableColumnPinning: features.pinning,
  });

  const visibleRows = table.getRowModel().rows;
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

  function resetColumns() {
    setLayout((prev) => ({
      ...defaults,
      sorting: prev.sorting,
      pageSize: prev.pageSize,
    }));
  }

  function visibleExportColumns(): DataGridColumn<T>[] {
    return table
      .getVisibleLeafColumns()
      .map((col) => columnMap.get(col.id))
      .filter((col): col is DataGridColumn<T> => Boolean(col));
  }

  async function onExport() {
    const filename = exportFilename(exportCsv, gridId);
    const cols = visibleExportColumns();
    const url = exportUrl(exportCsv);
    if (mode === "server" && url) {
      const q = new URLSearchParams();
      q.set("columns", cols.map((col) => col.id).join(","));
      const sort = server?.sorting;
      if (sort) {
        q.set("sort", sort.id);
        q.set("order", sort.desc ? "desc" : "asc");
      }
      for (const [key, value] of Object.entries(server?.filters ?? {})) {
        if (value) q.set(key, value);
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
      server.onChange({
        total: server.total,
        pageIndex: 0,
        pageSize,
        sorting: server.sorting,
        filters: { ...server.filters, [columnId]: value },
      });
      return;
    }
    table.getColumn(columnId)?.setFilterValue(value || undefined);
  }

  function filterValue(columnId: string): string {
    if (mode === "server") return server?.filters[columnId] ?? "";
    const value = table.getColumn(columnId)?.getFilterValue();
    return typeof value === "string" ? value : "";
  }

  function hasActiveFilters(): boolean {
    if (mode === "server") {
      return Object.values(server?.filters ?? {}).some((value) => Boolean(value));
    }
    return clientFilters.some((filter) => {
      const value = filter.value;
      return typeof value === "string" ? value.length > 0 : value != null;
    });
  }

  function clearFilters() {
    if (mode === "server" && server) {
      server.onChange({
        total: server.total,
        pageIndex: 0,
        pageSize,
        sorting: server.sorting,
        filters: {},
      });
      return;
    }
    setClientFilters([]);
  }

  const showReset =
    features.columnChooser ||
    features.resize ||
    features.reorder ||
    features.pinning;
  const showMenu =
    showReset || features.columnChooser || exportEnabled(exportCsv);
  const showHeader = showMenu || Boolean(toolbar);
  const filtersActive = hasActiveFilters();

  function closeMenu() {
    setMenuOpen(false);
    setChooserOpen(false);
  }

  function openMenuAt(x: number, y: number) {
    setMenuPos({ top: y, left: x });
    setMenuOpen(true);
  }

  function openMenuFromButton() {
    const rect = moreBtnRef.current?.getBoundingClientRect();
    if (!rect) {
      openMenuAt(8, 8);
      return;
    }
    openMenuAt(rect.right, rect.bottom + 4);
  }

  function menuItems(): HTMLElement[] {
    if (!menuRef.current) return [];
    return Array.from(
      menuRef.current.querySelectorAll<HTMLElement>('[role="menuitem"]'),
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
    }
  }, [menuOpen, chooserOpen, menuPos.left, menuPos.top]);

  useEffect(() => {
    if (!menuOpen) return;
    menuRef.current?.querySelector<HTMLElement>('[role="menuitem"]')?.focus();
  }, [menuOpen]);

  useEffect(() => {
    if (!menuOpen) return;
    function onPointerDown(event: PointerEvent) {
      const path = event.composedPath();
      if (menuRef.current && path.includes(menuRef.current)) return;
      if (moreBtnRef.current && path.includes(moreBtnRef.current)) return;
      closeMenu();
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        event.preventDefault();
        closeMenu();
        moreBtnRef.current?.focus();
        return;
      }
      if (!menuRef.current) return;
      const items = menuItems();
      if (items.length === 0) return;
      const active = document.activeElement;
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
        }
      } else if (event.key === "ArrowLeft") {
        event.preventDefault();
        setChooserOpen(false);
      }
    }
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [menuOpen]);
  const total = mode === "server" ? (server?.total ?? rows.length) : visibleRows.length;
  const pageCount = Math.max(1, Math.ceil(total / Math.max(1, pageSize)));

  const headers = table.getHeaderGroups()[0]?.headers ?? [];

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
        {row.getVisibleCells().map((cell) => {
          const pinned = cell.column.getIsPinned();
          return (
            <td
              key={cell.id}
              style={{ width: cell.column.getSize() }}
              className={
                pinned === "left"
                  ? "gd-grid-pin-left"
                  : pinned === "right"
                    ? "gd-grid-pin-right"
                    : undefined
              }
            >
              {flexRender(cell.column.columnDef.cell, cell.getContext())}
            </td>
          );
        })}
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
      {showHeader ? (
        <div className="gd-grid-header">
          {toolbar ? <div className="gd-grid-toolbar">{toolbar}</div> : <span />}
          {showMenu ? (
            <button
              ref={moreBtnRef}
              type="button"
              className="gd-grid-more"
              aria-label="Grid actions"
              aria-haspopup="menu"
              aria-expanded={menuOpen}
              onClick={() => {
                if (menuOpen) closeMenu();
                else openMenuFromButton();
              }}
              onKeyDown={(event: ReactKeyboardEvent<HTMLButtonElement>) => {
                if (event.key === "ArrowDown" || event.key === "Enter" || event.key === " ") {
                  event.preventDefault();
                  openMenuFromButton();
                }
              }}
            >
              ⋯
            </button>
          ) : null}
        </div>
      ) : null}
      {menuOpen ? (
        <div
          ref={menuRef}
          className="gd-grid-menu"
          role="menu"
          aria-label="Grid actions"
          style={{ top: menuPos.top, left: menuPos.left }}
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
            <div className="gd-grid-chooser" role="group" aria-label="Column visibility">
              {table.getAllLeafColumns().map((column) => {
                const def = columnMap.get(column.id);
                if (!def || def.enableHiding === false) return null;
                return (
                  <label key={column.id}>
                    <input
                      type="checkbox"
                      checked={column.getIsVisible()}
                      onChange={column.getToggleVisibilityHandler()}
                    />
                    {def.header}
                    {features.pinning ? (
                      <span className="gd-grid-pin">
                        <button
                          type="button"
                          onClick={() =>
                            column.pin(column.getIsPinned() === "left" ? false : "left")
                          }
                        >
                          Pin left
                        </button>
                        <button
                          type="button"
                          onClick={() =>
                            column.pin(column.getIsPinned() === "right" ? false : "right")
                          }
                        >
                          Pin right
                        </button>
                      </span>
                    ) : null}
                  </label>
                );
              })}
            </div>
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
        </div>
      ) : null}
      <div
        ref={scrollRef}
        className={`gd-table-wrap${virtualize ? " gd-grid-virtual" : ""}`}
      >
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragEnd={onDragEnd}
        >
          <table className="gd-table">
            <thead>
              <tr
                onContextMenu={(event) => {
                  if (!showMenu) return;
                  event.preventDefault();
                  openMenuAt(event.clientX, event.clientY);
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
                        reorder={features.reorder}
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
              {features.filters ? (
                <tr className="gd-grid-filter-row">
                  {headers.map((header) => (
                    <th key={`${header.id}-filter`}>
                      {header.column.getCanFilter() ? (
                        <input
                          aria-label={`Filter ${columnMap.get(header.column.id)?.header ?? header.column.id}`}
                          value={filterValue(header.column.id)}
                          onChange={(event) =>
                            onFilterChange(header.column.id, event.target.value)
                          }
                        />
                      ) : null}
                    </th>
                  ))}
                </tr>
              ) : null}
            </thead>
            <tbody>
              {visibleRows.length === 0 ? (
                <tr className="gd-grid-empty-row">
                  <td colSpan={Math.max(1, headers.length)}>
                    <div className="gd-grid-empty">
                      {empty ?? "No matching rows"}
                      {filtersActive ? (
                        <button type="button" className="gd-btn" onClick={clearFilters}>
                          Clear filters
                        </button>
                      ) : null}
                    </div>
                  </td>
                </tr>
              ) : virtualize ? (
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
            </tbody>
          </table>
        </DndContext>
      </div>
      {mode === "server" && server ? (
        <div className="gd-grid-pager">
          <button
            type="button"
            className="gd-btn"
            disabled={pageIndex <= 0}
            onClick={() =>
              server.onChange({
                total: server.total,
                pageIndex: pageIndex - 1,
                pageSize,
                sorting: server.sorting,
                filters: server.filters,
              })
            }
          >
            Previous
          </button>
          <span>
            Page {pageIndex + 1} of {pageCount} ({total} rows)
          </span>
          <button
            type="button"
            className="gd-btn"
            disabled={pageIndex + 1 >= pageCount}
            onClick={() =>
              server.onChange({
                total: server.total,
                pageIndex: pageIndex + 1,
                pageSize,
                sorting: server.sorting,
                filters: server.filters,
              })
            }
          >
            Next
          </button>
          <label>
            Page size{" "}
            <select
              value={pageSize}
              onChange={(event) => {
                const nextSize = Number(event.target.value) || DEFAULT_PAGE_SIZE;
                setLayout((prev) => ({ ...prev, pageSize: nextSize }));
                server.onChange({
                  total: server.total,
                  pageIndex: 0,
                  pageSize: nextSize,
                  sorting: server.sorting,
                  filters: server.filters,
                });
              }}
            >
              {[25, 50, 100, 200].map((size) => (
                <option key={size} value={size}>
                  {size}
                </option>
              ))}
            </select>
          </label>
        </div>
      ) : null}
    </div>
  );
}
