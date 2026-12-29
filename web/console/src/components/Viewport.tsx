import type { Me, NavItem } from "../api";
import { navItemKey } from "../api";
import { useWindowManager } from "../windows/WindowManager";
import { PageHost } from "./PageHost";

type ViewportProps = {
  selected: NavItem | null;
  nav: NavItem[];
  me: Me;
};

export function Viewport({ selected, nav, me }: ViewportProps) {
  const { openWindow } = useWindowManager();

  if (!selected) {
    return (
      <main className="viewport" aria-label="Docked App viewport">
        <div className="viewport-welcome">
          <img className="mark-large" src="/gatedock-mark-light.svg" alt="" />
          <p>Select a page from the sidebar to open a Docked App.</p>
        </div>
      </main>
    );
  }

  if (selected.ui_mode === "mounted") {
    return (
      <PageHost
        key={navItemKey(selected)}
        href={selected.href}
        nav={nav}
        me={me}
        chrome="viewport"
        iframeClassName="viewport-iframe"
        openWindow={openWindow}
      />
    );
  }

  if (selected.ui_mode === "server-rendered") {
    return (
      <main className="viewport" aria-label="Docked App viewport">
        <PageHost
          key={navItemKey(selected)}
          href={selected.href}
          nav={nav}
          me={me}
          chrome="viewport"
          iframeClassName="viewport-iframe"
          iframeTitle={selected.label}
          openWindow={openWindow}
        />
      </main>
    );
  }

  return (
    <main className="viewport" aria-label="Docked App viewport">
      <div className="viewport-placeholder">
        <h2>{selected.label}</h2>
        <p>
          This Docked App uses UI Mode <strong>api-only</strong>. Use the Gateway API routes under{" "}
          <code style={{ color: "var(--gd-accent)" }}>{selected.href}</code>.
        </p>
      </div>
    </main>
  );
}
