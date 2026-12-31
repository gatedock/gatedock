import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type PointerEvent as ReactPointerEvent,
  type ReactNode,
} from "react";
import { ExternalLink, X } from "lucide-react";
import type { Me, NavItem } from "../api";
import { PageHost } from "../components/PageHost";
import { trapTabKey } from "./focus";
import { parseAppRoute, resolvePage, routeKey } from "./resolve";
import {
  WINDOW_SIZES,
  normalizeSize,
  type ConsoleWindow,
  type OpenWindowOptions,
  type WindowCloseResult,
  type WindowSize,
} from "./types";

const MODAL_HISTORY_KEY = "gatedockModal";
const MOBILE_QUERY = "(max-width: 768px)";

type OpenRequest = {
  path: string;
  opts?: OpenWindowOptions;
  openerRequestId?: string;
  openerFrame?: Window | null;
  openerElement?: HTMLElement | null;
};

type WindowManagerValue = {
  openWindow: (path: string, opts?: OpenWindowOptions) => Promise<WindowCloseResult>;
};

const WindowManagerContext = createContext<WindowManagerValue | null>(null);

export function useWindowManager(): WindowManagerValue {
  const ctx = useContext(WindowManagerContext);
  if (!ctx) {
    throw new Error("useWindowManager must be used inside WindowManagerProvider");
  }
  return ctx;
}

type ProviderProps = {
  nav: NavItem[];
  me: Me;
  children: ReactNode;
};

let nextWindowSeq = 1;
let nextZ = 80;

function isMobile(): boolean {
  return window.matchMedia(MOBILE_QUERY).matches;
}

function defaultPosition(index: number, size: WindowSize): { x: number; y: number } {
  if (size === "full" || isMobile()) return { x: 0, y: 0 };
  const cascade = (index % 6) * 28;
  return { x: 280 + cascade, y: 88 + cascade };
}

function confirmDiscard(): boolean {
  return window.confirm("This window has unsaved changes. Close it anyway?");
}

export function WindowManagerProvider({ nav, me, children }: ProviderProps) {
  const [windows, setWindows] = useState<ConsoleWindow[]>([]);
  const [dragging, setDragging] = useState(false);
  const windowsRef = useRef(windows);
  windowsRef.current = windows;
  const navRef = useRef(nav);
  navRef.current = nav;
  const pendingClose = useRef(new Map<string, (result: WindowCloseResult) => void>());
  const requestResolvers = useRef(new Map<string, { frame: Window | null; resolve?: (result: WindowCloseResult) => void }>());
  const dragRef = useRef<{ id: string; dx: number; dy: number } | null>(null);
  const closingFromHistory = useRef(false);

  const notifyOpener = useCallback((win: ConsoleWindow, result: WindowCloseResult) => {
    if (win.openerRequestId) {
      const pending = requestResolvers.current.get(win.openerRequestId);
      requestResolvers.current.delete(win.openerRequestId);
      pending?.resolve?.(result);
      if (win.openerFrame) {
        try {
          win.openerFrame.postMessage(
            {
              source: "gatedock-console",
              type: "windowClosed",
              id: win.openerRequestId,
              result,
            },
            window.location.origin,
          );
        } catch {
          /* opener iframe may already be gone */
        }
      }
    }
    const local = pendingClose.current.get(win.id);
    if (local) {
      pendingClose.current.delete(win.id);
      local(result);
    }
    if (win.openerElement && document.contains(win.openerElement)) {
      win.openerElement.focus();
    }
  }, []);

  const closeWindowById = useCallback(
    (id: string, result: WindowCloseResult, opts?: { force?: boolean; fromHistory?: boolean }) => {
      const current = windowsRef.current.find((w) => w.id === id);
      if (!current) return false;
      if (!opts?.force && current.dirty && !confirmDiscard()) {
        return false;
      }
      setWindows((prev) => prev.filter((w) => w.id !== id));
      notifyOpener(current, result);
      if (current.modal && !opts?.fromHistory && history.state && history.state[MODAL_HISTORY_KEY] === id) {
        closingFromHistory.current = true;
        history.back();
      }
      return true;
    },
    [notifyOpener],
  );

  const focusWindow = useCallback((id: string) => {
    setWindows((prev) => {
      const maxZ = prev.reduce((m, w) => Math.max(m, w.z), nextZ);
      nextZ = maxZ + 1;
      return prev.map((w) => (w.id === id ? { ...w, z: nextZ } : w));
    });
  }, []);

  const openInternal = useCallback(
    (req: OpenRequest): Promise<WindowCloseResult> => {
      const key = routeKey(req.path);
      const parsed = parseAppRoute(req.path);
      if (!key || !parsed) {
        return Promise.resolve({ changed: false });
      }
      const existing = windowsRef.current.find((w) => w.routeKey === key);
      if (existing) {
        focusWindow(existing.id);
        return new Promise((resolve) => {
          const prev = pendingClose.current.get(existing.id);
          pendingClose.current.set(existing.id, (result) => {
            prev?.(result);
            resolve(result);
          });
        });
      }

      const page = resolvePage(req.path, navRef.current);
      const size = normalizeSize(req.opts?.size);
      const modal = !!req.opts?.modal;
      const id = `gw-${nextWindowSeq++}`;
      nextZ += 1;
      const pos = defaultPosition(windowsRef.current.length, size);
      const openerElement =
        req.openerElement ??
        (document.activeElement instanceof HTMLElement ? document.activeElement : null);

      const win: ConsoleWindow = {
        id,
        routeKey: key,
        href: parsed.href,
        title: page?.labelText || page?.label || parsed.appId,
        size,
        modal,
        dirty: false,
        changed: false,
        z: nextZ,
        x: pos.x,
        y: pos.y,
        openerRequestId: req.openerRequestId,
        openerFrame: req.openerFrame ?? null,
        openerElement,
      };

      if (modal) {
        history.pushState({ [MODAL_HISTORY_KEY]: id }, "");
      }

      setWindows((prev) => [...prev, win]);
      return new Promise((resolve) => {
        pendingClose.current.set(id, resolve);
      });
    },
    [focusWindow],
  );

  const openWindow = useCallback(
    (path: string, opts?: OpenWindowOptions) => openInternal({ path, opts }),
    [openInternal],
  );

  const findWindowForSource = useCallback((source: Window | null): ConsoleWindow | null => {
    if (!source) return null;
    const frames = document.querySelectorAll<HTMLIFrameElement>("iframe.gd-window-iframe");
    for (const frame of frames) {
      if (frame.contentWindow === source) {
        const id = frame.closest("[data-window-id]")?.getAttribute("data-window-id");
        if (!id) return null;
        return windowsRef.current.find((w) => w.id === id) ?? null;
      }
    }
    return null;
  }, []);

  useEffect(() => {
    const onMessage = (event: MessageEvent) => {
      if (event.origin !== window.location.origin) return;
      const data = event.data;
      if (!data || data.source !== "gatedock") return;
      const source = event.source as Window | null;

      if (data.type === "openWindow") {
        const requestId = typeof data.id === "string" ? data.id : undefined;
        if (requestId) {
          requestResolvers.current.set(requestId, { frame: source });
        }
        void openInternal({
          path: String(data.path || ""),
          opts: { size: data.size, modal: !!data.modal },
          openerRequestId: requestId,
          openerFrame: source,
        });
        return;
      }

      if (data.type === "escape") {
        const stack = [...windowsRef.current].sort((a, b) => b.z - a.z);
        const top = stack[0];
        if (top) closeWindowById(top.id, { changed: top.changed });
        return;
      }

      const owner = findWindowForSource(source);
      if (!owner) return;
      if (data.type === "closeWindow") {
        closeWindowById(owner.id, { changed: !!data.changed }, { force: true });
        return;
      }
      if (data.type === "setDirty") {
        setWindows((prev) => prev.map((w) => (w.id === owner.id ? { ...w, dirty: data.dirty !== false } : w)));
        return;
      }
      if (data.type === "setTitle" && typeof data.title === "string" && data.title.trim()) {
        setWindows((prev) => prev.map((w) => (w.id === owner.id ? { ...w, title: data.title.trim() } : w)));
      }
    };
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, [closeWindowById, findWindowForSource, openInternal]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      const stack = [...windowsRef.current].sort((a, b) => b.z - a.z);
      const top = stack[0];
      if (!top) return;
      event.preventDefault();
      closeWindowById(top.id, { changed: top.changed });
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [closeWindowById]);

  useEffect(() => {
    const onPop = () => {
      if (closingFromHistory.current) {
        closingFromHistory.current = false;
        return;
      }
      const modal = [...windowsRef.current].filter((w) => w.modal).sort((a, b) => b.z - a.z)[0];
      if (modal) {
        closeWindowById(modal.id, { changed: modal.changed }, { fromHistory: true });
      }
    };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, [closeWindowById]);

  useEffect(() => {
    const onMove = (event: PointerEvent) => {
      const drag = dragRef.current;
      if (!drag) return;
      setWindows((prev) =>
        prev.map((w) =>
          w.id === drag.id
            ? {
                ...w,
                x: Math.max(8, event.clientX - drag.dx),
                y: Math.max(8, event.clientY - drag.dy),
              }
            : w,
        ),
      );
    };
    const onUp = () => {
      if (!dragRef.current) return;
      dragRef.current = null;
      setDragging(false);
    };
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", onUp);
    return () => {
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", onUp);
    };
  }, []);

  const value = useMemo(() => ({ openWindow }), [openWindow]);
  const topModal = [...windows].filter((w) => w.modal).sort((a, b) => b.z - a.z)[0] ?? null;

  return (
    <WindowManagerContext.Provider value={value}>
      {children}
      <div className="gd-window-layer" aria-live="polite">
        {topModal ? <div className="gd-window-backdrop" data-testid="gd-window-backdrop" /> : null}
        {windows.map((win) => (
          <WindowChrome
            key={win.id}
            win={win}
            nav={nav}
            me={me}
            openWindow={openWindow}
            onFocus={() => focusWindow(win.id)}
            onClose={() => closeWindowById(win.id, { changed: win.changed })}
            onPopOut={() => window.open(win.href, "_blank", "noopener")}
            onDirty={(dirty) =>
              setWindows((prev) => prev.map((w) => (w.id === win.id ? { ...w, dirty } : w)))
            }
            onTitle={(title) =>
              setWindows((prev) => prev.map((w) => (w.id === win.id ? { ...w, title } : w)))
            }
            onCloseFromApp={(changed) => closeWindowById(win.id, { changed }, { force: true })}
            onDragStart={(event) => {
              if (win.modal || win.size === "full" || isMobile()) return;
              const target = event.currentTarget.parentElement;
              if (!target) return;
              const rect = target.getBoundingClientRect();
              dragRef.current = { id: win.id, dx: event.clientX - rect.left, dy: event.clientY - rect.top };
              setDragging(true);
              focusWindow(win.id);
            }}
          />
        ))}
        {dragging ? <div className="gd-window-drag-shield" data-testid="gd-window-drag-shield" /> : null}
      </div>
    </WindowManagerContext.Provider>
  );
}

type ChromeProps = {
  win: ConsoleWindow;
  nav: NavItem[];
  me: Me;
  openWindow: (path: string, opts?: OpenWindowOptions) => Promise<WindowCloseResult>;
  onFocus: () => void;
  onClose: () => void;
  onPopOut: () => void;
  onDirty: (dirty: boolean) => void;
  onTitle: (title: string) => void;
  onCloseFromApp: (changed: boolean) => void;
  onDragStart: (event: ReactPointerEvent<HTMLDivElement>) => void;
};

function WindowChrome({
  win,
  nav,
  me,
  openWindow,
  onFocus,
  onClose,
  onPopOut,
  onDirty,
  onTitle,
  onCloseFromApp,
  onDragStart,
}: ChromeProps) {
  const rootRef = useRef<HTMLDivElement>(null);
  const size = WINDOW_SIZES[win.size];
  const mobile = typeof window !== "undefined" && isMobile();
  const full = win.size === "full" || mobile;

  useEffect(() => {
    const root = rootRef.current;
    if (!root) return;
    const previouslyFocused = document.activeElement as HTMLElement | null;
    const focusTarget =
      root.querySelector<HTMLElement>(".gd-window-close") || root;
    focusTarget.focus();
    return () => {
      if (previouslyFocused && document.contains(previouslyFocused)) {
        previouslyFocused.focus();
      }
    };
  }, [win.id]);

  useEffect(() => {
    if (!win.modal) return;
    const root = rootRef.current;
    if (!root) return;
    const onKey = (event: KeyboardEvent) => trapTabKey(event, root);
    root.addEventListener("keydown", onKey);
    return () => root.removeEventListener("keydown", onKey);
  }, [win.modal, win.id]);

  const style: CSSProperties = full
    ? { zIndex: win.z }
    : {
        zIndex: win.z,
        width: size.width,
        height: size.height,
        left: win.x,
        top: win.y,
      };

  return (
    <div
      ref={rootRef}
      className={`gd-window${win.modal ? " modal" : ""}${full ? " full" : ""}`}
      style={style}
      role="dialog"
      aria-modal={win.modal ? "true" : "false"}
      aria-labelledby={`${win.id}-title`}
      data-window-id={win.id}
      data-testid="gd-window"
      data-route={win.href}
      tabIndex={-1}
      onMouseDown={onFocus}
    >
      <div
        className="gd-window-titlebar"
        data-testid="gd-window-titlebar"
        onPointerDown={onDragStart}
      >
        <h2 id={`${win.id}-title`} className="gd-window-title">
          {win.title}
          {win.dirty ? <span className="gd-window-dirty" title="Unsaved changes"> •</span> : null}
        </h2>
        <div className="gd-window-actions">
          <button
            type="button"
            className="gd-window-icon-btn"
            title="Open in browser tab"
            aria-label="Open in browser tab"
            onClick={onPopOut}
            onPointerDown={(e) => e.stopPropagation()}
          >
            <ExternalLink size={15} aria-hidden />
          </button>
          <button
            type="button"
            className="gd-window-icon-btn gd-window-close"
            title="Close window"
            aria-label="Close window"
            onClick={onClose}
            onPointerDown={(e) => e.stopPropagation()}
          >
            <X size={16} aria-hidden />
          </button>
        </div>
      </div>
      <div className="gd-window-body">
        <PageHost
          href={win.href}
          nav={nav}
          me={me}
          chrome="window"
          iframeClassName="gd-window-iframe"
          iframeTitle={win.title}
          inWindow
          openWindow={openWindow}
          closeWindow={(opts) => onCloseFromApp(!!opts?.changed)}
          setDirty={(dirty) => onDirty(dirty !== false)}
          setTitle={onTitle}
        />
      </div>
    </div>
  );
}
