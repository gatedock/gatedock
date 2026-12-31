import type { Me, NavItem } from "../api";
import { isAuthenticated, signInHref } from "../api";
import { resolvePage } from "../windows/resolve";
import { useWindowManager } from "../windows/WindowManager";
import { PageHost } from "./PageHost";

type ViewportProps = {
  selected: NavItem | null;
  pageHref: string | null;
  nav: NavItem[];
  me: Me;
};

export function Viewport({ selected, pageHref, nav, me }: ViewportProps) {
  const { openWindow } = useWindowManager();
  const href = pageHref || selected?.href || null;
  const page = href ? resolvePage(href, nav) : null;
  const signedIn = isAuthenticated(me);

  if (!href || !page) {
    return (
      <main className="viewport" aria-label="Docked App viewport">
        <div className="viewport-welcome">
          <img className="mark-large" src="/gatedock-mark-light.svg" alt="" />
          {signedIn ? (
            <p>Select a page from the sidebar to open a Docked App.</p>
          ) : nav.length === 0 ? (
            <>
              <p>No pages are available without signing in.</p>
              <a className="viewport-signin" href={signInHref()}>
                Sign in
              </a>
            </>
          ) : (
            <p>Select a page from the sidebar to open a Docked App.</p>
          )}
        </div>
      </main>
    );
  }

  if (page.uiMode === "mounted") {
    return (
      <PageHost
        key={href}
        href={href}
        nav={nav}
        me={me}
        chrome="viewport"
        iframeClassName="viewport-iframe"
        openWindow={openWindow}
      />
    );
  }

  return (
    <main className="viewport" aria-label="Docked App viewport">
      <PageHost
        key={href}
        href={href}
        nav={nav}
        me={me}
        chrome="viewport"
        iframeClassName="viewport-iframe"
        iframeTitle={selected?.label_text || selected?.label || page.labelText || page.label}
        openWindow={openWindow}
      />
    </main>
  );
}
