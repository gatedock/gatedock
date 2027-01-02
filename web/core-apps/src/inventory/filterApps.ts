import type { DiscoveryDoc, DockedApp } from "../types";
import { formatDependents, formatProvides, formatRequires, healthLabel } from "./health.ts";

export function parseDiscovery(raw: string): DiscoveryDoc {
  try {
    return JSON.parse(raw || "{}") as DiscoveryDoc;
  } catch {
    return {};
  }
}

export function inventoryAppName(app: DockedApp): string {
  return parseDiscovery(app.discovery_json).name || app.id;
}

export function inventoryAppVersion(app: DockedApp): string {
  return app.version || parseDiscovery(app.discovery_json).version || "—";
}

export function inventoryAppUIMode(app: DockedApp): string {
  return app.default_ui_mode || parseDiscovery(app.discovery_json).defaultUIMode || "—";
}

/** Visible table text plus identity fields the inventory search should match. */
export function inventoryHaystack(app: DockedApp): string {
  return [
    app.id,
    inventoryAppName(app),
    app.base_url,
    inventoryAppVersion(app),
    inventoryAppUIMode(app),
    healthLabel(app),
    formatProvides(app),
    formatRequires(app),
    formatDependents(app),
    app.core ? "yes" : "no",
    app.enabled === false ? "disabled" : "enabled",
  ]
    .filter(Boolean)
    .join(" ")
    .toLowerCase();
}

export function filterInventoryApps(apps: DockedApp[], query: string): DockedApp[] {
  const q = query.trim().toLowerCase();
  if (!q) return apps;
  return apps.filter((app) => inventoryHaystack(app).includes(q));
}
