import { useEffect, useId, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  RANGE_OPTION,
  decodeRange,
  encodeRange,
  formatRangeLabel,
  isRangeValue,
  resolveDateFilter,
} from "./dateRange";
import { gridOverlayRoot } from "./overlay";
import type { DataGridDateFilter } from "./types";

function focusable(root: HTMLElement): HTMLElement[] {
  return Array.from(
    root.querySelectorAll<HTMLElement>(
      'button, input, select, textarea, [tabindex]:not([tabindex="-1"])',
    ),
  ).filter((el) => !el.hasAttribute("disabled"));
}

export function DateFilter({
  label,
  value,
  filter,
  onChange,
}: {
  label: string;
  value: string;
  filter: DataGridDateFilter;
  onChange: (next: string) => void;
}) {
  const spec = resolveDateFilter(filter);
  const selectRef = useRef<HTMLSelectElement>(null);
  const dialogRef = useRef<HTMLDivElement>(null);
  const titleId = useId();
  const [open, setOpen] = useState(false);
  const applied = decodeRange(value);
  const [start, setStart] = useState(applied?.start ?? "");
  const [end, setEnd] = useState(applied?.end ?? "");
  const [error, setError] = useState("");

  const selectValue = isRangeValue(value) ? value : value || spec.defaultValue || "all";

  function closeDialog() {
    setOpen(false);
    setError("");
    queueMicrotask(() => selectRef.current?.focus());
  }

  function openDialog() {
    const current = decodeRange(value);
    setStart(current?.start ?? "");
    setEnd(current?.end ?? "");
    setError("");
    setOpen(true);
  }

  function applyRange() {
    if (start && end) {
      const startDate = new Date(start);
      const endDate = new Date(end);
      if (Number.isNaN(startDate.getTime()) || Number.isNaN(endDate.getTime())) {
        setError("Enter a valid start and end time");
        return;
      }
      if (startDate.getTime() > endDate.getTime()) {
        setError("Start time must be before or equal to end time");
        return;
      }
    }
    if (!start && !end) {
      setError("Enter a start or end time");
      return;
    }
    onChange(encodeRange(start, end));
    closeDialog();
  }

  useEffect(() => {
    if (!open) return;
    const dialog = dialogRef.current;
    const first = dialog ? focusable(dialog)[0] : null;
    first?.focus();
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        event.preventDefault();
        closeDialog();
        return;
      }
      if (event.key !== "Tab" || !dialogRef.current) return;
      const items = focusable(dialogRef.current);
      if (items.length === 0) return;
      const root = dialogRef.current.getRootNode();
      const active =
        root instanceof ShadowRoot || root instanceof Document
          ? root.activeElement
          : document.activeElement;
      const index = items.findIndex((item) => item === active);
      if (event.shiftKey && (index <= 0 || index === -1)) {
        event.preventDefault();
        items[items.length - 1]?.focus();
      } else if (!event.shiftKey && index === items.length - 1) {
        event.preventDefault();
        items[0]?.focus();
      }
    }
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [open]);

  return (
    <>
      <select
        ref={selectRef}
        aria-label={label}
        value={selectValue}
        onChange={(event) => {
          const next = event.target.value;
          if (next === RANGE_OPTION) {
            openDialog();
            return;
          }
          onChange(next);
        }}
      >
        {spec.presets.map((preset) => (
          <option key={preset.id} value={preset.id}>
            {preset.label}
          </option>
        ))}
        {isRangeValue(value) ? <option value={value}>{formatRangeLabel(value)}</option> : null}
        {spec.range ? <option value={RANGE_OPTION}>Select Date Range…</option> : null}
      </select>
      {open && selectRef.current
        ? createPortal(
            <div className="gd-grid-dialog-backdrop">
              <div
                ref={dialogRef}
                className="gd-grid-dialog"
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
              >
                <h2 id={titleId}>Time range</h2>
                <label>
                  Start
                  <input
                    type="datetime-local"
                    value={start}
                    onChange={(event) => setStart(event.target.value)}
                  />
                </label>
                <label>
                  End
                  <input
                    type="datetime-local"
                    value={end}
                    onChange={(event) => setEnd(event.target.value)}
                  />
                </label>
                {error ? (
                  <p className="gd-grid-dialog-error" role="alert">
                    {error}
                  </p>
                ) : null}
                <div className="gd-grid-dialog-actions">
                  <button type="button" className="gd-btn" onClick={closeDialog}>
                    Cancel
                  </button>
                  <button type="button" className="gd-btn" onClick={applyRange}>
                    Apply
                  </button>
                </div>
              </div>
            </div>,
            gridOverlayRoot(selectRef.current),
          )
        : null}
    </>
  );
}
