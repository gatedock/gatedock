const OVERLAY_ATTR = "data-gatedock-overlay";

/**
 * Portal target for grid overlays.
 * Light DOM uses document.body. Mounted apps render in a shadow root, so the
 * overlay stays in that root and keeps the injected grid styles.
 */
export function gridOverlayRoot(from: Node): HTMLElement {
  const root = from.getRootNode();
  if (root instanceof ShadowRoot) {
    // ShadowRoot.querySelector(":scope > …") does not match direct children, so
    // look through the child list. A missed lookup would append a new layer on
    // every render and remount the portal, which drops input focus.
    for (const child of Array.from(root.children)) {
      if (child instanceof HTMLElement && child.hasAttribute(OVERLAY_ATTR)) {
        return child;
      }
    }
    const layer = document.createElement("div");
    layer.setAttribute(OVERLAY_ATTR, "");
    root.appendChild(layer);
    return layer;
  }
  return document.body;
}
