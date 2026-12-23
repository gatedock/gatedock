import type { LucideIcon, LucideProps } from "lucide-react";
import {
  Boxes,
  Calculator,
  CircleHelp,
  FileCode,
  LayoutGrid,
  Network,
  Scale,
  ScrollText,
  Shield,
  Users,
} from "lucide-react";

/** Curated Lucide map for App Discovery icon names (kebab-case or PascalCase). */
const ICON_MAP: Record<string, LucideIcon> = {
  apps: LayoutGrid,
  boxes: Boxes,
  calculator: Calculator,
  circlehelp: CircleHelp,
  "circle-help": CircleHelp,
  filecode: FileCode,
  "file-code": FileCode,
  layoutgrid: LayoutGrid,
  "layout-grid": LayoutGrid,
  network: Network,
  scale: Scale,
  scroll: ScrollText,
  scrolltext: ScrollText,
  "scroll-text": ScrollText,
  shield: Shield,
  users: Users,
};

function normalizeIconName(name: string): string {
  return name
    .trim()
    .replace(/([a-z0-9])([A-Z])/g, "$1-$2")
    .replace(/[\s_]+/g, "-")
    .toLowerCase();
}

function lookupIcon(name: string): LucideIcon | undefined {
  const key = normalizeIconName(name);
  return ICON_MAP[key] ?? ICON_MAP[key.replace(/-/g, "")];
}

export function resolveNavIcon(name?: string | null): LucideIcon {
  if (!name) return CircleHelp;
  return lookupIcon(name) ?? CircleHelp;
}

export function NavIcon({
  name,
  className,
  size = 18,
  ...props
}: { name?: string | null; className?: string; size?: number } & Omit<LucideProps, "ref" | "size">) {
  const Icon = resolveNavIcon(name);
  return <Icon className={className} size={size} strokeWidth={1.75} aria-hidden {...props} />;
}

/** Prefer the first ordered item that has a known Lucide icon name. */
export function categoryIconName(items: { icon?: string; order: number }[]): string | undefined {
  const sorted = [...items].sort((a, b) => a.order - b.order);
  for (const item of sorted) {
    if (item.icon && lookupIcon(item.icon)) return item.icon;
  }
  for (const item of sorted) {
    if (item.icon) return item.icon;
  }
  return undefined;
}
