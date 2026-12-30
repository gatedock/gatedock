import { Badge as UiBadge, type BadgeTone } from "@gatedock/ui";
import type { ReactNode } from "react";

type LegacyTone = BadgeTone | "ok" | "bad" | "warn";

const TONE: Record<LegacyTone, BadgeTone> = {
  success: "success",
  danger: "danger",
  warning: "warning",
  info: "info",
  neutral: "neutral",
  ok: "success",
  bad: "danger",
  warn: "warning",
};

export function Badge({
  tone = "neutral",
  children,
}: {
  tone?: LegacyTone;
  children: ReactNode;
}) {
  return <UiBadge tone={TONE[tone]}>{children}</UiBadge>;
}
