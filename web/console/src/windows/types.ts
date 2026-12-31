export type WindowSize = "small" | "medium" | "large" | "full";

export type OpenWindowOptions = {
  size?: WindowSize | string;
  modal?: boolean;
};

export type WindowCloseResult = {
  changed: boolean;
};

export type ResolvedPage = {
  appId: string;
  appPath: string;
  href: string;
  label: string;
  labelText?: string;
  uiMode: string;
  scriptModule?: string;
};

export type ConsoleWindow = {
  id: string;
  routeKey: string;
  href: string;
  title: string;
  size: WindowSize;
  modal: boolean;
  dirty: boolean;
  changed: boolean;
  z: number;
  x: number;
  y: number;
  openerRequestId?: string;
  openerFrame?: Window | null;
  openerElement?: HTMLElement | null;
};

export const WINDOW_SIZES: Record<WindowSize, { width: number; height: number }> = {
  small: { width: 420, height: 320 },
  medium: { width: 680, height: 500 },
  large: { width: 920, height: 680 },
  full: { width: 0, height: 0 },
};

export function normalizeSize(size: string | undefined): WindowSize {
  if (size === "small" || size === "medium" || size === "large" || size === "full") {
    return size;
  }
  return "medium";
}
