const OVERLAY_ATTR = "data-gatedock-overlay";

function parentElementOrHost(node: Node): HTMLElement | null {
  if (node instanceof Element && node.parentElement) return node.parentElement;
  const root = node.getRootNode();
  if (root instanceof ShadowRoot && root.host instanceof HTMLElement) return root.host;
  return null;
}

function createsFixedContainingBlock(style: CSSStyleDeclaration): boolean {
  if (style.transform && style.transform !== "none") return true;
  if (style.perspective && style.perspective !== "none") return true;
  if (style.filter && style.filter !== "none") return true;
  if (style.backdropFilter && style.backdropFilter !== "none") return true;
  if (style.translate && style.translate !== "none") return true;
  if (style.rotate && style.rotate !== "none") return true;
  if (style.scale && style.scale !== "none") return true;
  const contain = style.contain || "";
  if (/\b(paint|layout|strict|content)\b/.test(contain)) return true;
  const willChange = style.willChange || "";
  return /\b(transform|perspective|filter|contain)\b/.test(willChange);
}

/** Nearest ancestor that makes `position: fixed` relative to itself instead of the viewport. */
export function fixedContainingBlock(from: Element): HTMLElement | null {
  let node = parentElementOrHost(from);
  while (node) {
    if (createsFixedContainingBlock(getComputedStyle(node))) return node;
    node = parentElementOrHost(node);
  }
  return null;
}

/**
 * Convert a viewport point into the CSS `top`/`left` used by a `position: fixed`
 * element. A transformed dialog ancestor becomes the containing block, so raw
 * clientX/clientY would otherwise land down and to the right of the click.
 */
export function fixedPositionForViewportPoint(
  from: Element,
  viewportX: number,
  viewportY: number,
): { top: number; left: number } {
  const block = fixedContainingBlock(from);
  if (!block) return { top: viewportY, left: viewportX };
  const rect = block.getBoundingClientRect();
  const style = getComputedStyle(block);
  const borderLeft = Number.parseFloat(style.borderLeftWidth) || 0;
  const borderTop = Number.parseFloat(style.borderTopWidth) || 0;
  return {
    left: viewportX - rect.left - borderLeft,
    top: viewportY - rect.top - borderTop,
  };
}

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
