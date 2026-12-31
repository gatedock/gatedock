import { forwardRef, useLayoutEffect, useRef, type ButtonHTMLAttributes, type ReactNode } from "react";
import { ensureGridStyles } from "./styles";

export type IconButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "aria-label" | "title" | "children"> & {
  /** Accessible name. Also used as the tooltip unless `title` is set. */
  label: string;
  /** Optional tooltip. Defaults to `label`. */
  title?: string;
  children: ReactNode;
};

/**
 * Square icon button for grid row actions. `label` is the accessible name
 * and the default tooltip. Pass a Lucide icon as the child.
 */
export const IconButton = forwardRef<HTMLButtonElement, IconButtonProps>(function IconButton(
  { label, title, className, children, type = "button", ...rest },
  ref,
) {
  const localRef = useRef<HTMLButtonElement | null>(null);
  useLayoutEffect(() => {
    ensureGridStyles(localRef.current);
  }, []);
  const classes = ["gd-btn", "gd-icon-btn", className].filter(Boolean).join(" ");
  return (
    <button
      ref={(node) => {
        localRef.current = node;
        if (typeof ref === "function") ref(node);
        else if (ref) ref.current = node;
      }}
      type={type}
      className={classes}
      title={title ?? label}
      aria-label={label}
      {...rest}
    >
      {children}
    </button>
  );
});
