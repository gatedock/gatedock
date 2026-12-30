const OVERLAY_ATTR = "data-gatedock-overlay";

/**
 * Portal target for grid overlays.
 * Light DOM uses document.body. Mounted apps render in a shadow root, so the
 * overlay stays in that root and keeps the injected grid styles.
 */
export function gridOverlayRoot(from: Node): HTMLElement {
  const root = from.getRootNode();
  if (root instanceof ShadowRoot) {
    const existing = root.querySelector(`:scope > [${OVERLAY_ATTR}]`);
    if (existing instanceof HTMLElement) return existing;
    const layer = document.createElement("div");
    layer.setAttribute(OVERLAY_ATTR, "");
    root.appendChild(layer);
    return layer;
  }
  return document.body;
}
