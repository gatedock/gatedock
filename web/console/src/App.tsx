import { useCallback, useEffect, useMemo, useState } from "react";
import {
  canonicalConsolePath,
  consoleBoot,
  consolePageURL,
  isDefaultAppPagePath,
  getBranding,
  getMe,
  getNav,
  getPins,
  getPreferences,
  putPins,
  putPreference,
  logout,
  isAuthenticated,
  signInHref,
  navItemKey,
  type Me,
  type NavItem,
  type Pin,
  type Branding,
  ApiError,
} from "./api";
import {
  Sidebar,
  SIDEBAR_DEFAULT_WIDTH,
  clampSidebarWidth,
  groupNavByCategory,
} from "./components/Sidebar";
import { TopBar } from "./components/TopBar";
import { AccountSettings } from "./components/AccountSettings";
import { Viewport } from "./components/Viewport";
import { WindowManagerProvider } from "./windows/WindowManager";

const DEFAULT_HEADER = "#0F172A";
const DEFAULT_NAV = "#0F172A";
const DEFAULT_ACCENT = "#0EA5E9";
const PREF_NAMESPACE = "console";
const PREF_SIDEBAR_COLLAPSED = "sidebar_collapsed";
const PREF_SIDEBAR_WIDTH = "sidebar_width";
const PREF_SIDEBAR_MENUS = "sidebar_menus";
const LS_SIDEBAR_COLLAPSED = "gatedock.console.sidebar_collapsed";
const LS_SIDEBAR_WIDTH = "gatedock.console.sidebar_width";
const LS_SIDEBAR_MENUS = "gatedock.console.sidebar_menus";

function isBareAppRoot(canonicalPath: string): boolean {
  const route = canonicalPath.replace(/\/+$/, "") || "/";
  return /^\/apps\/[^/]+$/.test(route);
}

function matchNavPage(nav: NavItem[], canonicalPath: string): NavItem | undefined {
  const route = canonicalPath.replace(/\/+$/, "") || "/";
  const match = nav.find((item) => {
    if (item.kind === "menu" || !item.path) return false;
    const href = item.href || `/apps/${item.app_id}${item.path}`;
    const base = href.split("?")[0].replace(/\/+$/, "") || "/";
    return route === base || route.startsWith(`${base}/`);
  });
  if (match) return match;
  if (!isBareAppRoot(canonicalPath)) return undefined;
  const appId = route.slice("/apps/".length);
  return nav.find((item) => item.app_id === appId && item.kind !== "menu" && !!item.path);
}

function readCollapsedMirror(): boolean {
  try {
    return localStorage.getItem(LS_SIDEBAR_COLLAPSED) === "1";
  } catch {
    return false;
  }
}

function writeCollapsedMirror(collapsed: boolean) {
  try {
    localStorage.setItem(LS_SIDEBAR_COLLAPSED, collapsed ? "1" : "0");
  } catch {
    /* ignore quota / private mode */
  }
}

function readWidthMirror(): number {
  try {
    const raw = localStorage.getItem(LS_SIDEBAR_WIDTH);
    if (!raw) return SIDEBAR_DEFAULT_WIDTH;
    return clampSidebarWidth(Number(raw));
  } catch {
    return SIDEBAR_DEFAULT_WIDTH;
  }
}

function writeWidthMirror(width: number) {
  try {
    localStorage.setItem(LS_SIDEBAR_WIDTH, String(width));
  } catch {
    /* ignore quota / private mode */
  }
}

function readMenusMirror(): string[] {
  try {
    const raw = localStorage.getItem(LS_SIDEBAR_MENUS);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as unknown;
    return Array.isArray(parsed) ? parsed.filter((v): v is string => typeof v === "string") : [];
  } catch {
    return [];
  }
}

function writeMenusMirror(keys: string[]) {
  try {
    localStorage.setItem(LS_SIDEBAR_MENUS, JSON.stringify(keys));
  } catch {
    /* ignore quota / private mode */
  }
}

/** Relative luminance for sRGB hex colors; returns null if unparsable. */
function luminance(hex: string): number | null {
  const raw = hex.trim().replace(/^#/, "");
  const full =
    raw.length === 3
      ? raw
          .split("")
          .map((c) => c + c)
          .join("")
      : raw;
  if (!/^[0-9a-fA-F]{6}$/.test(full)) return null;
  const n = parseInt(full, 16);
  const channels = [(n >> 16) & 255, (n >> 8) & 255, n & 255].map((c) => {
    const s = c / 255;
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * channels[0] + 0.7152 * channels[1] + 0.0722 * channels[2];
}

function chromeContrast(bg: string): { text: string; muted: string; border: string } {
  const lum = luminance(bg);
  if (lum === null || lum < 0.45) {
    return {
      text: "#f1f5f9",
      muted: "#94a3b8",
      border: "rgba(148, 163, 184, 0.14)",
    };
  }
  return {
    text: "#0f172a",
    muted: "#475569",
    border: "rgba(15, 23, 42, 0.12)",
  };
}

export function App() {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [me, setMe] = useState<Me | null>(null);
  const [nav, setNav] = useState<NavItem[]>([]);
  const [pins, setPins] = useState<Pin[]>([]);
  const [branding, setBranding] = useState<Branding>({
    org_title: "",
    subtitle: "",
    logo_url: "",
    header_color: "",
    header_bg: "",
    nav_bg: "",
    font_family: "",
    accent_color: "",
    custom_css: "",
  });
  const [selected, setSelected] = useState<NavItem | null>(null);
  const [pageHref, setPageHref] = useState<string | null>(null);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(readCollapsedMirror);
  const [sidebarWidth, setSidebarWidth] = useState(readWidthMirror);
  const [expandedMenus, setExpandedMenus] = useState<string[]>(readMenusMirror);
  const [accountOpen, setAccountOpen] = useState(false);

  const applyBranding = useCallback((b: Branding) => {
    const root = document.documentElement;
    const header = b.header_bg || b.header_color || DEFAULT_HEADER;
    const navBg = b.nav_bg || DEFAULT_NAV;
    const accent = b.accent_color || DEFAULT_ACCENT;
    const headerTone = chromeContrast(header);
    const navTone = chromeContrast(navBg);

    root.style.setProperty("--gd-header", header);
    root.style.setProperty("--gd-nav-bg", navBg);
    root.style.setProperty("--gd-accent", accent);
    root.style.setProperty("--gd-slate", header);
    root.style.setProperty("--gd-chrome-text", headerTone.text);
    root.style.setProperty("--gd-chrome-muted", headerTone.muted);
    root.style.setProperty("--gd-chrome-border", headerTone.border);
    root.style.setProperty("--gd-nav-text", navTone.text);
    root.style.setProperty("--gd-nav-muted", navTone.muted);
    root.style.setProperty("--gd-nav-border", navTone.border);
    root.dataset.gdChrome = luminance(header) !== null && luminance(header)! >= 0.45 ? "light" : "dark";

    if (b.font_family) {
      root.style.setProperty("--gd-font-display", b.font_family);
      root.style.setProperty("--gd-font-body", b.font_family);
    } else {
      root.style.removeProperty("--gd-font-display");
      root.style.removeProperty("--gd-font-body");
    }

    let el = document.getElementById("gatedock-branding-css");
    if (b.custom_css) {
      if (!el) {
        el = document.createElement("style");
        el.id = "gatedock-branding-css";
        document.head.appendChild(el);
      }
      el.textContent = b.custom_css;
    } else if (el) {
      el.remove();
    }

    const boot = consoleBoot();
    const title = boot.display_name || `${(b.org_title || "").trim() || "GateDock"} Web Console`;
    document.title = title;
  }, []);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const [meRes, navRes, pinsRes, brandRes, prefsRes] = await Promise.all([
          getMe(),
          getNav(),
          getPins(),
          getBranding(),
          getPreferences(PREF_NAMESPACE).catch(() => []),
        ]);
        if (cancelled) return;
        setMe(meRes);
        setNav(navRes);
        setPins(pinsRes);
        setBranding(brandRes);
        applyBranding(brandRes);

        const loc = `${window.location.pathname}${window.location.search}`;
        const canonicalPath = canonicalConsolePath(window.location.pathname);
        const canonicalLoc = `${canonicalPath}${window.location.search}`;
        if (canonicalPath.startsWith("/apps/")) {
          const match = matchNavPage(navRes, canonicalPath);
          if (match) {
            setSelected(match);
            const href = match.href || `/apps/${match.app_id}${match.path}`;
            if (isBareAppRoot(canonicalPath)) {
              setPageHref(href);
              try {
                window.history.replaceState({}, "", consolePageURL(href));
              } catch {
                /* ignore history errors */
              }
            } else {
              setPageHref(canonicalLoc);
            }
          } else {
            setPageHref(canonicalLoc);
            if (!isAuthenticated(meRes)) {
              window.location.replace(signInHref(loc));
              return;
            }
          }
        } else if (isDefaultAppPagePath(window.location.pathname)) {
          setPageHref(loc);
        }

        const collapsedPref = prefsRes.find((p) => p.key === PREF_SIDEBAR_COLLAPSED);
        if (collapsedPref && typeof collapsedPref.value === "boolean") {
          setSidebarCollapsed(collapsedPref.value);
          writeCollapsedMirror(collapsedPref.value);
        }
        const widthPref = prefsRes.find((p) => p.key === PREF_SIDEBAR_WIDTH);
        if (widthPref && typeof widthPref.value === "number") {
          const next = clampSidebarWidth(widthPref.value);
          setSidebarWidth(next);
          writeWidthMirror(next);
        }
        const menusPref = prefsRes.find((p) => p.key === PREF_SIDEBAR_MENUS);
        if (menusPref && Array.isArray(menusPref.value)) {
          const next = menusPref.value.filter((v): v is string => typeof v === "string");
          setExpandedMenus(next);
          writeMenusMirror(next);
        }
      } catch (e) {
        if (cancelled) return;
        if (e instanceof ApiError && e.status === 401) return;
        setError(e instanceof Error ? e.message : "Failed to load Web Console");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [applyBranding]);

  const groups = useMemo(() => groupNavByCategory(nav), [nav]);

  const navByKey = useMemo(() => {
    const map = new Map<string, NavItem>();
    for (const item of nav) {
      map.set(navItemKey(item), item);
    }
    return map;
  }, [nav]);

  const selectedKey = selected ? navItemKey(selected) : null;

  const openNavItem = useCallback((item: NavItem) => {
    if (item.down) return;
    setSelected(item);
    const href = item.href || `/apps/${item.app_id}${item.path}`;
    setPageHref(href);
    try {
      window.history.pushState({}, "", consolePageURL(href));
    } catch {
      /* ignore history errors */
    }
  }, []);

  useEffect(() => {
    const onPop = () => {
      const canonicalPath = canonicalConsolePath(window.location.pathname);
      const canonicalLoc = `${canonicalPath}${window.location.search}`;
      if (!canonicalPath.startsWith("/apps/")) {
        if (isDefaultAppPagePath(window.location.pathname)) {
          setPageHref(`${window.location.pathname}${window.location.search}`);
          setSelected(null);
          return;
        }
        setPageHref(null);
        setSelected(null);
        return;
      }
      const match = matchNavPage(nav, canonicalPath);
      if (match && isBareAppRoot(canonicalPath)) {
        const href = match.href || `/apps/${match.app_id}${match.path}`;
        setPageHref(href);
        setSelected(match);
        return;
      }
      setPageHref(canonicalLoc);
      setSelected(match ?? null);
    };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, [nav]);

  const persistPins = useCallback(async (next: Pin[]) => {
    if (!isAuthenticated(me)) return;
    setPins(next);
    try {
      await putPins(next);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return;
      setError(e instanceof Error ? e.message : "Failed to save pins");
    }
  }, [me]);

  const togglePin = useCallback(
    (item: NavItem) => {
      const key = navItemKey(item);
      const exists = pins.some((p) => navItemKey(p) === key);
      if (exists) {
        void persistPins(pins.filter((p) => navItemKey(p) !== key));
        return;
      }
      const next: Pin = {
        app_id: item.app_id,
        path: item.path,
        label: item.label_text || item.label,
        category: item.category,
        order: pins.length,
      };
      void persistPins([...pins, next]);
    },
    [me, pins, persistPins],
  );

  const persistPref = useCallback(
    (key: string, value: unknown) => {
      if (!isAuthenticated(me)) return;
      void putPreference(PREF_NAMESPACE, key, value).catch((e) => {
        if (e instanceof ApiError && e.status === 401) return;
        setError(e instanceof Error ? e.message : "Failed to save preferences");
      });
    },
    [me],
  );

  const changeSidebarWidth = useCallback(
    (width: number, persist: boolean) => {
      const next = clampSidebarWidth(width);
      setSidebarWidth(next);
      writeWidthMirror(next);
      if (persist) persistPref(PREF_SIDEBAR_WIDTH, next);
    },
    [persistPref],
  );

  const changeExpandedMenus = useCallback(
    (keys: string[], persist: boolean) => {
      setExpandedMenus(keys);
      writeMenusMirror(keys);
      if (persist) persistPref(PREF_SIDEBAR_MENUS, keys);
    },
    [persistPref],
  );

  const toggleSidebarCollapsed = useCallback(() => {
    setSidebarCollapsed((prev) => {
      const next = !prev;
      writeCollapsedMirror(next);
      persistPref(PREF_SIDEBAR_COLLAPSED, next);
      return next;
    });
  }, [persistPref]);

  const handleLogout = useCallback(() => {
    void logout();
  }, []);

  if (loading) {
    return (
      <div className="app-shell">
        <div className="loading-screen">
          <div className="loading-spinner" aria-hidden />
          <span>Loading GateDock Web Console…</span>
        </div>
      </div>
    );
  }

  if (!me) {
    return (
      <div className="app-shell">
        <div className="loading-screen">
          <span>{error ?? "Unable to start Web Console"}</span>
        </div>
      </div>
    );
  }

  return (
    <WindowManagerProvider nav={nav} me={me}>
      <div className="app-shell">
        <TopBar
          me={me}
          branding={branding}
          pins={pins}
          navByKey={navByKey}
          selectedKey={selectedKey}
          onOpenSidebar={() => setSidebarOpen(true)}
          onSelectPin={openNavItem}
          onLogout={handleLogout}
          onOpenAccountSettings={() => setAccountOpen(true)}
        />
        {accountOpen && isAuthenticated(me) ? <AccountSettings me={me} onClose={() => setAccountOpen(false)} /> : null}
        {error ? <div className="error-banner" role="alert">{error}</div> : null}
        <div className="app-body">
          <button
            type="button"
            className={`sidebar-backdrop${sidebarOpen ? " visible" : ""}`}
            aria-label="Close navigation"
            onClick={() => setSidebarOpen(false)}
          />
          <Sidebar
            groups={groups}
            selectedKey={selectedKey}
            selectedItem={selected}
            pins={pins}
            open={sidebarOpen}
            collapsed={sidebarCollapsed}
            width={sidebarWidth}
            expandedMenus={expandedMenus}
            onSelect={openNavItem}
            onTogglePin={togglePin}
            onClose={() => setSidebarOpen(false)}
            onToggleCollapsed={toggleSidebarCollapsed}
            onWidthChange={changeSidebarWidth}
            onExpandedMenusChange={changeExpandedMenus}
          />
          <Viewport selected={selected} pageHref={pageHref} nav={nav} me={me} />
        </div>
      </div>
    </WindowManagerProvider>
  );
}
