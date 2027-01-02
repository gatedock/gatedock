var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx, Fragment } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { forwardRef, createElement, useRef, useState, useCallback, useEffect, useMemo } from "react";
import { IconButton, DataGrid, Badge, Dialog } from "@gatedock/ui";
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
  if ((init == null ? void 0 : init.body) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json");
  }
  const res = await fetch(path, {
    credentials: "same-origin",
    ...init,
    headers
  });
  if (!res.ok) {
    const text22 = await res.text().catch(() => "");
    throw new ApiError(res.status, text22 || res.statusText);
  }
  const text2 = await res.text();
  if (!text2) {
    return null;
  }
  return JSON.parse(text2);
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
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const toKebabCase = (string) => string.replace(/([a-z0-9])([A-Z])/g, "$1-$2").toLowerCase();
const toCamelCase = (string) => string.replace(
  /^([A-Z])|[\s-_]+(\w)/g,
  (match, p1, p2) => p2 ? p2.toUpperCase() : p1.toLowerCase()
);
const toPascalCase = (string) => {
  const camelCase = toCamelCase(string);
  return camelCase.charAt(0).toUpperCase() + camelCase.slice(1);
};
const mergeClasses = (...classes) => classes.filter((className, index, array) => {
  return Boolean(className) && className.trim() !== "" && array.indexOf(className) === index;
}).join(" ").trim();
const hasA11yProp = (props) => {
  for (const prop in props) {
    if (prop.startsWith("aria-") || prop === "role" || prop === "title") {
      return true;
    }
  }
};
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
var defaultAttributes = {
  xmlns: "http://www.w3.org/2000/svg",
  width: 24,
  height: 24,
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 2,
  strokeLinecap: "round",
  strokeLinejoin: "round"
};
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const Icon = forwardRef(
  ({
    color = "currentColor",
    size = 24,
    strokeWidth = 2,
    absoluteStrokeWidth,
    className = "",
    children,
    iconNode,
    ...rest
  }, ref) => createElement(
    "svg",
    {
      ref,
      ...defaultAttributes,
      width: size,
      height: size,
      stroke: color,
      strokeWidth: absoluteStrokeWidth ? Number(strokeWidth) * 24 / Number(size) : strokeWidth,
      className: mergeClasses("lucide", className),
      ...!children && !hasA11yProp(rest) && { "aria-hidden": "true" },
      ...rest
    },
    [
      ...iconNode.map(([tag, attrs]) => createElement(tag, attrs)),
      ...Array.isArray(children) ? children : [children]
    ]
  )
);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const createLucideIcon = (iconName, iconNode) => {
  const Component = forwardRef(
    ({ className, ...props }, ref) => createElement(Icon, {
      ref,
      iconNode,
      className: mergeClasses(
        `lucide-${toKebabCase(toPascalCase(iconName))}`,
        `lucide-${iconName}`,
        className
      ),
      ...props
    })
  );
  Component.displayName = toPascalCase(iconName);
  return Component;
};
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$5 = [
  ["circle", { cx: "12", cy: "12", r: "10", key: "1mglay" }],
  ["line", { x1: "12", x2: "12", y1: "8", y2: "12", key: "1pkeuh" }],
  ["line", { x1: "12", x2: "12.01", y1: "16", y2: "16", key: "4dfq90" }]
];
const CircleAlert = createLucideIcon("circle-alert", __iconNode$5);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$4 = [
  [
    "path",
    {
      d: "M15 14c.2-1 .7-1.7 1.5-2.5 1-.9 1.5-2.2 1.5-3.5A6 6 0 0 0 6 8c0 1 .2 2.2 1.5 3.5.7.7 1.3 1.5 1.5 2.5",
      key: "1gvzjb"
    }
  ],
  ["path", { d: "M9 18h6", key: "x1upvd" }],
  ["path", { d: "M10 22h4", key: "ceow96" }]
];
const Lightbulb = createLucideIcon("lightbulb", __iconNode$4);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$3 = [
  [
    "path",
    {
      d: "M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z",
      key: "1a8usu"
    }
  ],
  ["path", { d: "m15 5 4 4", key: "1mk7zo" }]
];
const Pencil = createLucideIcon("pencil", __iconNode$3);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$2 = [
  ["path", { d: "M5 12h14", key: "1ays0h" }],
  ["path", { d: "M12 5v14", key: "s699le" }]
];
const Plus = createLucideIcon("plus", __iconNode$2);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$1 = [
  ["path", { d: "M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8", key: "v9h5vc" }],
  ["path", { d: "M21 3v5h-5", key: "1q7to0" }],
  ["path", { d: "M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16", key: "3uifl3" }],
  ["path", { d: "M8 16H3v5", key: "1cv678" }]
];
const RefreshCw = createLucideIcon("refresh-cw", __iconNode$1);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode = [
  ["path", { d: "M3 6h18", key: "d0wm0j" }],
  ["path", { d: "M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6", key: "4alrt4" }],
  ["path", { d: "M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2", key: "v07s0e" }],
  ["line", { x1: "10", x2: "10", y1: "11", y2: "17", key: "1uufr5" }],
  ["line", { x1: "14", x2: "14", y1: "11", y2: "17", key: "xtxkd" }]
];
const Trash2 = createLucideIcon("trash-2", __iconNode);
function EmptyState({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-empty gd-muted", children });
}
function ErrorState({ message }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-error", role: "alert", children: message });
}
function Field({ label, hint, error, children }) {
  return /* @__PURE__ */ jsxs("div", { className: "gd-field", children: [
    /* @__PURE__ */ jsxs("label", { children: [
      label,
      children
    ] }),
    hint ? /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: hint }) : null,
    error ? /* @__PURE__ */ jsx("span", { className: "gd-field-error", role: "alert", children: error }) : null
  ] });
}
function TextInput(props) {
  return /* @__PURE__ */ jsx("input", { ...props });
}
function TextArea(props) {
  return /* @__PURE__ */ jsx("textarea", { ...props });
}
function Panel({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-panel", children });
}
const SPACE = /* @__PURE__ */ new Set([" ", "\n", "\r", "	"]);
const PUNCT = /* @__PURE__ */ new Set(["{", "}", "[", "]", ",", ":"]);
function prettyJSON(value) {
  return JSON.stringify(value, null, 2);
}
function tokenizeJSON(source) {
  const tokens = [];
  let i = 0;
  while (i < source.length) {
    const ch = source[i];
    if (SPACE.has(ch)) {
      let j = i + 1;
      while (j < source.length && SPACE.has(source[j])) j += 1;
      tokens.push({ kind: "space", text: source.slice(i, j) });
      i = j;
      continue;
    }
    if (PUNCT.has(ch)) {
      tokens.push({ kind: "punct", text: ch });
      i += 1;
      continue;
    }
    if (ch === '"') {
      let j = i + 1;
      while (j < source.length) {
        if (source[j] === "\\") {
          j += 2;
          continue;
        }
        if (source[j] === '"') {
          j += 1;
          break;
        }
        j += 1;
      }
      const text2 = source.slice(i, Math.min(j, source.length));
      let k = Math.min(j, source.length);
      while (k < source.length && SPACE.has(source[k])) k += 1;
      tokens.push({ kind: source[k] === ":" ? "key" : "string", text: text2 });
      i = Math.min(j, source.length);
      continue;
    }
    if (ch === "-" || ch >= "0" && ch <= "9") {
      let j = i + 1;
      while (j < source.length && /[0-9eE+.\-]/.test(source[j])) j += 1;
      tokens.push({ kind: "number", text: source.slice(i, j) });
      i = j;
      continue;
    }
    if (source.startsWith("true", i)) {
      tokens.push({ kind: "literal", text: "true" });
      i += 4;
      continue;
    }
    if (source.startsWith("false", i)) {
      tokens.push({ kind: "literal", text: "false" });
      i += 5;
      continue;
    }
    if (source.startsWith("null", i)) {
      tokens.push({ kind: "literal", text: "null" });
      i += 4;
      continue;
    }
    tokens.push({ kind: "punct", text: ch });
    i += 1;
  }
  return tokens;
}
const HTTP_URL = /^https?:\/\//i;
const CORE_MODULE_PATH = /^\/(?:src|ui)\//;
function isMetadataURLValue(value) {
  const trimmed = value.trim();
  if (!trimmed) return false;
  if (HTTP_URL.test(trimmed) || trimmed.startsWith("core://")) return true;
  return CORE_MODULE_PATH.test(trimmed);
}
function rewriteCoreOriginURL(value) {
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
function mapCoreModulePath(path) {
  const src = path.match(/^\/src\/(.+)$/);
  if (src) return "core://" + src[1];
  const bundle = path.match(/^\/ui\/([^/]+)\.js$/);
  if (bundle) return `core://${bundle[1]}/entry.tsx`;
  const rest = path.replace(/^\/+/, "");
  return rest ? `core://${rest}` : "core://";
}
function displayMetadataDocument(document2, core) {
  if (!core || document2 == null) return document2;
  return rewriteValue(document2);
}
function rewriteValue(value) {
  if (typeof value === "string") return rewriteCoreOriginURL(value);
  if (Array.isArray(value)) return value.map(rewriteValue);
  if (value && typeof value === "object") {
    const out = {};
    for (const [key, nested] of Object.entries(value)) {
      out[key] = rewriteValue(nested);
    }
    return out;
  }
  return value;
}
const MAX_SLUG_LEN = 63;
const SLUG_PATTERN = /^[a-z][a-z0-9]*([.-][a-z0-9]+)*$/;
const RESERVED_APP_IDS = ["iam", "inventory", "audit", "apidocs", "system", "console", "auth", "mcp"];
const SLUG_ERROR = {
  tooLong: "Must be 63 characters or fewer",
  colon: "Can't contain a colon",
  uppercase: "Must be lowercase",
  start: "Must start with a letter",
  edge: "Can't start or end with a dot or dash",
  doubled: "Can't contain consecutive dots or dashes",
  slug: "Must be a lowercase slug",
  reserved: "Reserved App ID"
};
function validateSlug(value) {
  const trimmed = value.trim();
  if (!trimmed) return null;
  if (trimmed.length > MAX_SLUG_LEN) return SLUG_ERROR.tooLong;
  if (trimmed.includes(":")) return SLUG_ERROR.colon;
  if (/[A-Z]/.test(trimmed)) return SLUG_ERROR.uppercase;
  if (!/^[a-z]/.test(trimmed)) return SLUG_ERROR.start;
  if (/^[.-]|[.-]$/.test(trimmed)) return SLUG_ERROR.edge;
  if (/[.-]{2}/.test(trimmed)) return SLUG_ERROR.doubled;
  if (!SLUG_PATTERN.test(trimmed)) return SLUG_ERROR.slug;
  return null;
}
function isReservedAppId(id) {
  return RESERVED_APP_IDS.includes(id.trim());
}
function validateAppId(value) {
  const slugError = validateSlug(value);
  if (slugError) return slugError;
  if (value.trim() && isReservedAppId(value)) return SLUG_ERROR.reserved;
  return null;
}
function appFormErrors(form) {
  const errors = {};
  if (!form.id.trim()) errors.id = "App ID is required.";
  else {
    const idError = validateAppId(form.id);
    if (idError) errors.id = idError;
  }
  if (!form.baseURL.trim()) errors.baseURL = "Base URL is required.";
  const metadata = form.metadataURL.trim();
  if (metadata) {
    try {
      const parsed = new URL(metadata);
      if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        errors.metadataURL = "Metadata URL must be an absolute http or https URL.";
      }
    } catch {
      errors.metadataURL = "Metadata URL must be an absolute http or https URL.";
    }
  }
  return errors;
}
function appFormValid(form) {
  return Object.keys(appFormErrors(form)).length === 0;
}
function healthLabel(app2) {
  if (app2.enabled === false) return "disabled";
  if (!app2.healthy) return "down";
  if (app2.degraded) return "degraded";
  return "healthy";
}
function capabilityType(entry) {
  if (typeof entry === "string") return entry;
  return (entry.type || entry.capability || "").trim();
}
function formatProvides(app2) {
  const list = app2.provides ?? parseJSONList(app2.provides_json);
  const types = list.map((entry) => capabilityType(entry)).filter(Boolean);
  return types.length ? types.join(", ") : "—";
}
function formatRequires(app2) {
  const list = app2.requires ?? parseJSONList(app2.requires_json);
  const types = list.map((entry) => capabilityType(entry)).filter(Boolean);
  return types.length ? types.join(", ") : "—";
}
function formatDependents(app2) {
  const list = app2.dependents ?? [];
  return list.length ? list.join(", ") : "—";
}
function parseJSONList(raw) {
  if (!raw) return [];
  try {
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}
const DISABLED_REFRESH_TITLE = "Enable this Docked App to refresh";
function appIsEnabled(app2) {
  return (app2 == null ? void 0 : app2.enabled) !== false;
}
function refreshMetadataTitle(enabled) {
  return enabled === false ? DISABLED_REFRESH_TITLE : "Refresh metadata";
}
/*! @license DOMPurify 3.5.2 | (c) Cure53 and other contributors | Released under the Apache license 2.0 and Mozilla Public License 2.0 | github.com/cure53/DOMPurify/blob/3.5.2/LICENSE */
function _arrayLikeToArray(r, a) {
  (null == a || a > r.length) && (a = r.length);
  for (var e = 0, n = Array(a); e < a; e++) n[e] = r[e];
  return n;
}
function _iterableToArrayLimit(r, l) {
  var t = null == r ? null : "undefined" != typeof Symbol && r[Symbol.iterator] || r["@@iterator"];
  if (Array.isArray(r) && (null == t || t === ("undefined" != typeof Symbol && [][Symbol.iterator]) || t === []["@@iterator"])) return r;
  if (null != t) {
    var e, n, i, a, o = [], u = true, f = false;
    try {
      if (i = (t = t.call(r)).next, 0 === l) ;
      else for (; !(u = (e = i.call(t)).done) && (o.push(e.value), o.length !== l); u = true) ;
    } catch (r2) {
      f = true, n = r2;
    } finally {
      try {
        if (!u && null != (a = t.return) && (a = a.call(t), Object(a) !== a)) return;
      } finally {
        if (f) throw n;
      }
    }
    return o;
  }
}
function _nonIterableRest() {
  throw new TypeError("Invalid attempt to destructure non-iterable instance.\nIn order to be iterable, non-array objects must have a [Symbol.iterator]() method.");
}
/*! regenerator-runtime -- Copyright (c) 2014-present, Facebook, Inc. -- license (MIT): https://github.com/babel/babel/blob/main/packages/babel-helpers/LICENSE */
function _slicedToArray(r, e) {
  return _iterableToArrayLimit(r, e) || _unsupportedIterableToArray(r, e) || _nonIterableRest();
}
function _unsupportedIterableToArray(r, a) {
  if (r) {
    if ("string" == typeof r) return _arrayLikeToArray(r, a);
    var t = {}.toString.call(r).slice(8, -1);
    return "Object" === t && r.constructor && (t = r.constructor.name), "Map" === t || "Set" === t ? Array.from(r) : "Arguments" === t || /^(?:Ui|I)nt(?:8|16|32)(?:Clamped)?Array$/.test(t) ? _arrayLikeToArray(r, a) : void 0;
  }
}
const entries = Object.entries;
const objectKeys = Object.keys;
const setPrototypeOf = Object.setPrototypeOf;
const getPrototypeOf = Object.getPrototypeOf;
const getOwnPropertyDescriptor = Object.getOwnPropertyDescriptor;
const freeze = Object.freeze;
const seal = Object.seal;
const create = Object.create;
const apply = Reflect.apply;
const construct = Reflect.construct;
const NODE_TYPE = {
  element: 1,
  text: 3,
  processingInstruction: 7,
  comment: 8,
  document: 9,
  documentFragment: 11
};
const arrayForEach = unapply(Array.prototype.forEach);
const arrayLastIndexOf = unapply(Array.prototype.lastIndexOf);
const arrayPop = unapply(Array.prototype.pop);
const arrayPush = unapply(Array.prototype.push);
const arraySlice = unapply(Array.prototype.slice);
const arraySplice = unapply(Array.prototype.splice);
const arrayIsArray = Array.isArray;
const setCreate = unconstruct(Set);
const setAdd = unapply(Set.prototype.add);
const setHas = unapply(Set.prototype.has);
const setDelete = unapply(Set.prototype.delete);
const mapCreate = unconstruct(Map);
const mapGet = unapply(Map.prototype.get);
const mapSet = unapply(Map.prototype.set);
const stringToLowerCase = unapply(String.prototype.toLowerCase);
const stringToString = unapply(String.prototype.toString);
const stringMatch = unapply(String.prototype.match);
const stringReplace = unapply(String.prototype.replace);
const stringIndexOf = unapply(String.prototype.indexOf);
const stringTrim = unapply(String.prototype.trim);
const numberToString = unapply(Number.prototype.toString);
const booleanToString = unapply(Boolean.prototype.toString);
const bigintToString = typeof BigInt === "undefined" ? null : unapply(BigInt.prototype.toString);
const symbolToString = typeof Symbol === "undefined" ? null : unapply(Symbol.prototype.toString);
const objectHasOwnProperty = unapply(Object.prototype.hasOwnProperty);
const objectToString = unapply(Object.prototype.toString);
const regExpTestRaw = RegExp.prototype.test;
const regExpTest = function regExpTest2(regExp, value) {
  if (regExp instanceof RegExp) regExp.lastIndex = 0;
  return apply(regExpTestRaw, regExp, [value]);
};
const typeErrorCreate = unconstruct(TypeError);
function unapply(func) {
  return function(thisArg) {
    for (var _len = arguments.length, args = new Array(_len > 1 ? _len - 1 : 0), _key = 1; _key < _len; _key++) args[_key - 1] = arguments[_key];
    return apply(func, thisArg, args);
  };
}
function unconstruct(Func) {
  return function() {
    for (var _len2 = arguments.length, args = new Array(_len2), _key2 = 0; _key2 < _len2; _key2++) args[_key2] = arguments[_key2];
    return construct(Func, args);
  };
}
function addToSet(set, array) {
  let transformCaseFunc = arguments.length > 2 && arguments[2] !== void 0 ? arguments[2] : stringToLowerCase;
  setPrototypeOf(set, null);
  if (!arrayIsArray(array)) return set;
  let l = array.length;
  while (l--) {
    const element = array[l];
    set[typeof element === "string" ? transformCaseFunc(element) : element] = true;
  }
  return set;
}
function cleanArray(array) {
  const copy = [];
  for (let index = 0; index < array.length; index++) copy[index] = objectHasOwnProperty(array, index) ? array[index] : null;
  return copy;
}
function clone(object) {
  const newObject = create(null);
  for (const _ref of entries(object)) {
    var _ref2 = _slicedToArray(_ref, 2);
    const property = _ref2[0];
    const value = _ref2[1];
    if (arrayIsArray(value)) newObject[property] = cleanArray(value);
    else if (value && typeof value === "object" && value.constructor === Object) newObject[property] = clone(value);
    else newObject[property] = value;
  }
  return newObject;
}
function cloneSet(set) {
  const newSet = create(null);
  const keys = objectKeys(set);
  let l = keys.length;
  while (l--) newSet[keys[l]] = set[keys[l]];
  return newSet;
}
function stringifyValue(value) {
  switch (typeof value) {
    case "string":
      return value;
    case "number":
      return numberToString(value);
    case "boolean":
      return booleanToString(value);
    case "bigint":
      return bigintToString ? bigintToString(value) : "0";
    case "symbol":
      return symbolToString ? symbolToString(value) : "Symbol()";
    case "undefined":
      return objectToString(value);
    case "function":
    case "object": {
      if (value === null) return objectToString(value);
      const valueAsRecord = value;
      const valueToString = lookupGetter(valueAsRecord, "toString");
      if (typeof valueToString === "function") {
        const stringified = valueToString(valueAsRecord);
        return typeof stringified === "string" ? stringified : objectToString(stringified);
      }
      return objectToString(value);
    }
    default:
      return objectToString(value);
  }
}
function lookupGetter(object, prop) {
  while (object !== null) {
    const desc = getOwnPropertyDescriptor(object, prop);
    if (desc) {
      if (desc.get) return unapply(desc.get);
      if (typeof desc.value === "function") return unapply(desc.value);
    }
    object = getPrototypeOf(object);
  }
  function fallbackValue() {
    return null;
  }
  return fallbackValue;
}
function lookupAccessor(object, prop) {
  while (object !== null) {
    const desc = getOwnPropertyDescriptor(object, prop);
    if (desc) return desc.get ? unapply(desc.get) : null;
    object = getPrototypeOf(object);
  }
  return null;
}
function isRegex(value) {
  if (!value) return false;
  try {
    regExpTest(value, "");
    return true;
  } catch (_unused) {
    return false;
  }
}
const html$1 = freeze([
  "a",
  "abbr",
  "acronym",
  "address",
  "area",
  "article",
  "aside",
  "audio",
  "b",
  "bdi",
  "bdo",
  "big",
  "blink",
  "blockquote",
  "body",
  "br",
  "button",
  "canvas",
  "caption",
  "center",
  "cite",
  "code",
  "col",
  "colgroup",
  "content",
  "data",
  "datalist",
  "dd",
  "decorator",
  "del",
  "details",
  "dfn",
  "dialog",
  "dir",
  "div",
  "dl",
  "dt",
  "element",
  "em",
  "fieldset",
  "figcaption",
  "figure",
  "font",
  "footer",
  "form",
  "h1",
  "h2",
  "h3",
  "h4",
  "h5",
  "h6",
  "head",
  "header",
  "hgroup",
  "hr",
  "html",
  "i",
  "img",
  "input",
  "ins",
  "kbd",
  "label",
  "legend",
  "li",
  "main",
  "map",
  "mark",
  "marquee",
  "menu",
  "menuitem",
  "meter",
  "nav",
  "nobr",
  "ol",
  "optgroup",
  "option",
  "output",
  "p",
  "picture",
  "pre",
  "progress",
  "q",
  "rp",
  "rt",
  "ruby",
  "s",
  "samp",
  "search",
  "section",
  "select",
  "shadow",
  "slot",
  "small",
  "source",
  "spacer",
  "span",
  "strike",
  "strong",
  "style",
  "sub",
  "summary",
  "sup",
  "table",
  "tbody",
  "td",
  "template",
  "textarea",
  "tfoot",
  "th",
  "thead",
  "time",
  "tr",
  "track",
  "tt",
  "u",
  "ul",
  "var",
  "video",
  "wbr"
]);
const svg$1 = freeze([
  "svg",
  "a",
  "altglyph",
  "altglyphdef",
  "altglyphitem",
  "animatecolor",
  "animatemotion",
  "animatetransform",
  "circle",
  "clippath",
  "defs",
  "desc",
  "ellipse",
  "filter",
  "font",
  "g",
  "glyph",
  "glyphref",
  "hkern",
  "image",
  "line",
  "lineargradient",
  "marker",
  "mask",
  "metadata",
  "mpath",
  "path",
  "pattern",
  "polygon",
  "polyline",
  "radialgradient",
  "rect",
  "stop",
  "style",
  "switch",
  "symbol",
  "text",
  "textpath",
  "title",
  "tref",
  "tspan",
  "view",
  "vkern"
]);
const svgFilters = freeze([
  "feBlend",
  "feColorMatrix",
  "feComponentTransfer",
  "feComposite",
  "feConvolveMatrix",
  "feDiffuseLighting",
  "feDisplacementMap",
  "feDistantLight",
  "feDropShadow",
  "feFlood",
  "feFuncA",
  "feFuncB",
  "feFuncG",
  "feFuncR",
  "feGaussianBlur",
  "feImage",
  "feMerge",
  "feMergeNode",
  "feMorphology",
  "feOffset",
  "fePointLight",
  "feSpecularLighting",
  "feSpotLight",
  "feTile",
  "feTurbulence"
]);
const svgDisallowed = freeze([
  "animate",
  "color-profile",
  "cursor",
  "discard",
  "font-face",
  "font-face-format",
  "font-face-name",
  "font-face-src",
  "font-face-uri",
  "foreignobject",
  "hatch",
  "hatchpath",
  "mesh",
  "meshgradient",
  "meshpatch",
  "meshrow",
  "missing-glyph",
  "script",
  "set",
  "solidcolor",
  "unknown",
  "use"
]);
const mathMl$1 = freeze([
  "math",
  "menclose",
  "merror",
  "mfenced",
  "mfrac",
  "mglyph",
  "mi",
  "mlabeledtr",
  "mmultiscripts",
  "mn",
  "mo",
  "mover",
  "mpadded",
  "mphantom",
  "mroot",
  "mrow",
  "ms",
  "mspace",
  "msqrt",
  "mstyle",
  "msub",
  "msup",
  "msubsup",
  "mtable",
  "mtd",
  "mtext",
  "mtr",
  "munder",
  "munderover",
  "mprescripts"
]);
const mathMlDisallowed = freeze([
  "maction",
  "maligngroup",
  "malignmark",
  "mlongdiv",
  "mscarries",
  "mscarry",
  "msgroup",
  "mstack",
  "msline",
  "msrow",
  "semantics",
  "annotation",
  "annotation-xml",
  "none"
]);
const text = freeze(["#text"]);
const html = freeze([
  "accept",
  "action",
  "align",
  "alt",
  "autocapitalize",
  "autocomplete",
  "autopictureinpicture",
  "autoplay",
  "background",
  "bgcolor",
  "border",
  "capture",
  "cellpadding",
  "cellspacing",
  "checked",
  "cite",
  "class",
  "clear",
  "color",
  "cols",
  "colspan",
  "command",
  "commandfor",
  "controls",
  "controlslist",
  "coords",
  "crossorigin",
  "datetime",
  "decoding",
  "default",
  "dir",
  "disabled",
  "disablepictureinpicture",
  "disableremoteplayback",
  "download",
  "draggable",
  "enctype",
  "enterkeyhint",
  "exportparts",
  "face",
  "for",
  "headers",
  "height",
  "hidden",
  "high",
  "href",
  "hreflang",
  "id",
  "inert",
  "inputmode",
  "integrity",
  "ismap",
  "kind",
  "label",
  "lang",
  "list",
  "loading",
  "loop",
  "low",
  "max",
  "maxlength",
  "media",
  "method",
  "min",
  "minlength",
  "multiple",
  "muted",
  "name",
  "nonce",
  "noshade",
  "novalidate",
  "nowrap",
  "open",
  "optimum",
  "part",
  "pattern",
  "placeholder",
  "playsinline",
  "popover",
  "popovertarget",
  "popovertargetaction",
  "poster",
  "preload",
  "pubdate",
  "radiogroup",
  "readonly",
  "rel",
  "required",
  "rev",
  "reversed",
  "role",
  "rows",
  "rowspan",
  "spellcheck",
  "scope",
  "selected",
  "shape",
  "size",
  "sizes",
  "slot",
  "span",
  "srclang",
  "start",
  "src",
  "srcset",
  "step",
  "style",
  "summary",
  "tabindex",
  "title",
  "translate",
  "type",
  "usemap",
  "valign",
  "value",
  "width",
  "wrap",
  "xmlns"
]);
const svg = freeze([
  "accent-height",
  "accumulate",
  "additive",
  "alignment-baseline",
  "amplitude",
  "ascent",
  "attributename",
  "attributetype",
  "azimuth",
  "basefrequency",
  "baseline-shift",
  "begin",
  "bias",
  "by",
  "class",
  "clip",
  "clippathunits",
  "clip-path",
  "clip-rule",
  "color",
  "color-interpolation",
  "color-interpolation-filters",
  "color-profile",
  "color-rendering",
  "cx",
  "cy",
  "d",
  "dx",
  "dy",
  "diffuseconstant",
  "direction",
  "display",
  "divisor",
  "dominant-baseline",
  "dur",
  "edgemode",
  "elevation",
  "end",
  "exponent",
  "fill",
  "fill-opacity",
  "fill-rule",
  "filter",
  "filterunits",
  "flood-color",
  "flood-opacity",
  "font-family",
  "font-size",
  "font-size-adjust",
  "font-stretch",
  "font-style",
  "font-variant",
  "font-weight",
  "fx",
  "fy",
  "g1",
  "g2",
  "glyph-name",
  "glyphref",
  "gradientunits",
  "gradienttransform",
  "height",
  "href",
  "id",
  "image-rendering",
  "in",
  "in2",
  "intercept",
  "k",
  "k1",
  "k2",
  "k3",
  "k4",
  "kerning",
  "keypoints",
  "keysplines",
  "keytimes",
  "lang",
  "lengthadjust",
  "letter-spacing",
  "kernelmatrix",
  "kernelunitlength",
  "lighting-color",
  "local",
  "marker-end",
  "marker-mid",
  "marker-start",
  "markerheight",
  "markerunits",
  "markerwidth",
  "maskcontentunits",
  "maskunits",
  "max",
  "mask",
  "mask-type",
  "media",
  "method",
  "mode",
  "min",
  "name",
  "numoctaves",
  "offset",
  "operator",
  "opacity",
  "order",
  "orient",
  "orientation",
  "origin",
  "overflow",
  "paint-order",
  "path",
  "pathlength",
  "patterncontentunits",
  "patterntransform",
  "patternunits",
  "pointer-events",
  "points",
  "preservealpha",
  "preserveaspectratio",
  "primitiveunits",
  "r",
  "rx",
  "ry",
  "radius",
  "refx",
  "refy",
  "repeatcount",
  "repeatdur",
  "restart",
  "result",
  "rotate",
  "scale",
  "seed",
  "shape-rendering",
  "slope",
  "specularconstant",
  "specularexponent",
  "spreadmethod",
  "startoffset",
  "stddeviation",
  "stitchtiles",
  "stop-color",
  "stop-opacity",
  "stroke-dasharray",
  "stroke-dashoffset",
  "stroke-linecap",
  "stroke-linejoin",
  "stroke-miterlimit",
  "stroke-opacity",
  "stroke",
  "stroke-width",
  "style",
  "surfacescale",
  "systemlanguage",
  "tabindex",
  "tablevalues",
  "targetx",
  "targety",
  "transform",
  "transform-origin",
  "text-anchor",
  "text-decoration",
  "text-orientation",
  "text-rendering",
  "textlength",
  "type",
  "u1",
  "u2",
  "unicode",
  "values",
  "vector-effect",
  "viewbox",
  "visibility",
  "version",
  "vert-adv-y",
  "vert-origin-x",
  "vert-origin-y",
  "width",
  "word-spacing",
  "wrap",
  "writing-mode",
  "xchannelselector",
  "ychannelselector",
  "x",
  "x1",
  "x2",
  "xmlns",
  "y",
  "y1",
  "y2",
  "z",
  "zoomandpan"
]);
const mathMl = freeze([
  "accent",
  "accentunder",
  "align",
  "bevelled",
  "close",
  "columnalign",
  "columnlines",
  "columnspacing",
  "columnspan",
  "denomalign",
  "depth",
  "dir",
  "display",
  "displaystyle",
  "encoding",
  "fence",
  "frame",
  "height",
  "href",
  "id",
  "largeop",
  "length",
  "linethickness",
  "lquote",
  "lspace",
  "mathbackground",
  "mathcolor",
  "mathsize",
  "mathvariant",
  "maxsize",
  "minsize",
  "movablelimits",
  "notation",
  "numalign",
  "open",
  "rowalign",
  "rowlines",
  "rowspacing",
  "rowspan",
  "rspace",
  "rquote",
  "scriptlevel",
  "scriptminsize",
  "scriptsizemultiplier",
  "selection",
  "separator",
  "separators",
  "stretchy",
  "subscriptshift",
  "supscriptshift",
  "symmetric",
  "voffset",
  "width",
  "xmlns"
]);
const xml = freeze([
  "xlink:href",
  "xml:id",
  "xlink:title",
  "xml:space",
  "xmlns:xlink"
]);
const MUSTACHE_EXPR = seal(/{{[\w\W]*|^[\w\W]*}}/g);
const ERB_EXPR = seal(/<%[\w\W]*|^[\w\W]*%>/g);
const TMPLIT_EXPR = seal(/\${[\w\W]*/g);
const TMPL_MARKER = seal(/{{|}}|\${|<%|%>/);
const TMPL_MARKER_TRAILING = seal(/[{}%$<]+$/g);
const NON_WHITESPACE = seal(/[^\t\n\f\r ]/);
const NUL = seal(/\u0000/g);
const DATA_ATTR = seal(/^data-[\-\w.\u00B7-\uFFFF]+$/);
const ARIA_ATTR = seal(/^aria-[\-\w]+$/);
const IS_ALLOWED_URI = seal(/^(?:(?:(?:f|ht)tps?|mailto|tel|callto|sms|cid|xmpp|matrix):|[^a-z]|[a-z+.\-]+(?:[^a-z+.\-:]|$))/i);
const IS_SCRIPT_OR_DATA = seal(/^(?:\w+script|data):/i);
const ATTR_WHITESPACE = seal(/[\u0000-\u0020\u00A0\u1680\u180E\u2000-\u2029\u205F\u3000]/g);
const DOCTYPE_NAME = seal(/^html$/i);
const CUSTOM_ELEMENT = seal(/^[a-z][.\w]*(-[.\w]+)+$/i);
const ELEMENT_MARKUP_PROBE = seal(/<[/\w!]/g);
const COMMENT_MARKUP_PROBE = seal(/<[/\w]/g);
const COMMENT_UNSAFE = seal(/<[/\w]|^-?>|--!?>|<!-$/g);
const FALLBACK_TAG_CLOSE = seal(/<\/no(script|embed|frames)/i);
const SELF_CLOSING_TAG = seal(/\/>/i);
const ATTR_VALUE_BREAKOUT = seal(/((--!?|])>)|<\/(style|script|title|xmp|textarea|noscript|iframe|noembed|noframes)/i);
const LEADING_WHITESPACE = seal(/^[\r\n\t ]+/);
function createInPlaceSanitizer(env) {
  const getAttributes = env.getAttributes, getChildNodes = env.getChildNodes, getParentNode = env.getParentNode, getShadowRoot = env.getShadowRoot, removeChild = env.removeChild, MutationObserver = env.MutationObserver, readNodeType = env.readNodeType, readNodeName = env.readNodeName, isDocumentFragment = env.isDocumentFragment, stripAttributeNode = env.stripAttributeNode, isPatchLinkageAttribute = env.isPatchLinkageAttribute, transformCase = env.transformCase, isAllowedAttribute = env.isAllowedAttribute, isSafeForXml = env.isSafeForXml, getRemoved = env.getRemoved, createNodeIterator = env.createNodeIterator, sanitizeNode = env.sanitizeNode, runShadowNodeHooks = env.runShadowNodeHooks;
  let visitedNodes = null;
  let returnCounts = null;
  const saveTracking = function saveTracking2() {
    return {
      visitedNodes,
      returnCounts
    };
  };
  const startTracking = function startTracking2() {
    visitedNodes = setCreate();
    returnCounts = mapCreate();
  };
  const restoreTracking = function restoreTracking2(saved) {
    visitedNodes = saved.visitedNodes;
    returnCounts = saved.returnCounts;
  };
  const walkTree = function walkTree2(root, visit) {
    let intoShadow = arguments.length > 2 && arguments[2] !== void 0 ? arguments[2] : false;
    const stack = [root];
    while (stack.length > 0) {
      const node = stack.pop();
      if (visit(node) === false) continue;
      if (intoShadow && readNodeType(node) === NODE_TYPE.element) {
        const shadowRoot = getShadowRoot(node);
        if (isDocumentFragment(shadowRoot)) stack.push(shadowRoot);
      }
      const childNodes = getChildNodes(node);
      if (childNodes) for (let i = childNodes.length - 1; i >= 0; --i) stack.push(childNodes[i]);
    }
  };
  const stripAttributes = function stripAttributes2(element, keepAllowed) {
    const attributes = getAttributes(element);
    if (!attributes) return;
    for (let i = attributes.length - 1; i >= 0; --i) {
      const attribute = attributes[i];
      const name = attribute && attribute.name;
      if (typeof name === "string" && !(keepAllowed && isAllowedAttribute(name))) stripAttributeNode(element, attribute, name);
    }
  };
  const neutralizeSubtree = function neutralizeSubtree2(root) {
    walkTree(root, (node) => {
      if (readNodeType(node) === NODE_TYPE.element) stripAttributes(node, true);
    });
  };
  const neutralizeRoot = function neutralizeRoot2(root) {
    neutralizeSubtree(root);
    const childNodes = getChildNodes(root);
    if (childNodes) arrayForEach(arraySlice(childNodes), (child) => {
      try {
        removeChild(root, child);
      } catch (_) {
      }
    });
    if (readNodeType(root) === NODE_TYPE.element) stripAttributes(root, false);
  };
  const collectLiveNodes = function collectLiveNodes2(root) {
    const nodes = [];
    walkTree(root, (node) => {
      nodes.push(node);
    }, true);
    return nodes;
  };
  const observeMirrorTargets = function observeMirrorTargets2(before) {
    let observer = null;
    if (!MutationObserver) return observer;
    arrayForEach(before, (node) => {
      if (readNodeType(node) === NODE_TYPE.element && transformCase(readNodeName(node)) === "selectedcontent") {
        observer = observer || new MutationObserver(() => void 0);
        observer.observe(node, { childList: true });
      }
    });
    return observer;
  };
  const neutralizeMirrorCopies = function neutralizeMirrorCopies2(observer) {
    arrayForEach(observer.takeRecords(), (record) => {
      arrayForEach(record.addedNodes, neutralizeSubtree);
      arrayForEach(record.removedNodes, neutralizeSubtree);
    });
    observer.disconnect();
  };
  const neutralizeEscapedElements = function neutralizeEscapedElements2(root, before) {
    const reachable = setCreate();
    arrayForEach(collectLiveNodes(root), (node) => {
      if (readNodeType(node) === NODE_TYPE.element) setAdd(reachable, node);
    });
    arrayForEach(before, (node) => {
      if (readNodeType(node) === NODE_TYPE.element && !setHas(reachable, node)) stripAttributes(node, true);
    });
  };
  const neutralizeDiscarded = function neutralizeDiscarded2(root, before) {
    let rootRemoved = false;
    arrayForEach(getRemoved(), (entry) => {
      if (entry.element) {
        rootRemoved = rootRemoved || entry.element === root;
        neutralizeSubtree(entry.element);
      }
    });
    neutralizeEscapedElements(root, before);
    return rootRemoved;
  };
  const failClosed = function failClosed2(root, before) {
    neutralizeRoot(root);
    neutralizeDiscarded(root, before);
  };
  const MAX_UNVISITED_ROUNDS = 8;
  const TREE_KEPT_CHANGING = "the tree kept changing during in-place sanitization; refusing to return it";
  const markVisited = function markVisited2(node) {
    if (!visitedNodes) return;
    setAdd(visitedNodes, node);
    const returns = mapGet(returnCounts, node);
    if (returns === void 0) return;
    if (returns >= MAX_UNVISITED_ROUNDS) throw typeErrorCreate(TREE_KEPT_CHANGING);
    mapSet(returnCounts, node, returns + 1);
  };
  const unmarkVisited = function unmarkVisited2(node) {
    if (!visitedNodes) return;
    setDelete(visitedNodes, node);
    if (mapGet(returnCounts, node) === void 0) mapSet(returnCounts, node, 0);
  };
  const sanitizeUnvisitedIn = function sanitizeUnvisitedIn2(container, inShadow, root, original) {
    const iterator = createNodeIterator(container);
    let node;
    while (node = iterator.nextNode()) {
      if (!setHas(original, node) || setHas(visitedNodes, node)) continue;
      if (inShadow) runShadowNodeHooks(node);
      sanitizeNode(node, root);
    }
  };
  return {
    saveTracking,
    startTracking,
    restoreTracking,
    markVisited,
    unmarkVisited,
    neutralizeSubtree,
    neutralizePatchLinkage: function neutralizePatchLinkage(root) {
      if (!isSafeForXml()) return;
      walkTree(root, (node) => {
        const nodeType = readNodeType(node);
        if (nodeType === NODE_TYPE.processingInstruction || nodeType === NODE_TYPE.comment && regExpTest(COMMENT_MARKUP_PROBE, node.data)) {
          const parentNode = node === root ? null : getParentNode(node);
          if (parentNode) {
            arrayPush(getRemoved(), { element: node });
            removeChild(parentNode, node);
          }
          return false;
        }
        if (nodeType === NODE_TYPE.element) {
          const element = node;
          const lcTag = transformCase(readNodeName(node));
          try {
            if (element.hasAttribute && element.hasAttribute("patchsrc")) element.removeAttribute("patchsrc");
            if (element.hasAttribute && element.hasAttribute("for") && isPatchLinkageAttribute("for", lcTag)) element.removeAttribute("for");
          } catch (_) {
          }
        }
        return true;
      });
    },
    collectLiveNodes,
    observeMirrorTargets,
    neutralizeMirrorCopies,
    sanitizeUnvisitedNodes: function sanitizeUnvisitedNodes(root, before) {
      const visited = visitedNodes;
      let original = null;
      const getOriginal = () => {
        if (!original) {
          original = setCreate();
          arrayForEach(before, (beforeNode) => {
            setAdd(original, beforeNode);
          });
        }
        return original;
      };
      for (let round = 0; ; round++) {
        const live = collectLiveNodes(root);
        const containers = [root];
        let pending = false;
        arrayForEach(live, (node) => {
          if (readNodeType(node) === NODE_TYPE.documentFragment) arrayPush(containers, node);
          else if (!pending && !setHas(visited, node)) pending = setHas(getOriginal(), node);
        });
        if (!pending) return;
        if (round >= MAX_UNVISITED_ROUNDS) throw typeErrorCreate(TREE_KEPT_CHANGING);
        arrayForEach(containers, (container, index) => {
          sanitizeUnvisitedIn(container, index > 0, root, getOriginal());
        });
      }
    },
    neutralizeDiscarded,
    failClosed
  };
}
const LITERAL_TEXT_ELEMENTS = freeze(addToSet({}, [
  "style",
  "script",
  "xmp",
  "iframe",
  "noembed",
  "noframes",
  "plaintext",
  "noscript"
]));
const ESCAPABLE_TEXT_ELEMENTS = freeze(addToSet({}, ["textarea", "title"]));
const VOID_ELEMENTS = freeze(addToSet({}, [
  "area",
  "base",
  "basefont",
  "bgsound",
  "br",
  "col",
  "embed",
  "frame",
  "hr",
  "img",
  "input",
  "keygen",
  "link",
  "meta",
  "param",
  "source",
  "track",
  "wbr"
]));
const getGlobal = function getGlobal2() {
  return typeof window === "undefined" ? null : window;
};
const _createTrustedTypesPolicy = function _createTrustedTypesPolicy2(trustedTypes, purifyHostElement) {
  if (typeof trustedTypes !== "object" || typeof trustedTypes.createPolicy !== "function") return null;
  let suffix = null;
  const ATTR_NAME = "data-tt-policy-suffix";
  if (purifyHostElement && purifyHostElement.hasAttribute(ATTR_NAME)) suffix = purifyHostElement.getAttribute(ATTR_NAME);
  const policyName = "dompurify" + (suffix ? "#" + suffix : "");
  try {
    return trustedTypes.createPolicy(policyName, {
      createHTML(html2) {
        return html2;
      },
      createScriptURL(scriptUrl) {
        return scriptUrl;
      }
    });
  } catch (_) {
    console.warn("TrustedTypes policy " + policyName + " could not be created.");
    return null;
  }
};
const _createHooksMap = function _createHooksMap2() {
  return {
    afterSanitizeAttributes: [],
    afterSanitizeElements: [],
    afterSanitizeShadowDOM: [],
    beforeSanitizeAttributes: [],
    beforeSanitizeElements: [],
    beforeSanitizeShadowDOM: [],
    uponSanitizeAttribute: [],
    uponSanitizeElement: [],
    uponSanitizeShadowNode: []
  };
};
const _resolveSetOption = function _resolveSetOption2(cfg, key, fallback, options) {
  return objectHasOwnProperty(cfg, key) && arrayIsArray(cfg[key]) ? addToSet(options.base ? cloneSet(options.base) : {}, cfg[key], options.transform) : fallback;
};
const _resolveObjectOption = function _resolveObjectOption2(cfg, key, fallback) {
  const value = objectHasOwnProperty(cfg, key) ? cfg[key] : void 0;
  return value && typeof value === "object" ? clone(value) : fallback;
};
function createDOMPurify() {
  let window2 = arguments.length > 0 && arguments[0] !== void 0 ? arguments[0] : getGlobal();
  const DOMPurify = (root) => createDOMPurify(root);
  DOMPurify.version = "3.5.2";
  DOMPurify.removed = [];
  if (!window2 || !window2.document || window2.document.nodeType !== NODE_TYPE.document || !window2.Element) {
    DOMPurify.isSupported = false;
    return DOMPurify;
  }
  let document2 = window2.document;
  const originalDocument = document2;
  const HTMLTemplateElement = window2.HTMLTemplateElement, Node = window2.Node, Element = window2.Element, NodeFilter = window2.NodeFilter, DOMParser = window2.DOMParser, MutationObserver = window2.MutationObserver, trustedTypes = window2.trustedTypes;
  const ElementPrototype = Element.prototype;
  const removeChild = lookupGetter(ElementPrototype, "removeChild");
  const removeAttributeNode = lookupGetter(ElementPrototype, "removeAttributeNode");
  const getNextSibling = lookupGetter(ElementPrototype, "nextSibling");
  const closest = lookupGetter(ElementPrototype, "closest");
  const getChildNodes = lookupGetter(ElementPrototype, "childNodes");
  const getParentNode = lookupGetter(ElementPrototype, "parentNode");
  const getShadowRoot = lookupGetter(ElementPrototype, "shadowRoot");
  const getAttributes = lookupGetter(ElementPrototype, "attributes");
  const getNodeType = Node && Node.prototype ? lookupGetter(Node.prototype, "nodeType") : null;
  const getNodeName = Node && Node.prototype ? lookupGetter(Node.prototype, "nodeName") : null;
  const getOwnerDocument = Node && Node.prototype ? lookupGetter(Node.prototype, "ownerDocument") : null;
  const _readNodeType = function _readNodeType2(node) {
    return getNodeType ? getNodeType(node) : node.nodeType;
  };
  const _readNodeName = function _readNodeName2(node) {
    return getNodeName ? getNodeName(node) : node.nodeName;
  };
  const hostScript = originalDocument.currentScript;
  const currentScript = hostScript && getNodeName && stringToLowerCase(getNodeName(hostScript)) === "script" ? hostScript : null;
  const getNamespaceURI = lookupAccessor(ElementPrototype, "namespaceURI");
  const _readNamespaceURI = function _readNamespaceURI2(element) {
    return getNamespaceURI ? getNamespaceURI(element) : element.namespaceURI;
  };
  const _readAttributes = function _readAttributes2(node) {
    return _readNodeType(node) === NODE_TYPE.element ? getAttributes(node) : null;
  };
  if (typeof HTMLTemplateElement === "function") {
    const template = document2.createElement("template");
    if (template.content && template.content.ownerDocument) document2 = template.content.ownerDocument;
  }
  let trustedTypesPolicy;
  let emptyHTML = "";
  let defaultTrustedTypesPolicy;
  let defaultTrustedTypesPolicyResolved = false;
  let IN_TRUSTED_TYPES_POLICY = 0;
  const _assertNotInTrustedTypesPolicy = function _assertNotInTrustedTypesPolicy2() {
    if (IN_TRUSTED_TYPES_POLICY > 0) throw typeErrorCreate('A configured TRUSTED_TYPES_POLICY callback (createHTML or createScriptURL) must not call DOMPurify.sanitize, as that causes infinite recursion. Do not pass a policy whose callbacks wrap DOMPurify as TRUSTED_TYPES_POLICY; see the "DOMPurify and Trusted Types" section of the README.');
  };
  const _callTrustedTypesPolicy = function _callTrustedTypesPolicy2(method, value) {
    _assertNotInTrustedTypesPolicy();
    IN_TRUSTED_TYPES_POLICY++;
    try {
      return trustedTypesPolicy[method](value);
    } finally {
      IN_TRUSTED_TYPES_POLICY--;
    }
  };
  const _createTrustedHTML = function _createTrustedHTML2(html2) {
    return _callTrustedTypesPolicy("createHTML", html2);
  };
  const _createTrustedScriptURL = function _createTrustedScriptURL2(scriptUrl) {
    return _callTrustedTypesPolicy("createScriptURL", scriptUrl);
  };
  const _signOutput = function _signOutput2(html2) {
    return trustedTypesPolicy && RETURN_TRUSTED_TYPE ? _createTrustedHTML(html2) : html2;
  };
  const _getDefaultTrustedTypesPolicy = function _getDefaultTrustedTypesPolicy2() {
    if (!defaultTrustedTypesPolicyResolved) {
      defaultTrustedTypesPolicy = _createTrustedTypesPolicy(trustedTypes, currentScript);
      defaultTrustedTypesPolicyResolved = true;
    }
    return defaultTrustedTypesPolicy;
  };
  const _document = document2, implementation = _document.implementation, createNodeIterator = _document.createNodeIterator, createDocumentFragment = _document.createDocumentFragment, getElementsByTagName = _document.getElementsByTagName;
  const importNode = originalDocument.importNode;
  let hooks = _createHooksMap();
  DOMPurify.isSupported = Boolean(implementation) && typeof implementation.createDocument === "function";
  const MUSTACHE_EXPR$1 = MUSTACHE_EXPR, ERB_EXPR$1 = ERB_EXPR, TMPLIT_EXPR$1 = TMPLIT_EXPR, DATA_ATTR$1 = DATA_ATTR, ARIA_ATTR$1 = ARIA_ATTR, IS_SCRIPT_OR_DATA$1 = IS_SCRIPT_OR_DATA, ATTR_WHITESPACE$1 = ATTR_WHITESPACE, CUSTOM_ELEMENT$1 = CUSTOM_ELEMENT;
  let IS_ALLOWED_URI$1 = IS_ALLOWED_URI;
  let ALLOWED_TAGS2 = null;
  const DEFAULT_ALLOWED_TAGS = addToSet({}, [
    ...html$1,
    ...svg$1,
    ...svgFilters,
    ...mathMl$1,
    ...text
  ]);
  let ALLOWED_ATTR = null;
  const DEFAULT_ALLOWED_ATTR = addToSet({}, [
    ...html,
    ...svg,
    ...mathMl,
    ...xml
  ]);
  let CUSTOM_ELEMENT_HANDLING = null;
  let FORBID_TAGS = null;
  let FORBID_ATTR = null;
  let extraTagCheck = null;
  let extraAttrCheck = null;
  let ALLOW_ARIA_ATTR = true;
  let ALLOW_DATA_ATTR = true;
  let ALLOW_UNKNOWN_PROTOCOLS = false;
  let ALLOW_SELF_CLOSE_IN_ATTR = true;
  let SAFE_FOR_TEMPLATES = false;
  let SAFE_FOR_XML = true;
  let WHOLE_DOCUMENT = false;
  let SET_CONFIG = false;
  let SET_CONFIG_ALLOWED_TAGS = null;
  let SET_CONFIG_ALLOWED_ATTR = null;
  let FORCE_BODY = false;
  let RETURN_DOM = false;
  let RETURN_DOM_FRAGMENT = false;
  let RETURN_TRUSTED_TYPE = false;
  let SANITIZE_DOM = true;
  let SANITIZE_NAMED_PROPS = false;
  const SANITIZE_NAMED_PROPS_PREFIX = "user-content-";
  let KEEP_CONTENT = true;
  let IN_PLACE = false;
  let SANITIZED_SHADOW_ROOTS = null;
  let USE_PROFILES = false;
  let FORBID_CONTENTS = null;
  const DEFAULT_FORBID_CONTENTS = addToSet({}, [
    "annotation-xml",
    "audio",
    "colgroup",
    "desc",
    "foreignobject",
    "head",
    "iframe",
    "math",
    "mi",
    "mn",
    "mo",
    "ms",
    "mtext",
    "noembed",
    "noframes",
    "noscript",
    "plaintext",
    "script",
    "selectedcontent",
    "style",
    "svg",
    "template",
    "thead",
    "title",
    "video",
    "xmp"
  ]);
  let DATA_URI_TAGS = null;
  const DEFAULT_DATA_URI_TAGS = addToSet({}, [
    "audio",
    "video",
    "img",
    "source",
    "image",
    "track"
  ]);
  let URI_SAFE_ATTRIBUTES = null;
  const DEFAULT_URI_SAFE_ATTRIBUTES = addToSet({}, [
    "alt",
    "class",
    "for",
    "id",
    "label",
    "name",
    "pattern",
    "placeholder",
    "role",
    "summary",
    "title",
    "value",
    "style",
    "xmlns"
  ]);
  const MATHML_NAMESPACE = "http://www.w3.org/1998/Math/MathML";
  const SVG_NAMESPACE = "http://www.w3.org/2000/svg";
  const HTML_NAMESPACE = "http://www.w3.org/1999/xhtml";
  let NAMESPACE = HTML_NAMESPACE;
  let ALLOWED_NAMESPACES = null;
  const DEFAULT_ALLOWED_NAMESPACES = addToSet({}, [
    MATHML_NAMESPACE,
    SVG_NAMESPACE,
    HTML_NAMESPACE
  ], stringToString);
  const DEFAULT_MATHML_TEXT_INTEGRATION_POINTS = freeze(addToSet({}, [
    "mi",
    "mo",
    "mn",
    "ms",
    "mtext"
  ]));
  let MATHML_TEXT_INTEGRATION_POINTS = null;
  const DEFAULT_HTML_INTEGRATION_POINTS = freeze(addToSet({}, ["annotation-xml"]));
  let HTML_INTEGRATION_POINTS = null;
  const DEFAULT_CUSTOM_ELEMENT_HANDLING = freeze(create(null));
  const COMMON_SVG_AND_HTML_ELEMENTS = addToSet({}, [
    "title",
    "style",
    "font",
    "a",
    "script"
  ]);
  let PARSER_MEDIA_TYPE = null;
  const SUPPORTED_PARSER_MEDIA_TYPES = ["application/xhtml+xml", "text/html"];
  const DEFAULT_PARSER_MEDIA_TYPE = "text/html";
  let transformCaseFunc = null;
  let CONFIG = null;
  let ACTIVE_CONFIG = null;
  const formElement = document2.createElement("form");
  const isRegexOrFunction = function isRegexOrFunction2(testValue) {
    return testValue instanceof RegExp || testValue instanceof Function;
  };
  const _parseConfig = function _parseConfig2() {
    let cfg = arguments.length > 0 && arguments[0] !== void 0 ? arguments[0] : {};
    if (!cfg || typeof cfg !== "object") cfg = {};
    cfg = clone(cfg);
    PARSER_MEDIA_TYPE = SUPPORTED_PARSER_MEDIA_TYPES.indexOf(cfg.PARSER_MEDIA_TYPE) === -1 ? DEFAULT_PARSER_MEDIA_TYPE : cfg.PARSER_MEDIA_TYPE;
    transformCaseFunc = PARSER_MEDIA_TYPE === "application/xhtml+xml" ? stringToString : stringToLowerCase;
    ALLOWED_TAGS2 = _resolveSetOption(cfg, "ALLOWED_TAGS", DEFAULT_ALLOWED_TAGS, { transform: transformCaseFunc });
    ALLOWED_ATTR = _resolveSetOption(cfg, "ALLOWED_ATTR", DEFAULT_ALLOWED_ATTR, { transform: transformCaseFunc });
    ALLOWED_NAMESPACES = _resolveSetOption(cfg, "ALLOWED_NAMESPACES", DEFAULT_ALLOWED_NAMESPACES, { transform: stringToString });
    URI_SAFE_ATTRIBUTES = _resolveSetOption(cfg, "ADD_URI_SAFE_ATTR", DEFAULT_URI_SAFE_ATTRIBUTES, {
      transform: transformCaseFunc,
      base: DEFAULT_URI_SAFE_ATTRIBUTES
    });
    DATA_URI_TAGS = _resolveSetOption(cfg, "ADD_DATA_URI_TAGS", DEFAULT_DATA_URI_TAGS, {
      transform: transformCaseFunc,
      base: DEFAULT_DATA_URI_TAGS
    });
    FORBID_CONTENTS = _resolveSetOption(cfg, "FORBID_CONTENTS", DEFAULT_FORBID_CONTENTS, { transform: transformCaseFunc });
    FORBID_TAGS = _resolveSetOption(cfg, "FORBID_TAGS", create(null), { transform: transformCaseFunc });
    FORBID_ATTR = _resolveSetOption(cfg, "FORBID_ATTR", create(null), { transform: transformCaseFunc });
    USE_PROFILES = objectHasOwnProperty(cfg, "USE_PROFILES") ? cfg.USE_PROFILES && typeof cfg.USE_PROFILES === "object" ? clone(cfg.USE_PROFILES) : cfg.USE_PROFILES : false;
    ALLOW_ARIA_ATTR = cfg.ALLOW_ARIA_ATTR !== false;
    ALLOW_DATA_ATTR = cfg.ALLOW_DATA_ATTR !== false;
    ALLOW_UNKNOWN_PROTOCOLS = cfg.ALLOW_UNKNOWN_PROTOCOLS || false;
    ALLOW_SELF_CLOSE_IN_ATTR = cfg.ALLOW_SELF_CLOSE_IN_ATTR !== false;
    SAFE_FOR_TEMPLATES = cfg.SAFE_FOR_TEMPLATES || false;
    SAFE_FOR_XML = cfg.SAFE_FOR_XML !== false;
    WHOLE_DOCUMENT = cfg.WHOLE_DOCUMENT || false;
    RETURN_DOM = cfg.RETURN_DOM || false;
    RETURN_DOM_FRAGMENT = cfg.RETURN_DOM_FRAGMENT || false;
    RETURN_TRUSTED_TYPE = cfg.RETURN_TRUSTED_TYPE || false;
    FORCE_BODY = cfg.FORCE_BODY || false;
    SANITIZE_DOM = cfg.SANITIZE_DOM !== false;
    SANITIZE_NAMED_PROPS = cfg.SANITIZE_NAMED_PROPS || false;
    KEEP_CONTENT = cfg.KEEP_CONTENT !== false;
    IN_PLACE = cfg.IN_PLACE || false;
    IS_ALLOWED_URI$1 = isRegex(cfg.ALLOWED_URI_REGEXP) ? cfg.ALLOWED_URI_REGEXP : IS_ALLOWED_URI;
    NAMESPACE = typeof cfg.NAMESPACE === "string" ? cfg.NAMESPACE : HTML_NAMESPACE;
    MATHML_TEXT_INTEGRATION_POINTS = _resolveObjectOption(cfg, "MATHML_TEXT_INTEGRATION_POINTS", DEFAULT_MATHML_TEXT_INTEGRATION_POINTS);
    HTML_INTEGRATION_POINTS = _resolveObjectOption(cfg, "HTML_INTEGRATION_POINTS", DEFAULT_HTML_INTEGRATION_POINTS);
    const customElementHandling = _resolveObjectOption(cfg, "CUSTOM_ELEMENT_HANDLING", DEFAULT_CUSTOM_ELEMENT_HANDLING);
    CUSTOM_ELEMENT_HANDLING = create(null);
    if (objectHasOwnProperty(customElementHandling, "tagNameCheck") && isRegexOrFunction(customElementHandling.tagNameCheck)) CUSTOM_ELEMENT_HANDLING.tagNameCheck = customElementHandling.tagNameCheck;
    if (objectHasOwnProperty(customElementHandling, "attributeNameCheck") && isRegexOrFunction(customElementHandling.attributeNameCheck)) CUSTOM_ELEMENT_HANDLING.attributeNameCheck = customElementHandling.attributeNameCheck;
    if (objectHasOwnProperty(customElementHandling, "allowCustomizedBuiltInElements") && typeof customElementHandling.allowCustomizedBuiltInElements === "boolean") CUSTOM_ELEMENT_HANDLING.allowCustomizedBuiltInElements = customElementHandling.allowCustomizedBuiltInElements;
    seal(CUSTOM_ELEMENT_HANDLING);
    if (SAFE_FOR_TEMPLATES) ALLOW_DATA_ATTR = false;
    if (RETURN_DOM_FRAGMENT) RETURN_DOM = true;
    if (USE_PROFILES) {
      if ((objectHasOwnProperty(cfg, "ALLOWED_TAGS") || objectHasOwnProperty(cfg, "ALLOWED_ATTR")) && typeof console !== "undefined" && typeof console.warn === "function") console.warn("DOMPurify: USE_PROFILES overrides ALLOWED_TAGS and ALLOWED_ATTR. Do not use these options together.");
      ALLOWED_TAGS2 = addToSet({}, text);
      ALLOWED_ATTR = create(null);
      if (USE_PROFILES.html === true) {
        addToSet(ALLOWED_TAGS2, html$1);
        addToSet(ALLOWED_ATTR, html);
      }
      if (USE_PROFILES.svg === true) {
        addToSet(ALLOWED_TAGS2, svg$1);
        addToSet(ALLOWED_ATTR, svg);
        addToSet(ALLOWED_ATTR, xml);
      }
      if (USE_PROFILES.svgFilters === true) {
        addToSet(ALLOWED_TAGS2, svgFilters);
        addToSet(ALLOWED_ATTR, svg);
        addToSet(ALLOWED_ATTR, xml);
      }
      if (USE_PROFILES.mathMl === true) {
        addToSet(ALLOWED_TAGS2, mathMl$1);
        addToSet(ALLOWED_ATTR, mathMl);
        addToSet(ALLOWED_ATTR, xml);
      }
    }
    extraTagCheck = null;
    extraAttrCheck = null;
    if (objectHasOwnProperty(cfg, "ADD_TAGS")) {
      if (typeof cfg.ADD_TAGS === "function") extraTagCheck = cfg.ADD_TAGS;
      else if (arrayIsArray(cfg.ADD_TAGS)) {
        if (ALLOWED_TAGS2 === DEFAULT_ALLOWED_TAGS) ALLOWED_TAGS2 = cloneSet(ALLOWED_TAGS2);
        addToSet(ALLOWED_TAGS2, cfg.ADD_TAGS, transformCaseFunc);
      }
    }
    if (objectHasOwnProperty(cfg, "ADD_ATTR")) {
      if (typeof cfg.ADD_ATTR === "function") extraAttrCheck = cfg.ADD_ATTR;
      else if (arrayIsArray(cfg.ADD_ATTR)) {
        if (ALLOWED_ATTR === DEFAULT_ALLOWED_ATTR) ALLOWED_ATTR = cloneSet(ALLOWED_ATTR);
        addToSet(ALLOWED_ATTR, cfg.ADD_ATTR, transformCaseFunc);
      }
    }
    if (objectHasOwnProperty(cfg, "ADD_FORBID_CONTENTS") && arrayIsArray(cfg.ADD_FORBID_CONTENTS)) {
      if (FORBID_CONTENTS === DEFAULT_FORBID_CONTENTS) FORBID_CONTENTS = cloneSet(FORBID_CONTENTS);
      addToSet(FORBID_CONTENTS, cfg.ADD_FORBID_CONTENTS, transformCaseFunc);
    }
    if (KEEP_CONTENT) ALLOWED_TAGS2["#text"] = true;
    if (WHOLE_DOCUMENT) addToSet(ALLOWED_TAGS2, [
      "html",
      "head",
      "body"
    ]);
    if (ALLOWED_TAGS2.table) {
      ALLOWED_TAGS2.tbody = true;
      delete FORBID_TAGS.tbody;
    }
    if (cfg.TRUSTED_TYPES_POLICY) {
      if (typeof cfg.TRUSTED_TYPES_POLICY.createHTML !== "function") throw typeErrorCreate('TRUSTED_TYPES_POLICY configuration option must provide a "createHTML" hook.');
      if (typeof cfg.TRUSTED_TYPES_POLICY.createScriptURL !== "function") throw typeErrorCreate('TRUSTED_TYPES_POLICY configuration option must provide a "createScriptURL" hook.');
      const previousTrustedTypesPolicy = trustedTypesPolicy;
      trustedTypesPolicy = cfg.TRUSTED_TYPES_POLICY;
      try {
        emptyHTML = _createTrustedHTML("");
      } catch (error) {
        trustedTypesPolicy = previousTrustedTypesPolicy;
        throw error;
      }
    } else if (cfg.TRUSTED_TYPES_POLICY === null) {
      trustedTypesPolicy = void 0;
      emptyHTML = "";
    } else {
      if (trustedTypesPolicy === void 0) trustedTypesPolicy = _getDefaultTrustedTypesPolicy();
      if (trustedTypesPolicy && typeof emptyHTML === "string") emptyHTML = _createTrustedHTML("");
    }
    CONFIG = freeze(cfg);
  };
  const ALL_SVG_TAGS = addToSet({}, [
    ...svg$1,
    ...svgFilters,
    ...svgDisallowed
  ]);
  const ALL_MATHML_TAGS = addToSet({}, [...mathMl$1, ...mathMlDisallowed]);
  const _checkSvgNamespace = function _checkSvgNamespace2(tagName, parentNamespace, parentTagName) {
    if (parentNamespace === HTML_NAMESPACE) return tagName === "svg";
    if (parentNamespace === MATHML_NAMESPACE) return tagName === "svg" && (parentTagName === "annotation-xml" || MATHML_TEXT_INTEGRATION_POINTS[parentTagName]);
    return Boolean(ALL_SVG_TAGS[tagName]);
  };
  const _checkMathMlNamespace = function _checkMathMlNamespace2(tagName, parentNamespace, parentTagName) {
    if (parentNamespace === HTML_NAMESPACE) return tagName === "math";
    if (parentNamespace === SVG_NAMESPACE) return tagName === "math" && HTML_INTEGRATION_POINTS[parentTagName];
    return Boolean(ALL_MATHML_TAGS[tagName]);
  };
  const _checkHtmlNamespace = function _checkHtmlNamespace2(tagName, parentNamespace, parentTagName) {
    if (parentNamespace === SVG_NAMESPACE && !HTML_INTEGRATION_POINTS[parentTagName]) return false;
    if (parentNamespace === MATHML_NAMESPACE && !MATHML_TEXT_INTEGRATION_POINTS[parentTagName]) return false;
    return !ALL_MATHML_TAGS[tagName] && (COMMON_SVG_AND_HTML_ELEMENTS[tagName] || !ALL_SVG_TAGS[tagName]);
  };
  const _checkValidNamespace = function _checkValidNamespace2(element) {
    const elementNamespace = _readNamespaceURI(element);
    const tagName = stringToLowerCase(_readNodeName(element));
    const parentNode = getParentNode(element);
    let parentNamespace = NAMESPACE;
    let parentTagName = "template";
    if (parentNode && _readNodeType(parentNode) === NODE_TYPE.element) {
      parentNamespace = _readNamespaceURI(parentNode);
      parentTagName = stringToLowerCase(_readNodeName(parentNode));
    }
    if (!ALLOWED_NAMESPACES[elementNamespace]) return false;
    if (elementNamespace === SVG_NAMESPACE) return _checkSvgNamespace(tagName, parentNamespace, parentTagName);
    if (elementNamespace === MATHML_NAMESPACE) return _checkMathMlNamespace(tagName, parentNamespace, parentTagName);
    if (elementNamespace === HTML_NAMESPACE) return _checkHtmlNamespace(tagName, parentNamespace, parentTagName);
    return PARSER_MEDIA_TYPE === "application/xhtml+xml";
  };
  const _forceRemove = function _forceRemove2(node) {
    arrayPush(DOMPurify.removed, { element: node });
    inPlaceTree.unmarkVisited(node);
    const parentNode = node ? getParentNode(node) : null;
    if (!parentNode) throw typeErrorCreate("a node selected for removal could not be detached from its tree and cannot be safely returned; refusing to sanitize in place");
    removeChild(parentNode, node);
  };
  const _stripAttributeNode = function _stripAttributeNode2(element, attribute, name) {
    try {
      removeAttributeNode(element, attribute);
    } catch (_) {
      try {
        element.removeAttribute(name);
      } catch (_2) {
      }
    }
  };
  const _removeAttribute = function _removeAttribute2(name, element, attr) {
    if (!attr) try {
      attr = element.getAttributeNode(name);
    } catch (_) {
      attr = null;
    }
    arrayPush(DOMPurify.removed, {
      attribute: attr || null,
      from: element
    });
    if (attr) _stripAttributeNode(element, attr, name);
    else try {
      element.removeAttribute(name);
    } catch (_) {
    }
    if (name === "is") {
      if (RETURN_DOM || RETURN_DOM_FRAGMENT) try {
        _forceRemove(element);
      } catch (_) {
      }
      else try {
        element.setAttribute(name, "");
      } catch (_) {
      }
    }
  };
  const _isPatchLinkageAttribute = function _isPatchLinkageAttribute2(lcName, lcTag) {
    if (!SAFE_FOR_XML) return false;
    if (lcName === "patchsrc") return true;
    return lcName === "for" && lcTag !== "label" && lcTag !== "output";
  };
  const inPlaceTree = createInPlaceSanitizer({
    getAttributes,
    getChildNodes,
    getParentNode,
    getShadowRoot,
    removeChild,
    MutationObserver,
    readNodeType: _readNodeType,
    readNodeName: _readNodeName,
    isDocumentFragment: (value) => _isDocumentFragment(value),
    stripAttributeNode: _stripAttributeNode,
    isPatchLinkageAttribute: _isPatchLinkageAttribute,
    transformCase: (name) => transformCaseFunc(name),
    isAllowedAttribute: (name) => Boolean(ALLOWED_ATTR[transformCaseFunc(name)]),
    isSafeForXml: () => SAFE_FOR_XML,
    getRemoved: () => DOMPurify.removed,
    createNodeIterator: (root) => _createNodeIterator(root),
    sanitizeNode(node, root) {
      _sanitizeNode(node, root);
    },
    runShadowNodeHooks(node) {
      _executeHooks(hooks.uponSanitizeShadowNode, node, null);
    }
  });
  const _removeForceBodyMarker = function _removeForceBodyMarker2(body) {
    const marker = getChildNodes(body)[0];
    if (marker && stringToLowerCase(_readNodeName(marker)) === "remove") _forceRemove(marker);
  };
  const _initDocument = function _initDocument2(dirty) {
    let doc = null;
    let leadingWhitespace = null;
    if (FORCE_BODY) dirty = "<remove></remove>" + dirty;
    else {
      const matches = stringMatch(dirty, LEADING_WHITESPACE);
      leadingWhitespace = matches && matches[0];
    }
    if (PARSER_MEDIA_TYPE === "application/xhtml+xml" && NAMESPACE === HTML_NAMESPACE) dirty = '<html xmlns="http://www.w3.org/1999/xhtml"><head></head><body>' + dirty + "</body></html>";
    const dirtyPayload = trustedTypesPolicy ? _createTrustedHTML(dirty) : dirty;
    if (NAMESPACE === HTML_NAMESPACE) try {
      doc = new DOMParser().parseFromString(dirtyPayload, PARSER_MEDIA_TYPE);
    } catch (_) {
    }
    if (!doc || !doc.documentElement) {
      doc = implementation.createDocument(NAMESPACE, "template", null);
      try {
        doc.documentElement.innerHTML = dirtyPayload;
      } catch (_) {
      }
    }
    const body = doc.body || doc.documentElement;
    if (FORCE_BODY) _removeForceBodyMarker(body);
    if (dirty && leadingWhitespace) body.insertBefore(document2.createTextNode(leadingWhitespace), body.childNodes[0] || null);
    if (NAMESPACE === HTML_NAMESPACE) return getElementsByTagName.call(doc, WHOLE_DOCUMENT ? "html" : "body")[0];
    return WHOLE_DOCUMENT ? doc.documentElement : body;
  };
  const _createNodeIterator = function _createNodeIterator2(root) {
    let characterDataOnly = arguments.length > 1 && arguments[1] !== void 0 ? arguments[1] : false;
    const doc = getOwnerDocument ? getOwnerDocument(root) : root.ownerDocument;
    return createNodeIterator.call(doc || root, root, (characterDataOnly ? 0 : NodeFilter.SHOW_ELEMENT) | NodeFilter.SHOW_COMMENT | NodeFilter.SHOW_TEXT | NodeFilter.SHOW_PROCESSING_INSTRUCTION | NodeFilter.SHOW_CDATA_SECTION, null);
  };
  const _stripTemplateExpressions = function _stripTemplateExpressions2(value) {
    value = stringReplace(value, MUSTACHE_EXPR$1, " ");
    value = stringReplace(value, ERB_EXPR$1, " ");
    value = stringReplace(value, TMPLIT_EXPR$1, " ");
    return value;
  };
  const _scrubTemplateExpressions2 = function _scrubTemplateExpressions(node) {
    var _node$querySelectorAl;
    _scrubOwnCharacterData(node);
    const templates = (_node$querySelectorAl = node.querySelectorAll) === null || _node$querySelectorAl === void 0 ? void 0 : _node$querySelectorAl.call(node, "template");
    if (templates) arrayForEach(templates, (tmpl) => {
      if (_isDocumentFragment(tmpl.content)) _scrubTemplateExpressions2(tmpl.content);
    });
  };
  const TABLE_STRUCTURE = "table,tbody,thead,tfoot,tr,colgroup";
  const TABLE_REORDERING_PARTS = "caption caption,caption col,caption colgroup,caption tbody,caption td,caption tfoot,caption th,caption thead,caption tr,td caption,td col,td colgroup,td tbody,td td,td tfoot,td th,td thead,td tr,th caption,th col,th colgroup,th tbody,th td,th tfoot,th th,th thead,th tr";
  const TABLE_CONTENT = addToSet({}, [
    "caption",
    "colgroup",
    "col",
    "thead",
    "tbody",
    "tfoot",
    "tr",
    "td",
    "th",
    "style",
    "script",
    "template"
  ]);
  const _fosterTableContent = function _fosterTableContent2(root) {
    var _root$querySelectorAl;
    if (PARSER_MEDIA_TYPE === "application/xhtml+xml") return;
    const structures = (_root$querySelectorAl = root.querySelectorAll) === null || _root$querySelectorAl === void 0 ? void 0 : _root$querySelectorAl.call(root, TABLE_STRUCTURE);
    if (!structures || structures.length === 0) return;
    arrayForEach(structures, (structure) => {
      arrayForEach(arraySlice(getChildNodes(structure)), (child) => {
        const nodeType = _readNodeType(child);
        if (!(nodeType === NODE_TYPE.text ? regExpTest(NON_WHITESPACE, child.data) : nodeType === NODE_TYPE.element && !TABLE_CONTENT[stringToLowerCase(_readNodeName(child))])) return;
        let table = structure;
        while (table && stringToLowerCase(_readNodeName(table)) !== "table") table = table === root ? null : getParentNode(table);
        const tableParent = table && table !== root ? getParentNode(table) : null;
        if (tableParent) try {
          tableParent.insertBefore(child, table);
        } catch (_) {
        }
      });
    });
  };
  const _tablePartReorders = function _tablePartReorders2(root) {
    var _root$querySelectorAl2;
    if (PARSER_MEDIA_TYPE === "application/xhtml+xml") return false;
    const parts = (_root$querySelectorAl2 = root.querySelectorAll) === null || _root$querySelectorAl2 === void 0 ? void 0 : _root$querySelectorAl2.call(root, TABLE_REORDERING_PARTS);
    if (!parts || parts.length === 0) return false;
    let reorders = false;
    arrayForEach(parts, (part) => {
      if (reorders) return;
      const parent = getParentNode(part);
      const nearest = parent && _readNodeType(parent) === NODE_TYPE.element ? closest(parent, "table,caption,td,th") : null;
      if (nearest && stringToLowerCase(_readNodeName(nearest)) !== "table") reorders = true;
    });
    return reorders;
  };
  const MARKER_TAIL_CHARS = "{}%$<";
  const MARKER_HEAD_CHARS = "{}%>";
  const _mayFormMarker = function _mayFormMarker2(trailing, leading) {
    return stringIndexOf(trailing, "{") !== -1 && stringIndexOf(leading, "{") !== -1 || stringIndexOf(trailing, "}") !== -1 && stringIndexOf(leading, "}") !== -1 || stringIndexOf(trailing, "$") !== -1 && stringIndexOf(leading, "{") !== -1 || stringIndexOf(trailing, "<") !== -1 && stringIndexOf(leading, "%") !== -1 || stringIndexOf(trailing, "%") !== -1 && stringIndexOf(leading, ">") !== -1;
  };
  const _scrubOwnCharacterData = function _scrubOwnCharacterData2(node) {
    _fosterTableContent(node);
    node.normalize();
    const walker = _createNodeIterator(node, true);
    let previousText = null;
    const trailingHalfNodes = [];
    let trailingChars = "";
    let leadingChars = "";
    let currentNode = walker.nextNode();
    while (currentNode) {
      let data = currentNode.data;
      if (regExpTest(NUL, data)) {
        data = stringReplace(data, NUL, "");
        currentNode.data = data;
      }
      if (regExpTest(TMPL_MARKER, data)) {
        data = _stripTemplateExpressions(data);
        currentNode.data = data;
      }
      if (data && _readNodeType(currentNode) === NODE_TYPE.text) {
        const first = data[0];
        const last = data.slice(-1);
        if (stringIndexOf(MARKER_TAIL_CHARS, last) !== -1) {
          trailingChars += last;
          arrayPush(trailingHalfNodes, currentNode);
        }
        if (stringIndexOf(MARKER_HEAD_CHARS, first) !== -1) leadingChars += first;
        if (previousText) {
          const tail = previousText.data;
          const boundary = tail[tail.length - 1] + data[0];
          if (regExpTest(TMPL_MARKER, boundary)) previousText.data = _stripTemplateExpressions(tail + data[0]);
        }
        previousText = currentNode;
      }
      currentNode = walker.nextNode();
    }
    if (_mayFormMarker(trailingChars, leadingChars) && _tablePartReorders(node)) arrayForEach(trailingHalfNodes, (textNode) => {
      textNode.data = stringReplace(textNode.data, TMPL_MARKER_TRAILING, "");
    });
  };
  const _isClobbered = function _isClobbered2(element) {
    const realTagName = getNodeName ? getNodeName(element) : null;
    if (typeof realTagName !== "string") return false;
    if (transformCaseFunc(realTagName) !== "form") return false;
    return typeof element.nodeName !== "string" || typeof element.textContent !== "string" || typeof element.removeChild !== "function" || element.attributes !== getAttributes(element) || typeof element.removeAttribute !== "function" || typeof element.removeAttributeNode !== "function" || typeof element.getAttributeNode !== "function" || typeof element.setAttribute !== "function" || typeof element.namespaceURI !== "string" || typeof element.insertBefore !== "function" || typeof element.hasChildNodes !== "function" || element.nodeType !== getNodeType(element) || element.childNodes !== getChildNodes(element);
  };
  const _nodeTypeOf = function _nodeTypeOf2(value) {
    if (!getNodeType || typeof value !== "object" || value === null) return null;
    try {
      const nodeType = getNodeType(value);
      return typeof nodeType === "number" ? nodeType : null;
    } catch (_) {
      return null;
    }
  };
  const _isDocumentFragment = function _isDocumentFragment2(value) {
    return _nodeTypeOf(value) === NODE_TYPE.documentFragment;
  };
  const _isNode = function _isNode2(value) {
    return _nodeTypeOf(value) !== null;
  };
  function _executeHooks(hooks2, currentNode, data) {
    if (hooks2.length === 0) return;
    arrayForEach(hooks2, (hook) => {
      hook.call(DOMPurify, currentNode, data, CONFIG);
    });
  }
  const _isMalformedElement = function _isMalformedElement2(currentNode, tagName) {
    const isVoid = Boolean(VOID_ELEMENTS[tagName]);
    const literal = Boolean(LITERAL_TEXT_ELEMENTS[tagName]);
    if (!isVoid && !literal && !ESCAPABLE_TEXT_ELEMENTS[tagName]) return false;
    if (_readNamespaceURI(currentNode) !== HTML_NAMESPACE) return false;
    if (isVoid) return currentNode.hasChildNodes();
    if (_isNode(currentNode.firstElementChild)) return true;
    return literal && typeof currentNode.textContent === "string" && regExpTest(ELEMENT_MARKUP_PROBE, currentNode.textContent);
  };
  const _isUnsafeNode = function _isUnsafeNode2(currentNode, tagName, nodeType, root) {
    if (SAFE_FOR_XML && nodeType === NODE_TYPE.element && !(tagName === "body" && getParentNode(currentNode) === root) && currentNode.hasChildNodes() && !_isNode(currentNode.firstElementChild) && regExpTest(ELEMENT_MARKUP_PROBE, currentNode.textContent) && regExpTest(ELEMENT_MARKUP_PROBE, currentNode.innerHTML)) return true;
    if (SAFE_FOR_XML && nodeType === NODE_TYPE.element && _isMalformedElement(currentNode, tagName)) return true;
    if (nodeType === NODE_TYPE.processingInstruction) return true;
    if (SAFE_FOR_XML && nodeType === NODE_TYPE.comment && regExpTest(COMMENT_UNSAFE, currentNode.data)) return true;
    return false;
  };
  const _matchesNameCheck = function _matchesNameCheck2(check, name) {
    if (check instanceof RegExp) return regExpTest(check, name);
    if (check instanceof Function) {
      for (var _len = arguments.length, args = new Array(_len > 2 ? _len - 2 : 0), _key = 2; _key < _len; _key++) args[_key - 2] = arguments[_key];
      return Boolean(check(name, ...args));
    }
    return false;
  };
  const _sanitizeDisallowedNode = function _sanitizeDisallowedNode2(currentNode, tagName, root) {
    if (!FORBID_TAGS[tagName] && _isBasicCustomElement(tagName) && _matchesNameCheck(CUSTOM_ELEMENT_HANDLING.tagNameCheck, tagName)) return false;
    if (KEEP_CONTENT && !FORBID_CONTENTS[tagName] && !FORBID_CONTENTS[stringToLowerCase(tagName)]) {
      const parentNode = getParentNode(currentNode);
      const childNodes = getChildNodes(currentNode);
      if (childNodes && parentNode && currentNode !== root) {
        const childCount = childNodes.length;
        for (let i = childCount - 1; i >= 0; --i) parentNode.insertBefore(childNodes[i], getNextSibling(currentNode));
      }
    }
    _forceRemove(currentNode);
    return true;
  };
  const _forkSharedAllowlist = function _forkSharedAllowlist2(hookList, set, defaultSet, setConfigSet) {
    if (hookList.length === 0) return set;
    return set === defaultSet || set === setConfigSet ? cloneSet(set) : set;
  };
  const _handleHookDetachedNode = function _handleHookDetachedNode2(currentNode, root) {
    if (currentNode === root || getParentNode(currentNode) !== null) return false;
    if (IN_PLACE) inPlaceTree.neutralizeSubtree(currentNode);
    inPlaceTree.unmarkVisited(currentNode);
    return true;
  };
  const _sanitizeElements = function _sanitizeElements2(currentNode, root) {
    inPlaceTree.markVisited(currentNode);
    _executeHooks(hooks.beforeSanitizeElements, currentNode, null);
    if (_handleHookDetachedNode(currentNode, root)) return true;
    if (_isClobbered(currentNode)) {
      _forceRemove(currentNode);
      return true;
    }
    const tagName = transformCaseFunc(_readNodeName(currentNode));
    const nodeType = _readNodeType(currentNode);
    ALLOWED_TAGS2 = _forkSharedAllowlist(hooks.uponSanitizeElement, ALLOWED_TAGS2, DEFAULT_ALLOWED_TAGS, SET_CONFIG_ALLOWED_TAGS);
    _executeHooks(hooks.uponSanitizeElement, currentNode, {
      tagName,
      allowedTags: ALLOWED_TAGS2
    });
    if (_handleHookDetachedNode(currentNode, root)) return true;
    if (_isUnsafeNode(currentNode, tagName, nodeType, root)) {
      _forceRemove(currentNode);
      return true;
    }
    if ((FORBID_TAGS[tagName] || !ALLOWED_TAGS2[tagName] && !(extraTagCheck && extraTagCheck(tagName))) && _sanitizeDisallowedNode(currentNode, tagName, root)) return true;
    if (nodeType === NODE_TYPE.element && !_checkValidNamespace(currentNode)) {
      _forceRemove(currentNode);
      return true;
    }
    if ((tagName === "noscript" || tagName === "noembed" || tagName === "noframes") && regExpTest(FALLBACK_TAG_CLOSE, currentNode.innerHTML)) {
      _forceRemove(currentNode);
      return true;
    }
    if (SAFE_FOR_TEMPLATES && nodeType === NODE_TYPE.text) {
      const text2 = currentNode.textContent;
      const content = _stripTemplateExpressions(text2);
      if (text2 !== content) {
        arrayPush(DOMPurify.removed, { element: currentNode.cloneNode() });
        currentNode.textContent = content;
      }
    }
    _executeHooks(hooks.afterSanitizeElements, currentNode, null);
    return _handleHookDetachedNode(currentNode, root);
  };
  const _isValidAttribute = function _isValidAttribute2(lcTag, lcName, value) {
    if (FORBID_ATTR[lcName]) return false;
    if (_isPatchLinkageAttribute(lcName, lcTag)) return false;
    if (SANITIZE_DOM && (lcName === "id" || lcName === "name") && (value in document2 || value in formElement)) return false;
    if (ALLOW_DATA_ATTR && regExpTest(DATA_ATTR$1, lcName)) return true;
    if (ALLOW_ARIA_ATTR && regExpTest(ARIA_ATTR$1, lcName)) return true;
    if (!(ALLOWED_ATTR[lcName] || extraAttrCheck && extraAttrCheck(lcName, lcTag))) return _isBasicCustomElement(lcTag) && _matchesNameCheck(CUSTOM_ELEMENT_HANDLING.tagNameCheck, lcTag) && _matchesNameCheck(CUSTOM_ELEMENT_HANDLING.attributeNameCheck, lcName, lcTag) || lcName === "is" && CUSTOM_ELEMENT_HANDLING.allowCustomizedBuiltInElements && _matchesNameCheck(CUSTOM_ELEMENT_HANDLING.tagNameCheck, value);
    if (URI_SAFE_ATTRIBUTES[lcName]) return true;
    const compactValue = stringReplace(value, ATTR_WHITESPACE$1, "");
    if (regExpTest(IS_ALLOWED_URI$1, compactValue)) return true;
    if ((lcName === "src" || lcName === "xlink:href" || lcName === "href") && lcTag !== "script" && stringIndexOf(value, "data:") === 0 && DATA_URI_TAGS[lcTag]) return true;
    if (ALLOW_UNKNOWN_PROTOCOLS && !regExpTest(IS_SCRIPT_OR_DATA$1, compactValue)) return true;
    return !value;
  };
  const RESERVED_CUSTOM_ELEMENT_NAMES = addToSet({}, [
    "annotation-xml",
    "color-profile",
    "font-face",
    "font-face-format",
    "font-face-name",
    "font-face-src",
    "font-face-uri",
    "missing-glyph"
  ]);
  const _isBasicCustomElement = function _isBasicCustomElement2(tagName) {
    return !RESERVED_CUSTOM_ELEMENT_NAMES[stringToLowerCase(tagName)] && regExpTest(CUSTOM_ELEMENT$1, tagName);
  };
  const _applyTrustedTypesToAttribute = function _applyTrustedTypesToAttribute2(lcTag, lcName, namespaceURI, value) {
    if (trustedTypesPolicy && typeof trustedTypes === "object" && typeof trustedTypes.getAttributeType === "function" && !namespaceURI) switch (trustedTypes.getAttributeType(lcTag, lcName)) {
      case "TrustedHTML":
        return _createTrustedHTML(value);
      case "TrustedScriptURL":
        return _createTrustedScriptURL(value);
    }
    return value;
  };
  const _setAttributeValue = function _setAttributeValue2(currentNode, name, namespaceURI, value) {
    try {
      if (namespaceURI) currentNode.setAttributeNS(namespaceURI, name, value);
      else currentNode.setAttribute(name, value);
      if (_isClobbered(currentNode)) {
        _forceRemove(currentNode);
        return false;
      }
      return true;
    } catch (_) {
      _removeAttribute(name, currentNode);
      return false;
    }
  };
  const _isUnsafeAttributeValue = function _isUnsafeAttributeValue2(name, value) {
    if (SAFE_FOR_XML && regExpTest(ATTR_VALUE_BREAKOUT, value)) return true;
    return stringToLowerCase(name) === "attributename" && stringIndexOf(value, "href") !== -1;
  };
  const _sanitizeAttributes = function _sanitizeAttributes2(currentNode, root) {
    _executeHooks(hooks.beforeSanitizeAttributes, currentNode, null);
    if (_handleHookDetachedNode(currentNode, root)) return;
    const attributes = _readAttributes(currentNode);
    if (!attributes || _isClobbered(currentNode)) return;
    ALLOWED_ATTR = _forkSharedAllowlist(hooks.uponSanitizeAttribute, ALLOWED_ATTR, DEFAULT_ALLOWED_ATTR, SET_CONFIG_ALLOWED_ATTR);
    const hookEvent = {
      attrName: "",
      attrValue: "",
      keepAttr: true,
      allowedAttributes: ALLOWED_ATTR,
      forceKeepAttr: void 0
    };
    let l = attributes.length;
    const lcTag = transformCaseFunc(_readNodeName(currentNode));
    while (l--) {
      const attr = attributes[l];
      if (!attr) continue;
      const name = attr.name, namespaceURI = attr.namespaceURI, attrValue = attr.value;
      const lcName = transformCaseFunc(name);
      const initValue = attrValue;
      let value = name === "value" ? initValue : stringTrim(initValue);
      let recreatedNamedProp = false;
      hookEvent.attrName = lcName;
      hookEvent.attrValue = value;
      hookEvent.keepAttr = true;
      hookEvent.forceKeepAttr = void 0;
      _executeHooks(hooks.uponSanitizeAttribute, currentNode, hookEvent);
      value = hookEvent.attrValue;
      if (SANITIZE_NAMED_PROPS && (lcName === "id" || lcName === "name") && stringIndexOf(value, SANITIZE_NAMED_PROPS_PREFIX) !== 0) {
        _removeAttribute(name, currentNode, attr);
        value = SANITIZE_NAMED_PROPS_PREFIX + value;
        recreatedNamedProp = true;
      }
      if (_isUnsafeAttributeValue(name, value)) {
        _removeAttribute(name, currentNode, attr);
        continue;
      }
      if (hookEvent.forceKeepAttr) continue;
      if (!hookEvent.keepAttr) {
        _removeAttribute(name, currentNode, attr);
        continue;
      }
      if (!ALLOW_SELF_CLOSE_IN_ATTR && regExpTest(SELF_CLOSING_TAG, value)) {
        _removeAttribute(name, currentNode, attr);
        continue;
      }
      if (SAFE_FOR_TEMPLATES) value = _stripTemplateExpressions(value);
      if (!_isValidAttribute(lcTag, lcName, value)) {
        _removeAttribute(name, currentNode, attr);
        continue;
      }
      value = _applyTrustedTypesToAttribute(lcTag, lcName, namespaceURI, value);
      if (value !== initValue) {
        if (_setAttributeValue(currentNode, name, namespaceURI, value) && recreatedNamedProp) arrayPop(DOMPurify.removed);
      }
    }
    _executeHooks(hooks.afterSanitizeAttributes, currentNode, null);
    _handleHookDetachedNode(currentNode, root);
  };
  const _sanitizeNode = function _sanitizeNode2(node, root) {
    _sanitizeElements(node, root);
    _sanitizeAttributes(node, root);
    if (_isDocumentFragment(node.content)) _sanitizeShadowDOM2(node.content);
  };
  const _sanitizeMirrorCopies = function _sanitizeMirrorCopies2(root) {
    var _root$querySelectorAl3;
    if (!ALLOWED_TAGS2.selectedcontent && !extraTagCheck) return;
    const mirrors = (_root$querySelectorAl3 = root.querySelectorAll) === null || _root$querySelectorAl3 === void 0 ? void 0 : _root$querySelectorAl3.call(root, "selectedcontent");
    if (!mirrors || mirrors.length === 0) return;
    arrayForEach(arraySlice(mirrors), (mirror) => {
      const iterator = _createNodeIterator(mirror);
      let node = iterator.nextNode();
      while (node = iterator.nextNode()) _sanitizeNode(node, mirror);
    });
  };
  const _isSanitizedShadowRoot = function _isSanitizedShadowRoot2(shadowRoot) {
    return SANITIZED_SHADOW_ROOTS !== null && setHas(SANITIZED_SHADOW_ROOTS, shadowRoot);
  };
  const _sanitizeShadowDOM2 = function _sanitizeShadowDOM(fragment) {
    if (SANITIZED_SHADOW_ROOTS) setAdd(SANITIZED_SHADOW_ROOTS, fragment);
    let shadowNode = null;
    const shadowIterator = _createNodeIterator(fragment);
    _executeHooks(hooks.beforeSanitizeShadowDOM, fragment, null);
    while (shadowNode = shadowIterator.nextNode()) {
      _executeHooks(hooks.uponSanitizeShadowNode, shadowNode, null);
      _sanitizeNode(shadowNode, fragment);
      if (_readNodeType(shadowNode) === NODE_TYPE.element) {
        const innerSr = getShadowRoot(shadowNode);
        if (_isDocumentFragment(innerSr) && !_isSanitizedShadowRoot(innerSr)) {
          _sanitizeAttachedShadowRoots(innerSr);
          _sanitizeShadowDOM2(innerSr);
        }
      }
    }
    _sanitizeMirrorCopies(fragment);
    if (SAFE_FOR_TEMPLATES) _scrubOwnCharacterData(fragment);
    _executeHooks(hooks.afterSanitizeShadowDOM, fragment, null);
  };
  const _sanitizeAttachedShadowRoots = function _sanitizeAttachedShadowRoots2(root) {
    const stack = [{
      node: root,
      shadow: null
    }];
    while (stack.length > 0) {
      const item = stack.pop();
      if (item.shadow) {
        if (!_isSanitizedShadowRoot(item.shadow)) _sanitizeShadowDOM2(item.shadow);
        continue;
      }
      const node = item.node;
      const isElement = _readNodeType(node) === NODE_TYPE.element;
      const childNodes = getChildNodes(node);
      if (childNodes) for (let i = childNodes.length - 1; i >= 0; --i) stack.push({
        node: childNodes[i],
        shadow: null
      });
      if (isElement) {
        const rootName = getNodeName ? getNodeName(node) : null;
        if (typeof rootName === "string" && transformCaseFunc(rootName) === "template") {
          const content = node.content;
          if (_isDocumentFragment(content)) stack.push({
            node: content,
            shadow: null
          });
        }
      }
      if (isElement) {
        const sr = getShadowRoot(node);
        if (_isDocumentFragment(sr)) stack.push({
          node: null,
          shadow: sr
        }, {
          node: sr,
          shadow: null
        });
      }
    }
  };
  const _sanitize = function _sanitize2(dirty) {
    let cfg = arguments.length > 1 && arguments[1] !== void 0 ? arguments[1] : {};
    let body = null;
    let importedNode = null;
    let currentNode = null;
    let returnNode = null;
    if (!dirty) dirty = "";
    if (typeof dirty !== "string" && !_isNode(dirty)) {
      dirty = stringifyValue(dirty);
      if (typeof dirty !== "string") throw typeErrorCreate("dirty is not a string, aborting");
    }
    if (!DOMPurify.isSupported) return dirty;
    if (SET_CONFIG) {
      ALLOWED_TAGS2 = SET_CONFIG_ALLOWED_TAGS;
      ALLOWED_ATTR = SET_CONFIG_ALLOWED_ATTR;
    } else _parseConfig(cfg);
    ACTIVE_CONFIG = CONFIG;
    DOMPurify.removed = [];
    const inPlace = IN_PLACE && typeof dirty !== "string" && _isNode(dirty);
    let inPlaceNodes = [];
    const outerTracking = inPlaceTree.saveTracking();
    SANITIZED_SHADOW_ROOTS = _isNode(dirty) ? setCreate() : null;
    if (inPlace) {
      inPlaceTree.neutralizePatchLinkage(dirty);
      inPlaceNodes = inPlaceTree.collectLiveNodes(dirty);
      const nn = _readNodeName(dirty);
      if (typeof nn === "string") {
        const tagName = transformCaseFunc(nn);
        if (!ALLOWED_TAGS2[tagName] || FORBID_TAGS[tagName]) {
          inPlaceTree.failClosed(dirty, inPlaceNodes);
          throw typeErrorCreate("root node is forbidden and cannot be sanitized in-place");
        }
      }
      if (_isClobbered(dirty)) {
        inPlaceTree.failClosed(dirty, inPlaceNodes);
        throw typeErrorCreate("root node is clobbered and cannot be sanitized in-place");
      }
      inPlaceTree.startTracking();
    } else if (_isNode(dirty)) {
      body = _initDocument("<!---->");
      const scratchDocument = body.ownerDocument;
      importedNode = scratchDocument.importNode(dirty, true);
      const isHtmlElement = importedNode.nodeType === NODE_TYPE.element && _readNamespaceURI(importedNode) === HTML_NAMESPACE;
      if (isHtmlElement && scratchDocument.body && importedNode.nodeName === "BODY") {
        scratchDocument.documentElement.replaceChild(importedNode, scratchDocument.body);
        body = importedNode;
      } else if (isHtmlElement && importedNode.nodeName === "HTML") {
        scratchDocument.replaceChild(importedNode, scratchDocument.documentElement);
        body = importedNode;
      } else body.appendChild(importedNode);
      _sanitizeAttachedShadowRoots(body);
    } else {
      if (!RETURN_DOM && !SAFE_FOR_TEMPLATES && !WHOLE_DOCUMENT && dirty.indexOf("<") === -1) return _signOutput(dirty);
      body = _initDocument(dirty);
      if (!body) return RETURN_DOM ? null : RETURN_TRUSTED_TYPE ? emptyHTML : "";
    }
    const walkRoot = inPlace ? dirty : body;
    let mirrorObserver = null;
    try {
      if (inPlace) {
        mirrorObserver = inPlaceTree.observeMirrorTargets(inPlaceNodes);
        _sanitizeAttachedShadowRoots(dirty);
      }
      const nodeIterator = _createNodeIterator(walkRoot);
      while (currentNode = nodeIterator.nextNode()) _sanitizeNode(currentNode, walkRoot);
      if (inPlace) inPlaceTree.sanitizeUnvisitedNodes(dirty, inPlaceNodes);
      else _sanitizeMirrorCopies(body);
    } catch (error) {
      if (inPlace) inPlaceTree.failClosed(dirty, inPlaceNodes);
      throw error;
    } finally {
      if (mirrorObserver) inPlaceTree.neutralizeMirrorCopies(mirrorObserver);
      inPlaceTree.restoreTracking(outerTracking);
    }
    if (inPlace) {
      if (inPlaceTree.neutralizeDiscarded(dirty, inPlaceNodes)) throw typeErrorCreate("a node selected for removal could not be safely returned; refusing to sanitize in place");
      if (SAFE_FOR_TEMPLATES) _scrubTemplateExpressions2(dirty);
      return dirty;
    }
    if (RETURN_DOM) {
      if (SAFE_FOR_TEMPLATES) _scrubTemplateExpressions2(body);
      if (RETURN_DOM_FRAGMENT) {
        returnNode = createDocumentFragment.call(body.ownerDocument);
        while (body.firstChild) returnNode.appendChild(body.firstChild);
      } else returnNode = body;
      if (ALLOWED_ATTR.shadowroot || ALLOWED_ATTR.shadowrootmode) returnNode = importNode.call(originalDocument, returnNode, true);
      return returnNode;
    }
    if (SAFE_FOR_TEMPLATES) _scrubOwnCharacterData(body);
    let serializedHTML = WHOLE_DOCUMENT ? body.outerHTML : body.innerHTML;
    if (WHOLE_DOCUMENT && ALLOWED_TAGS2["!doctype"] && body.ownerDocument && body.ownerDocument.doctype && body.ownerDocument.doctype.name && regExpTest(DOCTYPE_NAME, body.ownerDocument.doctype.name)) serializedHTML = "<!DOCTYPE " + body.ownerDocument.doctype.name + ">\n" + serializedHTML;
    return _signOutput(serializedHTML);
  };
  DOMPurify.sanitize = function(dirty) {
    let cfg = arguments.length > 1 && arguments[1] !== void 0 ? arguments[1] : {};
    const outerConfig = ACTIVE_CONFIG;
    const outerTags = ALLOWED_TAGS2;
    const outerAttr = ALLOWED_ATTR;
    const outerRemoved = DOMPurify.removed;
    const outerShadowRoots = SANITIZED_SHADOW_ROOTS;
    ACTIVE_CONFIG = null;
    try {
      return _sanitize(dirty, cfg);
    } finally {
      ACTIVE_CONFIG = outerConfig;
      SANITIZED_SHADOW_ROOTS = outerShadowRoots;
      if (outerConfig) {
        if (!SET_CONFIG) _parseConfig(outerConfig);
        ALLOWED_TAGS2 = outerTags;
        ALLOWED_ATTR = outerAttr;
        DOMPurify.removed = outerRemoved;
      }
    }
  };
  DOMPurify.setConfig = function() {
    let cfg = arguments.length > 0 && arguments[0] !== void 0 ? arguments[0] : {};
    _parseConfig(cfg);
    SET_CONFIG = true;
    SET_CONFIG_ALLOWED_TAGS = ALLOWED_TAGS2;
    SET_CONFIG_ALLOWED_ATTR = ALLOWED_ATTR;
  };
  DOMPurify.clearConfig = function() {
    CONFIG = null;
    SET_CONFIG = false;
    SET_CONFIG_ALLOWED_TAGS = null;
    SET_CONFIG_ALLOWED_ATTR = null;
    trustedTypesPolicy = defaultTrustedTypesPolicy;
    emptyHTML = "";
  };
  DOMPurify.isValidAttribute = function(tag, attr, value) {
    if (!CONFIG) _parseConfig({});
    const lcTag = transformCaseFunc(tag);
    const lcName = transformCaseFunc(attr);
    if (typeof value === "string" && (_isUnsafeAttributeValue(attr, value) || !ALLOW_SELF_CLOSE_IN_ATTR && regExpTest(SELF_CLOSING_TAG, value))) return false;
    return _isValidAttribute(lcTag, lcName, value);
  };
  DOMPurify.addHook = function(entryPoint, hookFunction) {
    if (typeof hookFunction !== "function") return;
    if (!objectHasOwnProperty(hooks, entryPoint)) return;
    arrayPush(hooks[entryPoint], hookFunction);
  };
  DOMPurify.removeHook = function(entryPoint, hookFunction) {
    if (!objectHasOwnProperty(hooks, entryPoint)) return;
    if (hookFunction !== void 0) {
      const index = arrayLastIndexOf(hooks[entryPoint], hookFunction);
      return index === -1 ? void 0 : arraySplice(hooks[entryPoint], index, 1)[0];
    }
    return arrayPop(hooks[entryPoint]);
  };
  DOMPurify.removeHooks = function(entryPoint) {
    if (!objectHasOwnProperty(hooks, entryPoint)) return;
    hooks[entryPoint] = [];
  };
  DOMPurify.removeAllHooks = function() {
    hooks = _createHooksMap();
  };
  return DOMPurify;
}
var purify_default = createDOMPurify();
const NAV_LABEL_MAX_LEN = 500;
const ALLOWED_TAGS = ["sup", "sub", "span", "small", "b", "strong", "i", "em", "mark"];
const ALLOWED_STYLE_PROPS = /* @__PURE__ */ new Set([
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
  "opacity"
]);
const cssColor = /^(?:#[0-9a-f]{3,8}|[a-z]{1,32}|rgba?\(\s*[0-9.]+%?(?:\s*,\s*|\s+)[0-9.]+%?(?:\s*,\s*|\s+)[0-9.]+%?(?:\s*[,/]\s*[0-9.]+%?)?\s*\)|hsla?\(\s*[0-9.]+(?:deg)?(?:\s*,\s*|\s+)[0-9.]+%(?:\s*,\s*|\s+)[0-9.]+%(?:\s*[,/]\s*[0-9.]+%?)?\s*\))$/i;
const cssLength = /^(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)$/i;
const cssLengths = /^(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)(?:\s+(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)){0,3}$/i;
const cssFontSize = /^(?:xx-small|x-small|small|medium|large|x-large|xx-large|smaller|larger|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)$/i;
const cssFontWeight = /^(?:normal|bold|bolder|lighter|[1-9]00)$/i;
const cssFontStyle = /^(?:normal|italic|oblique)$/i;
const cssTextDecoration = /^(?:none|underline|overline|line-through)(?:\s+(?:underline|overline|line-through))*$/i;
const cssLetterSpacing = /^(?:normal|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch)?)$/i;
const cssVerticalAlign = /^(?:baseline|sub|super|top|text-top|middle|bottom|text-bottom|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch)?)$/i;
const cssOpacity = /^(?:0|1|0?\.[0-9]+|100%|[0-9]{1,2}%)$/i;
const STYLE_MATCHERS = {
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
  opacity: cssOpacity
};
function cssValueOK(value) {
  if (/[<>\\]/.test(value)) return false;
  const lower = value.toLowerCase();
  return !["url(", "expression", "javascript:", "@import"].some((bad) => lower.includes(bad));
}
function sanitizeNavLabelStyle(style) {
  const kept = [];
  for (const part of style.split(";")) {
    const idx = part.indexOf(":");
    if (idx < 0) continue;
    const prop = part.slice(0, idx).trim().toLowerCase();
    const value = part.slice(idx + 1).trim();
    if (!ALLOWED_STYLE_PROPS.has(prop) || !cssValueOK(value)) continue;
    const matcher = STYLE_MATCHERS[prop];
    if (!(matcher == null ? void 0 : matcher.test(value))) continue;
    kept.push(`${prop}: ${value}`);
  }
  return kept.join("; ");
}
let purifyInstance = null;
function purify() {
  if (purifyInstance) return purifyInstance;
  const root = typeof window !== "undefined" ? window : void 0;
  if (!root) {
    throw new Error("DOMPurify requires a window");
  }
  const instance = purify_default(root);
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
function sanitizeNavLabelHTML(raw) {
  return purify().sanitize(raw, {
    ALLOWED_TAGS,
    ALLOWED_ATTR: ["style"],
    ALLOW_DATA_ATTR: false,
    KEEP_CONTENT: true
  });
}
function escapeHTML(text2) {
  return text2.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;").replace(/'/g, "&#39;");
}
function navLabelPlain(raw) {
  const sanitized = sanitizeNavLabelHTML(raw);
  if (typeof document === "undefined") {
    return sanitized.replace(/<[^>]*>/g, "").trim();
  }
  const el = document.createElement("div");
  el.innerHTML = sanitized;
  return (el.textContent || "").trim();
}
function applyNavLabelOverride(template, metadataLabel) {
  const trimmed = template.trim();
  if (!trimmed) {
    return { html: escapeHTML(metadataLabel), text: metadataLabel };
  }
  const cleaned = sanitizeNavLabelHTML(trimmed.slice(0, NAV_LABEL_MAX_LEN));
  const rendered = cleaned.split("{label}").join(escapeHTML(metadataLabel));
  const html2 = sanitizeNavLabelHTML(rendered);
  const text2 = navLabelPlain(html2) || metadataLabel;
  return { html: html2, text: text2 };
}
function alsoDeleteRoutesGrantsLabel(appId, count) {
  return `Also delete ${count} grants under /Routes/${appId}/`;
}
function deleteAppQuery(deleteGrants) {
  return deleteGrants ? "?delete_grants=true" : "?delete_grants=false";
}
function managedRoleDeleteLabel(role) {
  const name = role.slug || role.name || role.id;
  const n = role.assignee_count || 0;
  const who = n === 1 ? "1 principal" : `${n} principals`;
  return `${name} — ${who} assigned or inheriting`;
}
function parseDiscovery(raw) {
  try {
    return JSON.parse(raw || "{}");
  } catch {
    return {};
  }
}
function inventoryAppName(app2) {
  return parseDiscovery(app2.discovery_json).name || app2.id;
}
function inventoryAppVersion(app2) {
  return app2.version || parseDiscovery(app2.discovery_json).version || "—";
}
function inventoryAppUIMode(app2) {
  return app2.default_ui_mode || parseDiscovery(app2.discovery_json).defaultUIMode || "—";
}
function inventoryHaystack(app2) {
  return [
    app2.id,
    inventoryAppName(app2),
    app2.base_url,
    inventoryAppVersion(app2),
    inventoryAppUIMode(app2),
    healthLabel(app2),
    formatProvides(app2),
    formatRequires(app2),
    formatDependents(app2),
    app2.core ? "yes" : "no",
    app2.enabled === false ? "disabled" : "enabled"
  ].filter(Boolean).join(" ").toLowerCase();
}
function filterInventoryApps(apps, query) {
  const q = query.trim().toLowerCase();
  if (!q) return apps;
  return apps.filter((app2) => inventoryHaystack(app2).includes(q));
}
const emptyForm$1 = {
  id: "sandbox",
  baseURL: "http://localhost:9090",
  metadataURL: "",
  navLabelOverride: "",
  enabled: true
};
function defaultMetadataPlaceholder(baseURL) {
  const base = baseURL.trim().replace(/\/+$/, "") || "<base URL>";
  return `${base}/.well-known/gatedock/metadata.json`;
}
function errorText$1(err) {
  const raw = err instanceof Error ? err.message : "Save failed";
  const trimmed = raw.trim();
  try {
    const parsed = JSON.parse(trimmed);
    if (parsed.error) return parsed.error;
  } catch {
  }
  return trimmed || (err instanceof ApiError ? err.message : "Save failed");
}
function formatFetchedAt(value) {
  if (!value) return "Never";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}
function HighlightedJSON({ source }) {
  return /* @__PURE__ */ jsx("pre", { className: "gd-json", tabIndex: 0, children: tokenizeJSON(source).map(
    (token, index) => token.kind === "space" ? token.text : /* @__PURE__ */ jsx("span", { className: `gd-json-${token.kind}`, children: token.text }, index)
  ) });
}
function InventoryApp() {
  var _a, _b, _c, _d;
  const rootRef = useRef(null);
  const addRef = useRef(null);
  const editRefs = useRef(/* @__PURE__ */ new Map());
  const viewButtonRef = useRef(null);
  const removeRefs = useRef(/* @__PURE__ */ new Map());
  const [anchor, setAnchor] = useState(null);
  const [apps, setApps] = useState([]);
  const [error, setError] = useState(null);
  const [editing, setEditing] = useState(null);
  const [returnFocus, setReturnFocus] = useState(null);
  const [form, setForm] = useState(emptyForm$1);
  const [advancedOpen, setAdvancedOpen] = useState(false);
  const [fieldErrors, setFieldErrors] = useState({});
  const [saveFailed, setSaveFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [query, setQuery] = useState("");
  const [viewId, setViewId] = useState(null);
  const [metadata, setMetadata] = useState(null);
  const [metadataError, setMetadataError] = useState(null);
  const [copied, setCopied] = useState(false);
  const [deleteId, setDeleteId] = useState(null);
  const [routesGrantCount, setRoutesGrantCount] = useState(0);
  const [managedRoles, setManagedRoles] = useState([]);
  const [deleteGrants, setDeleteGrants] = useState(true);
  const [deleteError, setDeleteError] = useState(null);
  const [disableWarn, setDisableWarn] = useState(null);
  const [overlapWarn, setOverlapWarn] = useState(null);
  const load = useCallback(async () => {
    const list = await api("/apps/inventory/api/apps");
    setApps(list ?? []);
  }, []);
  useEffect(() => {
    setAnchor(rootRef.current);
  }, []);
  useEffect(() => {
    load().catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load Docked Apps");
    });
  }, [load]);
  function closeForm() {
    setEditing(null);
    setFieldErrors({});
    setSaveFailed(false);
  }
  function patchForm(patch) {
    setForm((prev) => ({ ...prev, ...patch }));
    setFieldErrors({});
    setSaveFailed(false);
  }
  function startAdd() {
    closeMetadata();
    setReturnFocus(addRef.current);
    setEditing("new");
    setForm(emptyForm$1);
    setAdvancedOpen(false);
    setFieldErrors({});
    setSaveFailed(false);
    setError(null);
  }
  function startEdit(app2) {
    var _a2, _b2;
    closeMetadata();
    setReturnFocus(editRefs.current.get(app2.id) ?? null);
    setEditing(app2.id);
    setForm({
      id: app2.id,
      baseURL: app2.base_url || "",
      metadataURL: app2.metadata_url || "",
      navLabelOverride: app2.nav_label_override || "",
      enabled: app2.enabled !== false
    });
    setAdvancedOpen(Boolean(((_a2 = app2.metadata_url) == null ? void 0 : _a2.trim()) || ((_b2 = app2.nav_label_override) == null ? void 0 : _b2.trim())));
    setFieldErrors({});
    setSaveFailed(false);
    setError(null);
  }
  function dialogBody() {
    var _a2;
    const root = (_a2 = rootRef.current) == null ? void 0 : _a2.getRootNode();
    if (root instanceof ShadowRoot || root instanceof Document) {
      return root.querySelector(".gd-grid-dialog-body");
    }
    return document.querySelector(".gd-grid-dialog-body");
  }
  function revealSaveError(focusField) {
    var _a2;
    const body = dialogBody();
    if (!body) return;
    const problem = body.querySelector(".gd-field-error") ?? body.querySelector(".gd-error");
    problem == null ? void 0 : problem.scrollIntoView({ behavior: "smooth", block: "nearest" });
    if (!focusField || !problem) return;
    const field = (_a2 = problem.closest(".gd-field")) == null ? void 0 : _a2.querySelector("input, select, textarea");
    field == null ? void 0 : field.focus();
  }
  useEffect(() => {
    if (!saveFailed) return;
    const frame = requestAnimationFrame(() => revealSaveError(false));
    return () => cancelAnimationFrame(frame);
  }, [saveFailed, fieldErrors]);
  async function refreshOne(id) {
    const app2 = apps.find((row) => row.id === id);
    if (!appIsEnabled(app2)) return;
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${id}/refresh`, { method: "POST" });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Refresh failed");
    } finally {
      setBusy(false);
    }
  }
  async function refreshAll() {
    setBusy(true);
    setRefreshing(true);
    try {
      for (const app2 of apps) {
        if (!appIsEnabled(app2)) continue;
        try {
          await api(`/apps/inventory/api/apps/${app2.id}/refresh`, { method: "POST" });
        } catch {
        }
      }
      await load();
    } finally {
      setRefreshing(false);
      setBusy(false);
    }
  }
  async function saveForm(skipDisableWarn = false, skipOverlapWarn = false) {
    var _a2;
    const errors = appFormErrors(form);
    if (!appFormValid(form)) {
      setFieldErrors(errors);
      setSaveFailed(true);
      if (errors.metadataURL) setAdvancedOpen(true);
      return;
    }
    if (!skipDisableWarn && editing && editing !== "new" && !form.enabled) {
      const current2 = apps.find((app2) => app2.id === editing);
      if (current2 && current2.enabled !== false && (((_a2 = current2.last_provider_dependents) == null ? void 0 : _a2.length) ?? 0) > 0) {
        setDisableWarn(current2.last_provider_dependents ?? []);
        return;
      }
    }
    const current = editing && editing !== "new" ? apps.find((app2) => app2.id === editing) : void 0;
    const dockingEnabled = editing === "new" && form.enabled;
    const enabling = Boolean(editing && editing !== "new" && form.enabled && (current == null ? void 0 : current.enabled) === false);
    if (!skipOverlapWarn && (dockingEnabled || enabling)) {
      setBusy(true);
      setFieldErrors({});
      setSaveFailed(false);
      try {
        const preview = await api(
          "/apps/inventory/api/apps/preview",
          {
            method: "POST",
            body: JSON.stringify({
              id: form.id.trim(),
              base_url: form.baseURL.trim(),
              metadata_url: form.metadataURL.trim(),
              enabled: true
            })
          }
        );
        const warnings = preview.warnings ?? [];
        if (warnings.length > 0) {
          setOverlapWarn(warnings);
          return;
        }
      } catch (e) {
        const message = errorText$1(e);
        setFieldErrors({ form: message });
        setSaveFailed(true);
        return;
      } finally {
        setBusy(false);
      }
    }
    setBusy(true);
    setFieldErrors({});
    setSaveFailed(false);
    try {
      if (editing === "new") {
        await api("/apps/inventory/api/apps", {
          method: "POST",
          body: JSON.stringify({
            id: form.id.trim(),
            base_url: form.baseURL.trim(),
            metadata_url: form.metadataURL.trim(),
            nav_label_override: form.navLabelOverride || "",
            enabled: form.enabled
          })
        });
      } else if (editing) {
        await api(`/apps/inventory/api/apps/${encodeURIComponent(editing)}`, {
          method: "PATCH",
          body: JSON.stringify({
            base_url: form.baseURL.trim(),
            metadata_url: form.metadataURL.trim(),
            nav_label_override: form.navLabelOverride || "",
            enabled: form.enabled
          })
        });
      }
      closeForm();
      await load();
    } catch (e) {
      const message = errorText$1(e);
      const lower = message.toLowerCase();
      if (lower.includes("metadata") || lower.includes("same origin")) {
        setFieldErrors({ metadataURL: message });
        setAdvancedOpen(true);
      } else if (lower.includes("base")) {
        setFieldErrors({ baseURL: message });
      } else if (lower.includes("id")) {
        setFieldErrors({ id: message });
      } else {
        setFieldErrors({ form: message });
      }
      setSaveFailed(true);
    } finally {
      setBusy(false);
    }
  }
  function onFormKeyDown(event) {
    if (event.key !== "Enter") return;
    event.preventDefault();
    void saveForm();
  }
  async function openDelete(id, trigger) {
    setReturnFocus(trigger);
    setDeleteError(null);
    setDeleteGrants(true);
    setRoutesGrantCount(0);
    setManagedRoles([]);
    setDeleteId(id);
    try {
      const res = await api(
        `/apps/inventory/api/apps/${encodeURIComponent(id)}/delete-preview`
      );
      setManagedRoles((res == null ? void 0 : res.managed_roles) ?? []);
      setRoutesGrantCount((res == null ? void 0 : res.routes_grant_count) ?? 0);
    } catch (e) {
      setDeleteError(e instanceof Error ? e.message : "Failed to load delete preview for this Docked App");
    }
  }
  function closeDelete() {
    setDeleteId(null);
    setRoutesGrantCount(0);
    setManagedRoles([]);
    setDeleteError(null);
    setDeleteGrants(true);
  }
  async function confirmDelete() {
    if (!deleteId) return;
    setBusy(true);
    setDeleteError(null);
    try {
      await api(`/apps/inventory/api/apps/${encodeURIComponent(deleteId)}${deleteAppQuery(deleteGrants)}`, {
        method: "DELETE"
      });
      if (editing === deleteId) closeForm();
      if (viewId === deleteId) closeMetadata();
      closeDelete();
      await load();
    } catch (e) {
      setDeleteError(e instanceof Error ? e.message : "Failed to remove Docked App");
    } finally {
      setBusy(false);
    }
  }
  function closeMetadata() {
    setViewId(null);
    setMetadata(null);
    setMetadataError(null);
    setCopied(false);
  }
  async function openMetadata(id, button) {
    var _a2;
    closeForm();
    viewButtonRef.current = button;
    setViewId(id);
    setCopied(false);
    setMetadataError(null);
    setBusy(true);
    try {
      const view = await api(`/apps/inventory/api/apps/${encodeURIComponent(id)}/metadata`);
      setMetadata(view);
      setMetadataError(((_a2 = view.error) == null ? void 0 : _a2.trim()) ? view.error : null);
    } catch (e) {
      setMetadata(null);
      setMetadataError(e instanceof Error ? e.message : "Failed to load metadata");
    } finally {
      setBusy(false);
    }
  }
  async function refreshMetadata() {
    var _a2;
    if (!viewId) return;
    if (!appIsEnabled(apps.find((app2) => app2.id === viewId))) return;
    setBusy(true);
    setCopied(false);
    try {
      await api(`/apps/inventory/api/apps/${encodeURIComponent(viewId)}/refresh`, { method: "POST" });
      const view = await api(`/apps/inventory/api/apps/${encodeURIComponent(viewId)}/metadata`);
      setMetadata(view);
      setMetadataError(((_a2 = view.error) == null ? void 0 : _a2.trim()) ? view.error : null);
      await load();
    } catch (e) {
      setMetadataError(e instanceof Error ? e.message : "Refresh failed");
      await load().catch(() => void 0);
    } finally {
      setBusy(false);
    }
  }
  const filteredApps = useMemo(() => filterInventoryApps(apps, query), [apps, query]);
  const viewingCore = ((_a = apps.find((app2) => app2.id === viewId)) == null ? void 0 : _a.core) ?? false;
  const displayDocument = (metadata == null ? void 0 : metadata.document) == null ? null : displayMetadataDocument(metadata.document, viewingCore);
  async function copyMetadata() {
    if (displayDocument == null) return;
    try {
      await navigator.clipboard.writeText(prettyJSON(displayDocument));
      setCopied(true);
    } catch (e) {
      setMetadataError(e instanceof Error ? e.message : "Copy failed");
    }
  }
  const metadataJSON = displayDocument == null ? "" : prettyJSON(displayDocument);
  const idLocked = editing !== null && editing !== "new";
  const formTitle = editing === "new" ? "Add Docked App" : "Edit Docked App";
  const viewDisabled = viewId !== null && !appIsEnabled(apps.find((app2) => app2.id === viewId));
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", ref: rootRef, children: [
    /* @__PURE__ */ jsx(PageHeader, { title: "Docked Apps" }),
    /* @__PURE__ */ jsxs(Panel, { children: [
      /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
        /* @__PURE__ */ jsx(
          "input",
          {
            "aria-label": "Search Docked Apps",
            placeholder: "Search...",
            value: query,
            onChange: (e) => setQuery(e.target.value)
          }
        ),
        /* @__PURE__ */ jsxs("div", { className: "gd-toolbar-end gd-toolbar-actions", children: [
          /* @__PURE__ */ jsx(IconButton, { label: "Refresh discovery", disabled: busy, onClick: () => void refreshAll(), children: /* @__PURE__ */ jsx(RefreshCw, { size: 16, "aria-hidden": "true", className: refreshing ? "gd-spin" : void 0 }) }),
          /* @__PURE__ */ jsxs(Button, { ref: addRef, variant: "primary", disabled: busy, onClick: startAdd, children: [
            /* @__PURE__ */ jsx(Plus, { size: 16, "aria-hidden": "true" }),
            "Add Docked App"
          ] })
        ] })
      ] }),
      error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
      apps.length === 0 && !error ? /* @__PURE__ */ jsx(EmptyState, { children: "No Docked Apps in the inventory." }) : /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: "inventory.apps",
          exportCsv: { filename: "inventory-apps.csv" },
          columns: [
            { id: "id", header: "App ID", value: "id" },
            {
              id: "name",
              header: "Name",
              value: (a) => inventoryAppName(a)
            },
            {
              id: "version",
              header: "Version",
              value: (a) => inventoryAppVersion(a)
            },
            {
              id: "ui_mode",
              header: "UI Mode",
              value: (a) => inventoryAppUIMode(a),
              filter: { type: "select" }
            },
            {
              id: "health",
              header: "Health",
              value: (a) => healthLabel(a),
              filter: { type: "select", options: ["healthy", "degraded", "down", "disabled"] },
              cell: (a) => {
                const label = healthLabel(a);
                const tone = label === "disabled" ? "neutral" : label === "healthy" ? "success" : label === "degraded" ? "warning" : "danger";
                return /* @__PURE__ */ jsx(Badge, { tone, children: /* @__PURE__ */ jsx("span", { title: a.degraded_reason || void 0, children: label }) });
              }
            },
            {
              id: "provides",
              header: "Provides",
              value: (a) => formatProvides(a)
            },
            {
              id: "requires",
              header: "Requires",
              value: (a) => formatRequires(a)
            },
            {
              id: "dependents",
              header: "Dependents",
              value: (a) => formatDependents(a)
            },
            { id: "core", header: "Core", value: (a) => a.core ? "yes" : "no" },
            {
              id: "actions",
              header: "Actions",
              value: () => null,
              sortable: false,
              filterable: false,
              cell: (a) => /* @__PURE__ */ jsxs("span", { className: "gd-row-actions", children: [
                /* @__PURE__ */ jsx(
                  IconButton,
                  {
                    label: "View metadata",
                    disabled: busy,
                    onClick: (event) => void openMetadata(a.id, event.currentTarget),
                    children: /* @__PURE__ */ jsx(Lightbulb, { size: 16, "aria-hidden": "true" })
                  }
                ),
                /* @__PURE__ */ jsx(
                  IconButton,
                  {
                    label: "Refresh metadata",
                    title: refreshMetadataTitle(a.enabled),
                    disabled: busy || !appIsEnabled(a),
                    onClick: () => void refreshOne(a.id),
                    children: /* @__PURE__ */ jsx(RefreshCw, { size: 16, "aria-hidden": "true" })
                  }
                ),
                a.core ? null : /* @__PURE__ */ jsxs(Fragment, { children: [
                  /* @__PURE__ */ jsx(
                    IconButton,
                    {
                      ref: (node) => {
                        if (node) editRefs.current.set(a.id, node);
                        else editRefs.current.delete(a.id);
                      },
                      label: "Edit Docked App",
                      disabled: busy,
                      onClick: () => startEdit(a),
                      children: /* @__PURE__ */ jsx(Pencil, { size: 16, "aria-hidden": "true" })
                    }
                  ),
                  /* @__PURE__ */ jsx(
                    IconButton,
                    {
                      ref: (node) => {
                        if (node) removeRefs.current.set(a.id, node);
                        else removeRefs.current.delete(a.id);
                      },
                      label: "Remove Docked App",
                      disabled: busy,
                      onClick: (event) => void openDelete(a.id, event.currentTarget),
                      children: /* @__PURE__ */ jsx(Trash2, { size: 16, "aria-hidden": "true" })
                    }
                  )
                ] })
              ] })
            }
          ],
          rows: filteredApps,
          rowKey: (a) => a.id
        }
      )
    ] }),
    /* @__PURE__ */ jsxs(
      Dialog,
      {
        open: editing !== null,
        title: formTitle,
        anchor,
        returnFocus,
        wide: true,
        onClose: closeForm,
        footerError: saveFailed ? /* @__PURE__ */ jsxs(
          "button",
          {
            type: "button",
            className: "gd-grid-dialog-footer-error",
            role: "alert",
            "aria-live": "assertive",
            onClick: () => revealSaveError(true),
            children: [
              /* @__PURE__ */ jsx(CircleAlert, { size: 14, "aria-hidden": "true" }),
              "Couldn't save — see error above"
            ]
          }
        ) : null,
        footer: /* @__PURE__ */ jsxs(Fragment, { children: [
          /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: closeForm, children: "Cancel" }),
          /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void saveForm(), children: "Save" })
        ] }),
        children: [
          fieldErrors.form ? /* @__PURE__ */ jsx(ErrorState, { message: fieldErrors.form }) : null,
          /* @__PURE__ */ jsxs("fieldset", { className: "gd-form-section", children: [
            /* @__PURE__ */ jsx("legend", { children: "General" }),
            /* @__PURE__ */ jsx(
              Field,
              {
                label: "App ID",
                error: fieldErrors.id || (!idLocked && form.id.trim() ? validateAppId(form.id) ?? void 0 : void 0),
                children: /* @__PURE__ */ jsx(
                  TextInput,
                  {
                    value: form.id,
                    disabled: idLocked,
                    onChange: (e) => patchForm({ id: e.target.value }),
                    onKeyDown: onFormKeyDown
                  }
                )
              }
            ),
            /* @__PURE__ */ jsx(Field, { label: "Base URL", error: fieldErrors.baseURL, children: /* @__PURE__ */ jsx(
              TextInput,
              {
                value: form.baseURL,
                onChange: (e) => patchForm({ baseURL: e.target.value }),
                onKeyDown: onFormKeyDown
              }
            ) }),
            /* @__PURE__ */ jsxs(
              "button",
              {
                type: "button",
                className: "gd-switch",
                role: "switch",
                "aria-checked": form.enabled,
                onClick: () => patchForm({ enabled: !form.enabled }),
                children: [
                  /* @__PURE__ */ jsx("span", { className: "gd-switch-track", "aria-hidden": "true", children: /* @__PURE__ */ jsx("span", { className: "gd-switch-thumb" }) }),
                  "Enabled"
                ]
              }
            ),
            /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: "Disabled Docked Apps stay in the inventory and drop out of navigation." }),
            editing && editing !== "new" && ((_b = apps.find((app2) => app2.id === editing)) == null ? void 0 : _b.degraded) ? /* @__PURE__ */ jsxs("p", { className: "gd-field-hint", role: "status", children: [
              "Degraded: ",
              (_c = apps.find((app2) => app2.id === editing)) == null ? void 0 : _c.degraded_reason
            ] }) : null
          ] }),
          /* @__PURE__ */ jsxs(
            "details",
            {
              className: "gd-advanced",
              open: advancedOpen,
              onToggle: (e) => setAdvancedOpen(e.currentTarget.open),
              children: [
                /* @__PURE__ */ jsx("summary", { children: "Advanced" }),
                /* @__PURE__ */ jsx(
                  Field,
                  {
                    label: "Metadata URL",
                    hint: "Optional. Leave empty to use the default metadata path. It can be any same-origin URL that returns gatedock metadata json.",
                    error: fieldErrors.metadataURL,
                    children: /* @__PURE__ */ jsx(
                      TextInput,
                      {
                        value: form.metadataURL,
                        onChange: (e) => patchForm({ metadataURL: e.target.value }),
                        onKeyDown: onFormKeyDown,
                        placeholder: defaultMetadataPlaceholder(form.baseURL)
                      }
                    )
                  }
                ),
                /* @__PURE__ */ jsx(
                  Field,
                  {
                    label: "Nav Link Label Override",
                    hint: /* @__PURE__ */ jsxs(Fragment, { children: [
                      "Optional. ",
                      /* @__PURE__ */ jsx("code", { children: "{label}" }),
                      " is replaced by the nav link's label, so you can add a prefix, a suffix, or both. Basic HTML with inline styles is allowed, e.g.",
                      " ",
                      /* @__PURE__ */ jsx("code", { children: `{label}<sup style="color: red;">dev</sup>` }),
                      ".",
                      /* @__PURE__ */ jsxs("span", { className: "gd-nav-label-preview", children: [
                        "Preview:",
                        " ",
                        /* @__PURE__ */ jsx(
                          "span",
                          {
                            className: "gd-nav-label-preview-value",
                            dangerouslySetInnerHTML: {
                              __html: applyNavLabelOverride(form.navLabelOverride, "Nav Link").html
                            }
                          }
                        )
                      ] })
                    ] }),
                    children: /* @__PURE__ */ jsx(
                      TextInput,
                      {
                        value: form.navLabelOverride,
                        onChange: (e) => patchForm({ navLabelOverride: e.target.value }),
                        onKeyDown: onFormKeyDown,
                        placeholder: `{label}<sup style="color: red;">dev</sup>`,
                        maxLength: NAV_LABEL_MAX_LEN
                      }
                    )
                  }
                )
              ]
            }
          )
        ]
      }
    ),
    /* @__PURE__ */ jsxs(
      Dialog,
      {
        open: overlapWarn !== null,
        title: editing === "new" ? "Additional provider" : `Enable ${editing ?? "Docked App"}`,
        anchor,
        returnFocus,
        onClose: () => setOverlapWarn(null),
        footer: /* @__PURE__ */ jsxs(Fragment, { children: [
          /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => setOverlapWarn(null), children: "Cancel" }),
          /* @__PURE__ */ jsx(
            Button,
            {
              variant: "primary",
              disabled: busy,
              onClick: () => {
                setOverlapWarn(null);
                void saveForm(true, true);
              },
              children: "Confirm"
            }
          )
        ] }),
        children: [
          /* @__PURE__ */ jsxs("p", { children: [
            editing === "new" ? "This Docked App provides" : "Enabling this Docked App provides",
            " capability types that other enabled Docked Apps already provide:"
          ] }),
          /* @__PURE__ */ jsx("ul", { children: (overlapWarn ?? []).map((warning) => /* @__PURE__ */ jsxs("li", { children: [
            warning.type,
            ": ",
            warning.providers.join(", ")
          ] }, warning.type)) })
        ]
      }
    ),
    /* @__PURE__ */ jsx(
      Dialog,
      {
        open: disableWarn !== null,
        title: editing ? `Disable ${editing}` : "Disable Docked App",
        anchor,
        returnFocus,
        onClose: () => setDisableWarn(null),
        footer: /* @__PURE__ */ jsxs(Fragment, { children: [
          /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => setDisableWarn(null), children: "Cancel" }),
          /* @__PURE__ */ jsx(
            Button,
            {
              variant: "primary",
              disabled: busy,
              onClick: () => {
                setDisableWarn(null);
                void saveForm(true);
              },
              children: "Disable"
            }
          )
        ] }),
        children: /* @__PURE__ */ jsxs("p", { children: [
          "Disabling this provider will degrade Docked Apps that hard-require its capabilities:",
          " ",
          (disableWarn ?? []).join(", "),
          ". Those apps stay registered, and their routes return 503 until a provider is available again."
        ] })
      }
    ),
    /* @__PURE__ */ jsxs(
      Dialog,
      {
        open: deleteId !== null,
        title: deleteId ? `Remove ${deleteId}` : "Remove Docked App",
        anchor,
        returnFocus: deleteId ? removeRefs.current.get(deleteId) ?? returnFocus : returnFocus,
        onClose: closeDelete,
        footer: /* @__PURE__ */ jsxs(Fragment, { children: [
          /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: closeDelete, children: "Cancel" }),
          /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void confirmDelete(), children: "Remove" })
        ] }),
        children: [
          deleteError ? /* @__PURE__ */ jsx(ErrorState, { message: deleteError }) : null,
          /* @__PURE__ */ jsxs("p", { children: [
            "Remove Docked App ",
            deleteId,
            "? This stops proxying and drops it from inventory."
          ] }),
          managedRoles.length > 0 ? /* @__PURE__ */ jsxs(Fragment, { children: [
            /* @__PURE__ */ jsx("p", { children: "These app-managed roles are removed with this app:" }),
            /* @__PURE__ */ jsx("ul", { className: "gd-delete-roles", children: managedRoles.map((role) => /* @__PURE__ */ jsx("li", { children: managedRoleDeleteLabel(role) }, role.id)) })
          ] }) : null,
          routesGrantCount > 0 ? /* @__PURE__ */ jsxs("label", { children: [
            /* @__PURE__ */ jsx(
              "input",
              {
                type: "checkbox",
                checked: deleteGrants,
                onChange: (e) => setDeleteGrants(e.target.checked)
              }
            ),
            " ",
            alsoDeleteRoutesGrantsLabel(deleteId ?? "", routesGrantCount)
          ] }) : null
        ]
      }
    ),
    /* @__PURE__ */ jsxs(
      Dialog,
      {
        open: viewId !== null,
        title: viewId ? `Metadata for ${viewId}` : "Metadata",
        anchor,
        returnFocus: viewButtonRef.current,
        wide: true,
        onClose: closeMetadata,
        footer: /* @__PURE__ */ jsxs(Fragment, { children: [
          /* @__PURE__ */ jsx(Button, { disabled: busy || displayDocument == null, onClick: () => void copyMetadata(), children: copied ? "Copied" : "Copy" }),
          /* @__PURE__ */ jsx(
            Button,
            {
              variant: "primary",
              disabled: busy || !viewId || viewDisabled,
              title: viewDisabled ? DISABLED_REFRESH_TITLE : void 0,
              onClick: () => void refreshMetadata(),
              children: "Refresh"
            }
          )
        ] }),
        children: [
          metadataError ? /* @__PURE__ */ jsx(ErrorState, { message: metadataError }) : null,
          /* @__PURE__ */ jsxs("dl", { className: "gd-meta-facts", children: [
            /* @__PURE__ */ jsxs("div", { children: [
              /* @__PURE__ */ jsx("dt", { children: "Metadata URL" }),
              /* @__PURE__ */ jsx("dd", { children: (metadata == null ? void 0 : metadata.metadata_url) || (((_d = apps.find((app2) => app2.id === viewId)) == null ? void 0 : _d.core) ? "Built-In" : "—") })
            ] }),
            /* @__PURE__ */ jsxs("div", { children: [
              /* @__PURE__ */ jsx("dt", { children: "Last fetched" }),
              /* @__PURE__ */ jsx("dd", { children: formatFetchedAt(metadata == null ? void 0 : metadata.last_fetched_at) })
            ] }),
            (metadata == null ? void 0 : metadata.etag) ? /* @__PURE__ */ jsxs("div", { children: [
              /* @__PURE__ */ jsx("dt", { children: "ETag" }),
              /* @__PURE__ */ jsx("dd", { children: metadata.etag })
            ] }) : null
          ] }),
          metadataJSON ? /* @__PURE__ */ jsx(HighlightedJSON, { source: metadataJSON }) : /* @__PURE__ */ jsx(EmptyState, { children: "No metadata document stored yet." })
        ]
      }
    )
  ] });
}
const emptyForm = {
  id: "",
  display_name: "",
  prefix: "/",
  script_module: "",
  stylesheet: "",
  nav_tags_include: [],
  nav_tags_exclude: [],
  new_include: "",
  new_exclude: "",
  enabled: true,
  allow_anonymous: false,
  default_app: "",
  direct_paths: ""
};
function TagPicker({
  tags,
  draft,
  draftLabel,
  busy,
  onRemove,
  onDraft,
  onAdd
}) {
  return /* @__PURE__ */ jsxs("div", { children: [
    /* @__PURE__ */ jsxs("div", { className: "gd-chip-row", children: [
      tags.length === 0 ? /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: "No tags yet." }) : null,
      tags.map((tag) => /* @__PURE__ */ jsx(
        "button",
        {
          type: "button",
          className: "gd-grid-chip",
          title: "Click to remove",
          onClick: () => onRemove(tag),
          children: tag
        },
        tag
      ))
    ] }),
    /* @__PURE__ */ jsxs("div", { className: "gd-tag-add", children: [
      /* @__PURE__ */ jsx(
        TextInput,
        {
          className: "gd-tag-input",
          "aria-label": draftLabel,
          value: draft,
          placeholder: "new-tag",
          onChange: (e) => onDraft(e.target.value),
          onKeyDown: (e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              e.stopPropagation();
              onAdd();
            }
          }
        }
      ),
      /* @__PURE__ */ jsx(
        "button",
        {
          type: "button",
          className: "gd-btn gd-tag-add-btn",
          title: "Add tag",
          "aria-label": "Add tag",
          disabled: busy,
          onClick: onAdd,
          children: /* @__PURE__ */ jsx("svg", { width: "14", height: "14", viewBox: "0 0 16 16", "aria-hidden": "true", children: /* @__PURE__ */ jsx("path", { d: "M8 3v10M3 8h10", fill: "none", stroke: "currentColor", strokeWidth: "1.75", strokeLinecap: "round" }) })
        }
      )
    ] })
  ] });
}
function uniqueTags(tags) {
  const seen = /* @__PURE__ */ new Set();
  const out = [];
  for (const raw of tags) {
    const tag = raw.trim();
    if (!tag || seen.has(tag)) continue;
    seen.add(tag);
    out.push(tag);
  }
  return out;
}
function errorText(err) {
  const raw = err instanceof Error ? err.message : "Save failed";
  const trimmed = raw.trim();
  try {
    const parsed = JSON.parse(trimmed);
    if (parsed.error) return parsed.error;
  } catch {
  }
  return trimmed || (err instanceof ApiError ? err.message : "Save failed");
}
function looksBadPath(value) {
  const path = value.trim();
  if (!path) return false;
  return !path.startsWith("/") || path.startsWith("//") || path.includes("..") || path.includes("://");
}
function fieldForError(message, form) {
  const text2 = message.toLowerCase();
  if (text2.includes("display_name")) return "display_name";
  if (text2.includes("prefix") || text2.includes("overlap")) return "prefix";
  if (text2.includes("default_app")) return "default_app";
  if (text2.includes("nav_tags") || text2.includes("both") || text2.includes("slug")) return "nav_tags";
  if (text2.includes("direct_paths")) return "direct_paths";
  if (text2.includes("path must") || text2.includes("served by gatedock") || text2.includes("script_module") || text2.includes("stylesheet")) {
    if (looksBadPath(form.script_module)) return "script_module";
    if (looksBadPath(form.stylesheet)) return "stylesheet";
    return form.stylesheet.trim() && !form.script_module.trim() ? "stylesheet" : "script_module";
  }
  if (text2.includes("console id") || text2.includes("id ")) return "id";
  return "form";
}
function WebConsolesApp() {
  const rootRef = useRef(null);
  const [anchor, setAnchor] = useState(null);
  const addRef = useRef(null);
  const editRefs = useRef(/* @__PURE__ */ new Map());
  const [rows, setRows] = useState([]);
  const [apps, setApps] = useState([]);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState(null);
  const [returnFocus, setReturnFocus] = useState(null);
  const [form, setForm] = useState(emptyForm);
  const [fieldErrors, setFieldErrors] = useState({});
  const [saveFailed, setSaveFailed] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [pendingRemove, setPendingRemove] = useState(null);
  const load = useCallback(async () => {
    const [list, appList] = await Promise.all([
      api("/apps/inventory/api/consoles"),
      api("/apps/inventory/api/apps")
    ]);
    setRows(list ?? []);
    setApps(appList ?? []);
  }, []);
  useEffect(() => {
    setAnchor(rootRef.current);
  }, []);
  useEffect(() => {
    load().catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load Web Consoles");
    });
  }, [load]);
  function closeDialog() {
    setEditing(null);
    setConfirmDelete(false);
    setPendingRemove(null);
    setFieldErrors({});
    setSaveFailed(false);
  }
  function clearSaveError() {
    setFieldErrors({});
    setSaveFailed(false);
  }
  function patchForm(patch) {
    setForm((prev) => ({ ...prev, ...patch }));
    clearSaveError();
  }
  function dialogBody() {
    var _a;
    const root = (_a = rootRef.current) == null ? void 0 : _a.getRootNode();
    if (root instanceof ShadowRoot || root instanceof Document) {
      return root.querySelector(".gd-grid-dialog-body");
    }
    return document.querySelector(".gd-grid-dialog-body");
  }
  function revealSaveError(focusField) {
    var _a;
    const body = dialogBody();
    if (!body) return;
    const error2 = body.querySelector(".gd-field-error") ?? body.querySelector(".gd-error");
    error2 == null ? void 0 : error2.scrollIntoView({ behavior: "smooth", block: "nearest" });
    if (!focusField || !error2) return;
    const field = (_a = error2.closest(".gd-field")) == null ? void 0 : _a.querySelector("input, select, textarea");
    field == null ? void 0 : field.focus();
  }
  function startCreate() {
    setReturnFocus(addRef.current);
    setEditing("new");
    setForm(emptyForm);
    setFieldErrors({});
    setSaveFailed(false);
    setConfirmDelete(false);
    setPendingRemove(null);
    setError(null);
  }
  function startEdit(row) {
    setReturnFocus(editRefs.current.get(row.id) ?? null);
    setEditing(row.id);
    setForm({
      id: row.id,
      display_name: row.display_name,
      prefix: row.prefix,
      script_module: row.script_module,
      stylesheet: row.stylesheet,
      nav_tags_include: uniqueTags(row.nav_tags_include ?? []),
      nav_tags_exclude: uniqueTags(row.nav_tags_exclude ?? []),
      new_include: "",
      new_exclude: "",
      enabled: row.enabled,
      allow_anonymous: row.allow_anonymous,
      default_app: row.default_app || "",
      direct_paths: (row.direct_paths ?? []).join(", ")
    });
    setFieldErrors({});
    setSaveFailed(false);
    setConfirmDelete(false);
    setPendingRemove(null);
    setError(null);
  }
  function sharedTags(include, exclude) {
    const other = new Set(exclude);
    return include.filter((tag) => other.has(tag));
  }
  function requestRemoveTag(list, tag) {
    setPendingRemove({ list, tag });
  }
  function confirmRemoveTag() {
    if (!pendingRemove) return;
    const { list, tag } = pendingRemove;
    setForm((prev) => ({ ...prev, [list]: prev[list].filter((item) => item !== tag) }));
    setPendingRemove(null);
    clearSaveError();
  }
  function addTypedTag(list) {
    const draft = list === "nav_tags_include" ? form.new_include : form.new_exclude;
    const tag = draft.trim();
    if (!tag) return;
    setForm((prev) => ({
      ...prev,
      [list]: uniqueTags([...prev[list], tag]),
      new_include: list === "nav_tags_include" ? "" : prev.new_include,
      new_exclude: list === "nav_tags_exclude" ? "" : prev.new_exclude
    }));
    clearSaveError();
  }
  const current = rows.find((row) => row.id === editing) ?? null;
  const builtin = (current == null ? void 0 : current.builtin) === true;
  const idLocked = editing !== "new";
  const overlap = sharedTags(uniqueTags(form.nav_tags_include), uniqueTags(form.nav_tags_exclude));
  const overlapError = overlap.length > 0 ? `A tag cannot be in both lists: ${overlap.join(", ")}` : fieldErrors.nav_tags;
  async function save() {
    setBusy(true);
    setError(null);
    setFieldErrors({});
    setSaveFailed(false);
    const nav_tags_include = uniqueTags(form.nav_tags_include);
    const nav_tags_exclude = uniqueTags(form.nav_tags_exclude);
    const overlap2 = sharedTags(nav_tags_include, nav_tags_exclude);
    if (overlap2.length > 0) {
      setFieldErrors({ nav_tags: `A tag cannot be in both lists: ${overlap2.join(", ")}` });
      setSaveFailed(true);
      setBusy(false);
      return;
    }
    const direct_paths = form.direct_paths.split(/[\n,]/).map((path) => path.trim()).filter(Boolean);
    const payload = {
      display_name: form.display_name,
      prefix: form.prefix,
      script_module: form.script_module,
      stylesheet: form.stylesheet,
      enabled: form.enabled,
      allow_anonymous: form.allow_anonymous,
      nav_tags_include,
      nav_tags_exclude,
      default_app: form.default_app.trim(),
      direct_paths
    };
    try {
      if (editing === "new") {
        await api("/apps/inventory/api/consoles", {
          method: "POST",
          body: JSON.stringify({ id: form.id, ...payload })
        });
      } else if (editing) {
        await api(`/apps/inventory/api/consoles/${encodeURIComponent(editing)}`, {
          method: "PATCH",
          body: JSON.stringify(payload)
        });
      }
      closeDialog();
      await load();
    } catch (e) {
      const message = errorText(e);
      const field = fieldForError(message, form);
      setFieldErrors({ [field]: message });
      setSaveFailed(true);
    } finally {
      setBusy(false);
    }
  }
  async function remove() {
    if (!editing || editing === "new" || builtin) return;
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/inventory/api/consoles/${encodeURIComponent(editing)}`, { method: "DELETE" });
      closeDialog();
      await load();
    } catch (e) {
      setFieldErrors({ form: errorText(e) });
      setConfirmDelete(false);
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    if (!saveFailed) return;
    const frame = requestAnimationFrame(() => revealSaveError(false));
    return () => cancelAnimationFrame(frame);
  }, [saveFailed, fieldErrors]);
  const title = editing === "new" ? "Add Web Console" : `Edit ${(current == null ? void 0 : current.display_name) || editing || "Web Console"}`;
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", ref: rootRef, children: [
    /* @__PURE__ */ jsx(
      PageHeader,
      {
        title: "Web Consoles",
        description: "Admin-configured Web Consoles. Add or edit a Web Console in the dialog."
      }
    ),
    /* @__PURE__ */ jsxs(Panel, { children: [
      /* @__PURE__ */ jsx("div", { className: "gd-toolbar", children: /* @__PURE__ */ jsx("div", { className: "gd-toolbar-end gd-toolbar-actions", children: /* @__PURE__ */ jsxs(Button, { ref: addRef, variant: "primary", disabled: busy, onClick: startCreate, children: [
        /* @__PURE__ */ jsx(Plus, { size: 16, "aria-hidden": "true" }),
        "Add Web Console"
      ] }) }) }),
      error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
      rows.length === 0 && !error ? /* @__PURE__ */ jsx(EmptyState, { children: "No Web Consoles configured." }) : /* @__PURE__ */ jsx("div", { className: "gd-consoles-grid", children: /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: "inventory.consoles",
          columns: [
            { id: "id", header: "ID", value: "id", width: 72 },
            { id: "display_name", header: "Display name", value: "display_name", width: 128 },
            { id: "prefix", header: "Prefix", value: "prefix", width: 68 },
            {
              id: "script_module",
              header: "Script Module",
              width: 108,
              value: (c) => c.script_module || "(built-in)"
            },
            {
              id: "enabled",
              header: "Enabled",
              width: 72,
              value: (c) => c.enabled ? "yes" : "no",
              cell: (c) => /* @__PURE__ */ jsx(Badge, { tone: c.enabled ? "success" : "danger", children: c.enabled ? "yes" : "no" })
            },
            {
              id: "allow_anonymous",
              header: "Allow anonymous",
              width: 104,
              value: (c) => c.allow_anonymous ? "yes" : "no"
            },
            {
              id: "nav",
              header: "Navigation Tags",
              width: 112,
              value: (c) => {
                const include = (c.nav_tags_include ?? []).join(", ") || "all";
                const exclude = (c.nav_tags_exclude ?? []).join(", ");
                return exclude ? `include ${include}; exclude ${exclude}` : include;
              }
            },
            {
              id: "default_app",
              header: "Default Docked App",
              width: 120,
              value: (c) => c.default_app || ""
            },
            {
              id: "actions",
              header: "Actions",
              width: 84,
              value: () => null,
              sortable: false,
              filterable: false,
              cell: (c) => /* @__PURE__ */ jsx(
                Button,
                {
                  ref: (node) => {
                    if (node) editRefs.current.set(c.id, node);
                    else editRefs.current.delete(c.id);
                  },
                  disabled: busy,
                  onClick: () => startEdit(c),
                  children: "Edit"
                }
              )
            }
          ],
          rows,
          rowKey: (c) => c.id
        }
      ) })
    ] }),
    /* @__PURE__ */ jsx(
      Dialog,
      {
        open: editing !== null,
        title,
        anchor,
        returnFocus,
        wide: true,
        onClose: closeDialog,
        footerError: saveFailed && !confirmDelete ? /* @__PURE__ */ jsxs(
          "button",
          {
            type: "button",
            className: "gd-grid-dialog-footer-error",
            role: "alert",
            "aria-live": "assertive",
            onClick: () => revealSaveError(true),
            children: [
              /* @__PURE__ */ jsxs("svg", { width: "14", height: "14", viewBox: "0 0 16 16", "aria-hidden": "true", children: [
                /* @__PURE__ */ jsx("circle", { cx: "8", cy: "8", r: "7", fill: "none", stroke: "currentColor", strokeWidth: "1.5" }),
                /* @__PURE__ */ jsx("path", { d: "M8 4.2v5", stroke: "currentColor", strokeWidth: "1.5", strokeLinecap: "round" }),
                /* @__PURE__ */ jsx("circle", { cx: "8", cy: "11.4", r: "0.8", fill: "currentColor" })
              ] }),
              "Couldn't save — see error above"
            ]
          }
        ) : null,
        footer: confirmDelete ? /* @__PURE__ */ jsxs(Fragment, { children: [
          /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => setConfirmDelete(false), children: "Back" }),
          /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void remove(), children: "Delete Web Console" })
        ] }) : /* @__PURE__ */ jsxs(Fragment, { children: [
          !builtin && editing !== "new" ? /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => setConfirmDelete(true), children: "Delete" }) : null,
          /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: closeDialog, children: "Cancel" }),
          /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void save(), children: "Save" })
        ] }),
        children: confirmDelete ? /* @__PURE__ */ jsx("p", { role: "alert", children: "Delete this Web Console? This cannot be undone." }) : /* @__PURE__ */ jsxs(Fragment, { children: [
          fieldErrors.form ? /* @__PURE__ */ jsx(ErrorState, { message: fieldErrors.form }) : null,
          /* @__PURE__ */ jsxs("fieldset", { className: "gd-form-section", children: [
            /* @__PURE__ */ jsx("legend", { children: "General" }),
            /* @__PURE__ */ jsx(Field, { label: "Console ID", hint: "Lowercase slug. The built-in Console ID cannot change.", error: fieldErrors.id, children: /* @__PURE__ */ jsx(
              TextInput,
              {
                value: form.id,
                disabled: idLocked,
                onChange: (e) => patchForm({ id: e.target.value })
              }
            ) }),
            /* @__PURE__ */ jsx(Field, { label: "Display name", hint: "Shown in the document title.", error: fieldErrors.display_name, children: /* @__PURE__ */ jsx(
              TextInput,
              {
                value: form.display_name,
                onChange: (e) => patchForm({ display_name: e.target.value })
              }
            ) }),
            /* @__PURE__ */ jsx(
              Field,
              {
                label: "Prefix",
                hint: "Use / or a path such as /ops. Reserved and overlapping prefixes are rejected.",
                error: fieldErrors.prefix,
                children: /* @__PURE__ */ jsx(TextInput, { value: form.prefix, onChange: (e) => patchForm({ prefix: e.target.value }) })
              }
            ),
            /* @__PURE__ */ jsxs(
              "button",
              {
                type: "button",
                className: "gd-switch",
                role: "switch",
                "aria-checked": form.enabled,
                onClick: () => patchForm({ enabled: !form.enabled }),
                children: [
                  /* @__PURE__ */ jsx("span", { className: "gd-switch-track", "aria-hidden": "true", children: /* @__PURE__ */ jsx("span", { className: "gd-switch-thumb" }) }),
                  "Enabled"
                ]
              }
            ),
            /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: "Disabled Web Consoles are not served." }),
            /* @__PURE__ */ jsxs(
              "button",
              {
                type: "button",
                className: "gd-switch",
                role: "switch",
                "aria-checked": form.allow_anonymous,
                onClick: () => patchForm({ allow_anonymous: !form.allow_anonymous }),
                children: [
                  /* @__PURE__ */ jsx("span", { className: "gd-switch-track", "aria-hidden": "true", children: /* @__PURE__ */ jsx("span", { className: "gd-switch-thumb" }) }),
                  "Allow anonymous"
                ]
              }
            ),
            /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: "Visitors without a session can open this Web Console." })
          ] }),
          /* @__PURE__ */ jsxs("fieldset", { className: "gd-form-section", children: [
            /* @__PURE__ */ jsx("legend", { children: "Custom Implementation" }),
            /* @__PURE__ */ jsx(
              Field,
              {
                label: "Script Module",
                hint: "JS module served through GateDock. Leave blank to use the built-in Web Console.",
                error: fieldErrors.script_module,
                children: /* @__PURE__ */ jsx(
                  TextInput,
                  {
                    value: form.script_module,
                    placeholder: "/apps/my-console/console.js",
                    onChange: (e) => patchForm({ script_module: e.target.value })
                  }
                )
              }
            ),
            /* @__PURE__ */ jsx(
              Field,
              {
                label: "Stylesheet",
                hint: "Optional stylesheet served through GateDock, loaded before the Script Module.",
                error: fieldErrors.stylesheet,
                children: /* @__PURE__ */ jsx(
                  TextInput,
                  {
                    value: form.stylesheet,
                    placeholder: "/apps/my-console/theme.css",
                    onChange: (e) => patchForm({ stylesheet: e.target.value })
                  }
                )
              }
            )
          ] }),
          /* @__PURE__ */ jsxs("fieldset", { className: "gd-form-section", children: [
            /* @__PURE__ */ jsx("legend", { children: "Navigation Tags" }),
            overlapError ? /* @__PURE__ */ jsx("span", { className: "gd-field-error", role: "alert", children: overlapError }) : null,
            /* @__PURE__ */ jsxs("div", { className: "gd-tag-columns", children: [
              /* @__PURE__ */ jsxs("div", { className: "gd-field", children: [
                /* @__PURE__ */ jsx("span", { children: "Include only" }),
                /* @__PURE__ */ jsx(
                  TagPicker,
                  {
                    tags: form.nav_tags_include,
                    draft: form.new_include,
                    draftLabel: "New include tag",
                    busy,
                    onRemove: (tag) => requestRemoveTag("nav_tags_include", tag),
                    onDraft: (value) => patchForm({ new_include: value }),
                    onAdd: () => addTypedTag("nav_tags_include")
                  }
                ),
                /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: "Only show nav items with these tags. Leave empty to show all." })
              ] }),
              /* @__PURE__ */ jsxs("div", { className: "gd-field", children: [
                /* @__PURE__ */ jsx("span", { children: "Exclude" }),
                /* @__PURE__ */ jsx(
                  TagPicker,
                  {
                    tags: form.nav_tags_exclude,
                    draft: form.new_exclude,
                    draftLabel: "New exclude tag",
                    busy,
                    onRemove: (tag) => requestRemoveTag("nav_tags_exclude", tag),
                    onDraft: (value) => patchForm({ new_exclude: value }),
                    onAdd: () => addTypedTag("nav_tags_exclude")
                  }
                ),
                /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: "Hide nav items with these tags." })
              ] })
            ] }),
            pendingRemove ? /* @__PURE__ */ jsxs("div", { className: "gd-tag-confirm", children: [
              /* @__PURE__ */ jsxs("p", { role: "alert", children: [
                "Remove tag '",
                pendingRemove.tag,
                "'?"
              ] }),
              /* @__PURE__ */ jsxs("div", { className: "gd-tag-confirm-actions", children: [
                /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => setPendingRemove(null), children: "Cancel" }),
                /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: confirmRemoveTag, children: "Remove tag" })
              ] })
            ] }) : null
          ] }),
          /* @__PURE__ */ jsxs("fieldset", { className: "gd-form-section", children: [
            /* @__PURE__ */ jsx("legend", { children: "Backend" }),
            /* @__PURE__ */ jsx(
              Field,
              {
                label: "Default Docked App",
                hint: "Docked App that serves any path under this Web Console's prefix that isn't an /apps/ URL.",
                error: fieldErrors.default_app,
                children: /* @__PURE__ */ jsxs(
                  "select",
                  {
                    value: form.default_app,
                    onChange: (e) => patchForm({ default_app: e.target.value }),
                    children: [
                      /* @__PURE__ */ jsx("option", { value: "", children: "None" }),
                      apps.map((app2) => /* @__PURE__ */ jsx("option", { value: app2.id, children: app2.id }, app2.id))
                    ]
                  }
                )
              }
            ),
            /* @__PURE__ */ jsx(
              Field,
              {
                label: "Direct Paths",
                hint: "Comma-separated paths served directly by the Default Docked App, without the Web Console frame. Sign-in, permissions, and audit still apply.",
                error: fieldErrors.direct_paths,
                children: /* @__PURE__ */ jsx(
                  TextArea,
                  {
                    value: form.direct_paths,
                    onChange: (e) => patchForm({ direct_paths: e.target.value })
                  }
                )
              }
            )
          ] })
        ] })
      }
    )
  ] });
}
const app = createMountedApp(
  "inventory",
  (ctx) => ctx.path === "/consoles" || ctx.path.startsWith("/consoles/") ? /* @__PURE__ */ jsx(WebConsolesApp, {}) : /* @__PURE__ */ jsx(InventoryApp, {})
);
const mount = app.mount;
const unmount = app.unmount;
export {
  mount,
  unmount
};
