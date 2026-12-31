import type { NavItem } from "../api";
import { canonicalConsolePath, consoleBoot, isDefaultAppPagePath } from "../api";
import type { ResolvedPage } from "./types";

/** Parse a same-origin GateDock Page path such as `/apps/<id>/...` or `<prefix>/apps/<id>/...`. */
export function parseAppRoute(path: string): { appId: string; appPath: string; href: string } | null {
  if (typeof path !== "string" || !path.trim()) return null;
  let url: URL;
  try {
    url = new URL(path, window.location.origin);
  } catch {
    return null;
  }
  if (url.origin !== window.location.origin) return null;
  const pathname = canonicalConsolePath(url.pathname);
  const match = pathname.match(/^\/apps\/([^/]+)(\/.*)?$/);
  if (!match) return null;
  const appId = decodeURIComponent(match[1]);
  let appPath = match[2] || "/";
  if (!appPath.startsWith("/")) appPath = `/${appPath}`;
  // Keep the query string so mounted Pages can read linkable parameters.
  appPath = `${appPath}${url.search}`;
  return {
    appId,
    appPath,
    href: `${pathname}${url.search}${url.hash}`,
  };
}

function hrefPath(href: string): string {
  try {
    return new URL(href, window.location.origin).pathname;
  } catch {
    return href.split("?")[0] || href;
  }
}

function matchesNavHref(routePath: string, navHref: string): boolean {
  const base = hrefPath(navHref).replace(/\/+$/, "") || "/";
  const route = routePath.replace(/\/+$/, "") || "/";
  return route === base || route.startsWith(`${base}/`);
}

/**
 * Resolve UI Mode and mounted scriptModule from Console nav metadata.
 * Routes that are not sidebar Pages still inherit the app's mode from any
 * nav item of that app. Unknown or unauthorized apps fall back to an iframe
 * so the Gateway 403/404 body can render inside the window.
 */
export function resolvePage(path: string, nav: NavItem[]): ResolvedPage | null {
  const parsed = parseAppRoute(path);
  if (!parsed) {
    try {
      const url = new URL(path, window.location.origin);
      if (url.origin === window.location.origin && isDefaultAppPagePath(url.pathname)) {
        return {
          appId: consoleBoot().default_app,
          appPath: `${url.pathname}${url.search}`,
          href: `${url.pathname}${url.search}${url.hash}`,
          label: consoleBoot().display_name || "Page",
          uiMode: "server-rendered",
        };
      }
    } catch {
      return null;
    }
    return null;
  }

  const items = nav.filter((item) => item.app_id === parsed.appId && item.kind !== "menu" && !!item.path);
  const routePath = parsed.href.split("?")[0].split("#")[0];
  let best: NavItem | null = null;
  for (const item of items) {
    if (!matchesNavHref(routePath, item.href || `/apps/${item.app_id}${item.path}`)) {
      continue;
    }
    if (!best || hrefPath(item.href).length > hrefPath(best.href).length) {
      best = item;
    }
  }
  const fallback = best ?? items[0] ?? null;
  return {
    appId: parsed.appId,
    appPath: parsed.appPath,
    href: parsed.href,
    label: fallback?.label || parsed.appId,
    labelText: fallback?.label_text || fallback?.label || parsed.appId,
    uiMode: fallback?.ui_mode || "server-rendered",
    scriptModule: fallback?.scriptModule,
  };
}

export function routeKey(path: string): string | null {
  const parsed = parseAppRoute(path);
  if (!parsed) return null;
  return parsed.href;
}
