import { useLayoutEffect, useRef, useState } from "react";
import type { Me, NavItem } from "../api";

type FederatedModule = {
  mount: (el: HTMLElement, ctx: FederatedContext) => void;
  unmount: (el: HTMLElement) => void;
};

type FederatedContext = {
  mountPrefix: string;
  path: string;
  user: {
    id: string;
    username: string;
    email: string;
    name: string;
  };
  navigate: (path: string) => void;
};

type FederatedMountProps = {
  selected: NavItem;
  me: Me;
};

function entryURL(item: NavItem): string {
  const entry = item.entry || "";
  if (entry.startsWith("http://") || entry.startsWith("https://")) {
    return entry;
  }
  const prefix = `/apps/${item.app_id}`;
  if (entry.startsWith("/")) {
    return `${prefix}${entry}`;
  }
  return `${prefix}/${entry}`;
}

export function FederatedMount({ selected, me }: FederatedMountProps) {
  const hostRef = useRef<HTMLDivElement>(null);
  const [error, setError] = useState<string | null>(null);

  // Layout effect so unmount() runs before Console React removes the host node.
  // That matters when Core Docked Apps share this Console's React singleton.
  useLayoutEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    let cancelled = false;
    let mod: FederatedModule | null = null;

    (async () => {
      setError(null);
      try {
        const url = entryURL(selected);
        mod = (await import(/* @vite-ignore */ url)) as FederatedModule;
        if (cancelled || !hostRef.current) return;
        if (typeof mod.mount !== "function") {
          throw new Error("Docked App entry does not export mount()");
        }
        mod.mount(hostRef.current, {
          mountPrefix: `/apps/${selected.app_id}`,
          path: selected.path,
          user: {
            id: me.id,
            username: me.username,
            email: me.email,
            name: me.display_name,
          },
          navigate: () => {
            /* Console owns top-level navigation in v0.1 */
          },
        });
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
  }, [selected, me]);

  return (
    <main className="viewport" aria-label="Docked App viewport">
      {error ? (
        <div className="viewport-placeholder">
          <h2>{selected.label}</h2>
          <p>Could not load federated Docked App.</p>
          <p style={{ fontSize: "0.8125rem" }}>{error}</p>
        </div>
      ) : (
        <div ref={hostRef} className="viewport-federated" />
      )}
    </main>
  );
}
