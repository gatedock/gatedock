import { createRoot, type Root } from "react-dom/client";
import type { ReactNode } from "react";
import css from "./styles.css?inline";

/**
 * Context the Console passes to every mounted Docked App.
 * This is the same contract as calc-react in
 * https://github.com/gatedock/example-docked-apps and MountedApp.tsx.
 */
export type GateDockContext = {
  mountPrefix: string;
  path: string;
  user?: { username?: string; id?: string; email?: string; name?: string };
  navigate?: (path: string) => void;
  openWindow?: (
    path: string,
    opts?: { size?: "small" | "medium" | "large" | "full"; modal?: boolean },
  ) => Promise<{ changed: boolean }>;
  closeWindow?: (opts?: { changed?: boolean }) => void;
  setDirty?: (dirty?: boolean) => void;
  setTitle?: (title: string) => void;
  inWindow?: boolean;
  preferences?: {
    get: (key: string) => Promise<unknown>;
    set: (key: string, value: unknown) => Promise<unknown>;
    delete: (key: string) => Promise<void>;
  };
};

type MountedInstance = {
  root: Root;
  context: GateDockContext;
  render: (context: GateDockContext) => ReactNode;
  style: HTMLStyleElement;
};

const mounted = new Map<HTMLElement, MountedInstance>();

function paint(instance: MountedInstance): void {
  instance.style.textContent = css;
  instance.root.render(instance.render(instance.context));
}

function refreshMountedApps(): void {
  for (const instance of mounted.values()) {
    paint(instance);
  }
}

/**
 * Build the `mount` / `unmount` pair MountedApp expects.
 * Each Core Docked App entry file calls this once and re-exports the result.
 *
 * The app renders into a shadow root so Console React (shared singleton) does
 * not try to unmount the mounted DOM as if it had created those nodes.
 *
 * In Vite dev, HMR updates from :5175 are accepted here and active roots are
 * re-rendered in place so the Console page on :5173 does not need a refresh.
 */
export function createMountedApp(
  appId: string,
  render: (context: GateDockContext) => ReactNode,
): {
  mount: (element: HTMLElement, context: GateDockContext) => void;
  unmount: (element: HTMLElement) => void;
} {
  function unmount(element: HTMLElement): void {
    const instance = mounted.get(element);
    if (instance) {
      instance.root.unmount();
      mounted.delete(element);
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
    const instance = { root, context, render, style };
    mounted.set(element, instance);
    paint(instance);
  }

  return { mount, unmount };
}

if (import.meta.hot) {
  import.meta.hot.accept();
  import.meta.hot.on("vite:afterUpdate", () => {
    refreshMountedApps();
  });
}
