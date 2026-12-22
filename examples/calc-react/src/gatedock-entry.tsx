import { createRoot, type Root } from "react-dom/client";
import { App } from "./App";
import css from "./App.css?inline";

export type GateDockContext = {
  mountPrefix: string;
  path: string;
  user?: { username?: string; id?: string; email?: string; name?: string };
  navigate?: (path: string) => void;
};

const roots = new WeakMap<HTMLElement, Root>();
const styles = new WeakMap<HTMLElement, HTMLStyleElement>();

export function mount(element: HTMLElement, context: GateDockContext): void {
  unmount(element);
  const style = document.createElement("style");
  style.setAttribute("data-gatedock-app", "calc-react");
  style.textContent = css;
  document.head.appendChild(style);
  styles.set(element, style);

  const root = createRoot(element);
  roots.set(element, root);
  root.render(<App mountPrefix={context.mountPrefix} />);
}

export function unmount(element: HTMLElement): void {
  const root = roots.get(element);
  if (root) {
    root.unmount();
    roots.delete(element);
  }
  const style = styles.get(element);
  if (style) {
    style.remove();
    styles.delete(element);
  }
  element.replaceChildren();
}
