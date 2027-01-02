var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx, Fragment } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { forwardRef, createElement, useState, useEffect, useMemo, useRef } from "react";
import { Dialog, TokenList, TokenCreate, ManageGrantsDialog, uncoveredScopePaths, tokenScopePaths, Badge, IconButton, FilterCombobox, DataGrid } from "@gatedock/ui";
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
function PageHeader({ title, description }) {
  return /* @__PURE__ */ jsxs("header", { className: "gd-page-header", children: [
    /* @__PURE__ */ jsx("h1", { children: title }),
    description ? /* @__PURE__ */ jsx("p", { children: description }) : null
  ] });
}
function Tabs({ labels, active, onChange }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-tabs", children: labels.map((label, index) => /* @__PURE__ */ jsx(
    "button",
    {
      type: "button",
      className: index === active ? "active" : void 0,
      onClick: () => onChange(index),
      children: label
    },
    label
  )) });
}
function Panel({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-panel", children });
}
function ErrorState({ message }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-error", role: "alert", children: message });
}
const PRINCIPAL_TYPE_LABEL = {
  user: "User",
  group: "Group",
  role: "Role",
  service_account: "Service Account",
  app: "App"
};
const ADDABLE_TYPES = [
  { value: "user", label: "User" },
  { value: "group", label: "Group" },
  { value: "role", label: "Role" },
  { value: "service_account", label: "Service Account" }
];
const PRINCIPALS_VIEW_LABEL = "Directory";
const PERMISSIONS_VIEW_LABEL = "Permissions";
const SIGNING_KEYS_VIEW_LABEL = "JWT Signing Keys";
const TYPE_FILTERS$1 = [
  { value: "all", label: "All" },
  { value: "user", label: "User" },
  { value: "group", label: "Group" },
  { value: "role", label: "Role" },
  { value: "service_account", label: "Service Account" },
  { value: "app", label: "App" }
];
function typeLabel$1(type) {
  return PRINCIPAL_TYPE_LABEL[type] || type;
}
function initialAddType(filter) {
  if (filter === "user" || filter === "group" || filter === "role" || filter === "service_account") {
    return filter;
  }
  return "";
}
const APP_PRINCIPAL_ADD_MESSAGE = "Apps can't be added here. An app's principal is created automatically when the app is docked.";
function principalHaystack(row) {
  return [row.type, typeLabel$1(row.type), row.name, row.display_name, row.email, row.description, principalEnabledLabel(row), row.slug, row.label, row.managed_by].filter(Boolean).join(" ").toLowerCase();
}
function filterPrincipals(rows, type, query) {
  const q = query.trim().toLowerCase();
  return rows.filter((row) => {
    if (type !== "all" && row.type !== type) return false;
    if (!q) return true;
    return principalHaystack(row).includes(q);
  });
}
function isBuiltInRole(row) {
  return Boolean(row.built_in || row.managed_by === "system");
}
function isComputedBuiltInRole(row) {
  return row.slug === "system:anonymous" || row.slug === "system:authenticated" || row.name === "anonymous" || row.name === "authenticated";
}
function isGlobalAdminRole(row) {
  return row.slug === "system:global-admin" || row.name === "global-admin" || row.id === "rol_system_global_admin";
}
function isAppAdminRole(row) {
  return row.slug === "system:app-admin" || row.name === "app-admin" || row.id === "rol_system_app_admin";
}
function isAssignableBuiltInRole(row) {
  return isGlobalAdminRole(row) || isAppAdminRole(row);
}
function isManagedRole(row) {
  return row.type === "role" && !isBuiltInRole(row) && Boolean(row.managed_by);
}
function principalEnabledLabel(row) {
  return row.enabled === false ? "Disabled" : "Enabled";
}
function principalInfoSnapshot(row) {
  return {
    email: row.email ?? "",
    displayName: row.display_name ?? "",
    enabled: row.enabled !== false,
    name: row.name,
    label: row.label || row.display_name,
    description: row.description ?? ""
  };
}
function principalInfoChanged(type, current, loaded) {
  if (type === "user") {
    return current.email !== loaded.email || current.displayName !== loaded.displayName || current.enabled !== loaded.enabled;
  }
  if (type === "group") {
    return current.name !== loaded.name || current.description !== loaded.description;
  }
  if (type === "role") {
    return current.name !== loaded.name || current.label !== loaded.label || current.description !== loaded.description;
  }
  if (type === "service_account") {
    return current.name !== loaded.name || current.description !== loaded.description || current.enabled !== loaded.enabled;
  }
  return false;
}
function canCreatePrincipal(type, fields) {
  if (type === "user") return Boolean(fields.username.trim() && fields.password);
  if (type === "group" || type === "role" || type === "service_account") return Boolean(fields.name.trim());
  return false;
}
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
  ["path", { d: "m21 21-4.34-4.34", key: "14j7rj" }],
  ["circle", { cx: "11", cy: "11", r: "8", key: "4ej97u" }]
];
const Search = createLucideIcon("search", __iconNode$1);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode = [
  ["path", { d: "M18 6 6 18", key: "1bl5f8" }],
  ["path", { d: "m6 6 12 12", key: "d8bk6v" }]
];
const X = createLucideIcon("x", __iconNode);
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
    const text2 = await res.text().catch(() => "");
    throw new ApiError(res.status, text2 || res.statusText);
  }
  const text = await res.text();
  if (!text) {
    return null;
  }
  return JSON.parse(text);
}
const Button = forwardRef(function Button2({ variant = "default", className, children, type = "button", ...rest }, ref) {
  const classes = ["gd-btn", variant === "primary" ? "gd-btn-primary" : "", className].filter(Boolean).join(" ");
  return /* @__PURE__ */ jsx("button", { ref, type, className: classes, ...rest, children });
});
function EmptyState({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-empty gd-muted", children });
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
function Select(props) {
  return /* @__PURE__ */ jsx("select", { ...props });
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
  slug: "Must be a lowercase slug"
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
const MAX_PRINCIPAL_NAME_LEN = 512;
const RESERVED_ROLE_NAMES = /* @__PURE__ */ new Set([
  "anonymous",
  "authenticated",
  "global administrator",
  "global-admin",
  "app administrator",
  "app-admin",
  "system:anonymous",
  "system:authenticated",
  "system:global-admin",
  "system:app-admin"
]);
const NAME_ERROR = {
  tooLong: "Must be 512 characters or fewer",
  control: "Contains a control or invisible character",
  reserved: "Reserved name",
  reservedPrefix: "Can't start with a reserved app prefix"
};
function isAllowedCodePoint(cp) {
  if (cp === 32) return true;
  if (cp < 32 || cp >= 127 && cp <= 159) return false;
  const ch = String.fromCodePoint(cp);
  if (new RegExp("\\p{C}", "u").test(ch)) return false;
  if (new RegExp("\\p{Zl}|\\p{Zp}", "u").test(ch)) return false;
  return /[\p{L}\p{M}\p{N}\p{P}\p{S}]/u.test(ch);
}
function reservedAppPrefix(name, appIds) {
  const colon = name.indexOf(":");
  if (colon <= 0) return false;
  const prefix = name.slice(0, colon);
  const ids = [...RESERVED_APP_IDS, ...appIds];
  return ids.some((id) => id.toLowerCase() === prefix.toLowerCase());
}
function validatePrincipalName(value, options = {}) {
  const trimmed = value.trim();
  if (!trimmed) return null;
  const kind = options.kind ?? "principal";
  if (kind === "custom-role") {
    const slugError = validateSlug(trimmed);
    if (slugError) return slugError;
    if (RESERVED_ROLE_NAMES.has(trimmed.toLowerCase())) return NAME_ERROR.reserved;
    if (reservedAppPrefix(trimmed, options.appIds ?? [])) return NAME_ERROR.reservedPrefix;
    return null;
  }
  const normalized = trimmed.normalize("NFC");
  if ([...normalized].length > MAX_PRINCIPAL_NAME_LEN) return NAME_ERROR.tooLong;
  for (const ch of normalized) {
    const cp = ch.codePointAt(0);
    if (cp === void 0 || !isAllowedCodePoint(cp)) return NAME_ERROR.control;
  }
  if (kind === "role-label") {
    if (RESERVED_ROLE_NAMES.has(normalized.toLowerCase())) return NAME_ERROR.reserved;
  }
  return null;
}
function nameErrorFromServer(message, kind = "principal") {
  const text = message.replace(/^role label:\s*/i, "").trim();
  const lower = text.toLowerCase();
  if (lower.includes("control or invisible")) return NAME_ERROR.control;
  if (lower.includes("at most 512") || lower.includes("512 characters")) return NAME_ERROR.tooLong;
  if (lower.includes("63 characters")) return "Must be 63 characters or fewer";
  if (lower.includes("colon")) return "Can't contain a colon";
  if (lower.includes("must be lowercase") && !lower.includes("slug")) return "Must be lowercase";
  if (lower.includes("lowercase slug") || lower.includes("role name must")) return "Must be a lowercase slug";
  if (lower.includes("reserved") && (lower.includes("prefix") || lower.includes("<app-id>"))) {
    return NAME_ERROR.reservedPrefix;
  }
  if (lower.includes("reserved")) return NAME_ERROR.reserved;
  if (lower.includes("already used") || lower.includes("already exists")) {
    if (kind === "custom-role" || kind === "role-label" || lower.includes("role")) {
      return "A role with this name already exists";
    }
    if (lower.includes("group")) return "A group with this name already exists";
    if (lower.includes("service account")) return "A service account with this name already exists";
    return text;
  }
  return text;
}
function isNameServerError(message) {
  const lower = message.toLowerCase();
  return lower.includes("name") || lower.includes("label") || lower.includes("control or invisible") || lower.includes("512") || lower.includes("reserved") || lower.includes("already used") || lower.includes("already exists") || lower.includes("slug") || lower.includes("colon") || lower.includes("63");
}
function serverErrorTargetsLabel(message) {
  return /^role label:/i.test(message.trim());
}
function errorText$3(err) {
  const raw = err instanceof Error ? err.message : "Create failed";
  try {
    const parsed = JSON.parse(raw);
    if (parsed.error) return parsed.error;
  } catch {
  }
  return raw;
}
function nameKind(type) {
  if (type === "role") return "custom-role";
  return "principal";
}
function AddPrincipalDialog({
  open,
  initialFilter = "all",
  access,
  appIds = [],
  anchor,
  onClose,
  onCreated
}) {
  const addableTypes = ADDABLE_TYPES.filter((opt) => {
    if (opt.value === "user") return access.permissions.users_create;
    if (opt.value === "group") return access.permissions.groups_create;
    if (opt.value === "role") return access.permissions.roles_create;
    if (opt.value === "service_account") return access.permissions.service_accounts_create;
    return false;
  });
  const addingApp = initialFilter === "app";
  const [type, setType] = useState("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [label, setLabel] = useState("");
  const [description, setDescription] = useState("");
  const [error, setError] = useState(null);
  const [nameServerError, setNameServerError] = useState(null);
  const [labelServerError, setLabelServerError] = useState(null);
  const [busy, setBusy] = useState(false);
  function allowedType(filter) {
    var _a;
    const preferred = initialAddType(filter);
    if (preferred && addableTypes.some((opt) => opt.value === preferred)) return preferred;
    if (!preferred) return "";
    return ((_a = addableTypes[0]) == null ? void 0 : _a.value) ?? "";
  }
  function reset() {
    setType(allowedType(initialFilter));
    setUsername("");
    setEmail("");
    setDisplayName("");
    setPassword("");
    setName("");
    setLabel("");
    setDescription("");
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
    setBusy(false);
  }
  useEffect(() => {
    if (!open) return;
    setType(allowedType(initialFilter));
    setNameServerError(null);
    setLabelServerError(null);
    setError(null);
  }, [open, initialFilter]);
  function close() {
    reset();
    onClose();
  }
  const kind = nameKind(type);
  const nameClientError = type === "group" || type === "role" || type === "service_account" ? validatePrincipalName(name, { kind, appIds }) : null;
  const labelClientError = type === "role" && label.trim() ? validatePrincipalName(label, { kind: "role-label" }) : null;
  const nameFieldError = nameClientError || nameServerError;
  const labelFieldError = labelClientError || labelServerError;
  const canCreate = !addingApp && canCreatePrincipal(type, { username, password, name }) && !nameClientError && !labelClientError;
  async function create() {
    if (!type || !canCreate) return;
    setBusy(true);
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
    try {
      if (type === "user") {
        const created = await api(
          "/apps/iam/api/users",
          {
            method: "POST",
            body: JSON.stringify({
              username: username.trim(),
              email: email.trim(),
              display_name: displayName.trim() || username.trim(),
              password
            })
          }
        );
        onCreated({
          type: "user",
          id: created.id,
          name: created.username,
          display_name: created.display_name || created.username,
          email: created.email,
          enabled: true
        });
      } else if (type === "group") {
        const created = await api("/apps/iam/api/groups", {
          method: "POST",
          body: JSON.stringify({ name: name.trim(), description })
        });
        onCreated({
          type: "group",
          id: created.id,
          name: created.name,
          display_name: created.name,
          description: created.description,
          enabled: true
        });
      } else if (type === "role") {
        const created = await api(
          "/apps/iam/api/roles",
          {
            method: "POST",
            body: JSON.stringify({ name: name.trim(), label: label.trim() || name.trim(), description })
          }
        );
        onCreated({
          type: "role",
          id: created.id,
          name: created.name,
          display_name: created.label || created.name,
          description: created.description,
          enabled: true,
          label: created.label
        });
      } else {
        const created = await api(
          "/apps/iam/api/service-accounts",
          {
            method: "POST",
            body: JSON.stringify({ name: name.trim(), description })
          }
        );
        onCreated({
          type: "service_account",
          id: created.id,
          name: created.name,
          display_name: created.name,
          description: created.description,
          enabled: true
        });
      }
      reset();
    } catch (e) {
      const message = errorText$3(e);
      if (type !== "user" && isNameServerError(message)) {
        const mapped = nameErrorFromServer(message, serverErrorTargetsLabel(message) ? "role-label" : kind);
        if (serverErrorTargetsLabel(message)) setLabelServerError(mapped);
        else setNameServerError(mapped);
      } else {
        setError(message);
      }
    } finally {
      setBusy(false);
    }
  }
  return /* @__PURE__ */ jsxs(
    Dialog,
    {
      open,
      title: "Add principal",
      anchor,
      onClose: close,
      footer: /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: close, children: "Cancel" }),
        addingApp ? null : /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy || !canCreate, onClick: () => void create(), children: "Create" })
      ] }),
      children: [
        error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
        addingApp ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: APP_PRINCIPAL_ADD_MESSAGE }) : /* @__PURE__ */ jsxs(Fragment, { children: [
          /* @__PURE__ */ jsx(Field, { label: "Type", children: /* @__PURE__ */ jsxs(
            Select,
            {
              "aria-label": "Principal type",
              value: type,
              onChange: (e) => {
                setType(e.target.value);
                setName("");
                setLabel("");
                setNameServerError(null);
                setLabelServerError(null);
                setError(null);
              },
              children: [
                /* @__PURE__ */ jsx("option", { value: "", children: "Select a type…" }),
                addableTypes.map((opt) => /* @__PURE__ */ jsx("option", { value: opt.value, children: opt.label }, opt.value))
              ]
            }
          ) }),
          type === "user" ? /* @__PURE__ */ jsxs(Fragment, { children: [
            /* @__PURE__ */ jsx(Field, { label: "Username", children: /* @__PURE__ */ jsx(TextInput, { value: username, onChange: (e) => setUsername(e.target.value) }) }),
            /* @__PURE__ */ jsx(Field, { label: "Email", children: /* @__PURE__ */ jsx(TextInput, { value: email, onChange: (e) => setEmail(e.target.value) }) }),
            /* @__PURE__ */ jsx(Field, { label: "Display name", children: /* @__PURE__ */ jsx(TextInput, { value: displayName, onChange: (e) => setDisplayName(e.target.value) }) }),
            /* @__PURE__ */ jsx(Field, { label: "Password", children: /* @__PURE__ */ jsx(TextInput, { type: "password", value: password, onChange: (e) => setPassword(e.target.value) }) })
          ] }) : null,
          type === "group" || type === "service_account" ? /* @__PURE__ */ jsxs(Fragment, { children: [
            /* @__PURE__ */ jsx(Field, { label: "Name", error: nameFieldError ?? void 0, children: /* @__PURE__ */ jsx(
              TextInput,
              {
                value: name,
                onChange: (e) => {
                  setName(e.target.value);
                  setNameServerError(null);
                }
              }
            ) }),
            /* @__PURE__ */ jsx(Field, { label: "Description", children: /* @__PURE__ */ jsx(TextInput, { value: description, onChange: (e) => setDescription(e.target.value) }) })
          ] }) : null,
          type === "role" ? /* @__PURE__ */ jsxs(Fragment, { children: [
            /* @__PURE__ */ jsx(Field, { label: "Name", error: nameFieldError ?? void 0, children: /* @__PURE__ */ jsx(
              TextInput,
              {
                value: name,
                onChange: (e) => {
                  setName(e.target.value);
                  setNameServerError(null);
                },
                placeholder: "helpdesk-tier-1"
              }
            ) }),
            /* @__PURE__ */ jsx(Field, { label: "Label", error: labelFieldError ?? void 0, children: /* @__PURE__ */ jsx(
              TextInput,
              {
                value: label,
                onChange: (e) => {
                  setLabel(e.target.value);
                  setLabelServerError(null);
                },
                placeholder: "Helpdesk Tier 1"
              }
            ) }),
            /* @__PURE__ */ jsx(Field, { label: "Description", children: /* @__PURE__ */ jsx(TextInput, { value: description, onChange: (e) => setDescription(e.target.value) }) })
          ] }) : null
        ] })
      ]
    }
  );
}
function principalKey(row) {
  return `${row.type}:${row.id}`;
}
function normalizePath(path) {
  const trimmed = path.trim();
  if (!trimmed) return "";
  return trimmed.startsWith("/") ? trimmed : `/${trimmed}`;
}
function matchPath(grantPath, requestPath) {
  const grant = normalizePath(grantPath);
  const request = normalizePath(requestPath);
  if (grant === "/*" || grant === "*") return true;
  if (grant === request) return true;
  if (grant.endsWith("/*")) {
    const prefix = grant.slice(0, -2);
    if (!prefix) return true;
    return request === prefix || request.startsWith(`${prefix}/`);
  }
  return false;
}
function holdsPath(access, path) {
  if (access.full) return true;
  return access.effective.some((grant) => matchPath(grant, path));
}
function canCreateAnyPrincipal(access) {
  const p = access.permissions;
  return p.users_create || p.groups_create || p.roles_create || p.service_accounts_create;
}
function canManageGroupMembers(access, groupID) {
  return access.permissions.groups_modify_members || access.permissions.users_modify_groups || holdsPath(access, `/IAM/Groups/${groupID}/ModifyMembers`);
}
const EMPTY_PERMISSIONS = {
  directory_read: false,
  users_create: false,
  users_edit: false,
  users_disable: false,
  users_delete: false,
  users_modify_groups: false,
  users_modify_roles: false,
  users_reset_password: false,
  users_tokens_view: false,
  users_tokens_revoke: false,
  users_tokens_edit_scopes: false,
  users_tokens_delete: false,
  groups_create: false,
  groups_edit: false,
  groups_delete: false,
  groups_modify_members: false,
  groups_modify_roles: false,
  roles_create: false,
  roles_edit: false,
  roles_delete: false,
  roles_modify_members: false,
  grants: false,
  service_accounts_create: false,
  service_accounts_edit: false,
  service_accounts_delete: false,
  service_accounts_manage_tokens: false,
  tokens_read: false,
  tokens_revoke: false,
  tokens_create: false,
  tokens_create_self: false,
  signing_keys_manage: false,
  audit_read: false
};
const EMPTY_ACCESS = {
  user_id: "",
  full: false,
  effective: [],
  permissions: EMPTY_PERMISSIONS
};
async function loadIAMAccess() {
  const res = await api("/apps/iam/api/access");
  return {
    user_id: (res == null ? void 0 : res.user_id) ?? "",
    full: Boolean(res == null ? void 0 : res.full),
    effective: (res == null ? void 0 : res.effective) ?? [],
    permissions: { ...EMPTY_PERMISSIONS, ...(res == null ? void 0 : res.permissions) ?? {} }
  };
}
function errorText$2(err) {
  const raw = err instanceof Error ? err.message : "Request failed";
  try {
    const parsed = JSON.parse(raw);
    if (parsed.error) return parsed.error;
  } catch {
  }
  return raw;
}
function canCreateFor(principal, access) {
  if (principal.type === "service_account") return access.permissions.service_accounts_manage_tokens;
  if (principal.type === "app") return access.permissions.tokens_create;
  return false;
}
function canListFor(principal, access) {
  if (access.permissions.tokens_read) return true;
  return canCreateFor(principal, access);
}
function PrincipalTokensSection({ principal, access }) {
  const [tokens, setTokens] = useState([]);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [creating, setCreating] = useState(false);
  const canList = canListFor(principal, access);
  const canCreate = canCreateFor(principal, access);
  const ownerType = principal.type === "app" ? "app" : "service_account";
  async function load() {
    if (!canList) return;
    const list = await api(
      `/apps/iam/api/tokens?owner_type=${encodeURIComponent(ownerType)}&owner_id=${encodeURIComponent(principal.id)}`
    );
    setTokens(list ?? []);
  }
  useEffect(() => {
    setError(null);
    setCreating(false);
    load().catch((e) => setError(errorText$2(e)));
  }, [principal.id, principal.type, canList]);
  async function createToken(body) {
    setError(null);
    try {
      const minted = await api("/apps/iam/api/tokens", {
        method: "POST",
        body: JSON.stringify({
          name: body.name,
          description: body.description,
          expires_in_days: body.expires_in_days,
          owner_type: ownerType,
          owner_id: principal.id
        })
      });
      await load();
      return minted.token;
    } catch (e) {
      setError(errorText$2(e));
      throw e;
    }
  }
  async function revoke(id) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(errorText$2(e));
    } finally {
      setBusy(false);
    }
  }
  async function remove(id) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}/delete`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(errorText$2(e));
    } finally {
      setBusy(false);
    }
  }
  if (!canList && !canCreate) return null;
  return /* @__PURE__ */ jsxs("section", { className: "gd-stack", children: [
    error ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: error }) : null,
    /* @__PURE__ */ jsx(
      TokenList,
      {
        tokens,
        busy,
        canAct: access.permissions.tokens_revoke,
        heading: "Tokens",
        canCreate: canCreate && !creating,
        onCreate: () => setCreating(true),
        createPanel: /* @__PURE__ */ jsx(
          TokenCreate,
          {
            kind: ownerType,
            creating,
            onCreatingChange: setCreating,
            onCreate: createToken
          },
          principal.id
        ),
        empty: /* @__PURE__ */ jsx(EmptyState, { children: "No tokens for this principal." }),
        onRevoke: (id) => void revoke(id),
        onDelete: (id) => void remove(id)
      }
    )
  ] });
}
function errorText$1(err) {
  const raw = err instanceof Error ? err.message : "Request failed";
  try {
    const parsed = JSON.parse(raw);
    if (parsed.error) return parsed.error;
  } catch {
  }
  return raw;
}
function UserTokensSection({ principal, access, anchor }) {
  const [tokens, setTokens] = useState([]);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState(null);
  const [scopeChoices, setScopeChoices] = useState([]);
  const [ownerGrants, setOwnerGrants] = useState([]);
  const canView = access.permissions.users_tokens_view;
  const canRevoke = access.permissions.users_tokens_revoke;
  const canDelete = access.permissions.users_tokens_delete;
  const canEditScopes = access.permissions.users_tokens_edit_scopes;
  const base = `/apps/iam/api/users/${encodeURIComponent(principal.id)}/tokens`;
  async function load() {
    if (!canView) return;
    const list = await api(base);
    setTokens(list ?? []);
  }
  useEffect(() => {
    setError(null);
    setEditing(null);
    load().catch((e) => setError(errorText$1(e)));
  }, [principal.id, canView]);
  async function revoke(id) {
    setBusy(true);
    setError(null);
    try {
      await api(`${base}/${encodeURIComponent(id)}/revoke`, { method: "POST" });
      await load();
    } catch (e) {
      setError(errorText$1(e));
    } finally {
      setBusy(false);
    }
  }
  async function remove(id) {
    setBusy(true);
    setError(null);
    try {
      await api(`${base}/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(errorText$1(e));
    } finally {
      setBusy(false);
    }
  }
  async function openScopes(token) {
    const match = tokens.find((row) => row.id === token.id);
    if (!match) return;
    setError(null);
    try {
      const options = await api(`${base}/scope-options`);
      setScopeChoices(options.permissions ?? []);
      setOwnerGrants(options.effective ?? []);
      setEditing(match);
    } catch (e) {
      setError(errorText$1(e));
    }
  }
  async function saveScopes(next) {
    if (!editing) return;
    setBusy(true);
    setError(null);
    try {
      await api(`${base}/${encodeURIComponent(editing.id)}`, {
        method: "PATCH",
        body: JSON.stringify({ scopes: next.map((path) => ({ path })) })
      });
      const list = await api(base);
      setTokens(list ?? []);
      setEditing((current) => current ? (list ?? []).find((row) => row.id === current.id) ?? null : current);
    } catch (e) {
      setError(errorText$1(e));
      throw e;
    } finally {
      setBusy(false);
    }
  }
  if (!canView) return null;
  return /* @__PURE__ */ jsxs("section", { className: "gd-stack", children: [
    error ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: error }) : null,
    /* @__PURE__ */ jsx(
      TokenList,
      {
        tokens,
        busy,
        canRevoke,
        canDelete,
        showScopes: true,
        heading: "Tokens",
        empty: /* @__PURE__ */ jsx(EmptyState, { children: "No personal access tokens for this user." }),
        onRevoke: (id) => void revoke(id),
        onDelete: (id) => void remove(id),
        onEditScopes: canEditScopes ? (token) => void openScopes(token) : void 0
      }
    ),
    /* @__PURE__ */ jsx(
      ManageGrantsDialog,
      {
        mode: "scopes",
        scopesOpen: Boolean(editing),
        scopeSubject: editing == null ? void 0 : editing.name,
        scopes: tokenScopePaths(editing == null ? void 0 : editing.scopes),
        uncoveredScopes: uncoveredScopePaths(editing == null ? void 0 : editing.scopes),
        scopeOptions: scopeChoices,
        effectiveGrants: ownerGrants,
        anchor,
        onClose: () => setEditing(null),
        onScopesChange: saveScopes
      }
    )
  ] });
}
function errorText(err) {
  const raw = err instanceof Error ? err.message : "Request failed";
  try {
    const parsed = JSON.parse(raw);
    if (parsed.error) return parsed.error;
  } catch {
  }
  return raw;
}
function PrincipalDialog({ principal, principals, access, anchor, onClose, onChanged }) {
  const [error, setError] = useState(null);
  const [nameServerError, setNameServerError] = useState(null);
  const [labelServerError, setLabelServerError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [enabled, setEnabled] = useState(true);
  const [name, setName] = useState("");
  const [label, setLabel] = useState("");
  const [description, setDescription] = useState("");
  const [loadedInfo, setLoadedInfo] = useState(null);
  const [memberFilter, setMemberFilter] = useState("");
  const [memberChoice, setMemberChoice] = useState("");
  const [memberOfFilter, setMemberOfFilter] = useState("");
  const [memberOfChoice, setMemberOfChoice] = useState("");
  const [members, setMembers] = useState([]);
  const [memberOf, setMemberOf] = useState([]);
  const managed = principal ? isManagedRole(principal) : false;
  const builtIn = principal ? principal.type === "role" && isBuiltInRole(principal) : false;
  const computedBuiltIn = Boolean(principal && principal.type === "role" && isComputedBuiltInRole(principal));
  const globalAdmin = Boolean(principal && principal.type === "role" && isGlobalAdminRole(principal));
  const appAdmin = Boolean(principal && principal.type === "role" && isAppAdminRole(principal));
  const assignableBuiltIn = Boolean(principal && principal.type === "role" && isAssignableBuiltInRole(principal));
  const anonymous = Boolean(principal && (principal.slug === "system:anonymous" || principal.name === "anonymous"));
  const readOnlyInfo = !principal || principal.type === "app" || managed || builtIn;
  const canToggleEnabled = (principal == null ? void 0 : principal.type) === "user" && access.permissions.users_disable || (principal == null ? void 0 : principal.type) === "service_account" && access.permissions.service_accounts_edit;
  const canEditInfo = (principal == null ? void 0 : principal.type) === "user" && (access.permissions.users_edit || canToggleEnabled) || (principal == null ? void 0 : principal.type) === "group" && access.permissions.groups_edit || (principal == null ? void 0 : principal.type) === "role" && access.permissions.roles_edit && !managed && !builtIn || (principal == null ? void 0 : principal.type) === "service_account" && access.permissions.service_accounts_edit;
  const canDelete = (principal == null ? void 0 : principal.type) === "user" && access.permissions.users_delete && principal.id !== access.user_id || (principal == null ? void 0 : principal.type) === "group" && access.permissions.groups_delete || (principal == null ? void 0 : principal.type) === "role" && access.permissions.roles_delete && !managed && !builtIn || (principal == null ? void 0 : principal.type) === "service_account" && access.permissions.service_accounts_delete;
  const canModifyMembers = (principal == null ? void 0 : principal.type) === "group" && canManageGroupMembers(access, principal.id) || (principal == null ? void 0 : principal.type) === "role" && (access.permissions.roles_modify_members || access.permissions.users_modify_roles || access.permissions.groups_modify_roles) && !managed && !computedBuiltIn;
  const canModifyMemberOf = (principal == null ? void 0 : principal.type) === "user" && (access.permissions.users_modify_groups || access.permissions.users_modify_roles || access.permissions.groups_modify_members || access.permissions.roles_modify_members) || (principal == null ? void 0 : principal.type) === "group" && (access.permissions.groups_modify_roles || access.permissions.roles_modify_members) || (principal == null ? void 0 : principal.type) === "service_account" && (access.permissions.roles_modify_members || access.permissions.groups_modify_members || access.permissions.users_modify_groups) || (principal == null ? void 0 : principal.type) === "app" && access.permissions.roles_modify_members || (principal == null ? void 0 : principal.type) === "role" && access.permissions.roles_modify_members && !managed && !assignableBuiltIn;
  const showMembers = (principal == null ? void 0 : principal.type) === "group" || (principal == null ? void 0 : principal.type) === "role";
  const showMemberOf = (principal == null ? void 0 : principal.type) === "user" || (principal == null ? void 0 : principal.type) === "service_account" || (principal == null ? void 0 : principal.type) === "app" || (principal == null ? void 0 : principal.type) === "group" || (principal == null ? void 0 : principal.type) === "role";
  useEffect(() => {
    if (!principal) return;
    setEmail(principal.email ?? "");
    setDisplayName(principal.display_name ?? "");
    setEnabled(principal.enabled !== false);
    setName(principal.name);
    setLabel(principal.label || principal.display_name);
    setDescription(principal.description ?? "");
    setLoadedInfo(principalInfoSnapshot(principal));
    setMemberFilter("");
    setMemberChoice("");
    setMemberOfFilter("");
    setMemberOfChoice("");
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
    void reload(principal);
  }, [principal]);
  async function reload(row) {
    try {
      await loadMembership(row);
    } catch (e) {
      setError(errorText(e));
    }
  }
  async function loadMembership(row) {
    if (row.type === "group") {
      const [users, roles] = await Promise.all([
        api(`/apps/iam/api/groups/${encodeURIComponent(row.id)}/members`),
        api(`/apps/iam/api/groups/${encodeURIComponent(row.id)}/roles`)
      ]);
      setMembers(
        (users ?? []).map((u) => ({
          key: u.id,
          id: u.id,
          label: u.username,
          kind: "user"
        }))
      );
      setMemberOf(
        (roles ?? []).map((r) => ({
          key: r.id,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role"
        }))
      );
      return;
    }
    if (row.type === "role") {
      const [assignees, inherited] = await Promise.all([
        api(`/apps/iam/api/roles/${encodeURIComponent(row.id)}/members`),
        api(`/apps/iam/api/roles/${encodeURIComponent(row.id)}/inherits`)
      ]);
      setMembers(
        (assignees ?? []).map((m) => ({
          key: m.principal_id,
          id: m.principal_id,
          label: m.display_name || m.name,
          kind: m.principal_type
        }))
      );
      setMemberOf(
        (inherited ?? []).map((r) => ({
          key: r.id,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role"
        }))
      );
      return;
    }
    if (row.type === "user") {
      const [groups, roles] = await Promise.all([
        api(`/apps/iam/api/users/${encodeURIComponent(row.id)}/groups`),
        api(`/apps/iam/api/users/${encodeURIComponent(row.id)}/roles`)
      ]);
      setMemberOf([
        ...(groups ?? []).map((g) => ({ key: `g:${g.id}`, id: g.id, label: g.name, kind: "group" })),
        ...(roles ?? []).map((r) => ({
          key: `r:${r.id}`,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role"
        }))
      ]);
      setMembers([]);
      return;
    }
    if (row.type === "service_account" || row.type === "app") {
      const base = row.type === "app" ? `/apps/iam/api/apps/${encodeURIComponent(row.id)}` : `/apps/iam/api/service-accounts/${encodeURIComponent(row.id)}`;
      const [groups, roles] = await Promise.all([
        api(`${base}/groups`),
        api(`${base}/roles`)
      ]);
      setMemberOf([
        ...(groups ?? []).map((g) => ({ key: `g:${g.id}`, id: g.id, label: g.name, kind: "group" })),
        ...(roles ?? []).map((r) => ({
          key: `r:${r.id}`,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role"
        }))
      ]);
      setMembers([]);
    }
  }
  const memberOptions = useMemo(() => {
    if (!principal) return [];
    const taken = new Set(members.map((m) => m.id));
    if (principal.type === "group") {
      return principals.filter((p) => p.type === "user" && !taken.has(p.id)).map((p) => ({ id: p.id, label: p.name }));
    }
    if (principal.type === "role") {
      return principals.filter((p) => p.id !== principal.id && p.type !== "role" && !taken.has(p.id)).map((p) => ({
        id: `${p.type}:${p.id}`,
        label: `${typeLabel$1(p.type)} ${p.slug || p.display_name || p.name}`
      }));
    }
    return [];
  }, [principal, principals, members]);
  const memberOfOptions = useMemo(() => {
    if (!principal) return [];
    const taken = new Set(memberOf.map((m) => `${m.kind}:${m.id}`));
    const roles = principals.filter((p) => {
      if (p.type !== "role" || p.id === principal.id || taken.has(`role:${p.id}`)) return false;
      if (isComputedBuiltInRole(p)) return false;
      if (principal.type === "role" && isAssignableBuiltInRole(p)) return false;
      if (isBuiltInRole(p) && !isAssignableBuiltInRole(p)) return false;
      return true;
    }).map((p) => ({ id: `role:${p.id}`, label: `Role ${p.slug || p.display_name || p.name}` }));
    if (principal.type === "role") return roles;
    const groups = principals.filter((p) => p.type === "group" && !taken.has(`group:${p.id}`)).map((p) => ({ id: `group:${p.id}`, label: `Group ${p.name}` }));
    return [...groups, ...roles];
  }, [principal, principals, memberOf]);
  const visibleMembers = members.filter((m) => m.label.toLowerCase().includes(memberFilter.trim().toLowerCase()));
  const visibleMemberOf = memberOf.filter(
    (m) => `${m.kind} ${m.label}`.toLowerCase().includes(memberOfFilter.trim().toLowerCase())
  );
  const appIds = principals.filter((row) => row.type === "app").map((row) => row.id);
  const nameKind2 = (principal == null ? void 0 : principal.type) === "role" ? "custom-role" : "principal";
  const nameClientError = principal && (principal.type === "group" || principal.type === "role" || principal.type === "service_account") && !readOnlyInfo ? validatePrincipalName(name, { kind: nameKind2, appIds }) : null;
  const labelClientError = (principal == null ? void 0 : principal.type) === "role" && !readOnlyInfo && label.trim() ? validatePrincipalName(label, { kind: "role-label" }) : null;
  const nameFieldError = nameClientError || nameServerError;
  const labelFieldError = labelClientError || labelServerError;
  const namesValid = !nameClientError && !labelClientError;
  async function saveInfo() {
    if (!principal || readOnlyInfo || !canEditInfo || !namesValid) return;
    setBusy(true);
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
    try {
      if (principal.type === "user") {
        const body = {};
        if (access.permissions.users_edit) {
          body.email = email;
          body.display_name = displayName;
        }
        if (canToggleEnabled) body.enabled = enabled;
        await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify(body)
        });
      } else if (principal.type === "group") {
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify({ name, description })
        });
      } else if (principal.type === "role") {
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify({ name, label, description })
        });
      } else if (principal.type === "service_account") {
        await api(`/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify({ name, description, enabled })
        });
      }
      setLoadedInfo({ email, displayName, enabled, name, label, description });
      onChanged();
    } catch (e) {
      const message = errorText(e);
      if (isNameServerError(message)) {
        const mapped = nameErrorFromServer(
          message,
          serverErrorTargetsLabel(message) ? "role-label" : nameKind2
        );
        if (serverErrorTargetsLabel(message)) setLabelServerError(mapped);
        else setNameServerError(mapped);
      } else {
        setError(message);
      }
    } finally {
      setBusy(false);
    }
  }
  async function deletePrincipal() {
    if (!principal || !canDelete) return;
    try {
      if (principal.type === "user") {
        if (!window.confirm(`Delete user ${principal.name}?`)) return;
        await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else if (principal.type === "group") {
        if (!window.confirm(`Delete group ${principal.name}?`)) return;
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else if (principal.type === "role" && !managed && !builtIn) {
        if (!window.confirm(`Delete role ${principal.display_name || principal.name}?`)) return;
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else if (principal.type === "service_account") {
        if (!window.confirm(`Delete service account ${principal.name}?`)) return;
        await api(`/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else {
        return;
      }
      onChanged();
      onClose();
    } catch (e) {
      setError(errorText(e));
    }
  }
  async function resetPassword() {
    if (!principal || principal.type !== "user" || !access.permissions.users_reset_password) return;
    const password = window.prompt(`New password for ${principal.name}`);
    if (!password) return;
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}/password`, {
        method: "POST",
        body: JSON.stringify({ password })
      });
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  async function addMember() {
    if (!principal || !memberChoice) return;
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "group") {
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}/members`, {
          method: "POST",
          body: JSON.stringify({ user_id: memberChoice })
        });
      } else if (principal.type === "role") {
        const [ptype, pid] = memberChoice.split(":");
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}/members`, {
          method: "POST",
          body: JSON.stringify({ principal_type: ptype, principal_id: pid })
        });
      }
      setMemberChoice("");
      await loadMembership(principal);
      onChanged();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  async function deleteMember(row) {
    if (!principal) return;
    if (!window.confirm(`Remove ${row.label}?`)) return;
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "group") {
        await api(
          `/apps/iam/api/groups/${encodeURIComponent(principal.id)}/members?user_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" }
        );
      } else if (principal.type === "role") {
        await api(
          `/apps/iam/api/roles/${encodeURIComponent(principal.id)}/members?principal_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" }
        );
      }
      await loadMembership(principal);
      onChanged();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  async function addMemberOf() {
    if (!principal || !memberOfChoice) return;
    const [kind, id] = memberOfChoice.split(":");
    if (principal.type === "role" && anonymous) {
      if (!window.confirm(`Anonymous will inherit ${id}. Those permissions become public to signed-out visitors. Continue?`)) {
        return;
      }
    }
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "user") {
        if (kind === "group") {
          await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}/groups`, {
            method: "POST",
            body: JSON.stringify({ group_id: id })
          });
        } else {
          await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}/roles`, {
            method: "POST",
            body: JSON.stringify({ role_id: id })
          });
        }
      } else if (principal.type === "service_account" || principal.type === "app") {
        const base = principal.type === "app" ? `/apps/iam/api/apps/${encodeURIComponent(principal.id)}` : `/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`;
        if (kind === "group") {
          await api(`${base}/groups`, {
            method: "POST",
            body: JSON.stringify({ group_id: id })
          });
        } else {
          await api(`${base}/roles`, {
            method: "POST",
            body: JSON.stringify({ role_id: id })
          });
        }
      } else if (principal.type === "group") {
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}/roles`, {
          method: "POST",
          body: JSON.stringify({ role_id: id })
        });
      } else if (principal.type === "role") {
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}/inherits`, {
          method: "POST",
          body: JSON.stringify({ role_id: id })
        });
      }
      setMemberOfChoice("");
      await loadMembership(principal);
      onChanged();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  async function deleteMemberOf(row) {
    if (!principal) return;
    if (!window.confirm(`Remove ${row.label}?`)) return;
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "user") {
        if (row.kind === "group") {
          await api(
            `/apps/iam/api/users/${encodeURIComponent(principal.id)}/groups?group_id=${encodeURIComponent(row.id)}`,
            { method: "DELETE" }
          );
        } else {
          await api(
            `/apps/iam/api/users/${encodeURIComponent(principal.id)}/roles?role_id=${encodeURIComponent(row.id)}`,
            { method: "DELETE" }
          );
        }
      } else if (principal.type === "service_account" || principal.type === "app") {
        const base = principal.type === "app" ? `/apps/iam/api/apps/${encodeURIComponent(principal.id)}` : `/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`;
        if (row.kind === "group") {
          await api(`${base}/groups?group_id=${encodeURIComponent(row.id)}`, { method: "DELETE" });
        } else {
          await api(`${base}/roles?role_id=${encodeURIComponent(row.id)}`, { method: "DELETE" });
        }
      } else if (principal.type === "group") {
        await api(
          `/apps/iam/api/groups/${encodeURIComponent(principal.id)}/roles?role_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" }
        );
      } else if (principal.type === "role") {
        await api(
          `/apps/iam/api/roles/${encodeURIComponent(principal.id)}/inherits?role_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" }
        );
      }
      await loadMembership(principal);
      onChanged();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  const title = principal ? `${typeLabel$1(principal.type)} ${principal.display_name || principal.name}` : "Principal";
  const infoDirty = Boolean(principal && loadedInfo) && principalInfoChanged(
    (principal == null ? void 0 : principal.type) ?? "",
    { email, displayName, enabled, name, label, description },
    loadedInfo ?? principalInfoSnapshot({ name: "", display_name: "", enabled: true })
  );
  return /* @__PURE__ */ jsxs(
    Dialog,
    {
      open: Boolean(principal),
      title,
      anchor,
      wide: true,
      onClose,
      footer: /* @__PURE__ */ jsxs(Fragment, { children: [
        canDelete ? /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => void deletePrincipal(), children: "Delete" }) : null,
        (principal == null ? void 0 : principal.type) === "user" && access.permissions.users_reset_password ? /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => void resetPassword(), children: "Reset password" }) : null,
        /* @__PURE__ */ jsx(Button, { onClick: onClose, children: "Close" }),
        !readOnlyInfo && canEditInfo ? /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy || !infoDirty || !namesValid, onClick: () => void saveInfo(), children: "Save" }) : null
      ] }),
      children: [
        error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
        principal ? /* @__PURE__ */ jsxs("div", { className: "gd-stack gd-principal-dialog", children: [
          /* @__PURE__ */ jsxs("section", { className: "gd-stack", children: [
            /* @__PURE__ */ jsx("h3", { children: "Info" }),
            principal.type === "app" ? /* @__PURE__ */ jsxs(Fragment, { children: [
              /* @__PURE__ */ jsxs("p", { children: [
                "App ID: ",
                /* @__PURE__ */ jsx("code", { children: principal.id })
              ] }),
              /* @__PURE__ */ jsx("p", { className: "gd-muted", children: principal.description || "Docked App" }),
              principal.status_note ? /* @__PURE__ */ jsx(Badge, { tone: "warning", children: principal.status_note }) : null,
              /* @__PURE__ */ jsx("p", { children: /* @__PURE__ */ jsx("a", { href: "/apps/inventory/", children: "Open App Inventory" }) })
            ] }) : null,
            principal.type === "user" ? /* @__PURE__ */ jsxs(Fragment, { children: [
              /* @__PURE__ */ jsxs("p", { children: [
                "Username: ",
                /* @__PURE__ */ jsx("code", { children: principal.name })
              ] }),
              /* @__PURE__ */ jsx(Field, { label: "Email", children: /* @__PURE__ */ jsx(TextInput, { value: email, disabled: !access.permissions.users_edit, onChange: (e) => setEmail(e.target.value) }) }),
              /* @__PURE__ */ jsx(Field, { label: "Display name", children: /* @__PURE__ */ jsx(TextInput, { value: displayName, disabled: !access.permissions.users_edit, onChange: (e) => setDisplayName(e.target.value) }) }),
              /* @__PURE__ */ jsxs(
                "button",
                {
                  type: "button",
                  className: "gd-switch",
                  role: "switch",
                  "aria-checked": enabled,
                  "aria-label": "Enabled",
                  disabled: !canToggleEnabled,
                  onClick: () => {
                    if (!canToggleEnabled) return;
                    setEnabled((on) => !on);
                  },
                  children: [
                    /* @__PURE__ */ jsx("span", { className: "gd-switch-track", "aria-hidden": "true", children: /* @__PURE__ */ jsx("span", { className: "gd-switch-thumb" }) }),
                    "Enabled"
                  ]
                }
              )
            ] }) : null,
            principal.type === "group" ? /* @__PURE__ */ jsxs(Fragment, { children: [
              /* @__PURE__ */ jsx(Field, { label: "Name", error: nameFieldError ?? void 0, children: /* @__PURE__ */ jsx(
                TextInput,
                {
                  value: name,
                  disabled: !access.permissions.groups_edit,
                  onChange: (e) => {
                    setName(e.target.value);
                    setNameServerError(null);
                  }
                }
              ) }),
              /* @__PURE__ */ jsx(Field, { label: "Description", children: /* @__PURE__ */ jsx(TextInput, { value: description, disabled: !access.permissions.groups_edit, onChange: (e) => setDescription(e.target.value) }) })
            ] }) : null,
            principal.type === "role" ? /* @__PURE__ */ jsxs(Fragment, { children: [
              builtIn ? /* @__PURE__ */ jsx(Badge, { children: "built-in" }) : null,
              managed ? /* @__PURE__ */ jsxs(Badge, { tone: "warning", children: [
                "managed by ",
                principal.managed_by
              ] }) : null,
              principal.status_note ? /* @__PURE__ */ jsx(Badge, { tone: "warning", children: principal.status_note }) : null,
              computedBuiltIn ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "This built-in role cannot be renamed, deleted, assigned, or inherited by another role. Membership is computed." }) : null,
              globalAdmin ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "This built-in role holds /* and cannot be renamed, deleted, or have its grants edited. It can be assigned to users, groups, and service accounts. No role may inherit it." }) : null,
              appAdmin ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "This built-in role docks and manages apps and hands out Docked App access. It cannot be renamed, deleted, or have its grants edited. It can be assigned to users, groups, and service accounts. No role may inherit it." }) : null,
              anonymous ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Warning: grants or inherited roles on Anonymous are public to signed-out visitors." }) : null,
              /* @__PURE__ */ jsx(Field, { label: "Name", error: managed || builtIn ? void 0 : nameFieldError ?? void 0, children: /* @__PURE__ */ jsx(
                TextInput,
                {
                  value: name,
                  disabled: readOnlyInfo || builtIn,
                  onChange: (e) => {
                    setName(e.target.value);
                    setNameServerError(null);
                  }
                }
              ) }),
              /* @__PURE__ */ jsx(Field, { label: "Label", error: managed || builtIn ? void 0 : labelFieldError ?? void 0, children: /* @__PURE__ */ jsx(
                TextInput,
                {
                  value: label,
                  disabled: readOnlyInfo || builtIn,
                  onChange: (e) => {
                    setLabel(e.target.value);
                    setLabelServerError(null);
                  }
                }
              ) }),
              /* @__PURE__ */ jsx(Field, { label: "Description", children: /* @__PURE__ */ jsx(
                TextInput,
                {
                  value: description,
                  disabled: readOnlyInfo || builtIn,
                  onChange: (e) => setDescription(e.target.value)
                }
              ) })
            ] }) : null,
            principal.type === "service_account" ? /* @__PURE__ */ jsxs(Fragment, { children: [
              /* @__PURE__ */ jsx(Field, { label: "Name", error: nameFieldError ?? void 0, children: /* @__PURE__ */ jsx(
                TextInput,
                {
                  value: name,
                  disabled: !access.permissions.service_accounts_edit,
                  onChange: (e) => {
                    setName(e.target.value);
                    setNameServerError(null);
                  }
                }
              ) }),
              /* @__PURE__ */ jsx(Field, { label: "Description", children: /* @__PURE__ */ jsx(TextInput, { value: description, disabled: !access.permissions.service_accounts_edit, onChange: (e) => setDescription(e.target.value) }) }),
              /* @__PURE__ */ jsxs(
                "button",
                {
                  type: "button",
                  className: "gd-switch",
                  role: "switch",
                  "aria-checked": enabled,
                  "aria-label": "Enabled",
                  disabled: !canToggleEnabled,
                  onClick: () => {
                    if (!canToggleEnabled) return;
                    setEnabled((on) => !on);
                  },
                  children: [
                    /* @__PURE__ */ jsx("span", { className: "gd-switch-track", "aria-hidden": "true", children: /* @__PURE__ */ jsx("span", { className: "gd-switch-thumb" }) }),
                    "Enabled"
                  ]
                }
              )
            ] }) : null
          ] }),
          showMembers ? /* @__PURE__ */ jsxs("section", { className: "gd-stack", children: [
            /* @__PURE__ */ jsx("h3", { children: "Members" }),
            computedBuiltIn ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Membership is computed. Anonymous covers signed-out requests; Authenticated covers every signed-in user and service account." }) : /* @__PURE__ */ jsxs(Fragment, { children: [
              /* @__PURE__ */ jsx(
                "input",
                {
                  "aria-label": "Filter members",
                  placeholder: "Filter members",
                  value: memberFilter,
                  onChange: (e) => setMemberFilter(e.target.value)
                }
              ),
              /* @__PURE__ */ jsx("div", { className: "gd-scroll-table", children: /* @__PURE__ */ jsxs("table", { className: "gd-table", children: [
                /* @__PURE__ */ jsx("thead", { children: /* @__PURE__ */ jsxs("tr", { children: [
                  /* @__PURE__ */ jsx("th", { children: "Member" }),
                  /* @__PURE__ */ jsx("th", { children: "Type" }),
                  /* @__PURE__ */ jsx("th", { children: " " })
                ] }) }),
                /* @__PURE__ */ jsx("tbody", { children: visibleMembers.length === 0 ? /* @__PURE__ */ jsx("tr", { children: /* @__PURE__ */ jsx("td", { colSpan: 3, children: /* @__PURE__ */ jsx(EmptyState, { children: "No members match this filter." }) }) }) : visibleMembers.map((m) => /* @__PURE__ */ jsxs("tr", { children: [
                  /* @__PURE__ */ jsx("td", { children: m.label }),
                  /* @__PURE__ */ jsx("td", { children: typeLabel$1(m.kind) }),
                  /* @__PURE__ */ jsx("td", { children: managed || !canModifyMembers ? null : /* @__PURE__ */ jsx(IconButton, { label: `Remove ${m.label}`, disabled: busy, onClick: () => void deleteMember(m), children: /* @__PURE__ */ jsx(X, { size: 16, "aria-hidden": "true" }) }) })
                ] }, m.key)) })
              ] }) }),
              !managed && canModifyMembers ? /* @__PURE__ */ jsxs("div", { className: "gd-add-row", children: [
                /* @__PURE__ */ jsx(
                  FilterCombobox,
                  {
                    label: "Add member",
                    options: memberOptions,
                    value: memberChoice,
                    onChange: setMemberChoice,
                    placeholder: "Filter principals",
                    disabled: busy
                  }
                ),
                /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy || !memberChoice, onClick: () => void addMember(), children: "Add" })
              ] }) : null
            ] })
          ] }) : null,
          principal.type === "service_account" || principal.type === "app" ? /* @__PURE__ */ jsx(PrincipalTokensSection, { principal, access }) : null,
          principal.type === "user" ? /* @__PURE__ */ jsx(UserTokensSection, { principal, access, anchor }) : null,
          showMemberOf ? /* @__PURE__ */ jsxs("section", { className: "gd-stack", children: [
            /* @__PURE__ */ jsx("h3", { children: principal.type === "role" ? "Inherited roles" : "Member of" }),
            /* @__PURE__ */ jsx(
              "input",
              {
                "aria-label": principal.type === "role" ? "Filter inherited roles" : "Filter membership",
                placeholder: "Filter",
                value: memberOfFilter,
                onChange: (e) => setMemberOfFilter(e.target.value)
              }
            ),
            /* @__PURE__ */ jsx("div", { className: "gd-scroll-table", children: /* @__PURE__ */ jsxs("table", { className: "gd-table", children: [
              /* @__PURE__ */ jsx("thead", { children: /* @__PURE__ */ jsxs("tr", { children: [
                /* @__PURE__ */ jsx("th", { children: "Name" }),
                /* @__PURE__ */ jsx("th", { children: "Type" }),
                /* @__PURE__ */ jsx("th", { children: " " })
              ] }) }),
              /* @__PURE__ */ jsx("tbody", { children: visibleMemberOf.length === 0 ? /* @__PURE__ */ jsx("tr", { children: /* @__PURE__ */ jsx("td", { colSpan: 3, children: /* @__PURE__ */ jsx(EmptyState, { children: "No memberships match this filter." }) }) }) : visibleMemberOf.map((m) => /* @__PURE__ */ jsxs("tr", { children: [
                /* @__PURE__ */ jsx("td", { children: m.label }),
                /* @__PURE__ */ jsx("td", { children: typeLabel$1(m.kind) }),
                /* @__PURE__ */ jsx("td", { children: managed || !canModifyMemberOf ? null : /* @__PURE__ */ jsx(IconButton, { label: `Remove from ${m.label}`, disabled: busy, onClick: () => void deleteMemberOf(m), children: /* @__PURE__ */ jsx(X, { size: 16, "aria-hidden": "true" }) }) })
              ] }, m.key)) })
            ] }) }),
            !managed && canModifyMemberOf ? /* @__PURE__ */ jsxs("div", { className: "gd-add-row", children: [
              /* @__PURE__ */ jsx(
                FilterCombobox,
                {
                  label: principal.type === "role" ? "Add inherited role" : "Add membership",
                  options: memberOfOptions,
                  value: memberOfChoice,
                  onChange: setMemberOfChoice,
                  placeholder: "Filter",
                  disabled: busy
                }
              ),
              /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy || !memberOfChoice, onClick: () => void addMemberOf(), children: "Add" })
            ] }) : null
          ] }) : null
        ] }) : null
      ]
    }
  );
}
function PrincipalsTab({ access }) {
  const rootRef = useRef(null);
  const [anchor, setAnchor] = useState(null);
  const [rows, setRows] = useState([]);
  const [error, setError] = useState(null);
  const [type, setType] = useState("all");
  const [query, setQuery] = useState("");
  const [adding, setAdding] = useState(false);
  const [selected, setSelected] = useState(null);
  const [selectedIds, setSelectedIds] = useState([]);
  const [managing, setManaging] = useState(false);
  const [reload, setReload] = useState(0);
  useEffect(() => {
    setAnchor(rootRef.current);
  }, []);
  useEffect(() => {
    let cancelled = false;
    api("/apps/iam/api/principals").then((list) => {
      if (cancelled) return;
      const next = list ?? [];
      setRows(next);
      setError(null);
      setSelected((cur) => cur ? next.find((p) => p.id === cur.id && p.type === cur.type) ?? cur : null);
      const live = new Set(next.map(principalKey));
      setSelectedIds((cur) => cur.filter((id) => live.has(id)));
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load Directory");
    });
    return () => {
      cancelled = true;
    };
  }, [reload]);
  const filtered = useMemo(() => filterPrincipals(rows, type, query), [rows, type, query]);
  const selectedPrincipals = useMemo(
    () => rows.filter((row) => selectedIds.includes(principalKey(row))),
    [rows, selectedIds]
  );
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", ref: rootRef, children: [
    /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
      /* @__PURE__ */ jsxs("label", { children: [
        "Type",
        " ",
        /* @__PURE__ */ jsx(Select, { "aria-label": "Filter by type", value: type, onChange: (e) => setType(e.target.value), children: TYPE_FILTERS$1.map((opt) => /* @__PURE__ */ jsx("option", { value: opt.value, children: opt.label }, opt.value)) })
      ] }),
      /* @__PURE__ */ jsx(
        "input",
        {
          "aria-label": "Filter Directory",
          placeholder: "Search...",
          value: query,
          onChange: (e) => setQuery(e.target.value)
        }
      ),
      /* @__PURE__ */ jsxs("div", { className: "gd-toolbar-end gd-toolbar-actions", children: [
        selectedIds.length > 0 ? /* @__PURE__ */ jsxs("span", { className: "gd-selection-count", children: [
          selectedIds.length,
          " selected",
          /* @__PURE__ */ jsx("button", { type: "button", className: "gd-link-btn", onClick: () => setSelectedIds([]), children: "Clear" })
        ] }) : null,
        access.permissions.directory_read ? /* @__PURE__ */ jsx(Button, { disabled: selectedIds.length === 0, onClick: () => setManaging(true), children: "Manage Grants" }) : null,
        canCreateAnyPrincipal(access) ? /* @__PURE__ */ jsxs(Button, { variant: "primary", onClick: () => setAdding(true), children: [
          /* @__PURE__ */ jsx(Plus, { size: 16, "aria-hidden": "true" }),
          "Add"
        ] }) : null
      ] })
    ] }),
    error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
    filtered.length === 0 && !error ? /* @__PURE__ */ jsx(EmptyState, { children: "No Directory entries match this filter." }) : /* @__PURE__ */ jsx(
      DataGrid,
      {
        gridId: "iam.principals",
        exportCsv: { filename: "iam-directory.csv" },
        columns: [
          {
            id: "type",
            header: "Type",
            value: (r) => typeLabel$1(r.type),
            filter: { type: "select" },
            cell: (r) => /* @__PURE__ */ jsx(Badge, { children: typeLabel$1(r.type) })
          },
          { id: "name", header: "Name", value: (r) => r.display_name || r.name },
          {
            id: "description",
            header: "Description",
            value: (r) => r.description ?? "",
            width: 220,
            cell: (r) => {
              const text = r.description ?? "";
              return /* @__PURE__ */ jsx("span", { className: "gd-cell-clip", title: text || void 0, children: text });
            }
          },
          { id: "id", header: "ID", value: "name" },
          {
            id: "enabled",
            header: "Enabled",
            value: (r) => principalEnabledLabel(r),
            filter: { type: "select", options: ["Enabled", "Disabled"] },
            cell: (r) => {
              const label = principalEnabledLabel(r);
              return /* @__PURE__ */ jsx(Badge, { tone: label === "Disabled" ? "danger" : "success", children: r.status_note ? `${label} (${r.status_note})` : label });
            }
          }
        ],
        rows: filtered,
        rowKey: principalKey,
        selectable: true,
        selectedIds,
        onSelectedIdsChange: setSelectedIds,
        onRowClick: (r) => setSelected(r)
      }
    ),
    /* @__PURE__ */ jsx(
      AddPrincipalDialog,
      {
        open: adding,
        initialFilter: type,
        access,
        appIds: rows.filter((row) => row.type === "app").map((row) => row.id),
        anchor,
        onClose: () => setAdding(false),
        onCreated: (created) => {
          setAdding(false);
          setReload((n) => n + 1);
          setSelected(created);
        }
      }
    ),
    /* @__PURE__ */ jsx(
      ManageGrantsDialog,
      {
        principals: managing ? selectedPrincipals : [],
        access,
        anchor,
        onClose: () => setManaging(false),
        onChanged: () => setReload((n) => n + 1)
      }
    ),
    /* @__PURE__ */ jsx(
      PrincipalDialog,
      {
        principal: selected,
        principals: rows,
        access,
        anchor,
        onClose: () => setSelected(null),
        onChanged: () => setReload((n) => n + 1)
      }
    )
  ] });
}
function principalsHref(path) {
  return `/apps/iam/permissions?path=${encodeURIComponent(path)}`;
}
function ExplorePermissionsTab({ context }) {
  const [permissions, setPermissions] = useState(null);
  const [query, setQuery] = useState("");
  const [error, setError] = useState(null);
  useEffect(() => {
    let cancelled = false;
    api("/apps/iam/api/permissions").then((res) => {
      if (!cancelled) setPermissions((res == null ? void 0 : res.permissions) ?? []);
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load permissions");
    });
    return () => {
      cancelled = true;
    };
  }, []);
  const filtered = useMemo(() => {
    const list = permissions ?? [];
    const q = query.trim().toLowerCase();
    if (!q) return list;
    return list.filter((p) => {
      const hay = `${p.path} ${p.category} ${(p.apps ?? []).join(" ")}`.toLowerCase();
      return hay.includes(q);
    });
  }, [permissions, query]);
  const groups = useMemo(() => {
    const map = /* @__PURE__ */ new Map();
    for (const perm of filtered) {
      const key = perm.category || "*";
      const bucket = map.get(key) ?? [];
      bucket.push(perm);
      map.set(key, bucket);
    }
    return [...map.entries()];
  }, [filtered]);
  function openHolders(path) {
    const href = principalsHref(path);
    if (typeof context.openWindow === "function") {
      void context.openWindow(href, { modal: true, size: "large" });
      return;
    }
    window.location.assign(href);
  }
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
    /* @__PURE__ */ jsx("h3", { children: PERMISSIONS_VIEW_LABEL }),
    /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Every assignable permission from GateDock and Docked Apps, grouped by category." }),
    /* @__PURE__ */ jsx("div", { className: "gd-toolbar", children: /* @__PURE__ */ jsx(
      "input",
      {
        "aria-label": "Search permissions",
        placeholder: "Search path or app",
        value: query,
        onChange: (e) => setQuery(e.target.value)
      }
    ) }),
    error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
    permissions && filtered.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No permissions match this search." }) : null,
    groups.map(([category, rows]) => /* @__PURE__ */ jsxs("section", { className: "gd-stack", children: [
      /* @__PURE__ */ jsx("h4", { className: "gd-perm-category", children: category === "*" ? "All" : `/${category}` }),
      /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: `iam.permissions.${category === "*" ? "all" : category.replace(/[^A-Za-z0-9._-]/g, "-")}`,
          exportCsv: { filename: "iam-permissions.csv" },
          columns: [
            { id: "path", header: "Permission", value: "path" },
            {
              id: "apps",
              header: "Apps",
              value: (r) => r.apps && r.apps.length > 0 ? r.apps.join(", ") : "—"
            },
            {
              id: "holders",
              header: "Holders",
              value: () => null,
              sortable: false,
              filterable: false,
              cell: (r) => /* @__PURE__ */ jsx(IconButton, { label: "Who has this permission", onClick: () => openHolders(r.path), children: /* @__PURE__ */ jsx(Search, { size: 16, "aria-hidden": "true" }) })
            }
          ],
          rows,
          rowKey: (r) => r.path
        }
      )
    ] }, category))
  ] });
}
const TYPE_LABEL = {
  user: "User",
  group: "Group",
  role: "Role",
  service_account: "Service Account"
};
function typeLabel(t) {
  return TYPE_LABEL[t] || t;
}
function PermissionPrincipalsPage({ context, permissionPath }) {
  const [holders, setHolders] = useState(null);
  const [error, setError] = useState(null);
  useEffect(() => {
    if (context.inWindow && typeof context.setTitle === "function") {
      context.setTitle(`Who has ${permissionPath}`);
    }
  }, [context, permissionPath]);
  useEffect(() => {
    let cancelled = false;
    setHolders(null);
    setError(null);
    const q = new URLSearchParams({ path: permissionPath });
    api(`/apps/iam/api/permissions/holders?${q.toString()}`).then((res) => {
      if (!cancelled) setHolders((res == null ? void 0 : res.principals) ?? []);
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load principals");
    });
    return () => {
      cancelled = true;
    };
  }, [permissionPath]);
  const grouped = useMemo(() => {
    const order = ["user", "group", "role", "service_account"];
    const map = /* @__PURE__ */ new Map();
    for (const row of holders ?? []) {
      const bucket = map.get(row.principal_type) ?? [];
      bucket.push(row);
      map.set(row.principal_type, bucket);
    }
    return order.filter((t) => (map.get(t) ?? []).length > 0).map((t) => [t, map.get(t) ?? []]).concat(
      [...map.entries()].filter(([t]) => !order.includes(t))
    );
  }, [holders]);
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(
      PageHeader,
      {
        title: "Permission holders",
        description: `Principals that have ${permissionPath}, and how they received it.`
      }
    ),
    error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
    holders && holders.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No principals have this permission." }) : null,
    grouped.map(([type, rows]) => /* @__PURE__ */ jsxs("section", { className: "gd-stack", style: { marginBottom: "1rem" }, children: [
      /* @__PURE__ */ jsxs("h3", { children: [
        typeLabel(type),
        "s"
      ] }),
      /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: `iam.permission-holders.${type.replace(/[^A-Za-z0-9._-]/g, "-")}`,
          columns: [
            {
              id: "principal",
              header: "Principal",
              value: (r) => r.display_name || r.name
            },
            {
              id: "how",
              header: "How",
              value: (r) => r.reasons.map((reason) => reason.summary).join("; "),
              cell: (r) => /* @__PURE__ */ jsx("ul", { className: "gd-reason-list", children: r.reasons.map((reason, i) => /* @__PURE__ */ jsxs("li", { children: [
                /* @__PURE__ */ jsx(Badge, { children: reason.kind }),
                " ",
                reason.summary
              ] }, `${reason.grant_path}:${i}`)) })
            }
          ],
          rows,
          rowKey: (r) => r.principal_id
        }
      )
    ] }, type))
  ] });
}
function permissionPathFromContext(path) {
  const raw = path.startsWith("/") ? path : `/${path}`;
  let url;
  try {
    url = new URL(raw, "http://gatedock.local");
  } catch {
    return null;
  }
  if (!url.pathname.startsWith("/permissions")) return null;
  const fromQuery = url.searchParams.get("path");
  if (fromQuery) return fromQuery;
  return null;
}
const TYPE_FILTERS = [
  { value: "all", label: "All" },
  { value: "user", label: "User" },
  { value: "service_account", label: "Service Account" },
  { value: "app", label: "App" }
];
function useDebouncedValue(value, delayMs) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(value), delayMs);
    return () => window.clearTimeout(timer);
  }, [value, delayMs]);
  return debounced;
}
function TokensTab({ access }) {
  const [tokens, setTokens] = useState([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [type, setType] = useState("all");
  const [query, setQuery] = useState("");
  const debouncedQuery = useDebouncedValue(query, 250);
  async function load() {
    const list = await api("/apps/iam/api/tokens");
    setTokens(list ?? []);
  }
  useEffect(() => {
    load().then(() => setLoaded(true)).catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load tokens");
      setLoaded(true);
    });
  }, []);
  const filtered = useMemo(() => {
    const q = debouncedQuery.trim().toLowerCase();
    return tokens.filter((token) => {
      if (type !== "all" && token.owner_type !== type) return false;
      if (!q) return true;
      const principal = (token.owner_name || token.owner_id || "").toLowerCase();
      const prefix = (token.prefix || "").toLowerCase();
      return principal.includes(q) || prefix.includes(q);
    });
  }, [tokens, type, debouncedQuery]);
  async function revoke(id) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to revoke token");
    } finally {
      setBusy(false);
    }
  }
  async function remove(id) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}/delete`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to delete token");
    } finally {
      setBusy(false);
    }
  }
  if (error && tokens.length === 0) return /* @__PURE__ */ jsx(ErrorState, { message: error });
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
    /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "All tokens across users, service accounts, and apps. This list never creates tokens." }),
    /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
      /* @__PURE__ */ jsxs("label", { children: [
        "Principal type",
        " ",
        /* @__PURE__ */ jsx(Select, { "aria-label": "Principal type", value: type, onChange: (e) => setType(e.target.value), children: TYPE_FILTERS.map((opt) => /* @__PURE__ */ jsx("option", { value: opt.value, children: opt.label }, opt.value)) })
      ] }),
      /* @__PURE__ */ jsx(
        "input",
        {
          "aria-label": "Search tokens",
          placeholder: "Search principal name or token prefix",
          value: query,
          onChange: (e) => setQuery(e.target.value)
        }
      )
    ] }),
    error ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: error }) : null,
    !loaded ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Loading tokens…" }) : tokens.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No API tokens yet." }) : filtered.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No matching tokens." }) : /* @__PURE__ */ jsx(
      TokenList,
      {
        tokens: filtered,
        busy,
        canAct: access.permissions.tokens_revoke,
        showPrincipal: true,
        showScopes: true,
        principalType: (token) => typeLabel$1(token.owner_type || ""),
        onRevoke: (id) => void revoke(id),
        onDelete: (id) => void remove(id)
      }
    )
  ] });
}
function SigningKeysTab() {
  const [status, setStatus] = useState(null);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  async function load() {
    const next = await api("/apps/iam/api/assertion-keys");
    setStatus(next);
  }
  useEffect(() => {
    load().catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load signing keys");
    });
  }, []);
  async function rotateNow() {
    const ok = window.confirm(
      "Rotate the Gateway assertion signing key now? The current key is dropped immediately. Docked Apps will reject assertions until they refetch the JWKS."
    );
    if (!ok) return;
    setBusy(true);
    setError(null);
    try {
      const next = await api("/apps/iam/api/assertion-keys/rotate", { method: "POST" });
      setStatus(next);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to rotate signing key");
    } finally {
      setBusy(false);
    }
  }
  if (error && !status) return /* @__PURE__ */ jsx(ErrorState, { message: error });
  if (!status) return /* @__PURE__ */ jsx("p", { children: "Loading signing keys…" });
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
    /* @__PURE__ */ jsx("h3", { children: SIGNING_KEYS_VIEW_LABEL }),
    error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
    /* @__PURE__ */ jsx("p", { children: "The Gateway signs every Docked App assertion with the current Ed25519 key. The JWKS publishes the current key and, during rotation, the next and previous keys." }),
    /* @__PURE__ */ jsxs("dl", { children: [
      /* @__PURE__ */ jsx("dt", { children: "Current kid" }),
      /* @__PURE__ */ jsx("dd", { children: /* @__PURE__ */ jsx("code", { children: status.current_kid }) }),
      status.next_kid ? /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsx("dt", { children: "Next kid" }),
        /* @__PURE__ */ jsx("dd", { children: /* @__PURE__ */ jsx("code", { children: status.next_kid }) })
      ] }) : null,
      status.previous_kid ? /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsx("dt", { children: "Previous kid" }),
        /* @__PURE__ */ jsx("dd", { children: /* @__PURE__ */ jsx("code", { children: status.previous_kid }) })
      ] }) : null,
      /* @__PURE__ */ jsx("dt", { children: "Automatic rotation" }),
      /* @__PURE__ */ jsx("dd", { children: status.pinned ? "Disabled (operator-managed key)" : status.rotation_enabled ? "Enabled" : "Disabled" }),
      status.rotate_every ? /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsx("dt", { children: "Rotate every" }),
        /* @__PURE__ */ jsx("dd", { children: status.rotate_every })
      ] }) : null,
      status.next_rotation_at ? /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsx("dt", { children: "Next rotation" }),
        /* @__PURE__ */ jsx("dd", { children: status.next_rotation_at })
      ] }) : null
    ] }),
    /* @__PURE__ */ jsx("div", { children: /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy || status.pinned, onClick: () => void rotateNow(), children: "Rotate signing key now" }) }),
    status.pinned ? /* @__PURE__ */ jsx("p", { children: "This Gateway uses a pinned assertion key from configuration. Remove that key to enable rotation." }) : /* @__PURE__ */ jsx("p", { children: "Emergency rotation drops the old key immediately. Apps fail closed until they refetch JWKS on an unknown kid." })
  ] });
}
function IamApp({ context }) {
  var _a;
  const [tab, setTab] = useState(0);
  const [access, setAccess] = useState(EMPTY_ACCESS);
  const [accessError, setAccessError] = useState(null);
  const holdersPath = permissionPathFromContext(context.path || "/");
  const onHoldersPage = (context.path || "").split("?")[0] === "/permissions";
  useEffect(() => {
    let cancelled = false;
    loadIAMAccess().then((next) => {
      if (!cancelled) {
        setAccess(next);
        setAccessError(null);
      }
    }).catch((e) => {
      if (!cancelled) setAccessError(e instanceof Error ? e.message : "Failed to load IAM access");
    });
    return () => {
      cancelled = true;
    };
  }, []);
  const tabs = useMemo(() => {
    const next = [];
    if (access.permissions.directory_read) {
      next.push({ id: "directory", label: PRINCIPALS_VIEW_LABEL });
      next.push({ id: "permissions", label: PERMISSIONS_VIEW_LABEL });
    }
    if (access.permissions.tokens_read) {
      next.push({ id: "tokens", label: "All tokens" });
    }
    if (access.permissions.signing_keys_manage) {
      next.push({ id: "signing", label: SIGNING_KEYS_VIEW_LABEL });
    }
    return next;
  }, [access]);
  const active = Math.min(tab, Math.max(tabs.length - 1, 0));
  const activeId = (_a = tabs[active]) == null ? void 0 : _a.id;
  if (onHoldersPage) {
    if (!holdersPath) {
      return /* @__PURE__ */ jsx("div", { className: "gd-app", children: /* @__PURE__ */ jsx(PageHeader, { title: "Permission holders", description: "Add a path query parameter to inspect one permission." }) });
    }
    return /* @__PURE__ */ jsx(PermissionPrincipalsPage, { context, permissionPath: holdersPath });
  }
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(PageHeader, { title: "Users & Permissions" }),
    accessError ? /* @__PURE__ */ jsx(ErrorState, { message: accessError }) : null,
    tabs.length === 0 && !accessError ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "You can open IAM Admin, but you do not have a Directory, token, or signing-key permission." }) : null,
    tabs.length > 0 ? /* @__PURE__ */ jsx(Tabs, { labels: tabs.map((item) => item.label), active, onChange: setTab }) : null,
    /* @__PURE__ */ jsxs(Panel, { children: [
      activeId === "directory" ? /* @__PURE__ */ jsx(PrincipalsTab, { access }) : null,
      activeId === "permissions" ? /* @__PURE__ */ jsx(ExplorePermissionsTab, { context }) : null,
      activeId === "tokens" ? /* @__PURE__ */ jsx(TokensTab, { access }) : null,
      activeId === "signing" ? /* @__PURE__ */ jsx(SigningKeysTab, {}) : null
    ] })
  ] });
}
const app = createMountedApp("iam", (context) => /* @__PURE__ */ jsx(IamApp, { context }));
const mount = app.mount;
const unmount = app.unmount;
export {
  mount,
  unmount
};
