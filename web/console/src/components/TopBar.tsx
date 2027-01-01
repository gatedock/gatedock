import { useEffect, useRef, useState } from "react";
import { Menu } from "lucide-react";
import type { Me, NavItem, Pin, Branding } from "../api";
import { isAuthenticated, navItemKey, signInHref } from "../api";
import { navItemText } from "../navLabel";
import { NavLabel } from "./NavLabel";
import { APP_DOWN_TITLE, navItemDown } from "../navDown";

type TopBarProps = {
  me: Me;
  branding: Branding;
  pins: Pin[];
  navByKey: Map<string, NavItem>;
  selectedKey: string | null;
  onOpenSidebar: () => void;
  onSelectPin: (item: NavItem) => void;
  onLogout: () => void;
  onOpenAccountSettings: () => void;
};

export function TopBar({
  me,
  branding,
  pins,
  navByKey,
  selectedKey,
  onOpenSidebar,
  onSelectPin,
  onLogout,
  onOpenAccountSettings,
}: TopBarProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!menuOpen) return;
    const onDoc = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", onDoc);
    return () => document.removeEventListener("mousedown", onDoc);
  }, [menuOpen]);

  const displayName = me.display_name || me.username;
  const initials = displayName
    .split(/\s+/)
    .map((s) => s[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();

  const sortedPins = [...pins].sort((a, b) => a.order - b.order || navItemText(a).localeCompare(navItemText(b)));
  const orgTitle = (branding.org_title || "").trim() || "GateDock";
  const subtitle = (branding.subtitle || "").trim();
  const defaultMark =
    typeof document !== "undefined" && document.documentElement.dataset.gdChrome === "light"
      ? "/gatedock-mark-light.svg"
      : "/gatedock-mark-dark.svg";
  const logoSrc = (branding.logo_url || "").trim() || defaultMark;

  return (
    <header className="topbar">
      <button type="button" className="topbar-menu-btn" aria-label="Open navigation" onClick={onOpenSidebar}>
        <Menu size={20} aria-hidden />
      </button>

      <div className="topbar-brand">
        <img className="mark" src={logoSrc} alt="" />
        <div className="topbar-brand-text">
          <span className="topbar-wordmark">{orgTitle}</span>
          {subtitle ? <span className="topbar-subtitle">{subtitle}</span> : null}
        </div>
      </div>

      <nav className="topbar-pins" aria-label="Pinned shortcuts">
        {sortedPins.map((pin) => {
          const navItem = navByKey.get(navItemKey(pin));
          const key = navItemKey(pin);
          const active = selectedKey === key;
          const html = navItem?.label || pin.label;
          const text = navItem ? navItemText(navItem) : navItemText(pin);
          const down = navItemDown(navItem);
          return (
            <button
              key={key}
              type="button"
              className={`pin-chip${active ? " active" : ""}${down ? " down" : ""}`}
              aria-disabled={down}
              onClick={() => {
                if (navItem && !down) onSelectPin(navItem);
              }}
              title={down ? APP_DOWN_TITLE : pin.category ? `${pin.category} · ${text}` : text}
            >
              <NavLabel html={html} />
            </button>
          );
        })}
      </nav>

      <div className="topbar-user" ref={menuRef}>
        {isAuthenticated(me) ? (
          <>
            <button
              type="button"
              className="user-menu-trigger"
              aria-expanded={menuOpen}
              aria-haspopup="menu"
              onClick={() => setMenuOpen((o) => !o)}
            >
              <span className="user-avatar" aria-hidden>
                {initials}
              </span>
              <span>{displayName}</span>
            </button>
            {menuOpen ? (
              <div className="user-menu-dropdown" role="menu">
                <div className="user-menu-meta">
                  <div className="user-menu-name">{displayName}</div>
                  {me.email ? <div className="user-menu-email">{me.email}</div> : null}
                </div>
                <button
                  type="button"
                  role="menuitem"
                  className="user-menu-item"
                  onClick={() => {
                    setMenuOpen(false);
                    onOpenAccountSettings();
                  }}
                >
                  Account Settings
                </button>
                <button
                  type="button"
                  role="menuitem"
                  className="user-menu-signout"
                  onClick={() => {
                    setMenuOpen(false);
                    onLogout();
                  }}
                >
                  Sign out
                </button>
              </div>
            ) : null}
          </>
        ) : (
          <a className="user-menu-trigger topbar-signin" href={signInHref()}>
            Sign in
          </a>
        )}
      </div>
    </header>
  );
}