import { useLayoutEffect, useRef } from "react";
import { formatExactTimestamp, formatRelativeTime } from "./formatRelativeTime";
import { ensureGridStyles } from "./styles";

export type RelativeTimeProps = {
  value?: string | null;
  empty?: string;
};

/** Relative timestamp with the exact local time in the title tooltip. */
export function RelativeTime({ value, empty = "" }: RelativeTimeProps) {
  const ref = useRef<HTMLTimeElement>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  if (!value) return <>{empty}</>;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return <>{value}</>;
  return (
    <time ref={ref} dateTime={value} title={formatExactTimestamp(date)}>
      {formatRelativeTime(date)}
    </time>
  );
}
