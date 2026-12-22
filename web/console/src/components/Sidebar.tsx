import { PanelLeft, PanelLeftClose, Star } from "lucide-react";
import { useCallback, useEffect, useState, type FocusEvent, type MouseEvent } from "react";
import type { NavItem, Pin } from "../api";
import { navItemKey } from "../api";
import { NavIcon, categoryIconName } from "../icons";

export type CategoryGroup = {
  category: string;
  items: NavItem[];
};

type SidebarProps = {
  groups: CategoryGroup[];
  selectedKey: string | null;
  pins: Pin[];
  open: boolean;
  collapsed: boolean;
  onSelect: (item: NavItem) => void;
  onTogglePin: (item: NavItem) => void;
  onClose: () => void;
  onToggleCollapsed: () => void;
};

function isPinned(item: NavItem, pins: Pin[]): boolean {
  const key = navItemKey(item);
  return pins.some((p) => navItemKey(p) === key);
}

function isModifiedClick(e: MouseEvent): boolean {
  return e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0;
}

export function Sidebar({
  groups,
  selectedKey,
  pins,
  open,
  collapsed,
  onSelect,
  onTogglePin,
  onClose,
  onToggleCollapsed,
}: SidebarProps) {
  // JS-driven flyout avoids :focus-within sticking open after mouse clicks.
  const [flyout, setFlyout] = useState(false);

  useEffect(() => {
    if (!collapsed) setFlyout(false);
  }, [collapsed]);

  const onSidebarBlur = useCallback((e: FocusEvent<HTMLElement>) => {
    const next = e.relatedTarget as Node | null;
    if (next && e.currentTarget.contains(next)) return;
    setFlyout(false);
  }, []);

  return (
    <div className={`sidebar-slot${collapsed ? " collapsed" : ""}`}>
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
        <nav className="sidebar-nav">
          {groups.length === 0 ? (
            <p className="sidebar-empty">No Docked Apps in the sidebar yet.</p>
          ) : (
            groups.map((group) => {
              const iconName = categoryIconName(group.items);
              return (
                <div key={group.category} className="nav-category">
                  <div className="nav-category-label" title={group.category}>
                    <NavIcon name={iconName} className="nav-category-icon" size={18} />
                    <span className="nav-category-text">{group.category}</span>
                  </div>
                  <div className="nav-category-pages">
                    {group.items.map((item) => {
                      const key = navItemKey(item);
                      const pinned = isPinned(item, pins);
                      return (
                        <div key={key} className="nav-page">
                          <a
                            href={item.href}
                            className={`nav-page-link${selectedKey === key ? " active" : ""}`}
                            onClick={(e) => {
                              if (isModifiedClick(e)) return;
                              e.preventDefault();
                              onSelect(item);
                              onClose();
                              setFlyout(false);
                              (e.currentTarget as HTMLElement).blur();
                            }}
                          >
                            {item.icon ? (
                              <NavIcon name={item.icon} className="nav-page-icon" size={16} />
                            ) : null}
                            <span className="nav-page-label">{item.label}</span>
                          </a>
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
                    })}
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
      </aside>
    </div>
  );
}

export function groupNavByCategory(items: NavItem[] | null | undefined): CategoryGroup[] {
  const byCat = new Map<string, NavItem[]>();
  for (const item of items ?? []) {
    const list = byCat.get(item.category) ?? [];
    list.push(item);
    byCat.set(item.category, list);
  }
  const groups: CategoryGroup[] = [];
  for (const [category, catItems] of byCat) {
    const sorted = [...catItems].sort((a, b) => {
      if (a.order !== b.order) return a.order - b.order;
      return a.label.localeCompare(b.label);
    });
    groups.push({ category, items: sorted });
  }
  groups.sort((a, b) => a.category.localeCompare(b.category));
  return groups;
}
