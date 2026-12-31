import { useEffect, useId, useRef, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { gridOverlayRoot } from "./overlay";
import { ensureGridStyles } from "./styles";

function focusable(root: HTMLElement): HTMLElement[] {
  return Array.from(
    root.querySelectorAll<HTMLElement>(
      'button, input, select, textarea, [href], [tabindex]:not([tabindex="-1"])',
    ),
  ).filter((el) => !el.hasAttribute("disabled") && el.tabIndex !== -1);
}

export type DialogProps = {
  open: boolean;
  title: string;
  onClose: () => void;
  /** Element whose shadow root (or document) should host the overlay. */
  anchor: HTMLElement | null;
  /** Focus returns here when the dialog closes. */
  returnFocus?: HTMLElement | null;
  wide?: boolean;
  /** Nearly full-screen dialog, for multi-principal grant editing. */
  large?: boolean;
  children: ReactNode;
  footer?: ReactNode;
  /** Compact status shown on the left of the sticky footer actions. */
  footerError?: ReactNode;
};

/**
 * Modal dialog using the same overlay, panel, and focus trap as the grid's
 * range dialog. Callers supply the fields and footer actions.
 */
export function Dialog({
  open,
  title,
  onClose,
  anchor,
  returnFocus,
  wide,
  large,
  children,
  footer,
  footerError,
}: DialogProps) {
  const dialogRef = useRef<HTMLDivElement>(null);
  const titleId = useId();
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;
  const returnRef = useRef(returnFocus);
  returnRef.current = returnFocus;

  useEffect(() => {
    if (!open || !anchor) return;
    ensureGridStyles(anchor);
    const previously = returnRef.current ?? (document.activeElement as HTMLElement | null);
    const dialog = dialogRef.current;
    const fields = dialog
      ? Array.from(dialog.querySelectorAll<HTMLElement>("input, select, textarea")).filter(
          (el) => !el.hasAttribute("disabled"),
        )
      : [];
    (fields[0] ?? (dialog ? focusable(dialog)[0] : null))?.focus();

    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        onCloseRef.current();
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
      } else if (!event.shiftKey && (index === items.length - 1 || index === -1)) {
        event.preventDefault();
        items[0]?.focus();
      }
    }
    document.addEventListener("keydown", onKeyDown, true);
    return () => {
      document.removeEventListener("keydown", onKeyDown, true);
      queueMicrotask(() => previously?.focus());
    };
  }, [open, anchor]);

  if (!open || !anchor) return null;

  return createPortal(
    <div className="gd-grid-dialog-backdrop">
      <div
        ref={dialogRef}
        className={large ? "gd-grid-dialog large" : wide ? "gd-grid-dialog wide" : "gd-grid-dialog"}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
      >
        <div className="gd-grid-dialog-header">
          <h2 id={titleId}>{title}</h2>
          <button type="button" className="gd-btn" aria-label="Close" onClick={onClose}>
            Close
          </button>
        </div>
        <div className="gd-grid-dialog-body">{children}</div>
        {footer || footerError ? (
          <div className={footerError ? "gd-grid-dialog-actions has-error" : "gd-grid-dialog-actions"}>
            {footerError ? <div className="gd-grid-dialog-footer-error-slot">{footerError}</div> : null}
            {footer ? <div className="gd-grid-dialog-action-buttons">{footer}</div> : null}
          </div>
        ) : null}
      </div>
    </div>,
    gridOverlayRoot(anchor),
  );
}
