import { createRoot, type Root } from "react-dom/client";
import { App } from "./App";
import css from "./App.css?inline";

export type GateDockContext = {
  mountPrefix: string;
  path: string;
  user?: { username?: string; id?: string; email?: string; name?: string };
  navigate?: (path: string) => void;
};

type MountedInstance = {
  root: Root;
  context: GateDockContext;
  style: HTMLStyleElement;
};

const mounted = new Map<HTMLElement, MountedInstance>();

function paint(instance: MountedInstance): void {
  instance.style.textContent = css;
  instance.root.render(<App mountPrefix={instance.context.mountPrefix} />);
}

function refreshMountedApps(): void {
  for (const instance of mounted.values()) {
    paint(instance);
  }
}

export function mount(element: HTMLElement, context: GateDockContext): void {
  unmount(element);
  const style = document.createElement("style");
  style.setAttribute("data-gatedock-app", "calc-react");
  style.textContent = css;
  document.head.appendChild(style);

  const root = createRoot(element);
  const instance = { root, context, style };
  mounted.set(element, instance);
  paint(instance);
}

export function unmount(element: HTMLElement): void {
  const instance = mounted.get(element);
  if (instance) {
    instance.root.unmount();
    instance.style.remove();
    mounted.delete(element);
  }
  element.replaceChildren();
}

if (import.meta.hot) {
  import.meta.hot.accept();
  import.meta.hot.on("vite:afterUpdate", () => {
    refreshMountedApps();
  });
}
