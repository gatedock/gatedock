export type Me = {
  id: string;
  username: string;
  email: string;
  display_name: string;
  caller_type: string;
};

export type NavItem = {
  app_id: string;
  category: string;
  label: string;
  path: string;
  href: string;
  required_permission?: string;
  order: number;
  icon?: string;
  ui_mode: "federated" | "server-rendered" | "api-only" | string;
  entry?: string;
};

export type Pin = {
  app_id: string;
  path: string;
  label: string;
  category: string;
  order: number;
};

export type BrandingRaw = {
  OrgTitle?: string;
  org_title?: string;
  LogoURL?: string;
  logo_url?: string;
  HeaderColor?: string;
  header_color?: string;
  AccentColor?: string;
  accent_color?: string;
  CustomCSS?: string;
  custom_css?: string;
};

export type Branding = {
  org_title: string;
  logo_url: string;
  header_color: string;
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

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    credentials: "same-origin",
    ...init,
    headers: {
      Accept: "application/json",
      ...(init?.body ? { "Content-Type": "application/json" } : {}),
      ...init?.headers,
    },
  });
  if (res.status === 401) {
    window.location.assign("/login");
    throw new ApiError(401, "unauthenticated");
  }
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new ApiError(res.status, text || res.statusText);
  }
  return res.json() as Promise<T>;
}

export function normalizeBranding(raw: BrandingRaw): Branding {
  return {
    org_title: raw.org_title ?? raw.OrgTitle ?? "",
    logo_url: raw.logo_url ?? raw.LogoURL ?? "",
    header_color: raw.header_color ?? raw.HeaderColor ?? "",
    accent_color: raw.accent_color ?? raw.AccentColor ?? "",
    custom_css: raw.custom_css ?? raw.CustomCSS ?? "",
  };
}

export function getMe(): Promise<Me> {
  return request<Me>("/api/console/me");
}

export function getNav(): Promise<NavItem[]> {
  return request<NavItem[]>("/api/console/nav");
}

export function getPins(): Promise<Pin[]> {
  return request<Pin[]>("/api/console/pins");
}

export function putPins(pins: Pin[]): Promise<Pin[]> {
  return request<Pin[]>("/api/console/pins", {
    method: "PUT",
    body: JSON.stringify(pins),
  });
}

export function getBranding(): Promise<Branding> {
  return request<BrandingRaw>("/api/console/branding").then(normalizeBranding);
}

export async function logout(): Promise<void> {
  await request<{ status: string }>("/api/auth/logout", { method: "POST" });
  window.location.assign("/login");
}

export function navItemKey(item: Pick<NavItem, "app_id" | "path">): string {
  return `${item.app_id}::${item.path}`;
}

export function embeddedHref(href: string): string {
  const sep = href.includes("?") ? "&" : "?";
  return `${href}${sep}embedded=1`;
}