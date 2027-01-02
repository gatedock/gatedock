var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { forwardRef, useState, useRef, useCallback, useEffect } from "react";
import { resolveDateFilter, DEFAULT_BATCH_SIZE, DataGrid, DEFAULT_DATE_PRESETS, Badge, httpMethodTone, httpStatusTone, dateFilterQuery } from "@gatedock/ui";
const css = '/* Shared look for Core Docked Apps. Colors match the Console content pane. */\n:host {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  display: block;\n  min-height: 100%;\n}\n\n.gd-app {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  box-sizing: border-box;\n  padding: 1rem 1.25rem 2rem;\n  color: var(--gd-slate);\n  background: var(--gd-bg);\n  font-family: "IBM Plex Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 14px;\n  line-height: 1.45;\n  min-height: 100%;\n}\n\n.gd-app *,\n.gd-app *::before,\n.gd-app *::after {\n  box-sizing: border-box;\n}\n\n.gd-page-header {\n  margin: 0 0 1rem;\n}\n\n.gd-page-header h1 {\n  font-family: "DM Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 1.25rem;\n  font-weight: 650;\n  margin: 0 0 0.35rem;\n}\n\n.gd-page-header p {\n  margin: 0;\n  color: var(--gd-muted);\n}\n\n.gd-tabs {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 1rem;\n}\n\n.gd-tabs button {\n  border: 1px solid var(--gd-line);\n  background: #fff;\n  padding: 0.4rem 0.75rem;\n  border-radius: 6px;\n  cursor: pointer;\n  font: inherit;\n  font-weight: 600;\n  color: var(--gd-slate);\n}\n\n.gd-tabs button.active {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-panel {\n  background: #fff;\n  border: 1px solid var(--gd-line);\n  border-radius: 8px;\n  padding: 1rem;\n}\n\n.gd-toolbar {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 0.75rem;\n  align-items: center;\n}\n\n.gd-toolbar-end {\n  margin-left: auto;\n}\n\n.gd-toolbar-actions {\n  display: flex;\n  gap: 0.5rem;\n  align-items: center;\n  flex-wrap: wrap;\n}\n\n.gd-toolbar-actions .gd-btn {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.3rem;\n}\n\n.gd-toolbar-actions .gd-btn.gd-icon-btn {\n  width: 2rem;\n  height: 2rem;\n  min-width: 2rem;\n  padding: 0;\n  justify-content: center;\n}\n\n.gd-spin {\n  animation: gd-spin 0.7s linear infinite;\n}\n\n@keyframes gd-spin {\n  to {\n    transform: rotate(360deg);\n  }\n}\n\n.gd-selection-count {\n  display: inline-flex;\n  gap: 0.4rem;\n  align-items: center;\n  color: var(--gd-muted);\n  font-size: 0.8rem;\n}\n\n.gd-link-btn {\n  border: 0;\n  background: transparent;\n  color: var(--gd-sky-dim);\n  font: inherit;\n  font-weight: 600;\n  cursor: pointer;\n  padding: 0;\n}\n\n.gd-manage-grants {\n  display: flex;\n  flex-direction: column;\n  gap: 0.5rem;\n  min-height: 0;\n  flex: 1;\n  overflow: hidden;\n}\n\n.gd-manage-grants h3 {\n  margin: 1rem 0 0;\n}\n\n.gd-manage-grants-who p {\n  margin: 0;\n}\n\n.gd-manage-grants-who ul {\n  margin: 0.35rem 0 0;\n  padding-left: 1.1rem;\n}\n\n.gd-manage-grants-who,\n.gd-manage-grants h3,\n.gd-manage-grants > input,\n.gd-manage-grants .gd-add-row,\n.gd-manage-grants > p {\n  flex-shrink: 0;\n}\n\n.gd-scroll-table.gd-manage-grants-table {\n  flex: 1 1 auto;\n  min-height: 0;\n  max-height: none;\n}\n\n.gd-row {\n  display: flex;\n  gap: 1rem;\n  flex-wrap: wrap;\n}\n\n.gd-col {\n  flex: 1;\n  min-width: 240px;\n}\n\n.gd-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #fff;\n  color: var(--gd-slate);\n  cursor: pointer;\n}\n\n.gd-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-btn-primary {\n  background: var(--gd-sky);\n  color: #fff;\n  border-color: var(--gd-sky);\n}\n\n.gd-btn-primary:hover:not(:disabled) {\n  background: var(--gd-sky-dim);\n  border-color: var(--gd-sky-dim);\n}\n\n.gd-btn.active,\n.gd-btn.active:hover:not(:disabled) {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-audit-toolbar {\n  display: flex;\n  gap: 0.65rem;\n  flex-wrap: wrap;\n  align-items: center;\n}\n\n.gd-audit-refresh {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.35rem;\n  font-size: 0.75rem;\n  padding: 0.3rem 0.55rem;\n}\n\n.gd-audit-token {\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.8em;\n}\n\n.gd-switch {\n  display: inline-flex;\n  align-items: center;\n  justify-self: start;\n  gap: 0.4rem;\n  border: 0;\n  background: transparent;\n  color: var(--gd-slate);\n  font: inherit;\n  font-size: 0.75rem;\n  font-weight: 600;\n  cursor: pointer;\n  padding: 0.15rem 0.1rem;\n}\n\n.gd-switch:focus-visible {\n  outline: 2px solid var(--gd-sky);\n  outline-offset: 2px;\n}\n\n.gd-switch-track {\n  position: relative;\n  width: 1.85rem;\n  height: 1.05rem;\n  border-radius: 999px;\n  background: #cbd5e1;\n  transition: background-color 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-track {\n  background: var(--gd-sky);\n}\n\n.gd-switch-thumb {\n  position: absolute;\n  top: 0.12rem;\n  left: 0.12rem;\n  width: 0.8rem;\n  height: 0.8rem;\n  border-radius: 50%;\n  background: #fff;\n  transition: transform 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-thumb {\n  transform: translateX(0.8rem);\n}\n\n@media (prefers-reduced-motion: reduce) {\n  .gd-switch-track,\n  .gd-switch-thumb {\n    transition: none;\n  }\n}\n\n.gd-field {\n  display: grid;\n  gap: 0.2rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-field label {\n  display: grid;\n  gap: 0.2rem;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea,\n.gd-toolbar input,\n.gd-toolbar select {\n  padding: 0.45rem 0.6rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  font: inherit;\n  font-weight: 400;\n  color: var(--gd-slate);\n  background: #fff;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea {\n  box-sizing: border-box;\n  width: 100%;\n  max-width: 100%;\n}\n\n.gd-field textarea {\n  min-height: 4.5rem;\n  resize: vertical;\n  font-family: ui-monospace, monospace;\n  font-size: 0.8rem;\n}\n\n.gd-field-hint {\n  color: var(--gd-muted);\n  font-weight: 400;\n  font-size: 0.75rem;\n}\n\n.gd-field-error {\n  color: #b91c1c;\n  font-weight: 600;\n  font-size: 0.75rem;\n}\n\n.gd-form-section {\n  display: grid;\n  gap: 0.65rem;\n  margin: 0;\n  padding: 0;\n  border: 0;\n}\n\n.gd-form-section + .gd-form-section {\n  /* Dialog body already gaps children by 0.65rem; this brings the break to ~1.25rem. */\n  margin-top: 0.6rem;\n  padding-top: 0.5rem;\n  border-top: 1px solid var(--gd-line);\n}\n\n.gd-form-section legend {\n  display: block;\n  width: 100%;\n  font-size: 1.08rem;\n  font-weight: 600;\n  padding: 0;\n  margin: 0 0 0.65rem;\n  color: var(--gd-slate);\n}\n\n.gd-chip-row {\n  display: flex;\n  flex-wrap: wrap;\n  gap: 0.35rem;\n}\n\n.gd-tag-columns {\n  display: grid;\n  grid-template-columns: 1fr 1fr;\n  gap: 1rem;\n  align-items: start;\n}\n\n.gd-tag-add {\n  display: flex;\n  align-items: center;\n  gap: 0.35rem;\n  margin-top: 0.35rem;\n}\n\n.gd-grid-dialog .gd-tag-add .gd-tag-input {\n  width: 8.5rem;\n  max-width: calc(100% - 2.2rem);\n  flex: 0 0 8.5rem;\n  padding: 0.25rem 0.4rem;\n  font-size: 0.8rem;\n}\n\n.gd-tag-add-btn {\n  width: 1.7rem;\n  height: 1.7rem;\n  padding: 0;\n  display: inline-flex;\n  align-items: center;\n  justify-content: center;\n  flex: 0 0 auto;\n}\n\n.gd-tag-confirm {\n  margin-top: 0.4rem;\n}\n\n.gd-tag-confirm p {\n  margin: 0 0 0.35rem;\n}\n\n.gd-tag-confirm-actions {\n  display: flex;\n  gap: 0.35rem;\n}\n\n.gd-consoles-grid .gd-table {\n  table-layout: fixed;\n  width: 100%;\n  max-width: 100%;\n}\n\n.gd-consoles-grid .gd-table th {\n  white-space: normal;\n}\n\n.gd-consoles-grid .gd-table th,\n.gd-consoles-grid .gd-table td {\n  overflow: hidden;\n  text-overflow: ellipsis;\n}\n\n@media (max-width: 720px) {\n  .gd-tag-columns {\n    grid-template-columns: 1fr;\n  }\n}\n\n.gd-table-wrap {\n  overflow: auto;\n}\n\n.gd-table {\n  width: 100%;\n  border-collapse: collapse;\n  font-size: 0.875rem;\n}\n\n.gd-table th,\n.gd-table td {\n  text-align: left;\n  padding: 0.5rem;\n  border-bottom: 1px solid var(--gd-line);\n  vertical-align: top;\n}\n\n.gd-table th {\n  font-size: 0.75rem;\n  text-transform: uppercase;\n  letter-spacing: 0.04em;\n  color: var(--gd-muted);\n}\n\n.gd-table tbody tr.clickable {\n  cursor: pointer;\n}\n\n.gd-table tbody tr.clickable:hover {\n  background: #f8fafc;\n}\n\n.gd-table tbody tr.gd-selected {\n  background: #e0f2fe;\n}\n\n.gd-muted {\n  color: var(--gd-muted);\n}\n\n.gd-scope-item {\n  display: flex;\n  align-items: center;\n  gap: 8px;\n  margin: 4px 0;\n}\n\n.gd-inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-delete-roles {\n  margin: 0.5rem 0 0.75rem;\n  padding-left: 1.2rem;\n}\n\n.gd-tooltip {\n  border-bottom: 1px dotted var(--gd-muted);\n  cursor: help;\n}\n\n.gd-badge {\n  display: inline-block;\n  padding: 0.1rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n  font-size: 0.75rem;\n}\n\n.gd-badge.ok {\n  background: #dcfce7;\n}\n\n.gd-badge.bad {\n  background: #fee2e2;\n}\n\n.gd-badge.warn {\n  background: #fef9c3;\n}\n\n.gd-empty,\n.gd-error {\n  padding: 1rem;\n  border-radius: 8px;\n  border: 1px solid var(--gd-line);\n  background: #fff;\n}\n\n.gd-error {\n  border-color: #fecaca;\n  background: #fef2f2;\n  color: #991b1b;\n}\n\n.gd-listbox {\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  min-height: 180px;\n  max-height: 280px;\n  overflow: auto;\n  background: #fff;\n}\n\n.gd-listbox button {\n  display: block;\n  width: 100%;\n  text-align: left;\n  padding: 0.4rem 0.6rem;\n  cursor: pointer;\n  border: 0;\n  border-bottom: 1px solid #f1f5f9;\n  background: transparent;\n  font: inherit;\n  color: inherit;\n}\n\n.gd-listbox button:hover,\n.gd-listbox button.sel {\n  background: #e0f2fe;\n}\n\n.gd-listbox button.inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-method {\n  font-family: ui-monospace, monospace;\n  font-size: 0.75rem;\n  font-weight: 700;\n  padding: 0.15rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n}\n\n.gd-method.get {\n  background: #dbeafe;\n  color: #1e40af;\n}\n\n.gd-method.post {\n  background: #dcfce7;\n  color: #166534;\n}\n\n.gd-method.put,\n.gd-method.patch {\n  background: #fef9c3;\n  color: #854d0e;\n}\n\n.gd-method.delete {\n  background: #fee2e2;\n  color: #991b1b;\n}\n\n.gd-op-row {\n  display: flex;\n  gap: 0.75rem;\n  align-items: center;\n  flex-wrap: wrap;\n  margin: 0.35rem 0;\n}\n\n.gd-op-path {\n  font-family: ui-monospace, monospace;\n  font-size: 0.875rem;\n}\n\n.gd-try-form {\n  flex-basis: 100%;\n  display: grid;\n  gap: 0.5rem;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #f8fafc;\n}\n\n.gd-try-actions {\n  display: flex;\n  gap: 0.5rem;\n}\n\n.gd-try-out {\n  background: #0f172a;\n  color: #e2e8f0;\n  padding: 0.75rem;\n  border-radius: 6px;\n  overflow: auto;\n  font-size: 0.8rem;\n  max-height: 220px;\n  flex-basis: 100%;\n  white-space: pre-wrap;\n}\n\n.gd-stack {\n  display: grid;\n  gap: 0.75rem;\n}\n\n.gd-principal-dialog.gd-stack,\n.gd-principal-dialog .gd-stack {\n  gap: 0.375rem;\n}\n\n.gd-principal-dialog {\n  padding-bottom: 8rem;\n}\n\n.gd-principal-dialog h3 {\n  margin: 1rem 0 0;\n}\n\n.gd-principal-dialog > section:first-child > h3 {\n  margin-top: 0;\n}\n\n.gd-principal-dialog p {\n  margin: 0;\n}\n\n.gd-inline-form {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  align-items: end;\n  margin-bottom: 0.75rem;\n}\n\n.gd-advanced {\n  display: grid;\n  gap: 0.65rem;\n  flex: 1 1 100%;\n  min-width: 16rem;\n}\n\n.gd-advanced summary {\n  cursor: pointer;\n  font-weight: 600;\n}\n\n.gd-advanced .gd-field {\n  max-width: 36rem;\n}\n\n/* Help text sits inside the previous field, so the next label needs extra air. */\n.gd-advanced .gd-field + .gd-field {\n  margin-top: 1rem;\n}\n\n.gd-field-hint code {\n  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;\n  font-size: 0.72rem;\n  font-weight: 500;\n  color: var(--gd-slate);\n}\n\n.gd-nav-label-preview {\n  display: block;\n  margin-top: 0.35rem;\n}\n\n.gd-nav-label-preview-value {\n  font-weight: 600;\n  color: var(--gd-slate);\n}\n\n.gd-meta-facts {\n  display: grid;\n  gap: 0.35rem;\n  margin: 0 0 0.75rem;\n}\n\n.gd-meta-facts div {\n  display: grid;\n  grid-template-columns: 8.5rem 1fr;\n  gap: 0.5rem;\n}\n\n.gd-meta-facts dt {\n  margin: 0;\n  color: var(--gd-muted);\n  font-weight: 600;\n}\n\n.gd-meta-facts dd {\n  margin: 0;\n  overflow-wrap: anywhere;\n}\n\n.gd-json {\n  margin: 0;\n  max-height: 24rem;\n  overflow: auto;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: var(--gd-slate);\n  color: #e2e8f0;\n  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;\n  font-size: 0.8rem;\n  line-height: 1.45;\n  white-space: pre;\n}\n\n.gd-json-key {\n  color: #7dd3fc;\n}\n\n.gd-json-string {\n  color: #86efac;\n}\n\n.gd-json-number {\n  color: #fde68a;\n}\n\n.gd-json-literal {\n  color: #c4b5fd;\n}\n\n.gd-json-punct {\n  color: #cbd5e1;\n}\n\n.gd-perm-category {\n  margin: 0.25rem 0 0;\n  font-size: 0.95rem;\n}\n\n.gd-reason-list {\n  margin: 0;\n  padding-left: 1.1rem;\n}\n\n.gd-reason-list li {\n  margin: 0.15rem 0;\n}\n\n.gd-combobox {\n  position: relative;\n  min-width: 16rem;\n  flex: 1;\n}\n\n.gd-combobox-list {\n  position: fixed;\n  z-index: 80;\n  max-height: 12rem;\n  overflow: auto;\n  margin: 0;\n  padding: 0.2rem 0;\n  list-style: none;\n  background: #fff;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  box-shadow: 0 8px 20px rgba(15, 23, 42, 0.12);\n}\n\n.gd-combobox-list button {\n  display: block;\n  width: 100%;\n  text-align: left;\n  border: 0;\n  background: transparent;\n  padding: 0.35rem 0.6rem;\n  font: inherit;\n  cursor: pointer;\n}\n\n.gd-combobox-list button:hover,\n.gd-combobox-list button[aria-selected="true"] {\n  background: #e0f2fe;\n}\n\n.gd-scroll-table {\n  max-height: 14rem;\n  overflow: auto;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n}\n\n.gd-add-row {\n  display: flex;\n  gap: 0.5rem;\n  align-items: end;\n  flex-wrap: wrap;\n}\n\n.gd-cell-clip {\n  display: block;\n  max-width: 18rem;\n  overflow: hidden;\n  text-overflow: ellipsis;\n  white-space: nowrap;\n}\n';
const mounted = /* @__PURE__ */ new Map();
function paint(instance) {
  instance.style.textContent = css;
  instance.root.render(instance.render(instance.context));
}
function createMountedApp(appId, render) {
  function unmount2(element) {
    const instance = mounted.get(element);
    if (instance) {
      instance.root.unmount();
      mounted.delete(element);
    }
    if (element.shadowRoot) {
      element.shadowRoot.replaceChildren();
    }
  }
  function mount2(element, context) {
    unmount2(element);
    const shadow = element.shadowRoot ?? element.attachShadow({ mode: "open" });
    const style = document.createElement("style");
    style.setAttribute("data-gatedock-app", appId);
    style.textContent = css;
    const host = document.createElement("div");
    shadow.replaceChildren(style, host);
    const root = createRoot(host);
    const instance = { root, context, render, style };
    mounted.set(element, instance);
    paint(instance);
  }
  return { mount: mount2, unmount: unmount2 };
}
class ApiError extends Error {
  constructor(status, message) {
    super(message);
    __publicField(this, "status");
    this.name = "ApiError";
    this.status = status;
  }
}
async function api(path, init) {
  const headers = new Headers(init == null ? void 0 : init.headers);
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json");
  }
  const res = await fetch(path, {
    credentials: "same-origin",
    ...init,
    headers
  });
  if (!res.ok) {
    const text2 = await res.text().catch(() => "");
    throw new ApiError(res.status, text2 || res.statusText);
  }
  const text = await res.text();
  if (!text) {
    return null;
  }
  return JSON.parse(text);
}
function PageHeader({ title, description }) {
  return /* @__PURE__ */ jsxs("header", { className: "gd-page-header", children: [
    /* @__PURE__ */ jsx("h1", { children: title }),
    description ? /* @__PURE__ */ jsx("p", { children: description }) : null
  ] });
}
const Button = forwardRef(function Button2({ variant = "default", className, children, type = "button", ...rest }, ref) {
  const classes = ["gd-btn", variant === "primary" ? "gd-btn-primary" : "", className].filter(Boolean).join(" ");
  return /* @__PURE__ */ jsx("button", { ref, type, className: classes, ...rest, children });
});
function ErrorState({ message }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-error", role: "alert", children: message });
}
function Panel({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-panel", children });
}
const REFRESH_MS = 5e3;
const KNOWN_APP_IDS = ["iam", "inventory", "audit", "apidocs", "console", "auth", "mcp"];
const TIME_FILTER = resolveDateFilter({ type: "date", default: "15m" });
const DEFAULT_GRID = {
  sorting: { id: "timestamp", desc: true },
  filters: { timestamp: "15m" }
};
function isAbortError(err) {
  return err instanceof Error && err.name === "AbortError";
}
function timeBounds(grid, now) {
  return dateFilterQuery(grid.filters.timestamp ?? "15m", TIME_FILTER, now);
}
function buildEventsPath(grid, now, cursor, batchSize) {
  const q = new URLSearchParams();
  const bounds = timeBounds(grid, now);
  if (bounds.since) q.set("since", bounds.since);
  if (bounds.until) q.set("until", bounds.until);
  q.set("limit", String(batchSize));
  if (cursor) q.set("cursor", cursor);
  if (grid.sorting) {
    q.set("sort", grid.sorting.id);
    q.set("order", grid.sorting.desc ? "desc" : "asc");
  }
  for (const [key, value] of Object.entries(grid.filters)) {
    if (!value || key === "timestamp") continue;
    if (key === "status") {
      q.set("status_class", value);
      continue;
    }
    q.set(key, value);
  }
  return `/apps/audit/api/events?${q.toString()}`;
}
function buildFacetsPath(grid, now, field) {
  const q = new URLSearchParams();
  q.set("field", field);
  const bounds = timeBounds(grid, now);
  if (bounds.since) q.set("since", bounds.since);
  if (bounds.until) q.set("until", bounds.until);
  for (const [key, value] of Object.entries(grid.filters)) {
    if (!value || key === "timestamp" || key === field) continue;
    if (key === "status") {
      q.set("status_class", value);
      continue;
    }
    q.set(key, value);
  }
  return `/apps/audit/api/events/facets?${q.toString()}`;
}
function facetKey(grid, field) {
  const others = Object.entries(grid.filters).filter(([key, value]) => value && key !== field).sort(([left], [right]) => left.localeCompare(right)).map(([key, value]) => `${key}=${value}`).join("&");
  return `${grid.filters.timestamp ?? "15m"}|${grid.since ?? ""}|${grid.until ?? ""}|${others}`;
}
const CHANNEL_LABELS = {
  web: "Web",
  api: "API",
  app: "App",
  mcp: "MCP",
  system: "System"
};
function formatChannel(channel) {
  if (!channel) return "";
  return CHANNEL_LABELS[channel] ?? channel;
}
function channelFilterOptions(values) {
  const options = [];
  for (const value of ["web", "api", "app", "mcp", "system"]) {
    if (values.includes(value)) {
      options.push({ value, label: CHANNEL_LABELS[value] });
    }
  }
  for (const value of values) {
    if (CHANNEL_LABELS[value]) continue;
    options.push({ value, label: formatChannel(value) });
  }
  return options;
}
function formatConsole(consoleId) {
  if (!consoleId) return "";
  return consoleId;
}
function consoleFilterOptions(values) {
  const options = [];
  if (values.includes("direct")) {
    options.push({ value: "direct", label: "direct" });
  }
  for (const value of values) {
    if (value === "direct") continue;
    options.push({ value, label: value });
  }
  return options;
}
function principalTypeFilterOptions(values) {
  const options = [];
  if (values.includes("user") || values.includes("pat")) {
    options.push({ value: "user,pat", label: "User" });
  }
  if (values.includes("service") || values.includes("service_account")) {
    options.push({ value: "service", label: "Service Account" });
  }
  if (values.includes("anonymous")) {
    options.push({ value: "anonymous", label: "Anonymous" });
  }
  if (values.includes("app")) {
    options.push({ value: "app", label: "App" });
  }
  for (const value of values) {
    if (["user", "pat", "service", "service_account", "anonymous", "app"].includes(value)) continue;
    options.push({ value, label: value });
  }
  return options;
}
function csvExportUrl() {
  return "/apps/audit/api/events.csv";
}
function eventKey(event) {
  return String(event.id ?? `${event.timestamp}:${event.path}:${event.audit_note ?? ""}`);
}
function outcomeTone(outcome) {
  if (outcome === "allow") return "success";
  if (outcome === "deny") return "danger";
  if (outcome === "error") return "warning";
  return "neutral";
}
const PRINCIPAL_TYPE_BADGES = {
  user: { label: "User", tone: "info" },
  pat: { label: "User", tone: "info" },
  service: { label: "Service Account", tone: "neutral" },
  service_account: { label: "Service Account", tone: "neutral" },
  anonymous: { label: "Anonymous", tone: "warning" },
  app: { label: "App", tone: "neutral" }
};
function principalTypeBadge(callerType) {
  if (!callerType) return null;
  return PRINCIPAL_TYPE_BADGES[callerType] ?? null;
}
function shortTokenId(tokenId) {
  if (!tokenId) return "";
  return tokenId.length > 12 ? tokenId.slice(0, 12) : tokenId;
}
function RefreshIcon() {
  return /* @__PURE__ */ jsxs(
    "svg",
    {
      viewBox: "0 0 24 24",
      width: "14",
      height: "14",
      fill: "none",
      stroke: "currentColor",
      strokeWidth: "2",
      strokeLinecap: "round",
      strokeLinejoin: "round",
      "aria-hidden": "true",
      children: [
        /* @__PURE__ */ jsx("path", { d: "M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8" }),
        /* @__PURE__ */ jsx("path", { d: "M21 3v5h-5" }),
        /* @__PURE__ */ jsx("path", { d: "M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16" }),
        /* @__PURE__ */ jsx("path", { d: "M8 16H3v5" })
      ]
    }
  );
}
function AuditApp({ batchSize = DEFAULT_BATCH_SIZE }) {
  const [autoRefresh, setAutoRefresh] = useState(false);
  const [events, setEvents] = useState([]);
  const [total, setTotal] = useState(void 0);
  const [totalCapped, setTotalCapped] = useState(false);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState(null);
  const [grid, setGrid] = useState(DEFAULT_GRID);
  const [error, setError] = useState(null);
  const [appOptions, setAppOptions] = useState(KNOWN_APP_IDS);
  const gridRef = useRef(DEFAULT_GRID);
  const eventsRef = useRef([]);
  const cursorRef = useRef("");
  const abortRef = useRef(null);
  const inFlightRef = useRef(false);
  const scrolledPastFirstRef = useRef(false);
  const fetchPage = useCallback(
    async (nextGrid, cursor, signal) => {
      const res = await fetch(buildEventsPath(nextGrid, /* @__PURE__ */ new Date(), cursor, batchSize), {
        credentials: "same-origin",
        headers: { Accept: "application/json" },
        signal
      });
      if (!res.ok) {
        throw new Error(await res.text() || res.statusText);
      }
      const body = await res.json();
      return {
        events: body.events ?? [],
        nextCursor: body.next_cursor ?? "",
        total: body.total,
        totalCapped: Boolean(body.total_capped)
      };
    },
    [batchSize]
  );
  const loadFirst = useCallback(
    async (nextGrid, replaceInFlight) => {
      var _a;
      if (inFlightRef.current && !replaceInFlight) return;
      if (replaceInFlight) (_a = abortRef.current) == null ? void 0 : _a.abort();
      const ac = new AbortController();
      abortRef.current = ac;
      inFlightRef.current = true;
      setLoading(true);
      setLoadError(null);
      try {
        const page = await fetchPage(nextGrid, "", ac.signal);
        if (ac.signal.aborted) return;
        eventsRef.current = page.events;
        cursorRef.current = page.nextCursor;
        scrolledPastFirstRef.current = false;
        setEvents(page.events);
        setHasMore(Boolean(page.nextCursor));
        setTotal(page.total);
        setTotalCapped(page.totalCapped);
        setError(null);
      } catch (e) {
        if (isAbortError(e) || ac.signal.aborted) return;
        const message = e instanceof Error ? e.message : "Failed to load audit log";
        setError(message);
        setLoadError(message);
      } finally {
        if (abortRef.current === ac) {
          inFlightRef.current = false;
          setLoading(false);
        }
      }
    },
    [fetchPage]
  );
  const loadFacetValues = useCallback(async (field) => {
    const res = await fetch(buildFacetsPath(gridRef.current, /* @__PURE__ */ new Date(), field), {
      credentials: "same-origin",
      headers: { Accept: "application/json" }
    });
    if (!res.ok) {
      throw new Error(await res.text() || res.statusText);
    }
    const body = await res.json();
    return body.values ?? [];
  }, []);
  const loadMethodOptions = useCallback(async () => loadFacetValues("method"), [loadFacetValues]);
  const loadChannelOptions = useCallback(
    async () => channelFilterOptions(await loadFacetValues("channel")),
    [loadFacetValues]
  );
  const loadConsoleOptions = useCallback(
    async () => consoleFilterOptions(await loadFacetValues("console")),
    [loadFacetValues]
  );
  const loadPrincipalTypeOptions = useCallback(
    async () => principalTypeFilterOptions(await loadFacetValues("caller_type")),
    [loadFacetValues]
  );
  const loadMore = useCallback(async () => {
    if (inFlightRef.current || !cursorRef.current) return;
    const ac = new AbortController();
    abortRef.current = ac;
    inFlightRef.current = true;
    setLoading(true);
    setLoadError(null);
    try {
      const page = await fetchPage(gridRef.current, cursorRef.current, ac.signal);
      if (ac.signal.aborted) return;
      const seen = new Set(eventsRef.current.map(eventKey));
      const appended = page.events.filter((event) => !seen.has(eventKey(event)));
      const next = [...eventsRef.current, ...appended];
      eventsRef.current = next;
      cursorRef.current = page.nextCursor;
      scrolledPastFirstRef.current = true;
      setEvents(next);
      setHasMore(Boolean(page.nextCursor));
      if (page.total != null) setTotal(page.total);
      setTotalCapped(page.totalCapped);
    } catch (e) {
      if (isAbortError(e) || ac.signal.aborted) return;
      setLoadError(e instanceof Error ? e.message : "Failed to load more audit events");
    } finally {
      if (abortRef.current === ac) {
        inFlightRef.current = false;
        setLoading(false);
      }
    }
  }, [fetchPage]);
  const refreshHead = useCallback(async () => {
    if (inFlightRef.current) return;
    const ac = new AbortController();
    abortRef.current = ac;
    inFlightRef.current = true;
    try {
      const page = await fetchPage(gridRef.current, "", ac.signal);
      if (ac.signal.aborted) return;
      if (!scrolledPastFirstRef.current) {
        eventsRef.current = page.events;
        cursorRef.current = page.nextCursor;
        setEvents(page.events);
        setHasMore(Boolean(page.nextCursor));
      } else {
        const seen = new Set(eventsRef.current.map(eventKey));
        const fresh = page.events.filter((event) => !seen.has(eventKey(event)));
        if (fresh.length) {
          const next = [...fresh, ...eventsRef.current];
          eventsRef.current = next;
          setEvents(next);
        }
      }
      if (page.total != null) setTotal(page.total);
      setTotalCapped(page.totalCapped);
      setError(null);
    } catch (e) {
      if (isAbortError(e) || ac.signal.aborted) return;
      setError(e instanceof Error ? e.message : "Failed to load audit log");
    } finally {
      if (abortRef.current === ac) inFlightRef.current = false;
    }
  }, [fetchPage]);
  useEffect(() => {
    void loadFirst(DEFAULT_GRID, true);
    return () => {
      var _a;
      (_a = abortRef.current) == null ? void 0 : _a.abort();
    };
  }, [loadFirst]);
  useEffect(() => {
    let cancelled = false;
    api("/apps/inventory/api/apps").then((apps) => {
      if (cancelled) return;
      const ids = new Set(KNOWN_APP_IDS);
      for (const app2 of apps ?? []) {
        if (app2.id) ids.add(app2.id);
      }
      setAppOptions([...ids].sort((a, b) => a.localeCompare(b)));
    }).catch(() => {
      if (!cancelled) setAppOptions([...KNOWN_APP_IDS].sort((a, b) => a.localeCompare(b)));
    });
    return () => {
      cancelled = true;
    };
  }, []);
  useEffect(() => {
    if (!autoRefresh) return;
    const id = window.setInterval(() => {
      void refreshHead();
    }, REFRESH_MS);
    return () => {
      window.clearInterval(id);
    };
  }, [autoRefresh, refreshHead]);
  const timeToolbar = /* @__PURE__ */ jsxs("div", { className: "gd-audit-toolbar", children: [
    /* @__PURE__ */ jsxs(
      Button,
      {
        className: "gd-audit-refresh",
        "aria-label": "Refresh",
        onClick: () => {
          void loadFirst(gridRef.current, true);
        },
        children: [
          /* @__PURE__ */ jsx(RefreshIcon, {}),
          "Refresh"
        ]
      }
    ),
    /* @__PURE__ */ jsxs(
      "button",
      {
        type: "button",
        className: "gd-switch",
        role: "switch",
        "aria-checked": autoRefresh,
        onClick: () => setAutoRefresh((on) => !on),
        children: [
          /* @__PURE__ */ jsx("span", { className: "gd-switch-track", "aria-hidden": "true", children: /* @__PURE__ */ jsx("span", { className: "gd-switch-thumb" }) }),
          "Auto refresh"
        ]
      }
    )
  ] });
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(PageHeader, { title: "Audit Log" }),
    /* @__PURE__ */ jsxs(Panel, { children: [
      error && events.length === 0 ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
      /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: "audit.events",
          density: "compact",
          mode: "server",
          batchSize,
          toolbar: timeToolbar,
          exportCsv: {
            filename: "audit-events.csv",
            url: csvExportUrl()
          },
          columns: [
            {
              id: "timestamp",
              header: "Time",
              width: 260,
              value: "timestamp",
              filter: {
                type: "date",
                presets: DEFAULT_DATE_PRESETS,
                range: true,
                default: "15m"
              }
            },
            {
              id: "channel",
              header: "Channel",
              width: 220,
              value: (e) => formatChannel(e.channel),
              filter: {
                type: "select",
                loadOptions: loadChannelOptions,
                optionsKey: facetKey(grid, "channel")
              },
              cell: (e) => formatChannel(e.channel) || null
            },
            {
              id: "console",
              header: "Console",
              width: 180,
              value: (e) => formatConsole(e.console),
              filter: {
                type: "select",
                loadOptions: loadConsoleOptions,
                optionsKey: facetKey(grid, "console")
              },
              cell: (e) => formatConsole(e.console) || null
            },
            {
              id: "caller_type",
              header: "Principal Type",
              value: "caller_type",
              filter: {
                type: "select",
                loadOptions: loadPrincipalTypeOptions,
                optionsKey: facetKey(grid, "caller_type")
              },
              cell: (e) => {
                const badge = principalTypeBadge(e.caller_type);
                return badge ? /* @__PURE__ */ jsx(Badge, { tone: badge.tone, children: badge.label }) : e.caller_type || null;
              }
            },
            {
              id: "actor_username",
              header: "Principal",
              value: "actor_username"
            },
            { id: "source_ip", header: "IP", value: "source_ip" },
            {
              id: "app_id",
              header: "App",
              value: "app_id",
              filter: { type: "select", options: appOptions }
            },
            {
              id: "method",
              header: "Method",
              value: "method",
              filter: {
                type: "select",
                loadOptions: loadMethodOptions,
                optionsKey: facetKey(grid, "method")
              },
              cell: (e) => e.method ? /* @__PURE__ */ jsx(Badge, { tone: httpMethodTone(e.method), children: e.method }) : null
            },
            { id: "path", header: "Path", value: "path" },
            {
              id: "status",
              header: "Status",
              value: "status",
              filter: { type: "select", options: ["2xx", "3xx", "4xx", "5xx"] },
              cell: (e) => /* @__PURE__ */ jsx(Badge, { tone: httpStatusTone(e.status), children: e.status })
            },
            {
              id: "outcome",
              header: "Outcome",
              value: "outcome",
              filter: { type: "select", options: ["allow", "deny", "error"] },
              cell: (e) => e.outcome ? /* @__PURE__ */ jsx(Badge, { tone: outcomeTone(e.outcome), children: e.outcome }) : null
            },
            { id: "audit_note", header: "Note", value: "audit_note" },
            {
              id: "event_type",
              header: "Type",
              value: "event_type",
              hidden: true,
              filter: { type: "select", options: ["request", "iam", "auth"] }
            },
            {
              id: "token_id",
              header: "Token",
              value: "token_id",
              hidden: true,
              cell: (e) => e.token_id ? /* @__PURE__ */ jsx("span", { className: "gd-audit-token", title: e.token_id, children: shortTokenId(e.token_id) }) : null
            },
            {
              id: "on_behalf_of",
              header: "On behalf of",
              value: "on_behalf_of",
              hidden: true
            }
          ],
          rows: events,
          rowKey: (e) => eventKey(e),
          server: {
            sorting: grid.sorting,
            filters: grid.filters,
            since: grid.since,
            until: grid.until,
            hasMore,
            loading,
            error: loadError,
            total,
            totalCapped,
            onChange: (next) => {
              gridRef.current = next;
              setGrid(next);
              void loadFirst(next, true);
            },
            onLoadMore: () => {
              void loadMore();
            },
            onRetry: () => {
              if (eventsRef.current.length === 0) {
                void loadFirst(gridRef.current, true);
              } else {
                void loadMore();
              }
            }
          }
        }
      )
    ] })
  ] });
}
const app = createMountedApp("audit", () => /* @__PURE__ */ jsx(AuditApp, {}));
const mount = app.mount;
const unmount = app.unmount;
export {
  mount,
  unmount
};
