var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx, Fragment } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { forwardRef, createElement, useRef, useState, useCallback, useEffect } from "react";
import { DataGrid, Badge, IconButton, Dialog } from "@gatedock/ui";
const css = '/* Shared look for Core Docked Apps. Colors match the Console content pane. */\n:host {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  display: block;\n  min-height: 100%;\n}\n\n.gd-app {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  box-sizing: border-box;\n  padding: 1rem 1.25rem 2rem;\n  color: var(--gd-slate);\n  background: var(--gd-bg);\n  font-family: "IBM Plex Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 14px;\n  line-height: 1.45;\n  min-height: 100%;\n}\n\n.gd-app *,\n.gd-app *::before,\n.gd-app *::after {\n  box-sizing: border-box;\n}\n\n.gd-page-header {\n  margin: 0 0 1rem;\n}\n\n.gd-page-header h1 {\n  font-family: "DM Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 1.25rem;\n  font-weight: 650;\n  margin: 0 0 0.35rem;\n}\n\n.gd-page-header p {\n  margin: 0;\n  color: var(--gd-muted);\n}\n\n.gd-tabs {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 1rem;\n}\n\n.gd-tabs button {\n  border: 1px solid var(--gd-line);\n  background: #fff;\n  padding: 0.4rem 0.75rem;\n  border-radius: 6px;\n  cursor: pointer;\n  font: inherit;\n  font-weight: 600;\n  color: var(--gd-slate);\n}\n\n.gd-tabs button.active {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-panel {\n  background: #fff;\n  border: 1px solid var(--gd-line);\n  border-radius: 8px;\n  padding: 1rem;\n}\n\n.gd-toolbar {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 0.75rem;\n  align-items: center;\n}\n\n.gd-row {\n  display: flex;\n  gap: 1rem;\n  flex-wrap: wrap;\n}\n\n.gd-col {\n  flex: 1;\n  min-width: 240px;\n}\n\n.gd-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #fff;\n  color: var(--gd-slate);\n  cursor: pointer;\n}\n\n.gd-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-btn-primary {\n  background: var(--gd-sky);\n  color: #fff;\n  border-color: var(--gd-sky);\n}\n\n.gd-btn-primary:hover:not(:disabled) {\n  background: var(--gd-sky-dim);\n  border-color: var(--gd-sky-dim);\n}\n\n.gd-btn.active,\n.gd-btn.active:hover:not(:disabled) {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-audit-toolbar {\n  display: flex;\n  gap: 0.65rem;\n  flex-wrap: wrap;\n  align-items: center;\n}\n\n.gd-audit-refresh {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.35rem;\n  font-size: 0.75rem;\n  padding: 0.3rem 0.55rem;\n}\n\n.gd-audit-token {\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.8em;\n}\n\n.gd-switch {\n  display: inline-flex;\n  align-items: center;\n  justify-self: start;\n  gap: 0.4rem;\n  border: 0;\n  background: transparent;\n  color: var(--gd-slate);\n  font: inherit;\n  font-size: 0.75rem;\n  font-weight: 600;\n  cursor: pointer;\n  padding: 0.15rem 0.1rem;\n}\n\n.gd-switch:focus-visible {\n  outline: 2px solid var(--gd-sky);\n  outline-offset: 2px;\n}\n\n.gd-switch-track {\n  position: relative;\n  width: 1.85rem;\n  height: 1.05rem;\n  border-radius: 999px;\n  background: #cbd5e1;\n  transition: background-color 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-track {\n  background: var(--gd-sky);\n}\n\n.gd-switch-thumb {\n  position: absolute;\n  top: 0.12rem;\n  left: 0.12rem;\n  width: 0.8rem;\n  height: 0.8rem;\n  border-radius: 50%;\n  background: #fff;\n  transition: transform 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-thumb {\n  transform: translateX(0.8rem);\n}\n\n@media (prefers-reduced-motion: reduce) {\n  .gd-switch-track,\n  .gd-switch-thumb {\n    transition: none;\n  }\n}\n\n.gd-field {\n  display: grid;\n  gap: 0.2rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea,\n.gd-toolbar input,\n.gd-toolbar select {\n  padding: 0.45rem 0.6rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  font: inherit;\n  font-weight: 400;\n  color: var(--gd-slate);\n  background: #fff;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea {\n  box-sizing: border-box;\n  width: 100%;\n  max-width: 100%;\n}\n\n.gd-field textarea {\n  min-height: 4.5rem;\n  resize: vertical;\n  font-family: ui-monospace, monospace;\n  font-size: 0.8rem;\n}\n\n.gd-field-hint {\n  color: var(--gd-muted);\n  font-weight: 400;\n  font-size: 0.75rem;\n}\n\n.gd-field-error {\n  color: #b91c1c;\n  font-weight: 600;\n  font-size: 0.75rem;\n}\n\n.gd-form-section {\n  display: grid;\n  gap: 0.65rem;\n  margin: 0;\n  padding: 0;\n  border: 0;\n}\n\n.gd-form-section + .gd-form-section {\n  /* Dialog body already gaps children by 0.65rem; this brings the break to ~1.25rem. */\n  margin-top: 0.6rem;\n  padding-top: 0.5rem;\n  border-top: 1px solid var(--gd-line);\n}\n\n.gd-form-section legend {\n  display: block;\n  width: 100%;\n  font-size: 1.08rem;\n  font-weight: 600;\n  padding: 0;\n  color: var(--gd-slate);\n}\n\n.gd-chip-row {\n  display: flex;\n  flex-wrap: wrap;\n  gap: 0.35rem;\n}\n\n.gd-tag-columns {\n  display: grid;\n  grid-template-columns: 1fr 1fr;\n  gap: 1rem;\n  align-items: start;\n}\n\n.gd-tag-add {\n  display: flex;\n  align-items: center;\n  gap: 0.35rem;\n  margin-top: 0.35rem;\n}\n\n.gd-grid-dialog .gd-tag-add .gd-tag-input {\n  width: 8.5rem;\n  max-width: calc(100% - 2.2rem);\n  flex: 0 0 8.5rem;\n  padding: 0.25rem 0.4rem;\n  font-size: 0.8rem;\n}\n\n.gd-tag-add-btn {\n  width: 1.7rem;\n  height: 1.7rem;\n  padding: 0;\n  display: inline-flex;\n  align-items: center;\n  justify-content: center;\n  flex: 0 0 auto;\n}\n\n.gd-tag-confirm {\n  margin-top: 0.4rem;\n}\n\n.gd-tag-confirm p {\n  margin: 0 0 0.35rem;\n}\n\n.gd-tag-confirm-actions {\n  display: flex;\n  gap: 0.35rem;\n}\n\n.gd-consoles-grid .gd-table {\n  table-layout: fixed;\n  width: 100%;\n  max-width: 100%;\n}\n\n.gd-consoles-grid .gd-table th {\n  white-space: normal;\n}\n\n.gd-consoles-grid .gd-table th,\n.gd-consoles-grid .gd-table td {\n  overflow: hidden;\n  text-overflow: ellipsis;\n}\n\n@media (max-width: 720px) {\n  .gd-tag-columns {\n    grid-template-columns: 1fr;\n  }\n}\n\n.gd-table-wrap {\n  overflow: auto;\n}\n\n.gd-table {\n  width: 100%;\n  border-collapse: collapse;\n  font-size: 0.875rem;\n}\n\n.gd-table th,\n.gd-table td {\n  text-align: left;\n  padding: 0.5rem;\n  border-bottom: 1px solid var(--gd-line);\n  vertical-align: top;\n}\n\n.gd-table th {\n  font-size: 0.75rem;\n  text-transform: uppercase;\n  letter-spacing: 0.04em;\n  color: var(--gd-muted);\n}\n\n.gd-table tbody tr.clickable {\n  cursor: pointer;\n}\n\n.gd-table tbody tr.clickable:hover {\n  background: #f8fafc;\n}\n\n.gd-table tbody tr.gd-selected {\n  background: #e0f2fe;\n}\n\n.gd-muted {\n  color: var(--gd-muted);\n}\n\n.gd-inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-tooltip {\n  border-bottom: 1px dotted var(--gd-muted);\n  cursor: help;\n}\n\n.gd-badge {\n  display: inline-block;\n  padding: 0.1rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n  font-size: 0.75rem;\n}\n\n.gd-badge.ok {\n  background: #dcfce7;\n}\n\n.gd-badge.bad {\n  background: #fee2e2;\n}\n\n.gd-badge.warn {\n  background: #fef9c3;\n}\n\n.gd-empty,\n.gd-error {\n  padding: 1rem;\n  border-radius: 8px;\n  border: 1px solid var(--gd-line);\n  background: #fff;\n}\n\n.gd-error {\n  border-color: #fecaca;\n  background: #fef2f2;\n  color: #991b1b;\n}\n\n.gd-listbox {\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  min-height: 180px;\n  max-height: 280px;\n  overflow: auto;\n  background: #fff;\n}\n\n.gd-listbox button {\n  display: block;\n  width: 100%;\n  text-align: left;\n  padding: 0.4rem 0.6rem;\n  cursor: pointer;\n  border: 0;\n  border-bottom: 1px solid #f1f5f9;\n  background: transparent;\n  font: inherit;\n  color: inherit;\n}\n\n.gd-listbox button:hover,\n.gd-listbox button.sel {\n  background: #e0f2fe;\n}\n\n.gd-listbox button.inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-method {\n  font-family: ui-monospace, monospace;\n  font-size: 0.75rem;\n  font-weight: 700;\n  padding: 0.15rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n}\n\n.gd-method.get {\n  background: #dbeafe;\n  color: #1e40af;\n}\n\n.gd-method.post {\n  background: #dcfce7;\n  color: #166534;\n}\n\n.gd-method.put,\n.gd-method.patch {\n  background: #fef9c3;\n  color: #854d0e;\n}\n\n.gd-method.delete {\n  background: #fee2e2;\n  color: #991b1b;\n}\n\n.gd-op-row {\n  display: flex;\n  gap: 0.75rem;\n  align-items: center;\n  flex-wrap: wrap;\n  margin: 0.35rem 0;\n}\n\n.gd-op-path {\n  font-family: ui-monospace, monospace;\n  font-size: 0.875rem;\n}\n\n.gd-try-form {\n  flex-basis: 100%;\n  display: grid;\n  gap: 0.5rem;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #f8fafc;\n}\n\n.gd-try-actions {\n  display: flex;\n  gap: 0.5rem;\n}\n\n.gd-try-out {\n  background: #0f172a;\n  color: #e2e8f0;\n  padding: 0.75rem;\n  border-radius: 6px;\n  overflow: auto;\n  font-size: 0.8rem;\n  max-height: 220px;\n  flex-basis: 100%;\n  white-space: pre-wrap;\n}\n\n.gd-stack {\n  display: grid;\n  gap: 0.75rem;\n}\n\n.gd-inline-form {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  align-items: end;\n  margin-bottom: 0.75rem;\n}\n\n.gd-advanced {\n  flex: 1 1 100%;\n  min-width: 16rem;\n}\n\n.gd-advanced summary {\n  cursor: pointer;\n  font-weight: 600;\n  margin-bottom: 0.4rem;\n}\n\n.gd-advanced .gd-field {\n  max-width: 36rem;\n}\n\n.gd-meta-facts {\n  display: grid;\n  gap: 0.35rem;\n  margin: 0 0 0.75rem;\n}\n\n.gd-meta-facts div {\n  display: grid;\n  grid-template-columns: 8.5rem 1fr;\n  gap: 0.5rem;\n}\n\n.gd-meta-facts dt {\n  margin: 0;\n  color: var(--gd-muted);\n  font-weight: 600;\n}\n\n.gd-meta-facts dd {\n  margin: 0;\n  overflow-wrap: anywhere;\n}\n\n.gd-json {\n  margin: 0;\n  max-height: 24rem;\n  overflow: auto;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: var(--gd-slate);\n  color: #e2e8f0;\n  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;\n  font-size: 0.8rem;\n  line-height: 1.45;\n  white-space: pre;\n}\n\n.gd-json-key {\n  color: #7dd3fc;\n}\n\n.gd-json-string {\n  color: #86efac;\n}\n\n.gd-json-number {\n  color: #fde68a;\n}\n\n.gd-json-literal {\n  color: #c4b5fd;\n}\n\n.gd-json-punct {\n  color: #cbd5e1;\n}\n\n.gd-perm-category {\n  margin: 0.25rem 0 0;\n  font-size: 0.95rem;\n}\n\n.gd-reason-list {\n  margin: 0;\n  padding-left: 1.1rem;\n}\n\n.gd-reason-list li {\n  margin: 0.15rem 0;\n}\n';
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
const __iconNode$4 = [
  ["circle", { cx: "12", cy: "12", r: "10", key: "1mglay" }],
  ["line", { x1: "12", x2: "12", y1: "8", y2: "12", key: "1pkeuh" }],
  ["line", { x1: "12", x2: "12.01", y1: "16", y2: "16", key: "4dfq90" }]
];
const CircleAlert = createLucideIcon("circle-alert", __iconNode$4);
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
      d: "M15 14c.2-1 .7-1.7 1.5-2.5 1-.9 1.5-2.2 1.5-3.5A6 6 0 0 0 6 8c0 1 .2 2.2 1.5 3.5.7.7 1.3 1.5 1.5 2.5",
      key: "1gvzjb"
    }
  ],
  ["path", { d: "M9 18h6", key: "x1upvd" }],
  ["path", { d: "M10 22h4", key: "ceow96" }]
];
const Lightbulb = createLucideIcon("lightbulb", __iconNode$3);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$2 = [
  [
    "path",
    {
      d: "M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z",
      key: "1a8usu"
    }
  ],
  ["path", { d: "m15 5 4 4", key: "1mk7zo" }]
];
const Pencil = createLucideIcon("pencil", __iconNode$2);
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
  return /* @__PURE__ */ jsxs("label", { className: "gd-field", children: [
    label,
    children,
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
      const text = source.slice(i, Math.min(j, source.length));
      let k = Math.min(j, source.length);
      while (k < source.length && SPACE.has(source[k])) k += 1;
      tokens.push({ kind: source[k] === ":" ? "key" : "string", text });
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
function appFormErrors(form) {
  const errors = {};
  if (!form.id.trim()) errors.id = "App ID is required.";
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
  return app2.healthy ? "healthy" : "down";
}
const DISABLED_REFRESH_TITLE = "Enable this Docked App to refresh";
function appIsEnabled(app2) {
  return (app2 == null ? void 0 : app2.enabled) !== false;
}
function refreshMetadataTitle(enabled) {
  return enabled === false ? DISABLED_REFRESH_TITLE : "Refresh metadata";
}
const emptyForm$1 = {
  id: "sandbox",
  baseURL: "http://localhost:9090",
  metadataURL: "",
  navPrefix: "",
  enabled: true
};
function parseDiscovery(raw) {
  try {
    return JSON.parse(raw || "{}");
  } catch {
    return {};
  }
}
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
  var _a;
  const rootRef = useRef(null);
  const addRef = useRef(null);
  const editRefs = useRef(/* @__PURE__ */ new Map());
  const viewButtonRef = useRef(null);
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
  const [viewId, setViewId] = useState(null);
  const [metadata, setMetadata] = useState(null);
  const [metadataError, setMetadataError] = useState(null);
  const [copied, setCopied] = useState(false);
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
    var _a2, _b;
    closeMetadata();
    setReturnFocus(editRefs.current.get(app2.id) ?? null);
    setEditing(app2.id);
    setForm({
      id: app2.id,
      baseURL: app2.base_url || "",
      metadataURL: app2.metadata_url || "",
      navPrefix: app2.nav_prefix || "",
      enabled: app2.enabled !== false
    });
    setAdvancedOpen(Boolean(((_a2 = app2.metadata_url) == null ? void 0 : _a2.trim()) || ((_b = app2.nav_prefix) == null ? void 0 : _b.trim())));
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
    const field = (_a2 = problem.closest("label")) == null ? void 0 : _a2.querySelector("input, select, textarea");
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
      setBusy(false);
    }
  }
  async function saveForm() {
    const errors = appFormErrors(form);
    if (!appFormValid(form)) {
      setFieldErrors(errors);
      setSaveFailed(true);
      if (errors.metadataURL) setAdvancedOpen(true);
      return;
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
            nav_prefix: form.navPrefix || "",
            enabled: form.enabled
          })
        });
      } else if (editing) {
        await api(`/apps/inventory/api/apps/${encodeURIComponent(editing)}`, {
          method: "PATCH",
          body: JSON.stringify({
            base_url: form.baseURL.trim(),
            metadata_url: form.metadataURL.trim(),
            nav_prefix: form.navPrefix || "",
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
  async function removeApp(id) {
    if (!window.confirm("Remove?")) return;
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${id}`, { method: "DELETE" });
      if (editing === id) closeForm();
      if (viewId === id) closeMetadata();
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to remove Docked App");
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
  async function copyMetadata() {
    if ((metadata == null ? void 0 : metadata.document) == null) return;
    try {
      await navigator.clipboard.writeText(prettyJSON(metadata.document));
      setCopied(true);
    } catch (e) {
      setMetadataError(e instanceof Error ? e.message : "Copy failed");
    }
  }
  const metadataJSON = (metadata == null ? void 0 : metadata.document) == null ? "" : prettyJSON(metadata.document);
  const idLocked = editing !== null && editing !== "new";
  const formTitle = editing === "new" ? "Add Docked App" : "Edit Docked App";
  const viewDisabled = viewId !== null && !appIsEnabled(apps.find((app2) => app2.id === viewId));
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", ref: rootRef, children: [
    /* @__PURE__ */ jsx(PageHeader, { title: "Docked Apps" }),
    /* @__PURE__ */ jsxs(Panel, { children: [
      /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
        /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void refreshAll(), children: "Refresh Discovery" }),
        /* @__PURE__ */ jsx(Button, { ref: addRef, disabled: busy, onClick: startAdd, children: "Add Docked App" })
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
              value: (a) => parseDiscovery(a.discovery_json).name || a.id
            },
            {
              id: "version",
              header: "Version",
              value: (a) => a.version || parseDiscovery(a.discovery_json).version || "—"
            },
            {
              id: "ui_mode",
              header: "UI Mode",
              value: (a) => a.default_ui_mode || parseDiscovery(a.discovery_json).defaultUIMode || "—",
              filter: { type: "select" }
            },
            {
              id: "health",
              header: "Health",
              value: (a) => healthLabel(a),
              filter: { type: "select", options: ["healthy", "down", "disabled"] },
              cell: (a) => {
                const label = healthLabel(a);
                const tone = label === "disabled" ? "neutral" : label === "healthy" ? "success" : "danger";
                return /* @__PURE__ */ jsx(Badge, { tone, children: label });
              }
            },
            {
              id: "stale",
              header: "Stale",
              value: (a) => a.stale ? "stale" : "fresh",
              cell: (a) => /* @__PURE__ */ jsx(Badge, { tone: a.stale ? "warning" : "success", children: a.stale ? "stale" : "fresh" })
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
                  /* @__PURE__ */ jsx(IconButton, { label: "Remove Docked App", disabled: busy, onClick: () => void removeApp(a.id), children: /* @__PURE__ */ jsx(Trash2, { size: 16, "aria-hidden": "true" }) })
                ] })
              ] })
            }
          ],
          rows: apps,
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
            /* @__PURE__ */ jsx(Field, { label: "App ID", error: fieldErrors.id, children: /* @__PURE__ */ jsx(
              TextInput,
              {
                value: form.id,
                disabled: idLocked,
                onChange: (e) => patchForm({ id: e.target.value }),
                onKeyDown: onFormKeyDown
              }
            ) }),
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
            /* @__PURE__ */ jsx("span", { className: "gd-field-hint", children: "Disabled Docked Apps stay in the inventory and drop out of navigation." })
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
                /* @__PURE__ */ jsx(Field, { label: "Optional nav_prefix", children: /* @__PURE__ */ jsx(
                  TextInput,
                  {
                    value: form.navPrefix,
                    onChange: (e) => patchForm({ navPrefix: e.target.value }),
                    onKeyDown: onFormKeyDown
                  }
                ) })
              ]
            }
          )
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
          /* @__PURE__ */ jsx(Button, { disabled: busy || (metadata == null ? void 0 : metadata.document) == null, onClick: () => void copyMetadata(), children: copied ? "Copied" : "Copy" }),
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
              /* @__PURE__ */ jsx("dd", { children: (metadata == null ? void 0 : metadata.metadata_url) || (((_a = apps.find((app2) => app2.id === viewId)) == null ? void 0 : _a.core) ? "Built-In" : "—") })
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
  const text = message.toLowerCase();
  if (text.includes("display_name")) return "display_name";
  if (text.includes("prefix") || text.includes("overlap")) return "prefix";
  if (text.includes("default_app")) return "default_app";
  if (text.includes("nav_tags") || text.includes("both") || text.includes("slug")) return "nav_tags";
  if (text.includes("direct_paths")) return "direct_paths";
  if (text.includes("path must") || text.includes("served by gatedock") || text.includes("script_module") || text.includes("stylesheet")) {
    if (looksBadPath(form.script_module)) return "script_module";
    if (looksBadPath(form.stylesheet)) return "stylesheet";
    return form.stylesheet.trim() && !form.script_module.trim() ? "stylesheet" : "script_module";
  }
  if (text.includes("id ")) return "id";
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
    const field = (_a = error2.closest("label")) == null ? void 0 : _a.querySelector("input, select, textarea");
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
      /* @__PURE__ */ jsx("div", { className: "gd-toolbar", children: /* @__PURE__ */ jsx(Button, { ref: addRef, variant: "primary", disabled: busy, onClick: startCreate, children: "Add Web Console" }) }),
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
            /* @__PURE__ */ jsx("legend", { children: "Basics" }),
            /* @__PURE__ */ jsx(Field, { label: "Id", hint: "Lowercase slug. The built-in id cannot change.", error: fieldErrors.id, children: /* @__PURE__ */ jsx(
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
            /* @__PURE__ */ jsx("legend", { children: "Navigation & legacy" }),
            /* @__PURE__ */ jsx(
              Field,
              {
                label: "Default Docked App",
                hint: "Docked App that serves any path under this Web Console's prefix that isn't a Web Console page.",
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
