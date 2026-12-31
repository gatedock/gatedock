import { ChevronRight, PanelLeft, PanelLeftClose, Star } from "lucide-react";
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type FocusEvent,
  type KeyboardEvent,
  type MouseEvent,
  type PointerEvent as ReactPointerEvent,
} from "react";
import type { NavItem, Pin } from "../api";
import { consolePageURL, isNavMenu, navItemKey } from "../api";
import { NavIcon, categoryIconName } from "../icons";
import { NavLabel, navPlain } from "./NavLabel";
import { navItemDown, navLinkTitle } from "../navDown";
import {
  ancestorMenuKeys,
  groupNavByCategory,
  menuExpandKey,
  type CategoryGroup,
  type NavNode,
} from "../navTree";

export type { CategoryGroup };
export { groupNavByCategory };

export const SIDEBAR_MIN_WIDTH = 180;
export const SIDEBAR_MAX_WIDTH = 480;
export const SIDEBAR_DEFAULT_WIDTH = 260;
const SIDEBAR_RESIZE_STEP = 16;

type SidebarProps = {
  groups: CategoryGroup[];
  selectedKey: string | null;
  selectedItem: NavItem | null;
  pins: Pin[];
  open: boolean;
  collapsed: boolean;
  width: number;
  expandedMenus: string[];
  onSelect: (item: NavItem) => void;
  onTogglePin: (item: NavItem) => void;
  onClose: () => void;
  onToggleCollapsed: () => void;
  onWidthChange: (width: number, persist: boolean) => void;
  onExpandedMenusChange: (keys: string[], persist: boolean) => void;
};

function isPinned(item: NavItem, pins: Pin[]): boolean {
  const key = navItemKey(item);
  return pins.some((p) => navItemKey(p) === key);
}

function isModifiedClick(e: MouseEvent): boolean {
  return e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0;
}

export function clampSidebarWidth(width: number): number {
  if (!Number.isFinite(width)) return SIDEBAR_DEFAULT_WIDTH;
  return Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, Math.round(width)));
}

export function Sidebar({
  groups,
  selectedKey,
  selectedItem,
  pins,
  open,
  collapsed,
  width,
  expandedMenus,
  onSelect,
  onTogglePin,
  onClose,
  onToggleCollapsed,
  onWidthChange,
  onExpandedMenusChange,
}: SidebarProps) {
  // JS-driven flyout avoids :focus-within sticking open after mouse clicks.
  const [flyout, setFlyout] = useState(false);
  const [resizing, setResizing] = useState(false);
  const navRef = useRef<HTMLElement>(null);
  const expanded = useMemo(() => new Set(expandedMenus), [expandedMenus]);

  useEffect(() => {
    if (!collapsed) setFlyout(false);
  }, [collapsed]);

  useEffect(() => {
    if (!selectedItem || isNavMenu(selectedItem)) return;
    const needed = ancestorMenuKeys(selectedItem);
    if (needed.length === 0) return;
    const missing = needed.filter((key) => !expanded.has(key));
    if (missing.length === 0) return;
    onExpandedMenusChange([...expandedMenus, ...missing], true);
  }, [selectedItem, expanded, expandedMenus, onExpandedMenusChange]);

  const onSidebarBlur = useCallback((e: FocusEvent<HTMLElement>) => {
    const next = e.relatedTarget as Node | null;
    if (next && e.currentTarget.contains(next)) return;
    setFlyout(false);
  }, []);

  const toggleMenu = useCallback(
    (category: string, path: string) => {
      const key = menuExpandKey(category, path);
      const next = expanded.has(key) ? expandedMenus.filter((k) => k !== key) : [...expandedMenus, key];
      onExpandedMenusChange(next, true);
    },
    [expanded, expandedMenus, onExpandedMenusChange],
  );

  const focusNavItem = (delta: number) => {
    const root = navRef.current;
    if (!root) return;
    const items = [...root.querySelectorAll<HTMLElement>("[data-nav-focus]")];
    const index = items.findIndex((el) => el === document.activeElement);
    const next = items[Math.max(0, Math.min(items.length - 1, (index < 0 ? 0 : index) + delta))];
    next?.focus();
  };

  const onNavKeyDown = (e: KeyboardEvent<HTMLElement>) => {
    const target = e.target as HTMLElement;
    const menuPath = target.dataset.menuPath;
    const category = target.dataset.menuCategory;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      focusNavItem(1);
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      focusNavItem(-1);
      return;
    }
    if (!menuPath || !category) return;
    const key = menuExpandKey(category, menuPath);
    const isOpen = expanded.has(key);
    if (e.key === "ArrowRight" && !isOpen) {
      e.preventDefault();
      toggleMenu(category, menuPath);
    } else if (e.key === "ArrowLeft" && isOpen) {
      e.preventDefault();
      toggleMenu(category, menuPath);
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      toggleMenu(category, menuPath);
    }
  };

  const startResize = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (collapsed) return;
    e.preventDefault();
    e.currentTarget.setPointerCapture(e.pointerId);
    const startX = e.clientX;
    const startW = width;
    setResizing(true);
    const onMove = (ev: PointerEvent) => {
      onWidthChange(clampSidebarWidth(startW + (ev.clientX - startX)), false);
    };
    const onUp = (ev: PointerEvent) => {
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", onUp);
      setResizing(false);
      onWidthChange(clampSidebarWidth(startW + (ev.clientX - startX)), true);
    };
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", onUp);
  };

  const onHandleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === "ArrowLeft") {
      e.preventDefault();
      onWidthChange(clampSidebarWidth(width - SIDEBAR_RESIZE_STEP), true);
    } else if (e.key === "ArrowRight") {
      e.preventDefault();
      onWidthChange(clampSidebarWidth(width + SIDEBAR_RESIZE_STEP), true);
    } else if (e.key === "Home") {
      e.preventDefault();
      onWidthChange(SIDEBAR_MIN_WIDTH, true);
    } else if (e.key === "End") {
      e.preventDefault();
      onWidthChange(SIDEBAR_MAX_WIDTH, true);
    }
  };

  return (
    <div className={`sidebar-slot${collapsed ? " collapsed" : ""}`} style={{ ["--gd-sidebar-width" as string]: `${width}px` }}>
      <aside
        className={`sidebar${open ? " open" : ""}${collapsed ? " collapsed" : ""}${collapsed && flyout ? " flyout" : ""}`}
        aria-label="Console navigation"
        onMouseEnter={() => {
          if (collapsed) setFlyout(true);
        }}
        onMouseLeave={() => setFlyout(false)}
        onFocus={() => {
          if (collapsed) setFlyout(true);
        }}
        onBlur={onSidebarBlur}
      >
        <nav className="sidebar-nav" ref={navRef} onKeyDown={onNavKeyDown}>
          {groups.length === 0 ? (
            <p className="sidebar-empty">No Docked Apps in the sidebar yet.</p>
          ) : (
            groups.map((group) => {
              const iconName = categoryIconName(group.items.filter((item) => !isNavMenu(item)));
              return (
                <div key={group.category} className="nav-category">
                  <div className="nav-category-label" title={group.category}>
                    <NavIcon name={iconName} className="nav-category-icon" size={18} />
                    <span className="nav-category-text">{group.category}</span>
                  </div>
                  <div className="nav-category-pages">
                    {group.nodes.map((node) => (
                      <NavTreeNode
                        key={node.type === "menu" ? `menu:${node.path}` : navItemKey(node.item)}
                        node={node}
                        category={group.category}
                        selectedKey={selectedKey}
                        pins={pins}
                        expanded={expanded}
                        onSelect={onSelect}
                        onTogglePin={onTogglePin}
                        onClose={onClose}
                        onToggleMenu={toggleMenu}
                        closeFlyout={() => setFlyout(false)}
                      />
                    ))}
                  </div>
                </div>
              );
            })
          )}
        </nav>
        <div className="sidebar-footer">
          <button
            type="button"
            className="sidebar-collapse-btn"
            title={collapsed ? "Expand navigation" : "Collapse navigation"}
            aria-label={collapsed ? "Expand navigation" : "Collapse navigation"}
            aria-pressed={collapsed}
            onClick={(e) => {
              onToggleCollapsed();
              setFlyout(false);
              (e.currentTarget as HTMLElement).blur();
            }}
          >
            {collapsed ? <PanelLeft size={18} aria-hidden /> : <PanelLeftClose size={18} aria-hidden />}
            <span className="sidebar-collapse-label">{collapsed ? "Expand" : "Collapse"}</span>
          </button>
        </div>
        {!collapsed ? (
          <div
            className="sidebar-resize-handle"
            role="separator"
            aria-orientation="vertical"
            aria-label="Resize navigation"
            aria-valuemin={SIDEBAR_MIN_WIDTH}
            aria-valuemax={SIDEBAR_MAX_WIDTH}
            aria-valuenow={width}
            tabIndex={0}
            onPointerDown={startResize}
            onDoubleClick={() => onWidthChange(SIDEBAR_DEFAULT_WIDTH, true)}
            onKeyDown={onHandleKeyDown}
          />
        ) : null}
      </aside>
      {resizing ? <div className="sidebar-resize-shield" data-testid="sidebar-resize-shield" /> : null}
    </div>
  );
}

type NodeProps = {
  node: NavNode;
  category: string;
  selectedKey: string | null;
  pins: Pin[];
  expanded: Set<string>;
  onSelect: (item: NavItem) => void;
  onTogglePin: (item: NavItem) => void;
  onClose: () => void;
  onToggleMenu: (category: string, path: string) => void;
  closeFlyout: () => void;
};

function NavTreeNode({
  node,
  category,
  selectedKey,
  pins,
  expanded,
  onSelect,
  onTogglePin,
  onClose,
  onToggleMenu,
  closeFlyout,
}: NodeProps) {
  if (node.type === "menu") {
    const key = menuExpandKey(category, node.path);
    const isOpen = expanded.has(key);
    return (
      <div className={`nav-submenu${isOpen ? " open" : ""}`}>
        <button
          type="button"
          className="nav-submenu-btn"
          data-nav-focus=""
          data-menu-path={node.path}
          data-menu-category={category}
          aria-expanded={isOpen}
          title={navPlain(node.item)}
          onClick={() => onToggleMenu(category, node.path)}
        >
          <NavLabel className="nav-page-label" html={node.item.label} />
          <ChevronRight className="nav-submenu-chevron" size={16} aria-hidden />
        </button>
        {isOpen ? (
          <div className="nav-submenu-children">
            {node.children.map((child) => (
              <NavTreeNode
                key={child.type === "menu" ? `menu:${child.path}` : navItemKey(child.item)}
                node={child}
                category={category}
                selectedKey={selectedKey}
                pins={pins}
                expanded={expanded}
                onSelect={onSelect}
                onTogglePin={onTogglePin}
                onClose={onClose}
                onToggleMenu={onToggleMenu}
                closeFlyout={closeFlyout}
              />
            ))}
          </div>
        ) : null}
      </div>
    );
  }

  const item = node.item;
  const key = navItemKey(item);
  const pinned = isPinned(item, pins);
  const down = navItemDown(item);
  const title = navLinkTitle(item, navPlain(item));
  return (
    <div className="nav-page">
      {down ? (
        <span
          className="nav-page-link down"
          data-nav-focus=""
          tabIndex={0}
          title={title}
          aria-disabled="true"
        >
          <NavLabel className="nav-page-label" html={item.label} />
        </span>
      ) : (
        <a
          href={consolePageURL(item.href)}
          className={`nav-page-link${selectedKey === key ? " active" : ""}`}
          data-nav-focus=""
          title={title}
          onClick={(e) => {
            if (isModifiedClick(e)) return;
            e.preventDefault();
            onSelect(item);
            onClose();
            closeFlyout();
            (e.currentTarget as HTMLElement).blur();
          }}
        >
          <NavLabel className="nav-page-label" html={item.label} />
        </a>
      )}
      <button
        type="button"
        className={`nav-pin-btn${pinned ? " pinned" : ""}`}
        title={pinned ? "Unpin shortcut" : "Pin shortcut"}
        aria-label={pinned ? "Unpin shortcut" : "Pin shortcut"}
        onClick={(e) => {
          e.stopPropagation();
          onTogglePin(item);
        }}
      >
        <Star size={15} fill={pinned ? "currentColor" : "none"} aria-hidden />
      </button>
    </div>
  );
}
