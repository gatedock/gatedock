import { parseLayout, readCachedLayout, writeCachedLayout } from "./layout";
import type { DataGridLayout } from "./types";

const GRID_NAMESPACE = "grid";

function gridPrefURL(gridId: string): string {
  return `/api/me/preferences/${GRID_NAMESPACE}/${encodeURIComponent(gridId)}`;
}

export async function loadGridLayout(
  gridId: string,
  fallback: DataGridLayout,
): Promise<DataGridLayout> {
  const cached = parseLayout(readCachedLayout(gridId), fallback);
  try {
    const res = await fetch(gridPrefURL(gridId), {
      credentials: "same-origin",
      headers: { Accept: "application/json" },
    });
    if (res.status === 404) return cached;
    if (!res.ok) return cached;
    const body = (await res.json()) as { value?: unknown };
    const layout = parseLayout(body.value, fallback);
    writeCachedLayout(gridId, layout);
    return layout;
  } catch {
    return cached;
  }
}

export async function saveGridLayout(
  gridId: string,
  layout: DataGridLayout,
): Promise<void> {
  writeCachedLayout(gridId, layout);
  try {
    await fetch(gridPrefURL(gridId), {
      method: "PUT",
      credentials: "same-origin",
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json",
      },
      body: JSON.stringify(layout),
    });
  } catch {
    /* cache still holds the layout */
  }
}
