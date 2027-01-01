export type Me = {
  id: string;
  username: string;
  email: string;
  display_name: string;
  caller_type: string;
  authenticated?: boolean;
  tokens_create_self?: boolean;
  effective?: string[];
};

export type PersonalTokenScope = {
  path: string;
  covered?: boolean;
};

export type PersonalToken = {
  id: string;
  name: string;
  description?: string;
  prefix: string;
  scopes?: PersonalTokenScope[];
  scopes_updated_at?: string | null;
  expires_at?: string | null;
  last_used_at?: string | null;
  created_at: string;
  revoked_at?: string | null;
};

export type MintedPersonalToken = PersonalToken & {
  token: string;
  warning?: string;
};

export type NavItem = {
  app_id: string;
  category: string;
  label: string;
  label_text?: string;
  path: string;
  href: string;
  menu?: string;
  kind?: "page" | "menu" | string;
  required_permission?: string;
  order: number;
  icon?: string;
  ui_mode: "mounted" | "server-rendered" | "api-only" | string;
  scriptModule?: string;
  down?: boolean;
};

export function isNavMenu(item: Pick<NavItem, "kind" | "path" | "menu">): boolean {
  return item.kind === "menu" || (!item.path && !!item.menu);
}

export type Pin = {
  app_id: string;
  path: string;
  label: string;
  category: string;
  order: number;
};

export type UserPreference = {
  namespace: string;
  key: string;
  value: unknown;
  updated_at: string;
};

export type BrandingRaw = {
  OrgTitle?: string;
  org_title?: string;
  Subtitle?: string;
  subtitle?: string;
  LogoURL?: string;
  logo_url?: string;
  HeaderColor?: string;
  header_color?: string;
  HeaderBG?: string;
  header_bg?: string;
  NavBG?: string;
  nav_bg?: string;
  FontFamily?: string;
  font_family?: string;
  AccentColor?: string;
  accent_color?: string;
  CustomCSS?: string;
  custom_css?: string;
};

export type Branding = {
  org_title: string;
  subtitle: string;
  logo_url: string;
  header_color: string;
  header_bg: string;
  nav_bg: string;
  font_family: string;
  accent_color: string;
  custom_css: string;
};

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

let sessionClosed = false;
let redirectingToLogin = false;
const inflight = new Set<AbortController>();

export function isAuthenticated(me: Me | null | undefined): boolean {
  if (!me) return false;
  if (typeof me.authenticated === "boolean") return me.authenticated;
  return me.caller_type !== "anonymous";
}

export function signInHref(returnPath?: string): string {
  const ret = returnPath ?? `${window.location.pathname}${window.location.search}`;
  if (!ret || ret === "/") return "/login";
  return `/login?return=${encodeURIComponent(ret)}`;
}

function redirectToLogin() {
  if (redirectingToLogin) return;
  redirectingToLogin = true;
  window.location.replace(signInHref());
}

function abortInflight() {
  for (const ac of inflight) {
    ac.abort();
  }
  inflight.clear();
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  if (sessionClosed) {
    throw new ApiError(401, "unauthenticated");
  }
  const ac = new AbortController();
  inflight.add(ac);
  try {
    const res = await fetch(url, {
      credentials: "same-origin",
      ...init,
      signal: ac.signal,
      headers: {
        Accept: "application/json",
        ...(init?.body ? { "Content-Type": "application/json" } : {}),
        ...init?.headers,
      },
    });
    if (res.status === 401) {
      sessionClosed = true;
      abortInflight();
      redirectToLogin();
      throw new ApiError(401, "unauthenticated");
    }
    if (!res.ok) {
      const text = await res.text().catch(() => "");
      throw new ApiError(res.status, text || res.statusText);
    }
    return res.json() as Promise<T>;
  } catch (e) {
    if (e instanceof DOMException && e.name === "AbortError") {
      throw new ApiError(401, "unauthenticated");
    }
    throw e;
  } finally {
    inflight.delete(ac);
  }
}

export function normalizeBranding(raw: BrandingRaw): Branding {
  const header = raw.header_bg ?? raw.HeaderBG ?? raw.header_color ?? raw.HeaderColor ?? "";
  return {
    org_title: raw.org_title ?? raw.OrgTitle ?? "",
    subtitle: raw.subtitle ?? raw.Subtitle ?? "",
    logo_url: raw.logo_url ?? raw.LogoURL ?? "",
    header_color: header,
    header_bg: header,
    nav_bg: raw.nav_bg ?? raw.NavBG ?? "",
    font_family: raw.font_family ?? raw.FontFamily ?? "",
    accent_color: raw.accent_color ?? raw.AccentColor ?? "",
    custom_css: raw.custom_css ?? raw.CustomCSS ?? "",
  };
}

export type ConsoleBoot = {
  console: string;
  prefix: string;
  display_name: string;
  allow_anonymous: boolean;
  builtin: boolean;
  default_app: string;
};

declare global {
  interface Window {
    gatedock?: Partial<ConsoleBoot>;
  }
}

export function consoleBoot(): ConsoleBoot {
  const raw = typeof window !== "undefined" ? window.gatedock : undefined;
  return {
    console: (raw?.console || "default").trim() || "default",
    prefix: (raw?.prefix || "/").trim() || "/",
    display_name: (raw?.display_name || "").trim(),
    allow_anonymous: !!raw?.allow_anonymous,
    builtin: raw?.builtin !== false,
    default_app: (raw?.default_app || "").trim(),
  };
}

/** True when this Web Console URL is a Default Docked App page rather than bootstrap or /apps/. */
export function isDefaultAppPagePath(pathname: string): boolean {
  const boot = consoleBoot();
  if (!boot.default_app) return false;
  const prefix = boot.prefix || "/";
  if (prefix === "/") {
    if (pathname === "/" || pathname === "/apps" || pathname.startsWith("/apps/")) return false;
    return pathname.startsWith("/");
  }
  if (pathname === prefix || pathname === `${prefix}/`) return false;
  if (pathname !== prefix && !pathname.startsWith(`${prefix}/`)) return false;
  const rest = pathname.slice(prefix.length) || "/";
  return rest !== "/apps" && !rest.startsWith("/apps/");
}

/** Address-bar URL for a canonical `/apps/<id>/...` Page inside this Web Console. */
export function consolePageURL(canonicalHref: string): string {
  const prefix = consoleBoot().prefix;
  if (!canonicalHref.startsWith("/")) canonicalHref = `/${canonicalHref}`;
  if (!prefix || prefix === "/") return canonicalHref;
  if (canonicalHref === prefix || canonicalHref.startsWith(`${prefix}/`)) return canonicalHref;
  return `${prefix}${canonicalHref}`;
}

/** Strip this Web Console's prefix so Page loading uses canonical `/apps/<id>/...`. */
export function canonicalConsolePath(pathname: string): string {
  const prefix = consoleBoot().prefix;
  if (!prefix || prefix === "/") return pathname;
  if (pathname === prefix) return "/";
  if (pathname.startsWith(`${prefix}/`)) {
    const rest = pathname.slice(prefix.length);
    return rest.startsWith("/") ? rest : `/${rest}`;
  }
  return pathname;
}

function withConsole(path: string): string {
  const id = consoleBoot().console;
  if (!id) return path;
  return path.includes("?")
    ? `${path}&console=${encodeURIComponent(id)}`
    : `${path}?console=${encodeURIComponent(id)}`;
}

export function getMe(): Promise<Me> {
  return request<Me>(withConsole("/api/console/me"));
}

export function listMyTokens(): Promise<PersonalToken[]> {
  return request<PersonalToken[]>("/api/me/tokens").then((tokens) => tokens ?? []);
}

export function createMyToken(body: {
  name: string;
  description: string;
  scopes?: { path: string }[];
  expires_in_days?: number | null;
}): Promise<MintedPersonalToken> {
  return request<MintedPersonalToken>("/api/me/tokens", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function revokeMyToken(id: string): Promise<{ status: string }> {
  return request<{ status: string }>(`/api/me/tokens/${encodeURIComponent(id)}/revoke`, {
    method: "POST",
  });
}

export function deleteMyToken(id: string): Promise<{ status: string }> {
  return request<{ status: string }>(`/api/me/tokens/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

export function updateMyTokenScopes(id: string, scopes: string[]): Promise<PersonalToken> {
  return request<PersonalToken>(`/api/me/tokens/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify({ scopes: scopes.map((path) => ({ path })) }),
  });
}

export function listMyScopeOptions(): Promise<{ permissions: string[]; effective: string[] }> {
  return request<{ permissions: string[]; effective: string[] }>("/api/me/scope-options").then((res) => ({
    permissions: res?.permissions ?? [],
    effective: res?.effective ?? [],
  }));
}

export function getNav(): Promise<NavItem[]> {
  return request<NavItem[]>(withConsole("/api/console/nav")).then((items) => items ?? []);
}

export function getPins(): Promise<Pin[]> {
  return request<Pin[]>(withConsole("/api/console/pins")).then((pins) => pins ?? []);
}

export function putPins(pins: Pin[]): Promise<Pin[]> {
  return request<Pin[]>(withConsole("/api/console/pins"), {
    method: "PUT",
    body: JSON.stringify(pins),
  });
}

export function getBranding(): Promise<Branding> {
  return request<BrandingRaw>("/api/console/branding").then(normalizeBranding);
}

export function getPreferences(namespace: string): Promise<UserPreference[]> {
  return request<{ preferences: UserPreference[] }>(
    withConsole(`/api/me/preferences/${encodeURIComponent(namespace)}`),
  ).then((res) => res.preferences ?? []);
}

export function putPreference(namespace: string, key: string, value: unknown): Promise<UserPreference> {
  return request<UserPreference>(`/api/me/preferences/${encodeURIComponent(namespace)}/${encodeURIComponent(key)}`, {
    method: "PUT",
    body: JSON.stringify(value),
  });
}

function redirectToLoggedOut() {
  window.location.replace("/logged-out");
}

export async function logout(): Promise<void> {
  sessionClosed = true;
  abortInflight();
  try {
    await fetch("/api/auth/logout", {
      method: "POST",
      credentials: "same-origin",
      headers: { Accept: "application/json" },
    });
  } catch {
    /* still leave the Console */
  }
  // Land on the signed-out page (not /login) so SSO buttons do not look like an instant re-login.
  redirectToLoggedOut();
}

export function navItemKey(item: Pick<NavItem, "app_id" | "path">): string {
  return `${item.app_id}::${item.path}`;
}

export function embeddedHref(href: string): string {
  try {
    const url = new URL(href, window.location.origin);
    if (isDefaultAppPagePath(url.pathname)) {
      return href;
    }
  } catch {
    /* keep the usual embedded query */
  }
  const sep = href.includes("?") ? "&" : "?";
  return `${href}${sep}embedded=1`;
}
