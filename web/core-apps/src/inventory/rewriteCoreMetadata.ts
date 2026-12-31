/**
 * Display-only rewrite for Core Docked App metadata previews.
 * Stored discovery documents keep the real module URLs used at runtime.
 */

const HTTP_URL = /^https?:\/\//i;
const CORE_MODULE_PATH = /^\/(?:src|ui)\//;

/** True when a string looks like a URL the metadata preview should rewrite. */
export function isMetadataURLValue(value: string): boolean {
  const trimmed = value.trim();
  if (!trimmed) return false;
  if (HTTP_URL.test(trimmed) || trimmed.startsWith("core://")) return true;
  return CORE_MODULE_PATH.test(trimmed);
}

/**
 * Replace an internal Core Docked App origin or module path with a stable
 * `core://` URL. Non-URL strings are returned unchanged.
 */
export function rewriteCoreOriginURL(value: string): string {
  const trimmed = value.trim();
  if (!isMetadataURLValue(trimmed)) return value;
  if (trimmed.startsWith("core://")) return trimmed;

  let path = trimmed;
  let search = "";
  let hash = "";
  if (HTTP_URL.test(trimmed)) {
    try {
      const parsed = new URL(trimmed);
      path = parsed.pathname;
      search = parsed.search;
      hash = parsed.hash;
    } catch {
      return value;
    }
  }

  const mapped = mapCoreModulePath(path);
  return mapped + search + hash;
}

function mapCoreModulePath(path: string): string {
  const src = path.match(/^\/src\/(.+)$/);
  if (src) return "core://" + src[1];

  const bundle = path.match(/^\/ui\/([^/]+)\.js$/);
  if (bundle) return `core://${bundle[1]}/entry.tsx`;

  const rest = path.replace(/^\/+/, "");
  return rest ? `core://${rest}` : "core://";
}

/**
 * Recursively rewrite URL-valued strings in a metadata document.
 * When `core` is false the original value is returned unchanged.
 */
export function displayMetadataDocument(document: unknown, core: boolean): unknown {
  if (!core || document == null) return document;
  return rewriteValue(document);
}

function rewriteValue(value: unknown): unknown {
  if (typeof value === "string") return rewriteCoreOriginURL(value);
  if (Array.isArray(value)) return value.map(rewriteValue);
  if (value && typeof value === "object") {
    const out: Record<string, unknown> = {};
    for (const [key, nested] of Object.entries(value as Record<string, unknown>)) {
      out[key] = rewriteValue(nested);
    }
    return out;
  }
  return value;
}
