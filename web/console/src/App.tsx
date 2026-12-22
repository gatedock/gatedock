import { useCallback, useEffect, useMemo, useState } from "react";
import {
  getBranding,
  getMe,
  getNav,
  getPins,
  putPins,
  logout,
  navItemKey,
  type Me,
  type NavItem,
  type Pin,
  type Branding,
  ApiError,
} from "./api";
import { Sidebar, groupNavByCategory } from "./components/Sidebar";
import { TopBar } from "./components/TopBar";
import { Viewport } from "./components/Viewport";

const DEFAULT_HEADER = "#0F172A";
const DEFAULT_ACCENT = "#0EA5E9";

export function App() {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [me, setMe] = useState<Me | null>(null);
  const [nav, setNav] = useState<NavItem[]>([]);
  const [pins, setPins] = useState<Pin[]>([]);
  const [branding, setBranding] = useState<Branding>({
    org_title: "",
    logo_url: "",
    header_color: "",
    accent_color: "",
    custom_css: "",
  });
  const [selected, setSelected] = useState<NavItem | null>(null);
  const [sidebarOpen, setSidebarOpen] = useState(false);

  const applyBranding = useCallback((b: Branding) => {
    const root = document.documentElement;
    const header = b.header_color || DEFAULT_HEADER;
    const accent = b.accent_color || DEFAULT_ACCENT;
    root.style.setProperty("--gd-header", header);
    root.style.setProperty("--gd-accent", accent);
    root.style.setProperty("--gd-slate", header);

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
  }, []);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const [meRes, navRes, pinsRes, brandRes] = await Promise.all([
          getMe(),
          getNav(),
          getPins(),
          getBranding(),
        ]);
        if (cancelled) return;
        setMe(meRes);
        setNav(navRes);
        setPins(pinsRes);
        setBranding(brandRes);
        applyBranding(brandRes);
      } catch (e) {
        if (cancelled) return;
        if (e instanceof ApiError && e.status === 401) return;
        setError(e instanceof Error ? e.message : "Failed to load Console");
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

  const persistPins = useCallback(async (next: Pin[]) => {
    setPins(next);
    try {
      await putPins(next);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return;
      setError(e instanceof Error ? e.message : "Failed to save pins");
    }
  }, []);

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
        label: item.label,
        category: item.category,
        order: pins.length,
      };
      void persistPins([...pins, next]);
    },
    [pins, persistPins],
  );

  const handleLogout = useCallback(() => {
    void logout();
  }, []);

  if (loading) {
    return (
      <div className="app-shell">
        <div className="loading-screen">
          <div className="loading-spinner" aria-hidden />
          <span>Loading GateDock Console…</span>
        </div>
      </div>
    );
  }

  if (!me) {
    return (
      <div className="app-shell">
        <div className="loading-screen">
          <span>{error ?? "Unable to start Console"}</span>
        </div>
      </div>
    );
  }

  return (
    <div className="app-shell">
      <TopBar
        me={me}
        branding={branding}
        pins={pins}
        navByKey={navByKey}
        selectedKey={selectedKey}
        onOpenSidebar={() => setSidebarOpen(true)}
        onSelectPin={(item) => setSelected(item)}
        onLogout={handleLogout}
      />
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
          pins={pins}
          open={sidebarOpen}
          onSelect={setSelected}
          onTogglePin={togglePin}
          onClose={() => setSidebarOpen(false)}
        />
        <Viewport selected={selected} me={me} />
      </div>
    </div>
  );
}