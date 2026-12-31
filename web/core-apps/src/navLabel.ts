import createDOMPurify, { type DOMPurify as DOMPurifyInstance } from "dompurify";

export const NAV_LABEL_MAX_LEN = 500;

const ALLOWED_TAGS = ["sup", "sub", "span", "small", "b", "strong", "i", "em", "mark"];
const ALLOWED_STYLE_PROPS = new Set([
  "color",
  "background-color",
  "font-size",
  "font-weight",
  "font-style",
  "text-decoration",
  "padding",
  "padding-left",
  "padding-right",
  "margin-left",
  "margin-right",
  "border-radius",
  "letter-spacing",
  "vertical-align",
  "opacity",
]);

const cssColor =
  /^(?:#[0-9a-f]{3,8}|[a-z]{1,32}|rgba?\(\s*[0-9.]+%?(?:\s*,\s*|\s+)[0-9.]+%?(?:\s*,\s*|\s+)[0-9.]+%?(?:\s*[,/]\s*[0-9.]+%?)?\s*\)|hsla?\(\s*[0-9.]+(?:deg)?(?:\s*,\s*|\s+)[0-9.]+%(?:\s*,\s*|\s+)[0-9.]+%(?:\s*[,/]\s*[0-9.]+%?)?\s*\))$/i;
const cssLength = /^(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)$/i;
const cssLengths =
  /^(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)(?:\s+(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)){0,3}$/i;
const cssFontSize =
  /^(?:xx-small|x-small|small|medium|large|x-large|xx-large|smaller|larger|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)$/i;
const cssFontWeight = /^(?:normal|bold|bolder|lighter|[1-9]00)$/i;
const cssFontStyle = /^(?:normal|italic|oblique)$/i;
const cssTextDecoration = /^(?:none|underline|overline|line-through)(?:\s+(?:underline|overline|line-through))*$/i;
const cssLetterSpacing = /^(?:normal|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch)?)$/i;
const cssVerticalAlign =
  /^(?:baseline|sub|super|top|text-top|middle|bottom|text-bottom|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch)?)$/i;
const cssOpacity = /^(?:0|1|0?\.[0-9]+|100%|[0-9]{1,2}%)$/i;

const STYLE_MATCHERS: Record<string, RegExp> = {
  color: cssColor,
  "background-color": cssColor,
  "font-size": cssFontSize,
  "font-weight": cssFontWeight,
  "font-style": cssFontStyle,
  "text-decoration": cssTextDecoration,
  padding: cssLengths,
  "padding-left": cssLength,
  "padding-right": cssLength,
  "margin-left": cssLength,
  "margin-right": cssLength,
  "border-radius": cssLengths,
  "letter-spacing": cssLetterSpacing,
  "vertical-align": cssVerticalAlign,
  opacity: cssOpacity,
};

function cssValueOK(value: string): boolean {
  if (/[<>\\]/.test(value)) return false;
  const lower = value.toLowerCase();
  return !["url(", "expression", "javascript:", "@import"].some((bad) => lower.includes(bad));
}

export function sanitizeNavLabelStyle(style: string): string {
  const kept: string[] = [];
  for (const part of style.split(";")) {
    const idx = part.indexOf(":");
    if (idx < 0) continue;
    const prop = part.slice(0, idx).trim().toLowerCase();
    const value = part.slice(idx + 1).trim();
    if (!ALLOWED_STYLE_PROPS.has(prop) || !cssValueOK(value)) continue;
    const matcher = STYLE_MATCHERS[prop];
    if (!matcher?.test(value)) continue;
    kept.push(`${prop}: ${value}`);
  }
  return kept.join("; ");
}

let purifyInstance: DOMPurifyInstance | null = null;

function purify(): DOMPurifyInstance {
  if (purifyInstance) return purifyInstance;
  const root = typeof window !== "undefined" ? window : undefined;
  if (!root) {
    throw new Error("DOMPurify requires a window");
  }
  const instance = createDOMPurify(root);
  instance.addHook("uponSanitizeAttribute", (_node, data) => {
    if (data.attrName !== "style") return;
    const cleaned = sanitizeNavLabelStyle(data.attrValue);
    if (!cleaned) {
      data.keepAttr = false;
      data.attrValue = "";
      return;
    }
    data.attrValue = cleaned;
  });
  purifyInstance = instance;
  return instance;
}

/** Sanitize nav label HTML with the same allowlist as the Gateway. */
export function sanitizeNavLabelHTML(raw: string): string {
  return purify().sanitize(raw, {
    ALLOWED_TAGS,
    ALLOWED_ATTR: ["style"],
    ALLOW_DATA_ATTR: false,
    KEEP_CONTENT: true,
  });
}

export function escapeHTML(text: string): string {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

/** Text-only rendering with tags stripped. */
export function navLabelPlain(raw: string): string {
  const sanitized = sanitizeNavLabelHTML(raw);
  if (typeof document === "undefined") {
    return sanitized.replace(/<[^>]*>/g, "").trim();
  }
  const el = document.createElement("div");
  el.innerHTML = sanitized;
  return (el.textContent || "").trim();
}

export function applyNavLabelOverride(template: string, metadataLabel: string): { html: string; text: string } {
  const trimmed = template.trim();
  if (!trimmed) {
    return { html: escapeHTML(metadataLabel), text: metadataLabel };
  }
  const cleaned = sanitizeNavLabelHTML(trimmed.slice(0, NAV_LABEL_MAX_LEN));
  const rendered = cleaned.split("{label}").join(escapeHTML(metadataLabel));
  const html = sanitizeNavLabelHTML(rendered);
  const text = navLabelPlain(html) || metadataLabel;
  return { html, text };
}

export function navItemHTML(item: { label: string }): string {
  return sanitizeNavLabelHTML(item.label);
}

export function navItemText(item: { label: string; label_text?: string }): string {
  if (item.label_text?.trim()) return item.label_text;
  return navLabelPlain(item.label) || item.label;
}
