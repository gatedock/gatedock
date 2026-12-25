import type { ReactNode } from "react";

type BadgeProps = {
  tone?: "neutral" | "ok" | "bad" | "warn";
  children: ReactNode;
};

export function Badge({ tone = "neutral", children }: BadgeProps) {
  const extra = tone === "neutral" ? "" : tone;
  return <span className={["gd-badge", extra].filter(Boolean).join(" ")}>{children}</span>;
}
