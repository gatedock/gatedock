import { forwardRef, type ButtonHTMLAttributes, type ReactNode } from "react";

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "default" | "primary";
  children: ReactNode;
};

/** Console-styled button. `primary` is the sky-blue action button. */
export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { variant = "default", className, children, type = "button", ...rest },
  ref,
) {
  const classes = ["gd-btn", variant === "primary" ? "gd-btn-primary" : "", className]
    .filter(Boolean)
    .join(" ");
  return (
    <button ref={ref} type={type} className={classes} {...rest}>
      {children}
    </button>
  );
});
