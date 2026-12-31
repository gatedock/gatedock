import { isNavMenu, type NavItem } from "./api";
import { navItemText } from "./navLabel";

export type NavNode =
  | { type: "page"; item: NavItem }
  | { type: "menu"; item: NavItem; path: string; children: NavNode[] };

export type CategoryGroup = {
  category: string;
  items: NavItem[];
  nodes: NavNode[];
};

function parentMenuPath(path: string): string {
  const i = path.lastIndexOf("/");
  return i < 0 ? "" : path.slice(0, i);
}

function sortItems(items: NavItem[]): NavItem[] {
  return [...items].sort((a, b) => {
    if (a.order !== b.order) return a.order - b.order;
    return navItemText(a).localeCompare(navItemText(b));
  });
}

export function menuExpandKey(category: string, menuPath: string): string {
  return `${category}::${menuPath}`;
}

export function ancestorMenuKeys(item: NavItem): string[] {
  const keys: string[] = [];
  let path = item.menu ?? "";
  while (path) {
    keys.push(menuExpandKey(item.category, path));
    path = parentMenuPath(path);
  }
  return keys;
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
    const sorted = sortItems(catItems);
    groups.push({ category, items: sorted, nodes: buildCategoryNodes(sorted) });
  }
  groups.sort((a, b) => a.category.localeCompare(b.category));
  return groups;
}

function buildCategoryNodes(items: NavItem[]): NavNode[] {
  const menus = new Map<string, NavItem>();
  for (const item of items) {
    if (isNavMenu(item) && item.menu) menus.set(item.menu, item);
  }

  const childrenOf = new Map<string, NavItem[]>();
  const roots: NavItem[] = [];
  const attach = (parent: string, item: NavItem) => {
    const list = childrenOf.get(parent) ?? [];
    list.push(item);
    childrenOf.set(parent, list);
  };

  for (const item of items) {
    if (isNavMenu(item)) {
      const path = item.menu ?? "";
      const parent = parentMenuPath(path);
      if (parent && menus.has(parent)) attach(parent, item);
      else roots.push(item);
      continue;
    }
    const parent = item.menu ?? "";
    if (parent && menus.has(parent)) attach(parent, item);
    else roots.push(item);
  }

  const toNode = (item: NavItem): NavNode | null => {
    if (!isNavMenu(item)) return { type: "page", item };
    const path = item.menu ?? "";
    const children = sortItems(childrenOf.get(path) ?? [])
      .map(toNode)
      .filter((n): n is NavNode => n !== null);
    if (children.length === 0) return null;
    return { type: "menu", item, path, children };
  };

  return sortItems(roots)
    .map(toNode)
    .filter((n): n is NavNode => n !== null);
}
