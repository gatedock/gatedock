import type { Me, NavItem } from "../api";
import { embeddedHref } from "../api";
import { resolvePage } from "../windows/resolve";
import { MountedApp, type MountContext } from "./MountedApp";
import { NavLabel } from "./NavLabel";

type PageHostProps = {
  href: string;
  nav: NavItem[];
  me: Me;
  chrome: "viewport" | "window";
  iframeClassName: string;
  iframeTitle?: string;
  inWindow?: boolean;
  openWindow: MountContext["openWindow"];
  closeWindow?: MountContext["closeWindow"];
  setDirty?: MountContext["setDirty"];
  setTitle?: MountContext["setTitle"];
  onIframe?: (frame: HTMLIFrameElement | null) => void;
};

export function PageHost({
  href,
  nav,
  me,
  chrome,
  iframeClassName,
  iframeTitle,
  inWindow = false,
  openWindow,
  closeWindow,
  setDirty,
  setTitle,
  onIframe,
}: PageHostProps) {
  const page = resolvePage(href, nav);
  if (!page) {
    const invalid = (
      <div className="viewport-placeholder">
        <h2>Cannot open Page</h2>
        <p>Windows can only open same-origin GateDock routes under /apps/.</p>
      </div>
    );
    return chrome === "window" ? <div className="gd-window-page">{invalid}</div> : invalid;
  }

  if (page.uiMode === "mounted") {
    return (
      <MountedApp
        page={{ appId: page.appId, path: page.appPath, scriptModule: page.scriptModule, label: page.label }}
        me={me}
        chrome={chrome}
        inWindow={inWindow}
        openWindow={openWindow}
        closeWindow={closeWindow}
        setDirty={setDirty}
        setTitle={setTitle}
      />
    );
  }

  if (page.uiMode === "api-only") {
    const placeholder = (
      <div className="viewport-placeholder">
        <h2>
          <NavLabel html={page.label} />
        </h2>
        <p>
          This Docked App uses UI Mode <strong>api-only</strong>. Use the Gateway API routes under{" "}
          <code style={{ color: "var(--gd-accent)" }}>{page.href}</code>.
        </p>
      </div>
    );
    return chrome === "window" ? <div className="gd-window-page">{placeholder}</div> : placeholder;
  }

  const src = embeddedHref(page.href);
  const frame = (
    <iframe
      ref={onIframe}
      className={iframeClassName}
      title={iframeTitle || page.labelText || page.label}
      src={src}
      allow="fullscreen"
    />
  );
  if (chrome === "window") {
    return <div className="gd-window-page">{frame}</div>;
  }
  return frame;
}
