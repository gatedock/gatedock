import type { NavItem } from "./api";

export const APP_DOWN_TITLE = "This app is down";

export function navItemDown(item: Pick<NavItem, "down"> | null | undefined): boolean {
  return !!item?.down;
}

export function navLinkTitle(item: NavItem, plainLabel: string): string {
  if (navItemDown(item)) return APP_DOWN_TITLE;
  return plainLabel;
}
