/** Health column label. Disabled Docked Apps show disabled instead of healthy/down. */
export function healthLabel(app: {
  enabled?: boolean;
  healthy: boolean;
  degraded?: boolean;
}): "disabled" | "healthy" | "down" | "degraded" {
  if (app.enabled === false) return "disabled";
  if (!app.healthy) return "down";
  if (app.degraded) return "degraded";
  return "healthy";
}

export function capabilityType(entry: string | { type?: string; capability?: string }): string {
  if (typeof entry === "string") return entry;
  return (entry.type || entry.capability || "").trim();
}

export function formatProvides(app: {
  provides?: Array<string | { type?: string; metadata?: unknown }>;
  provides_json?: string;
}): string {
  const list = app.provides ?? parseJSONList(app.provides_json);
  const types = list.map((entry) => capabilityType(entry)).filter(Boolean);
  return types.length ? types.join(", ") : "—";
}

export function formatRequires(app: {
  requires?: Array<string | { capability?: string }>;
  requires_json?: string;
}): string {
  const list = app.requires ?? parseJSONList(app.requires_json);
  const types = list.map((entry) => capabilityType(entry)).filter(Boolean);
  return types.length ? types.join(", ") : "—";
}

export function formatDependents(app: { dependents?: string[] }): string {
  const list = app.dependents ?? [];
  return list.length ? list.join(", ") : "—";
}

function parseJSONList(raw: string | undefined): Array<string | { type?: string; capability?: string }> {
  if (!raw) return [];
  try {
    const parsed = JSON.parse(raw) as unknown;
    return Array.isArray(parsed) ? (parsed as Array<string | { type?: string; capability?: string }>) : [];
  } catch {
    return [];
  }
}
