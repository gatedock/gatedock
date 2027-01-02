var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { forwardRef, useState, useEffect } from "react";
import { Badge as Badge$1 } from "@gatedock/ui";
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
const TONE = {
  success: "success",
  danger: "danger",
  warning: "warning",
  info: "info",
  neutral: "neutral",
  ok: "success",
  bad: "danger",
  warn: "warning"
};
function Badge({
  tone = "neutral",
  children
}) {
  return /* @__PURE__ */ jsx(Badge$1, { tone: TONE[tone], children });
}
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
function schemaType(schema) {
  return (schema == null ? void 0 : schema.type) || "string";
}
function isPrimitiveSchema(schema) {
  const t = schemaType(schema);
  return t === "string" || t === "number" || t === "integer" || t === "boolean";
}
function jsonBodySchema(op) {
  const rb = op == null ? void 0 : op.requestBody;
  if (!(rb == null ? void 0 : rb.content)) return null;
  const content = rb.content["application/json"] || rb.content["application/*+json"];
  return (content == null ? void 0 : content.schema) ?? null;
}
function primitiveObjectProps(schema) {
  if (!schema || schemaType(schema) !== "object" || !schema.properties) return null;
  const keys = Object.keys(schema.properties);
  if (!keys.length) return null;
  for (const k of keys) {
    if (!isPrimitiveSchema(schema.properties[k])) return null;
  }
  return keys;
}
function opParameters(pathItem, op) {
  const fromPath = (pathItem == null ? void 0 : pathItem.parameters) ?? [];
  const fromOp = (op == null ? void 0 : op.parameters) ?? [];
  return [...fromPath, ...fromOp];
}
function findSpecOp(spec, path, method) {
  var _a;
  const item = (_a = spec == null ? void 0 : spec.paths) == null ? void 0 : _a[path];
  if (!item) return { pathItem: null, op: null };
  const op = item[String(method || "GET").toLowerCase()];
  return {
    pathItem: item,
    op: op && typeof op === "object" ? op : null
  };
}
function fieldValue(value, checked, schema) {
  if (schemaType(schema) === "boolean") return checked;
  if (value === "" || value == null) return void 0;
  if (schemaType(schema) === "number" || schemaType(schema) === "integer") {
    const n = Number(value);
    return Number.isFinite(n) ? n : value;
  }
  return value;
}
function TryItForm({
  op,
  spec
}) {
  const found = findSpecOp(spec, op.path, op.method);
  const params = opParameters(found.pathItem, found.op).filter(
    (p) => p && (p.in === "query" || p.in === "path") && isPrimitiveSchema(p.schema || { type: "string" })
  );
  const bodySchema = jsonBodySchema(found.op);
  const bodyKeys = primitiveObjectProps(bodySchema);
  const method = (op.method || "GET").toUpperCase();
  const needsRawBody = !bodyKeys && Boolean(
    bodySchema || method !== "GET" && method !== "HEAD" && method !== "DELETE"
  );
  const [fields, setFields] = useState(() => {
    const init = {};
    for (const p of params) {
      const schema = p.schema || {};
      init[p.name] = {
        value: schema.default != null ? String(schema.default) : "",
        checked: Boolean(schema.default)
      };
    }
    if (bodyKeys && (bodySchema == null ? void 0 : bodySchema.properties)) {
      for (const k of bodyKeys) {
        const schema = bodySchema.properties[k];
        init[k] = {
          value: (schema == null ? void 0 : schema.default) != null ? String(schema.default) : "",
          checked: Boolean(schema == null ? void 0 : schema.default)
        };
      }
    }
    return init;
  });
  const [rawBody, setRawBody] = useState(
    bodySchema && schemaType(bodySchema) === "object" ? "{}" : ""
  );
  const [output, setOutput] = useState(null);
  function setField(name, patch) {
    setFields((cur) => {
      var _a, _b;
      return {
        ...cur,
        [name]: { value: ((_a = cur[name]) == null ? void 0 : _a.value) ?? "", checked: ((_b = cur[name]) == null ? void 0 : _b.checked) ?? false, ...patch }
      };
    });
  }
  async function send() {
    setOutput("…");
    try {
      let url = op.gateway_path || op.path;
      const q = new URLSearchParams();
      for (const p of params) {
        const state = fields[p.name];
        if (!state) continue;
        const val = fieldValue(state.value, state.checked, p.schema || { type: "string" });
        if (val === void 0) continue;
        if (p.in === "path") {
          url = url.replace(`{${p.name}}`, encodeURIComponent(String(val)));
        } else {
          q.set(p.name, String(val));
        }
      }
      const qs = q.toString();
      if (qs) url += (url.includes("?") ? "&" : "?") + qs;
      const init = {
        method,
        credentials: "same-origin",
        headers: { Accept: "application/json" }
      };
      if (bodyKeys && (bodySchema == null ? void 0 : bodySchema.properties)) {
        const obj = {};
        for (const k of bodyKeys) {
          const state = fields[k];
          const val = fieldValue(
            (state == null ? void 0 : state.value) ?? "",
            (state == null ? void 0 : state.checked) ?? false,
            bodySchema.properties[k]
          );
          if (val !== void 0) obj[k] = val;
        }
        init.headers["Content-Type"] = "application/json";
        init.body = JSON.stringify(obj);
      } else if (needsRawBody) {
        init.headers["Content-Type"] = "application/json";
        init.body = rawBody || "{}";
      }
      const res = await fetch(url, init);
      const text = await res.text();
      setOutput(`${res.status} ${res.statusText}
${text}`);
    } catch (err) {
      setOutput(String(err));
    }
  }
  return /* @__PURE__ */ jsxs("div", { className: "gd-try-form", children: [
    params.map((p) => /* @__PURE__ */ jsx(
      SchemaField,
      {
        name: p.name,
        schema: p.schema || { type: "string" },
        required: Boolean(p.required),
        state: fields[p.name],
        onChange: setField
      },
      `p-${p.name}`
    )),
    bodyKeys && (bodySchema == null ? void 0 : bodySchema.properties) ? bodyKeys.map((k) => /* @__PURE__ */ jsx(
      SchemaField,
      {
        name: k,
        schema: bodySchema.properties[k],
        required: (bodySchema.required || []).includes(k),
        state: fields[k],
        onChange: setField
      },
      `b-${k}`
    )) : null,
    needsRawBody ? /* @__PURE__ */ jsx(Field, { label: "JSON body", children: /* @__PURE__ */ jsx(TextArea, { value: rawBody, onChange: (e) => setRawBody(e.target.value) }) }) : null,
    /* @__PURE__ */ jsx("div", { className: "gd-try-actions", children: /* @__PURE__ */ jsx(Button, { variant: "primary", onClick: () => void send(), children: "Send" }) }),
    output != null ? /* @__PURE__ */ jsx("pre", { className: "gd-try-out", children: output }) : null
  ] });
}
function SchemaField({
  name,
  schema,
  required,
  state,
  onChange
}) {
  const t = schemaType(schema);
  const label = `${name}${required ? " *" : ""} (${t})`;
  if (t === "boolean") {
    return /* @__PURE__ */ jsx(Field, { label, children: /* @__PURE__ */ jsx(
      "input",
      {
        type: "checkbox",
        checked: (state == null ? void 0 : state.checked) ?? false,
        onChange: (e) => onChange(name, { checked: e.target.checked })
      }
    ) });
  }
  return /* @__PURE__ */ jsx(Field, { label, children: /* @__PURE__ */ jsx(
    TextInput,
    {
      type: t === "number" || t === "integer" ? "number" : "text",
      step: t === "integer" ? "1" : "any",
      value: (state == null ? void 0 : state.value) ?? "",
      onChange: (e) => onChange(name, { value: e.target.value })
    }
  ) });
}
function AppBlock({ app: app2 }) {
  const [spec, setSpec] = useState(null);
  const [openKey, setOpenKey] = useState(null);
  useEffect(() => {
    let cancelled = false;
    api(app2.spec_url).then((doc) => {
      if (!cancelled) setSpec(doc);
    }).catch(() => {
      if (!cancelled) setSpec(null);
    });
    return () => {
      cancelled = true;
    };
  }, [app2.spec_url]);
  return /* @__PURE__ */ jsxs("div", { style: { marginBottom: "1.5rem" }, children: [
    /* @__PURE__ */ jsx("h2", { style: { fontSize: "1.05rem", margin: "0 0 0.35rem" }, children: app2.name || app2.id }),
    /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
      /* @__PURE__ */ jsx(Badge, { children: app2.id }),
      app2.version ? /* @__PURE__ */ jsxs("span", { className: "gd-muted", children: [
        "v",
        app2.version
      ] }) : null,
      /* @__PURE__ */ jsx("a", { href: app2.spec_url, target: "_blank", rel: "noopener", children: "Raw OpenAPI" })
    ] }),
    (app2.operations || []).map((op) => {
      const key = `${op.method}:${op.path}`;
      return /* @__PURE__ */ jsxs("div", { className: "gd-op-row", children: [
        /* @__PURE__ */ jsx("span", { className: `gd-method ${(op.method || "").toLowerCase()}`, children: op.method || "?" }),
        /* @__PURE__ */ jsx("span", { className: "gd-op-path", children: op.gateway_path || op.path }),
        op.summary ? /* @__PURE__ */ jsx("span", { className: "gd-muted", children: op.summary }) : null,
        /* @__PURE__ */ jsx(Button, { onClick: () => setOpenKey((cur) => cur === key ? null : key), children: "Try it" }),
        openKey === key ? /* @__PURE__ */ jsx(TryItForm, { op, spec }) : null
      ] }, key);
    })
  ] });
}
function ApiDocsApp() {
  const [catalog, setCatalog] = useState(null);
  const [error, setError] = useState(null);
  useEffect(() => {
    let cancelled = false;
    api("/api/openapi").then((doc) => {
      if (!cancelled) setCatalog(doc);
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load catalog");
    });
    return () => {
      cancelled = true;
    };
  }, []);
  const apps = (catalog == null ? void 0 : catalog.apps) ?? [];
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(
      PageHeader,
      {
        title: "API Docs",
        description: "Docked App APIs you can call through the Gateway. Specs are filtered to routes your Routes grants allow. Mint a PAT in Account Settings to call them from scripts."
      }
    ),
    /* @__PURE__ */ jsxs(Panel, { children: [
      error ? /* @__PURE__ */ jsx(ErrorState, { message: `Failed to load catalog: ${error}` }) : null,
      !error && catalog && apps.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No OpenAPI docs available for your permissions. Docked Apps advertise the openapi key via App Discovery." }) : null,
      apps.map((app2) => /* @__PURE__ */ jsx(AppBlock, { app: app2 }, app2.id))
    ] })
  ] });
}
const app = createMountedApp("apidocs", () => /* @__PURE__ */ jsx(ApiDocsApp, {}));
const mount = app.mount;
const unmount = app.unmount;
export {
  mount,
  unmount
};
