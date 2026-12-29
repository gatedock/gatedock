import css from "./styles.css?inline";

const STYLE_ATTR = "data-gatedock-ui";

/** Inject DataGrid CSS into the document or the host shadow root. */
export function ensureGridStyles(host: HTMLElement | null): void {
  if (!host) return;
  const root = host.getRootNode();
  const parent: ParentNode =
    root instanceof ShadowRoot ? root : document.head;
  if (parent.querySelector(`style[${STYLE_ATTR}]`)) return;
  const style = document.createElement("style");
  style.setAttribute(STYLE_ATTR, "1");
  style.textContent = css;
  if (root instanceof ShadowRoot) {
    root.appendChild(style);
  } else {
    document.head.appendChild(style);
  }
}
