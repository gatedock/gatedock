import type { Me, NavItem } from "../api";
import { embeddedHref, navItemKey } from "../api";
import { FederatedMount } from "./FederatedMount";

type ViewportProps = {
  selected: NavItem | null;
  me: Me;
};

export function Viewport({ selected, me }: ViewportProps) {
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

  if (selected.ui_mode === "server-rendered") {
    const src = embeddedHref(selected.href);
    return (
      <main className="viewport" aria-label="Docked App viewport">
        <iframe
          key={navItemKey(selected)}
          className="viewport-iframe"
          title={selected.label}
          src={src}
          allow="fullscreen"
        />
      </main>
    );
  }

  if (selected.ui_mode === "federated") {
    return <FederatedMount key={navItemKey(selected)} selected={selected} me={me} />;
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
