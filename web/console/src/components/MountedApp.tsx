import { useLayoutEffect, useRef, useState } from "react";
import type { Me } from "../api";
import { NavLabel } from "./NavLabel";
import { createPreferencesHelper, type PreferencesHelper } from "../preferences";
import type { OpenWindowOptions, WindowCloseResult } from "../windows/types";

export type MountedModule = {
  mount: (el: HTMLElement, ctx: MountContext) => void;
  unmount: (el: HTMLElement) => void;
};

export type MountContext = {
  mountPrefix: string;
  path: string;
  user: {
    id: string;
    username: string;
    email: string;
    name: string;
  };
  navigate: (path: string) => void;
  openWindow: (path: string, opts?: OpenWindowOptions) => Promise<WindowCloseResult>;
  closeWindow: (opts?: { changed?: boolean }) => void;
  setDirty: (dirty?: boolean) => void;
  setTitle: (title: string) => void;
  inWindow: boolean;
  preferences: PreferencesHelper;
};

export type MountedPage = {
  appId: string;
  path: string;
  scriptModule?: string;
  label: string;
};

type MountedAppProps = {
  page: MountedPage;
  me: Me;
  chrome: "viewport" | "window";
  inWindow?: boolean;
  openWindow: MountContext["openWindow"];
  closeWindow?: MountContext["closeWindow"];
  setDirty?: MountContext["setDirty"];
  setTitle?: MountContext["setTitle"];
};

const moduleCache = new Map<string, Promise<MountedModule>>();

export function entryURL(page: MountedPage): string {
  const scriptModule = page.scriptModule || "";
  // Absolute URLs are used for Vite HMR (Core Docked Apps :5175, and any
  // mounted Docked App that advertises an absolute module URL).
  // Production relative URLs resolve under /apps/<id>/.
  if (scriptModule.startsWith("http://") || scriptModule.startsWith("https://")) {
    return scriptModule;
  }
  const prefix = `/apps/${page.appId}`;
  if (scriptModule.startsWith("/")) {
    return `${prefix}${scriptModule}`;
  }
  return `${prefix}/${scriptModule}`;
}

function loadMountedModule(url: string): Promise<MountedModule> {
  const cached = moduleCache.get(url);
  if (cached) return cached;
  const pending = import(/* @vite-ignore */ url).then((mod) => mod as MountedModule);
  moduleCache.set(url, pending);
  pending.catch(() => {
    moduleCache.delete(url);
  });
  return pending;
}

export function MountedApp({
  page,
  me,
  chrome,
  inWindow = false,
  openWindow,
  closeWindow,
  setDirty,
  setTitle,
}: MountedAppProps) {
  const hostRef = useRef<HTMLDivElement>(null);
  const [error, setError] = useState<string | null>(null);
  const ctxRef = useRef({ openWindow, closeWindow, setDirty, setTitle });
  ctxRef.current = { openWindow, closeWindow, setDirty, setTitle };

  // Layout effect so unmount() runs before Console React removes the host node.
  // That matters when Core Docked Apps share this Console's React singleton.
  useLayoutEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    let cancelled = false;
    let mod: MountedModule | null = null;

    (async () => {
      setError(null);
      try {
        const url = entryURL(page);
        mod = await loadMountedModule(url);
        if (cancelled || !hostRef.current) return;
        if (typeof mod.mount !== "function") {
          throw new Error("Docked App scriptModule does not export mount()");
        }
        const ctx: MountContext = {
          mountPrefix: `/apps/${page.appId}`,
          path: page.path,
          user: {
            id: me.id,
            username: me.username,
            email: me.email,
            name: me.display_name,
          },
          navigate: () => {
            /* Console owns top-level navigation in v0.1 */
          },
          openWindow: (path, opts) => ctxRef.current.openWindow(path, opts),
          closeWindow: (opts) => ctxRef.current.closeWindow?.(opts),
          setDirty: (dirty) => ctxRef.current.setDirty?.(dirty),
          setTitle: (title) => ctxRef.current.setTitle?.(title),
          inWindow,
          preferences: createPreferencesHelper(page.appId),
        };
        mod.mount(hostRef.current, ctx);
      } catch (e) {
        if (!cancelled) {
          setError(e instanceof Error ? e.message : "Failed to load Docked App");
        }
      }
    })();

    return () => {
      cancelled = true;
      if (mod && host && typeof mod.unmount === "function") {
        try {
          mod.unmount(host);
        } catch {
          /* ignore unmount errors */
        }
      } else if (host) {
        host.replaceChildren();
      }
    };
  }, [page.appId, page.path, page.scriptModule, page.label, me, inWindow]);

  const body = error ? (
    <div className="viewport-placeholder">
      <h2>
        <NavLabel html={page.label} />
      </h2>
      <p>Could not load mounted Docked App.</p>
      <p style={{ fontSize: "0.8125rem" }}>{error}</p>
    </div>
  ) : (
    <div ref={hostRef} className={chrome === "window" ? "gd-window-mounted" : "viewport-mounted"} />
  );

  if (chrome === "window") {
    return <div className="gd-window-page">{body}</div>;
  }

  return (
    <main className="viewport" aria-label="Docked App viewport">
      {body}
    </main>
  );
}
