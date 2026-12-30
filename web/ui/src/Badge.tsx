import { useLayoutEffect, useRef, type ReactNode } from "react";
import { ensureGridStyles } from "./styles";

export type BadgeTone = "success" | "danger" | "warning" | "info" | "neutral";

export type BadgeProps = {
  tone?: BadgeTone;
  children: ReactNode;
};

/** Compact status pill. Tones match the Console HTTP method badges. */
export function Badge({ tone = "neutral", children }: BadgeProps) {
  const ref = useRef<HTMLSpanElement>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  return (
    <span ref={ref} className={`gd-badge gd-badge-${tone}`}>
      {children}
    </span>
  );
}

export function httpStatusTone(status: number): BadgeTone {
  if (status >= 500) return "danger";
  if (status >= 400) return "warning";
  if (status >= 300) return "info";
  if (status >= 200) return "success";
  return "neutral";
}

export function httpMethodTone(method: string): BadgeTone {
  switch (method.toUpperCase()) {
    case "GET":
      return "success";
    case "POST":
      return "info";
    case "PUT":
    case "PATCH":
      return "warning";
    case "DELETE":
      return "danger";
    default:
      return "neutral";
  }
}
