import type { ReactNode } from "react";

type Column<T> = {
  header: string;
  cell: (row: T) => ReactNode;
};

type TableProps<T> = {
  columns: Column<T>[];
  rows: T[];
  rowKey: (row: T, index: number) => string;
  onRowClick?: (row: T) => void;
  rowClassName?: (row: T) => string | undefined;
};

/** Simple data table used by the admin lists. */
export function Table<T>({
  columns,
  rows,
  rowKey,
  onRowClick,
  rowClassName,
}: TableProps<T>) {
  return (
    <div className="gd-table-wrap">
      <table className="gd-table">
        <thead>
          <tr>
            {columns.map((col) => (
              <th key={col.header}>{col.header}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, index) => {
            const extra = rowClassName?.(row);
            const clickable = Boolean(onRowClick);
            const className = [clickable ? "clickable" : "", extra]
              .filter(Boolean)
              .join(" ");
            return (
              <tr
                key={rowKey(row, index)}
                className={className || undefined}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
              >
                {columns.map((col) => (
                  <td key={col.header}>{col.cell(row)}</td>
                ))}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
