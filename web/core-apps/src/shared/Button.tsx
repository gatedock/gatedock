import type { ButtonHTMLAttributes, ReactNode } from "react";

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "default" | "primary";
  children: ReactNode;
};

/** Console-styled button. `primary` is the sky-blue action button. */
export function Button({
  variant = "default",
  className,
  children,
  type = "button",
  ...rest
}: ButtonProps) {
  const classes = ["gd-btn", variant === "primary" ? "gd-btn-primary" : "", className]
    .filter(Boolean)
    .join(" ");
  return (
    <button type={type} className={classes} {...rest}>
      {children}
    </button>
  );
}
