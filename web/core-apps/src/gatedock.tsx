import { createRoot, type Root } from "react-dom/client";
import type { ReactNode } from "react";
import css from "./styles.css?inline";

/**
 * Context the Console passes to every federated Docked App.
 * This is the same contract as examples/calc-react and FederatedMount.tsx.
 */
export type GateDockContext = {
  mountPrefix: string;
  path: string;
  user?: { username?: string; id?: string; email?: string; name?: string };
  navigate?: (path: string) => void;
};

const roots = new WeakMap<HTMLElement, Root>();

/**
 * Build the `mount` / `unmount` pair FederatedMount expects.
 * Each Core Docked App entry file calls this once and re-exports the result.
 *
 * The app renders into a shadow root so Console React (shared singleton) does
 * not try to unmount the federated DOM as if it had created those nodes.
 */
export function createFederatedApp(
  appId: string,
  render: (context: GateDockContext) => ReactNode,
): {
  mount: (element: HTMLElement, context: GateDockContext) => void;
  unmount: (element: HTMLElement) => void;
} {
  function unmount(element: HTMLElement): void {
    const root = roots.get(element);
    if (root) {
      root.unmount();
      roots.delete(element);
    }
    if (element.shadowRoot) {
      element.shadowRoot.replaceChildren();
    }
  }

  function mount(element: HTMLElement, context: GateDockContext): void {
    unmount(element);

    const shadow = element.shadowRoot ?? element.attachShadow({ mode: "open" });
    const style = document.createElement("style");
    style.setAttribute("data-gatedock-app", appId);
    style.textContent = css;
    const host = document.createElement("div");
    shadow.replaceChildren(style, host);

    const root = createRoot(host);
    roots.set(element, root);
    root.render(render(context));
  }

  return { mount, unmount };
}
