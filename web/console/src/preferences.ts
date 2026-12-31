/** Per-user preference helper for mounted Docked Apps. Namespace defaults to the app id. */

const KEY_RE = /^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$/;

export type PreferencesHelper = {
  get: (key: string) => Promise<unknown>;
  set: (key: string, value: unknown) => Promise<unknown>;
  delete: (key: string) => Promise<void>;
};

export function preferenceURL(namespace: string, key: string): string {
  if (!KEY_RE.test(namespace)) {
    throw new Error("invalid preference namespace");
  }
  if (!KEY_RE.test(key)) {
    throw new Error("invalid preference key");
  }
  return `/api/me/preferences/${encodeURIComponent(namespace)}/${encodeURIComponent(key)}`;
}

export function createPreferencesHelper(namespace: string): PreferencesHelper {
  return {
    async get(key: string) {
      const res = await fetch(preferenceURL(namespace, key), {
        credentials: "same-origin",
        headers: { Accept: "application/json" },
      });
      if (res.status === 404) return undefined;
      if (!res.ok) {
        throw new Error(`preference get failed: ${res.status}`);
      }
      const body = (await res.json()) as { value?: unknown };
      return body.value;
    },
    async set(key: string, value: unknown) {
      const res = await fetch(preferenceURL(namespace, key), {
        method: "PUT",
        credentials: "same-origin",
        headers: { Accept: "application/json", "Content-Type": "application/json" },
        body: JSON.stringify(value),
      });
      if (!res.ok) {
        throw new Error(`preference set failed: ${res.status}`);
      }
      const body = (await res.json()) as { value?: unknown };
      return body.value;
    },
    async delete(key: string) {
      const res = await fetch(preferenceURL(namespace, key), {
        method: "DELETE",
        credentials: "same-origin",
        headers: { Accept: "application/json" },
      });
      if (res.status === 404) return;
      if (!res.ok) {
        throw new Error(`preference delete failed: ${res.status}`);
      }
    },
  };
}
