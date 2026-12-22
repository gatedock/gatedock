import type { NavItem, Pin } from "../api";
import { navItemKey } from "../api";

export type CategoryGroup = {
  category: string;
  items: NavItem[];
};

type SidebarProps = {
  groups: CategoryGroup[];
  selectedKey: string | null;
  pins: Pin[];
  open: boolean;
  onSelect: (item: NavItem) => void;
  onTogglePin: (item: NavItem) => void;
  onClose: () => void;
};

function isPinned(item: NavItem, pins: Pin[]): boolean {
  const key = navItemKey(item);
  return pins.some((p) => navItemKey(p) === key);
}

export function Sidebar({
  groups,
  selectedKey,
  pins,
  open,
  onSelect,
  onTogglePin,
  onClose,
}: SidebarProps) {
  return (
    <aside className={`sidebar${open ? " open" : ""}`} aria-label="Console navigation">
      <nav className="sidebar-nav">
        {groups.length === 0 ? (
          <p style={{ padding: "12px 10px", color: "var(--gd-text-muted)", margin: 0 }}>
            No Docked Apps in the sidebar yet.
          </p>
        ) : (
          groups.map((group) => (
            <div key={group.category} className="nav-category">
              <div className="nav-category-label">{group.category}</div>
              {group.items.map((item) => {
                const key = navItemKey(item);
                const pinned = isPinned(item, pins);
                return (
                  <div key={key} className="nav-page">
                    <button
                      type="button"
                      className={`nav-page-link${selectedKey === key ? " active" : ""}`}
                      onClick={() => {
                        onSelect(item);
                        onClose();
                      }}
                    >
                      <span className="nav-page-label">{item.label}</span>
                    </button>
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
                      <StarIcon filled={pinned} />
                    </button>
                  </div>
                );
              })}
            </div>
          ))
        )}
      </nav>
    </aside>
  );
}

function StarIcon({ filled }: { filled: boolean }) {
  if (filled) {
    return (
      <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden>
        <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z" />
      </svg>
    );
  }
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
      <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z" />
    </svg>
  );
}

export function groupNavByCategory(items: NavItem[]): CategoryGroup[] {
  const byCat = new Map<string, NavItem[]>();
  for (const item of items) {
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