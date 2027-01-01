import { useLayoutEffect, useRef, type ButtonHTMLAttributes, type ReactNode } from "react";
import { ensureGridStyles } from "./styles";

export type TokenButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "default" | "primary";
  children: ReactNode;
};

/** Shared token action button used by Account Settings and IAM token screens. */
export function TokenButton({ variant = "default", className, children, type = "button", ...rest }: TokenButtonProps) {
  const ref = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  const classes = ["gd-token-btn", variant === "primary" ? "gd-token-btn-primary" : "", className]
    .filter(Boolean)
    .join(" ");
  return (
    <button ref={ref} type={type} className={classes} {...rest}>
      {children}
    </button>
  );
}
