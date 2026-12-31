/** Grid label for a Docked App's enabled flag. Missing values count as enabled. */
export function enabledLabel(enabled: boolean | undefined): "yes" | "no" {
  return enabled !== false ? "yes" : "no";
}
