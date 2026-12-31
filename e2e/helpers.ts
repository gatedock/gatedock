import { expect, type APIRequestContext, type Browser, type Page } from "@playwright/test";

export const ADMIN = { username: "admin", password: "admin" };
export const RESTRICTED = { username: "restricted", password: "restricted-e2e" };
export const OIDC_USER = { email: "oidc-user@example.com", password: "e2e-oidc-password" };
export const SAML_USER = { username: "samluser", password: "samlpass" };

/** Unique suffix so UI-mode re-runs against a live DB do not collide. */
export function uniqueRunId(): string {
  return `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
}

/** Sidebar landmark is an aside, not the inner nav. */
export function consoleNav(page: Page) {
  return page.getByRole("complementary", { name: "Console navigation" });
}

export async function loginLocal(page: Page, username: string, password: string) {
  await page.goto("/login");
  await page.getByLabel("Username").fill(username);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(consoleNav(page)).toBeVisible();
}

export async function logout(page: Page) {
  await page.locator(".user-menu-trigger").click();
  await page.getByRole("menuitem", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "You're signed out of GateDock" })).toBeVisible();
}

export async function openNav(page: Page, label: string) {
  await consoleNav(page).getByRole("link", { name: label, exact: true }).click();
}

export async function apiLogin(request: APIRequestContext, username: string, password: string) {
  const res = await request.post("/api/auth/login", {
    data: { username, password },
  });
  expect(res.ok(), `login ${username}: ${res.status()}`).toBeTruthy();
}

export async function newLoggedInPage(browser: Browser, username: string, password: string) {
  const context = await browser.newContext();
  const page = await context.newPage();
  await loginLocal(page, username, password);
  return { context, page };
}

/** Audit list API returns `{ events, next_cursor, total, total_capped }`. */
export async function auditEvents<T = { path: string; audit_note?: string; app_id?: string; method?: string }>(
  res: { json: () => Promise<unknown> },
): Promise<T[]> {
  const body = await res.json();
  if (Array.isArray(body)) return body as T[];
  if (body && typeof body === "object" && Array.isArray((body as { events?: unknown }).events)) {
    return (body as { events: T[] }).events;
  }
  return [];
}

export async function openGridMenu(page: Page) {
  await page.locator(".gd-table thead tr").first().click({ button: "right" });
  await expect(page.getByRole("menu", { name: "Grid actions" })).toBeVisible();
}

export async function showGridFilters(page: Page) {
  const filter = page.locator(".gd-grid-filter-row");
  if (await filter.count()) return;
  await openGridMenu(page);
  await page.getByRole("menuitem", { name: "Show filters" }).click();
  await expect(page.locator(".gd-grid-filter-row")).toBeVisible();
}

export async function openIamPrincipals(page: Page) {
  await openNav(page, "Users & Permissions");
  await expect(page.getByRole("heading", { name: "Users & Permissions" })).toBeVisible();
}

export async function userIdByUsername(request: APIRequestContext, username: string): Promise<string> {
  const res = await request.get("/apps/iam/api/users");
  expect(res.ok(), `list users: ${res.status()}`).toBeTruthy();
  const users = (await res.json()) as Array<{ id: string; username: string }>;
  const user = users.find((row) => row.username === username);
  expect(user, `user ${username}`).toBeTruthy();
  return user!.id;
}

export async function grantPath(request: APIRequestContext, userId: string, path: string) {
  const res = await request.post("/apps/iam/api/grants", {
    data: { principal_type: "user", principal_id: userId, path },
  });
  expect(res.status(), `grant ${path}`).toBe(200);
  return (await res.json()) as { id: string };
}

export async function createLocalUser(
  request: APIRequestContext,
  username: string,
  password: string,
  displayName = username,
) {
  const res = await request.post("/apps/iam/api/users", {
    data: {
      username,
      email: `${username}@example.test`,
      display_name: displayName,
      password,
    },
  });
  expect(res.status(), `create user ${username}`).toBe(200);
  return (await res.json()) as { id: string; username: string };
}

export async function filterPrincipals(page: Page, query: string) {
  await page.getByLabel("Filter Directory").fill(query);
}

export async function openPrincipalRow(page: Page, name: string | RegExp) {
  await page.getByRole("row", { name }).first().click();
  await expect(page.getByRole("dialog")).toBeVisible();
}

export async function hideGridFilters(page: Page) {
  const filter = page.locator(".gd-grid-filter-row");
  if (!(await filter.count())) return;
  await openGridMenu(page);
  await page.getByRole("menuitem", { name: "Hide filters" }).click();
  await expect(page.locator(".gd-grid-filter-row")).toHaveCount(0);
}
