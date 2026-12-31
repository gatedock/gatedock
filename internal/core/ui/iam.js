var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx, Fragment } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { useState, useEffect, forwardRef, useMemo } from "react";
import { DataGrid, Badge } from "@gatedock/ui";
const css = '/* Shared look for Core Docked Apps. Colors match the Console content pane. */\n:host {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  display: block;\n  min-height: 100%;\n}\n\n.gd-app {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  box-sizing: border-box;\n  padding: 1rem 1.25rem 2rem;\n  color: var(--gd-slate);\n  background: var(--gd-bg);\n  font-family: "IBM Plex Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 14px;\n  line-height: 1.45;\n  min-height: 100%;\n}\n\n.gd-app *,\n.gd-app *::before,\n.gd-app *::after {\n  box-sizing: border-box;\n}\n\n.gd-page-header {\n  margin: 0 0 1rem;\n}\n\n.gd-page-header h1 {\n  font-family: "DM Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 1.25rem;\n  font-weight: 650;\n  margin: 0 0 0.35rem;\n}\n\n.gd-page-header p {\n  margin: 0;\n  color: var(--gd-muted);\n}\n\n.gd-tabs {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 1rem;\n}\n\n.gd-tabs button {\n  border: 1px solid var(--gd-line);\n  background: #fff;\n  padding: 0.4rem 0.75rem;\n  border-radius: 6px;\n  cursor: pointer;\n  font: inherit;\n  font-weight: 600;\n  color: var(--gd-slate);\n}\n\n.gd-tabs button.active {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-panel {\n  background: #fff;\n  border: 1px solid var(--gd-line);\n  border-radius: 8px;\n  padding: 1rem;\n}\n\n.gd-toolbar {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 0.75rem;\n  align-items: center;\n}\n\n.gd-row {\n  display: flex;\n  gap: 1rem;\n  flex-wrap: wrap;\n}\n\n.gd-col {\n  flex: 1;\n  min-width: 240px;\n}\n\n.gd-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #fff;\n  color: var(--gd-slate);\n  cursor: pointer;\n}\n\n.gd-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-btn-primary {\n  background: var(--gd-sky);\n  color: #fff;\n  border-color: var(--gd-sky);\n}\n\n.gd-btn-primary:hover:not(:disabled) {\n  background: var(--gd-sky-dim);\n  border-color: var(--gd-sky-dim);\n}\n\n.gd-btn.active,\n.gd-btn.active:hover:not(:disabled) {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-audit-toolbar {\n  display: flex;\n  gap: 0.65rem;\n  flex-wrap: wrap;\n  align-items: center;\n}\n\n.gd-audit-refresh {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.35rem;\n  font-size: 0.75rem;\n  padding: 0.3rem 0.55rem;\n}\n\n.gd-audit-token {\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.8em;\n}\n\n.gd-switch {\n  display: inline-flex;\n  align-items: center;\n  justify-self: start;\n  gap: 0.4rem;\n  border: 0;\n  background: transparent;\n  color: var(--gd-slate);\n  font: inherit;\n  font-size: 0.75rem;\n  font-weight: 600;\n  cursor: pointer;\n  padding: 0.15rem 0.1rem;\n}\n\n.gd-switch:focus-visible {\n  outline: 2px solid var(--gd-sky);\n  outline-offset: 2px;\n}\n\n.gd-switch-track {\n  position: relative;\n  width: 1.85rem;\n  height: 1.05rem;\n  border-radius: 999px;\n  background: #cbd5e1;\n  transition: background-color 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-track {\n  background: var(--gd-sky);\n}\n\n.gd-switch-thumb {\n  position: absolute;\n  top: 0.12rem;\n  left: 0.12rem;\n  width: 0.8rem;\n  height: 0.8rem;\n  border-radius: 50%;\n  background: #fff;\n  transition: transform 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-thumb {\n  transform: translateX(0.8rem);\n}\n\n@media (prefers-reduced-motion: reduce) {\n  .gd-switch-track,\n  .gd-switch-thumb {\n    transition: none;\n  }\n}\n\n.gd-field {\n  display: grid;\n  gap: 0.2rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea,\n.gd-toolbar input,\n.gd-toolbar select {\n  padding: 0.45rem 0.6rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  font: inherit;\n  font-weight: 400;\n  color: var(--gd-slate);\n  background: #fff;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea {\n  box-sizing: border-box;\n  width: 100%;\n  max-width: 100%;\n}\n\n.gd-field textarea {\n  min-height: 4.5rem;\n  resize: vertical;\n  font-family: ui-monospace, monospace;\n  font-size: 0.8rem;\n}\n\n.gd-field-hint {\n  color: var(--gd-muted);\n  font-weight: 400;\n  font-size: 0.75rem;\n}\n\n.gd-field-error {\n  color: #b91c1c;\n  font-weight: 600;\n  font-size: 0.75rem;\n}\n\n.gd-form-section {\n  display: grid;\n  gap: 0.65rem;\n  margin: 0;\n  padding: 0;\n  border: 0;\n}\n\n.gd-form-section + .gd-form-section {\n  /* Dialog body already gaps children by 0.65rem; this brings the break to ~1.25rem. */\n  margin-top: 0.6rem;\n  padding-top: 0.5rem;\n  border-top: 1px solid var(--gd-line);\n}\n\n.gd-form-section legend {\n  display: block;\n  width: 100%;\n  font-size: 1.08rem;\n  font-weight: 600;\n  padding: 0;\n  margin: 0 0 0.65rem;\n  color: var(--gd-slate);\n}\n\n.gd-chip-row {\n  display: flex;\n  flex-wrap: wrap;\n  gap: 0.35rem;\n}\n\n.gd-tag-columns {\n  display: grid;\n  grid-template-columns: 1fr 1fr;\n  gap: 1rem;\n  align-items: start;\n}\n\n.gd-tag-add {\n  display: flex;\n  align-items: center;\n  gap: 0.35rem;\n  margin-top: 0.35rem;\n}\n\n.gd-grid-dialog .gd-tag-add .gd-tag-input {\n  width: 8.5rem;\n  max-width: calc(100% - 2.2rem);\n  flex: 0 0 8.5rem;\n  padding: 0.25rem 0.4rem;\n  font-size: 0.8rem;\n}\n\n.gd-tag-add-btn {\n  width: 1.7rem;\n  height: 1.7rem;\n  padding: 0;\n  display: inline-flex;\n  align-items: center;\n  justify-content: center;\n  flex: 0 0 auto;\n}\n\n.gd-tag-confirm {\n  margin-top: 0.4rem;\n}\n\n.gd-tag-confirm p {\n  margin: 0 0 0.35rem;\n}\n\n.gd-tag-confirm-actions {\n  display: flex;\n  gap: 0.35rem;\n}\n\n.gd-consoles-grid .gd-table {\n  table-layout: fixed;\n  width: 100%;\n  max-width: 100%;\n}\n\n.gd-consoles-grid .gd-table th {\n  white-space: normal;\n}\n\n.gd-consoles-grid .gd-table th,\n.gd-consoles-grid .gd-table td {\n  overflow: hidden;\n  text-overflow: ellipsis;\n}\n\n@media (max-width: 720px) {\n  .gd-tag-columns {\n    grid-template-columns: 1fr;\n  }\n}\n\n.gd-table-wrap {\n  overflow: auto;\n}\n\n.gd-table {\n  width: 100%;\n  border-collapse: collapse;\n  font-size: 0.875rem;\n}\n\n.gd-table th,\n.gd-table td {\n  text-align: left;\n  padding: 0.5rem;\n  border-bottom: 1px solid var(--gd-line);\n  vertical-align: top;\n}\n\n.gd-table th {\n  font-size: 0.75rem;\n  text-transform: uppercase;\n  letter-spacing: 0.04em;\n  color: var(--gd-muted);\n}\n\n.gd-table tbody tr.clickable {\n  cursor: pointer;\n}\n\n.gd-table tbody tr.clickable:hover {\n  background: #f8fafc;\n}\n\n.gd-table tbody tr.gd-selected {\n  background: #e0f2fe;\n}\n\n.gd-muted {\n  color: var(--gd-muted);\n}\n\n.gd-inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-tooltip {\n  border-bottom: 1px dotted var(--gd-muted);\n  cursor: help;\n}\n\n.gd-badge {\n  display: inline-block;\n  padding: 0.1rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n  font-size: 0.75rem;\n}\n\n.gd-badge.ok {\n  background: #dcfce7;\n}\n\n.gd-badge.bad {\n  background: #fee2e2;\n}\n\n.gd-badge.warn {\n  background: #fef9c3;\n}\n\n.gd-empty,\n.gd-error {\n  padding: 1rem;\n  border-radius: 8px;\n  border: 1px solid var(--gd-line);\n  background: #fff;\n}\n\n.gd-error {\n  border-color: #fecaca;\n  background: #fef2f2;\n  color: #991b1b;\n}\n\n.gd-listbox {\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  min-height: 180px;\n  max-height: 280px;\n  overflow: auto;\n  background: #fff;\n}\n\n.gd-listbox button {\n  display: block;\n  width: 100%;\n  text-align: left;\n  padding: 0.4rem 0.6rem;\n  cursor: pointer;\n  border: 0;\n  border-bottom: 1px solid #f1f5f9;\n  background: transparent;\n  font: inherit;\n  color: inherit;\n}\n\n.gd-listbox button:hover,\n.gd-listbox button.sel {\n  background: #e0f2fe;\n}\n\n.gd-listbox button.inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-method {\n  font-family: ui-monospace, monospace;\n  font-size: 0.75rem;\n  font-weight: 700;\n  padding: 0.15rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n}\n\n.gd-method.get {\n  background: #dbeafe;\n  color: #1e40af;\n}\n\n.gd-method.post {\n  background: #dcfce7;\n  color: #166534;\n}\n\n.gd-method.put,\n.gd-method.patch {\n  background: #fef9c3;\n  color: #854d0e;\n}\n\n.gd-method.delete {\n  background: #fee2e2;\n  color: #991b1b;\n}\n\n.gd-op-row {\n  display: flex;\n  gap: 0.75rem;\n  align-items: center;\n  flex-wrap: wrap;\n  margin: 0.35rem 0;\n}\n\n.gd-op-path {\n  font-family: ui-monospace, monospace;\n  font-size: 0.875rem;\n}\n\n.gd-try-form {\n  flex-basis: 100%;\n  display: grid;\n  gap: 0.5rem;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #f8fafc;\n}\n\n.gd-try-actions {\n  display: flex;\n  gap: 0.5rem;\n}\n\n.gd-try-out {\n  background: #0f172a;\n  color: #e2e8f0;\n  padding: 0.75rem;\n  border-radius: 6px;\n  overflow: auto;\n  font-size: 0.8rem;\n  max-height: 220px;\n  flex-basis: 100%;\n  white-space: pre-wrap;\n}\n\n.gd-stack {\n  display: grid;\n  gap: 0.75rem;\n}\n\n.gd-inline-form {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  align-items: end;\n  margin-bottom: 0.75rem;\n}\n\n.gd-advanced {\n  display: grid;\n  gap: 0.65rem;\n  flex: 1 1 100%;\n  min-width: 16rem;\n}\n\n.gd-advanced summary {\n  cursor: pointer;\n  font-weight: 600;\n}\n\n.gd-advanced .gd-field {\n  max-width: 36rem;\n}\n\n/* Help text sits inside the previous field, so the next label needs extra air. */\n.gd-advanced .gd-field + .gd-field {\n  margin-top: 1rem;\n}\n\n.gd-field-hint code {\n  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;\n  font-size: 0.72rem;\n  font-weight: 500;\n  color: var(--gd-slate);\n}\n\n.gd-nav-label-preview {\n  display: block;\n  margin-top: 0.35rem;\n}\n\n.gd-nav-label-preview-value {\n  font-weight: 600;\n  color: var(--gd-slate);\n}\n\n.gd-meta-facts {\n  display: grid;\n  gap: 0.35rem;\n  margin: 0 0 0.75rem;\n}\n\n.gd-meta-facts div {\n  display: grid;\n  grid-template-columns: 8.5rem 1fr;\n  gap: 0.5rem;\n}\n\n.gd-meta-facts dt {\n  margin: 0;\n  color: var(--gd-muted);\n  font-weight: 600;\n}\n\n.gd-meta-facts dd {\n  margin: 0;\n  overflow-wrap: anywhere;\n}\n\n.gd-json {\n  margin: 0;\n  max-height: 24rem;\n  overflow: auto;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: var(--gd-slate);\n  color: #e2e8f0;\n  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;\n  font-size: 0.8rem;\n  line-height: 1.45;\n  white-space: pre;\n}\n\n.gd-json-key {\n  color: #7dd3fc;\n}\n\n.gd-json-string {\n  color: #86efac;\n}\n\n.gd-json-number {\n  color: #fde68a;\n}\n\n.gd-json-literal {\n  color: #c4b5fd;\n}\n\n.gd-json-punct {\n  color: #cbd5e1;\n}\n\n.gd-perm-category {\n  margin: 0.25rem 0 0;\n  font-size: 0.95rem;\n}\n\n.gd-reason-list {\n  margin: 0;\n  padding-left: 1.1rem;\n}\n\n.gd-reason-list li {\n  margin: 0.15rem 0;\n}\n';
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
function EmptyState({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-empty gd-muted", children });
}
function ErrorState({ message }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-error", role: "alert", children: message });
}
function UsersTab() {
  const [users, setUsers] = useState([]);
  const [error, setError] = useState(null);
  const [selected, setSelected] = useState(null);
  const [grants, setGrants] = useState(null);
  const [grantError, setGrantError] = useState(null);
  useEffect(() => {
    let cancelled = false;
    api("/apps/iam/api/users").then((list) => {
      if (!cancelled) setUsers(list ?? []);
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load users");
    });
    return () => {
      cancelled = true;
    };
  }, []);
  async function openUser(user) {
    setSelected(user);
    setGrants(null);
    setGrantError(null);
    try {
      const list = await api(`/apps/iam/api/users/${user.id}/grants`);
      setGrants(list ?? []);
    } catch (e) {
      setGrantError(e instanceof Error ? e.message : "Failed to load grants");
    }
  }
  if (error) return /* @__PURE__ */ jsx(ErrorState, { message: error });
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
    /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Click a user to see effective grants. Inherited grants are greyed with tooltips." }),
    users.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No users yet." }) : /* @__PURE__ */ jsx(
      DataGrid,
      {
        gridId: "iam.users",
        exportCsv: { filename: "iam-users.csv" },
        columns: [
          { id: "username", header: "Username", value: "username" },
          { id: "email", header: "Email", value: "email" },
          { id: "name", header: "Name", value: "display_name" },
          {
            id: "status",
            header: "Status",
            value: (u) => u.disabled ? "disabled" : "active",
            filter: { type: "select", options: ["active", "disabled"] },
            cell: (u) => /* @__PURE__ */ jsx(Badge, { tone: u.disabled ? "danger" : "success", children: u.disabled ? "disabled" : "active" })
          }
        ],
        rows: users,
        rowKey: (u) => u.id,
        onRowClick: (u) => {
          void openUser(u);
        }
      }
    ),
    selected ? /* @__PURE__ */ jsxs("div", { children: [
      /* @__PURE__ */ jsxs("h3", { children: [
        selected.username,
        " — effective grants"
      ] }),
      grantError ? /* @__PURE__ */ jsx(ErrorState, { message: grantError }) : null,
      grants && grants.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "This user has no effective grants." }) : null,
      grants && grants.length > 0 ? /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: "iam.users.grants",
          columns: [
            { id: "path", header: "Path", value: "path" },
            { id: "category", header: "Category", value: "category" },
            { id: "app", header: "App", value: "app_id" },
            {
              id: "source",
              header: "Source",
              value: (g) => g.inherited ? g.inherited_from || g.source_name : "direct",
              cell: (g) => g.inherited ? /* @__PURE__ */ jsx(
                "span",
                {
                  className: "gd-inherited gd-tooltip",
                  title: `Inherited from ${g.inherited_from || g.source_name}`,
                  children: g.inherited_from || g.source_name
                }
              ) : "direct"
            }
          ],
          rows: grants,
          rowKey: (g, i) => `${g.app_id}:${g.category}:${g.path}:${i}`,
          rowClassName: (g) => g.inherited ? "gd-inherited" : void 0
        }
      ) : null
    ] }) : null
  ] });
}
function GroupsTab() {
  const [groups, setGroups] = useState([]);
  const [error, setError] = useState(null);
  useEffect(() => {
    let cancelled = false;
    api("/apps/iam/api/groups").then((list) => {
      if (!cancelled) setGroups(list ?? []);
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load groups");
    });
    return () => {
      cancelled = true;
    };
  }, []);
  if (error) return /* @__PURE__ */ jsx(ErrorState, { message: error });
  if (groups.length === 0) return /* @__PURE__ */ jsx(EmptyState, { children: "No groups yet." });
  return /* @__PURE__ */ jsx(
    DataGrid,
    {
      gridId: "iam.groups",
      exportCsv: { filename: "iam-groups.csv" },
      columns: [
        { id: "name", header: "Name", value: "name" },
        { id: "description", header: "Description", value: "description" }
      ],
      rows: groups,
      rowKey: (g) => g.id
    }
  );
}
const Button = forwardRef(function Button2({ variant = "default", className, children, type = "button", ...rest }, ref) {
  const classes = ["gd-btn", variant === "primary" ? "gd-btn-primary" : "", className].filter(Boolean).join(" ");
  return /* @__PURE__ */ jsx("button", { ref, type, className: classes, ...rest, children });
});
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
function Select(props) {
  return /* @__PURE__ */ jsx("select", { ...props });
}
function isBuiltIn(role) {
  return Boolean(role.built_in || role.managed_by === "system");
}
function isManaged(role) {
  return !isBuiltIn(role) && Boolean(role.managed_by || role.app_id || role.is_preset);
}
function managedBy(role) {
  return role.managed_by || role.app_id || "";
}
function roleLabel(role) {
  return role.label || role.name;
}
function RolesTab() {
  const [roles, setRoles] = useState([]);
  const [error, setError] = useState(null);
  const [selectedId, setSelectedId] = useState("");
  const [inherited, setInherited] = useState([]);
  const [inheritId, setInheritId] = useState("");
  const [name, setName] = useState("");
  const [label, setLabel] = useState("");
  const [description, setDescription] = useState("");
  const [editName, setEditName] = useState("");
  const [editLabel, setEditLabel] = useState("");
  const [editDescription, setEditDescription] = useState("");
  const [reload, setReload] = useState(0);
  const selected = useMemo(
    () => roles.find((r) => r.id === selectedId) ?? null,
    [roles, selectedId]
  );
  useEffect(() => {
    let cancelled = false;
    api("/apps/iam/api/roles").then((list) => {
      if (cancelled) return;
      const next = list ?? [];
      setRoles(next);
      setError(null);
      if (selectedId && !next.some((r) => r.id === selectedId)) {
        setSelectedId("");
      }
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load roles");
    });
    return () => {
      cancelled = true;
    };
  }, [reload, selectedId]);
  useEffect(() => {
    if (!selected) {
      setInherited([]);
      return;
    }
    setEditName(selected.name);
    setEditLabel(selected.label);
    setEditDescription(selected.description ?? "");
    let cancelled = false;
    api(`/apps/iam/api/roles/${encodeURIComponent(selected.id)}/inherits`).then((list) => {
      if (!cancelled) setInherited(list ?? []);
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load inherited roles");
    });
    return () => {
      cancelled = true;
    };
  }, [selected, reload]);
  async function createRole() {
    try {
      const created = await api("/apps/iam/api/roles", {
        method: "POST",
        body: JSON.stringify({ name, label: label || name, description })
      });
      setName("");
      setLabel("");
      setDescription("");
      setSelectedId(created.id);
      setReload((n) => n + 1);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to create role");
    }
  }
  async function saveRole() {
    if (!selected || isManaged(selected) || isBuiltIn(selected)) return;
    try {
      await api(`/apps/iam/api/roles/${encodeURIComponent(selected.id)}`, {
        method: "PATCH",
        body: JSON.stringify({
          name: editName,
          label: editLabel,
          description: editDescription
        })
      });
      setReload((n) => n + 1);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to update role");
    }
  }
  async function deleteRole() {
    if (!selected || isManaged(selected) || isBuiltIn(selected)) return;
    try {
      await api(`/apps/iam/api/roles/${encodeURIComponent(selected.id)}`, {
        method: "DELETE"
      });
      setSelectedId("");
      setReload((n) => n + 1);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to delete role");
    }
  }
  async function addInheritance() {
    if (!selected || isManaged(selected) || !inheritId) return;
    if (selected.slug === "system:anonymous" || selected.name === "anonymous") {
      const inheritedRole = roles.find((r) => r.id === inheritId);
      const label2 = inheritedRole ? inheritedRole.slug || inheritedRole.name : inheritId;
      if (!window.confirm(
        `Anonymous will inherit ${label2}. Those permissions become public to signed-out visitors. Continue?`
      )) {
        return;
      }
    }
    try {
      await api(`/apps/iam/api/roles/${encodeURIComponent(selected.id)}/inherits`, {
        method: "POST",
        body: JSON.stringify({ role_id: inheritId })
      });
      setInheritId("");
      setReload((n) => n + 1);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to add inherited role");
    }
  }
  async function removeInheritance(roleId) {
    if (!selected || isManaged(selected)) return;
    try {
      await api(
        `/apps/iam/api/roles/${encodeURIComponent(selected.id)}/inherits?role_id=${encodeURIComponent(roleId)}`,
        { method: "DELETE" }
      );
      setReload((n) => n + 1);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to remove inherited role");
    }
  }
  const inheritChoices = roles.filter(
    (r) => r.id !== selectedId && !isBuiltIn(r) && !inherited.some((inh) => inh.id === r.id)
  );
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
    /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Built-in Anonymous and Authenticated roles always exist. Membership is computed. Admins can grant permissions on them and let them inherit custom or app-provided roles. No role may inherit a built-in role. Grants or inheritance on Anonymous make those permissions public. App-provided roles are live-synced from Docked Apps and cannot be edited. Custom roles can inherit one or more roles and hold extra grants." }),
    error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
    /* @__PURE__ */ jsxs("div", { className: "gd-inline-form", children: [
      /* @__PURE__ */ jsx(Field, { label: "Name", children: /* @__PURE__ */ jsx(
        TextInput,
        {
          value: name,
          onChange: (e) => setName(e.target.value),
          placeholder: "helpdesk-tier-1"
        }
      ) }),
      /* @__PURE__ */ jsx(Field, { label: "Label", children: /* @__PURE__ */ jsx(
        TextInput,
        {
          value: label,
          onChange: (e) => setLabel(e.target.value),
          placeholder: "Helpdesk Tier 1"
        }
      ) }),
      /* @__PURE__ */ jsx(Field, { label: "Description", children: /* @__PURE__ */ jsx(
        TextInput,
        {
          value: description,
          onChange: (e) => setDescription(e.target.value)
        }
      ) }),
      /* @__PURE__ */ jsx(Button, { variant: "primary", onClick: () => void createRole(), disabled: !name.trim(), children: "Create custom role" })
    ] }),
    roles.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No roles yet." }) : /* @__PURE__ */ jsx(
      DataGrid,
      {
        gridId: "iam.roles",
        exportCsv: { filename: "iam-roles.csv" },
        columns: [
          { id: "name", header: "Name", value: (r) => r.slug || r.name },
          { id: "label", header: "Label", value: "label" },
          {
            id: "kind",
            header: "Kind",
            value: (r) => isBuiltIn(r) ? "built-in" : isManaged(r) ? `managed by ${managedBy(r)}` : "custom",
            filter: { type: "select" },
            cell: (r) => isBuiltIn(r) ? /* @__PURE__ */ jsx(Badge, { children: "built-in" }) : isManaged(r) ? /* @__PURE__ */ jsxs(Badge, { tone: "warning", children: [
              "managed by ",
              managedBy(r)
            ] }) : /* @__PURE__ */ jsx(Badge, { children: "custom" })
          },
          {
            id: "access",
            header: "Access",
            value: (r) => isBuiltIn(r) ? "grants and inheritance editable" : isManaged(r) ? "read-only" : "editable"
          }
        ],
        rows: roles,
        rowKey: (r) => r.id,
        onRowClick: (r) => setSelectedId(r.id),
        rowClassName: (r) => r.id === selectedId ? "gd-selected" : void 0
      }
    ),
    selected ? /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
      /* @__PURE__ */ jsxs("h3", { children: [
        roleLabel(selected),
        " ",
        isBuiltIn(selected) ? /* @__PURE__ */ jsx(Badge, { children: "built-in" }) : isManaged(selected) ? /* @__PURE__ */ jsxs(Badge, { tone: "warning", children: [
          "managed by ",
          managedBy(selected),
          " · read-only"
        ] }) : /* @__PURE__ */ jsx(Badge, { children: "custom" })
      ] }),
      isBuiltIn(selected) ? /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "This built-in role cannot be renamed, deleted, assigned, or inherited by another role. Membership is computed: Anonymous covers signed-out requests, and Authenticated covers every signed-in user and service account. Signed-in callers also receive Anonymous grants. This role can inherit custom or app-provided roles. Edit direct grants on the Grants tab." }),
        selected.slug === "system:anonymous" ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Warning: grants or inherited roles on Anonymous are public to signed-out visitors." }) : null,
        /* @__PURE__ */ jsxs("div", { className: "gd-inline-form", children: [
          /* @__PURE__ */ jsx(Field, { label: "Inherit role", children: /* @__PURE__ */ jsxs(Select, { value: inheritId, onChange: (e) => setInheritId(e.target.value), children: [
            /* @__PURE__ */ jsx("option", { value: "", children: "Select a role…" }),
            inheritChoices.map((r) => /* @__PURE__ */ jsxs("option", { value: r.id, children: [
              r.slug || r.name,
              " (",
              roleLabel(r),
              ")"
            ] }, r.id))
          ] }) }),
          /* @__PURE__ */ jsx(Button, { variant: "primary", onClick: () => void addInheritance(), disabled: !inheritId, children: "Add inheritance" })
        ] })
      ] }) : isManaged(selected) ? /* @__PURE__ */ jsxs("p", { className: "gd-muted", children: [
        "This role is provided by ",
        managedBy(selected),
        ". Name, grants, and inheritance are managed by that Docked App."
      ] }) : /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsxs("div", { className: "gd-inline-form", children: [
          /* @__PURE__ */ jsx(Field, { label: "Name", children: /* @__PURE__ */ jsx(TextInput, { value: editName, onChange: (e) => setEditName(e.target.value) }) }),
          /* @__PURE__ */ jsx(Field, { label: "Label", children: /* @__PURE__ */ jsx(TextInput, { value: editLabel, onChange: (e) => setEditLabel(e.target.value) }) }),
          /* @__PURE__ */ jsx(Field, { label: "Description", children: /* @__PURE__ */ jsx(
            TextInput,
            {
              value: editDescription,
              onChange: (e) => setEditDescription(e.target.value)
            }
          ) }),
          /* @__PURE__ */ jsx(Button, { onClick: () => void saveRole(), children: "Save" }),
          /* @__PURE__ */ jsx(Button, { onClick: () => void deleteRole(), children: "Delete custom role" })
        ] }),
        /* @__PURE__ */ jsxs("div", { className: "gd-inline-form", children: [
          /* @__PURE__ */ jsx(Field, { label: "Inherit role", children: /* @__PURE__ */ jsxs(Select, { value: inheritId, onChange: (e) => setInheritId(e.target.value), children: [
            /* @__PURE__ */ jsx("option", { value: "", children: "Select a role…" }),
            inheritChoices.map((r) => /* @__PURE__ */ jsxs("option", { value: r.id, children: [
              r.slug || r.name,
              " (",
              roleLabel(r),
              ")"
            ] }, r.id))
          ] }) }),
          /* @__PURE__ */ jsx(Button, { variant: "primary", onClick: () => void addInheritance(), disabled: !inheritId, children: "Add inheritance" })
        ] })
      ] }),
      /* @__PURE__ */ jsx("h4", { children: "Inherited roles" }),
      inherited.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "This role does not inherit another role." }) : /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: "iam.roles.inherited",
          columns: [
            { id: "name", header: "Name", value: (r) => r.slug || r.name },
            { id: "label", header: "Label", value: "label" },
            {
              id: "kind",
              header: "Kind",
              value: (r) => isBuiltIn(r) ? "built-in" : isManaged(r) ? `managed by ${managedBy(r)}` : "custom",
              filter: { type: "select" },
              cell: (r) => isBuiltIn(r) ? /* @__PURE__ */ jsx(Badge, { children: "built-in" }) : isManaged(r) ? /* @__PURE__ */ jsxs(Badge, { tone: "warning", children: [
                "managed by ",
                managedBy(r)
              ] }) : /* @__PURE__ */ jsx(Badge, { children: "custom" })
            },
            {
              id: "actions",
              header: "Actions",
              value: () => null,
              sortable: false,
              filterable: false,
              cell: (r) => isManaged(selected) ? "—" : /* @__PURE__ */ jsx(Button, { onClick: () => void removeInheritance(r.id), children: "Remove" })
            }
          ],
          rows: inherited,
          rowKey: (r) => r.id
        }
      )
    ] }) : null
  ] });
}
const PRINCIPAL_TYPES = [
  { value: "role", label: "Role" },
  { value: "group", label: "Group" },
  { value: "user", label: "User" },
  { value: "service_account", label: "Service Account" }
];
function isBuiltInRole(role) {
  return Boolean(role && (role.built_in || role.managed_by === "system"));
}
function isManagedRole(role) {
  return Boolean(role && !isBuiltInRole(role) && (role.managed_by || role.app_id || role.is_preset));
}
function GrantsTab() {
  const [apps, setApps] = useState([]);
  const [roles, setRoles] = useState([]);
  const [groups, setGroups] = useState([]);
  const [users, setUsers] = useState([]);
  const [services, setServices] = useState([]);
  const [principalType, setPrincipalType] = useState("role");
  const [principalId, setPrincipalId] = useState("");
  const [appId, setAppId] = useState("");
  const [categories, setCategories] = useState([]);
  const [category, setCategory] = useState("Routes");
  const [available, setAvailable] = useState([]);
  const [granted, setGranted] = useState([]);
  const [selectedAvail, setSelectedAvail] = useState([]);
  const [selectedGranted, setSelectedGranted] = useState([]);
  const [error, setError] = useState(null);
  const [reload, setReload] = useState(0);
  const selectedRole = useMemo(
    () => principalType === "role" ? roles.find((r) => r.id === principalId) : void 0,
    [principalType, roles, principalId]
  );
  const managed = isManagedRole(selectedRole);
  const managedBy2 = (selectedRole == null ? void 0 : selectedRole.managed_by) || (selectedRole == null ? void 0 : selectedRole.app_id) || "";
  const anonymousRole = isBuiltInRole(selectedRole) && ((selectedRole == null ? void 0 : selectedRole.slug) === "system:anonymous" || (selectedRole == null ? void 0 : selectedRole.name) === "anonymous");
  const pickerLabel = principalType === "role" ? "Role" : principalType === "group" ? "Group" : principalType === "user" ? "User" : "Service Account";
  const pickerOptions = useMemo(() => {
    if (principalType === "role") {
      return roles.map((r) => ({
        id: r.id,
        label: `${r.label || r.name}${isBuiltInRole(r) ? " (built-in)" : isManagedRole(r) ? ` (managed by ${r.managed_by || r.app_id})` : ""}`
      }));
    }
    if (principalType === "group") {
      return groups.map((g) => ({ id: g.id, label: g.name }));
    }
    if (principalType === "user") {
      return users.map((u) => ({ id: u.id, label: u.username }));
    }
    return services.map((s) => ({ id: s.id, label: s.name }));
  }, [principalType, roles, groups, users, services]);
  useEffect(() => {
    let cancelled = false;
    Promise.all([
      api("/apps/inventory/api/apps"),
      api("/apps/iam/api/roles"),
      api("/apps/iam/api/groups"),
      api("/apps/iam/api/users"),
      api("/apps/iam/api/service-accounts")
    ]).then(([appList, roleList, groupList, userList, serviceList]) => {
      if (cancelled) return;
      const nextApps = appList ?? [];
      const nextRoles = roleList ?? [];
      setApps(nextApps);
      setRoles(nextRoles);
      setGroups(groupList ?? []);
      setUsers(userList ?? []);
      setServices(serviceList ?? []);
      if (nextApps[0]) setAppId(nextApps[0].id);
      if (nextRoles[0]) setPrincipalId(nextRoles[0].id);
    }).catch((e) => {
      if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load grants UI");
    });
    return () => {
      cancelled = true;
    };
  }, []);
  useEffect(() => {
    var _a;
    const first = ((_a = pickerOptions[0]) == null ? void 0 : _a.id) ?? "";
    if (!pickerOptions.some((o) => o.id === principalId)) {
      setPrincipalId(first);
    }
  }, [pickerOptions, principalId]);
  useEffect(() => {
    if (!appId || !principalId) return;
    let cancelled = false;
    async function refresh() {
      var _a;
      try {
        let catalog = { categories: [] };
        try {
          catalog = await api(`/apps/iam/api/permissions/${appId}`);
        } catch {
          catalog = { categories: [] };
        }
        const cats = ((_a = catalog.categories) == null ? void 0 : _a.length) > 0 ? catalog.categories : [{ category: "Routes", children: [{ path: "/*", label: "All routes" }] }];
        if (cancelled) return;
        setCategories(cats);
        const active = cats.find((c) => c.category === category) ?? cats[0];
        const activeName = (active == null ? void 0 : active.category) ?? "Routes";
        if (activeName !== category) {
          setCategory(activeName);
        }
        const nodes = (active == null ? void 0 : active.children) ?? [{ path: "/*", label: "All" }];
        const [direct, effective] = await Promise.all([
          api(
            `/apps/iam/api/grants?principal_type=${encodeURIComponent(principalType)}&principal_id=${encodeURIComponent(principalId)}`
          ),
          api(
            `/apps/iam/api/grants?principal_id=${encodeURIComponent(principalId)}&effective=1`
          )
        ]);
        if (cancelled) return;
        const compose = (p) => {
          if (p.startsWith("/Routes/") || p === "/*") return p;
          if (activeName === "Routes") {
            if (p === "/*" || p === "*") return `/Routes/${appId}/*`;
            return `/Routes/${appId}${p.startsWith("/") ? p : `/${p}`}`;
          }
          if (p.startsWith(`/${activeName}`)) return p;
          return `/${activeName}${p.startsWith("/") ? p : `/${p}`}`;
        };
        const inCategory = (path) => {
          if (path === "/*") return true;
          if (activeName === "Routes") return path.startsWith("/Routes/");
          return path === `/${activeName}` || path.startsWith(`/${activeName}/`);
        };
        const directList = (direct ?? []).filter((g) => inCategory(g.path) || g.path === "/*");
        const inheritedList = (effective ?? []).filter(
          (g) => g.inherited && (inCategory(g.path) || g.path === "/*")
        );
        const grantedPaths = /* @__PURE__ */ new Set([
          ...directList.map((g) => g.path),
          ...inheritedList.map((g) => g.path)
        ]);
        setAvailable(
          nodes.filter((n) => !grantedPaths.has(compose(n.path)) && !grantedPaths.has(n.path)).map((n) => ({ path: compose(n.path), label: `${n.label} (${compose(n.path)})` }))
        );
        setGranted([
          ...directList.map((g) => ({
            path: g.path,
            label: g.path,
            grantId: g.id
          })),
          ...inheritedList.filter((g) => !directList.some((d) => d.path === g.path)).map((g) => ({
            path: g.path,
            label: `${g.path} (inherited from ${g.inherited_from || g.source_name})`,
            inherited: true,
            inheritedFrom: g.inherited_from || g.source_name
          }))
        ]);
        setSelectedAvail([]);
        setSelectedGranted([]);
        setError(null);
      } catch (e) {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to refresh grants");
      }
    }
    void refresh();
    return () => {
      cancelled = true;
    };
  }, [appId, principalId, principalType, category, reload]);
  function toggle(list, path) {
    return list.includes(path) ? list.filter((p) => p !== path) : [...list, path];
  }
  async function grantSelected() {
    if (managed) return;
    if (anonymousRole) {
      if (!window.confirm(
        "Granting a permission to Anonymous makes it public to signed-out visitors. Continue?"
      )) {
        return;
      }
    }
    try {
      for (const path of selectedAvail) {
        await api("/apps/iam/api/grants", {
          method: "POST",
          body: JSON.stringify({
            principal_type: principalType,
            principal_id: principalId,
            path
          })
        });
      }
      setReload((n) => n + 1);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to grant permission");
    }
  }
  async function revokeSelected() {
    if (managed) return;
    try {
      for (const path of selectedGranted) {
        const item = granted.find((g) => g.path === path);
        if ((item == null ? void 0 : item.inherited) || !(item == null ? void 0 : item.grantId)) continue;
        await api(`/apps/iam/api/grants?id=${encodeURIComponent(item.grantId)}`, {
          method: "DELETE"
        });
      }
      setReload((n) => n + 1);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to revoke permission");
    }
  }
  if (error && apps.length === 0) return /* @__PURE__ */ jsx(ErrorState, { message: error });
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
    /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Dual-listbox permission assignment by category. Inherited grants appear greyed." }),
    error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
    managed ? /* @__PURE__ */ jsxs("p", { className: "gd-muted", children: [
      "Grants on this role are managed by ",
      managedBy2,
      " and cannot be changed here."
    ] }) : null,
    anonymousRole ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Warning: grants on Anonymous are public to signed-out visitors." }) : null,
    /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
      /* @__PURE__ */ jsxs("label", { children: [
        "Principal Type",
        " ",
        /* @__PURE__ */ jsx(
          Select,
          {
            value: principalType,
            onChange: (e) => setPrincipalType(e.target.value),
            children: PRINCIPAL_TYPES.map((t) => /* @__PURE__ */ jsx("option", { value: t.value, children: t.label }, t.value))
          }
        )
      ] }),
      /* @__PURE__ */ jsxs("label", { children: [
        pickerLabel,
        " ",
        /* @__PURE__ */ jsx(Select, { value: principalId, onChange: (e) => setPrincipalId(e.target.value), children: pickerOptions.map((o) => /* @__PURE__ */ jsx("option", { value: o.id, children: o.label }, o.id)) })
      ] }),
      /* @__PURE__ */ jsxs("label", { children: [
        "App",
        " ",
        /* @__PURE__ */ jsx(Select, { value: appId, onChange: (e) => setAppId(e.target.value), children: apps.map((a) => /* @__PURE__ */ jsx("option", { value: a.id, children: a.id }, a.id)) })
      ] }),
      /* @__PURE__ */ jsxs("label", { children: [
        "Category",
        " ",
        /* @__PURE__ */ jsx(Select, { value: category, onChange: (e) => setCategory(e.target.value), children: categories.map((c) => /* @__PURE__ */ jsx("option", { value: c.category, children: c.category }, c.category)) })
      ] })
    ] }),
    /* @__PURE__ */ jsxs("div", { className: "gd-row", children: [
      /* @__PURE__ */ jsxs("div", { className: "gd-col", children: [
        /* @__PURE__ */ jsx("h3", { children: "Available" }),
        /* @__PURE__ */ jsx("div", { className: "gd-listbox", children: available.map((item) => /* @__PURE__ */ jsx(
          "button",
          {
            type: "button",
            className: selectedAvail.includes(item.path) ? "sel" : void 0,
            onClick: () => setSelectedAvail((cur) => toggle(cur, item.path)),
            disabled: managed,
            children: item.label
          },
          item.path
        )) })
      ] }),
      /* @__PURE__ */ jsxs(
        "div",
        {
          style: {
            display: "flex",
            flexDirection: "column",
            gap: "0.5rem",
            justifyContent: "center"
          },
          children: [
            /* @__PURE__ */ jsx(Button, { variant: "primary", onClick: () => void grantSelected(), disabled: managed, children: "Grant →" }),
            /* @__PURE__ */ jsx(Button, { onClick: () => void revokeSelected(), disabled: managed, children: "← Revoke" })
          ]
        }
      ),
      /* @__PURE__ */ jsxs("div", { className: "gd-col", children: [
        /* @__PURE__ */ jsx("h3", { children: "Granted" }),
        /* @__PURE__ */ jsx("div", { className: "gd-listbox", children: granted.map((item) => /* @__PURE__ */ jsx(
          "button",
          {
            type: "button",
            className: [
              selectedGranted.includes(item.path) ? "sel" : "",
              item.inherited ? "inherited" : ""
            ].filter(Boolean).join(" ") || void 0,
            title: item.inherited ? `Inherited from ${item.inheritedFrom || "another principal"}` : void 0,
            onClick: () => {
              if (item.inherited) return;
              setSelectedGranted((cur) => toggle(cur, item.path));
            },
            children: item.label
          },
          item.grantId || `${item.path}:${item.inherited ? "inh" : "dir"}`
        )) })
      ] })
    ] })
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
      const hay = `${p.path} ${p.label} ${p.category} ${(p.apps ?? []).join(" ")}`.toLowerCase();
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
    /* @__PURE__ */ jsx("h3", { children: "Explore Permissions" }),
    /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "Every assignable permission from GateDock and Docked Apps, grouped by category." }),
    /* @__PURE__ */ jsx("div", { className: "gd-toolbar", children: /* @__PURE__ */ jsx(
      "input",
      {
        "aria-label": "Search permissions",
        placeholder: "Search path, label, or app",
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
            { id: "label", header: "Label", value: "label" },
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
              cell: (r) => /* @__PURE__ */ jsx(
                Button,
                {
                  variant: "primary",
                  "aria-label": `Who has ${r.path}`,
                  onClick: () => openHolders(r.path),
                  children: "Who has this"
                }
              )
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
function TokensTab() {
  const [tokens, setTokens] = useState([]);
  const [error, setError] = useState(null);
  const [shownOnce, setShownOnce] = useState(null);
  async function load() {
    const list = await api("/apps/iam/api/tokens?owner_type=user");
    setTokens(list ?? []);
  }
  useEffect(() => {
    load().catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load tokens");
    });
  }, []);
  async function createPat() {
    const name = window.prompt("Token name", "demo-pat");
    if (!name) return;
    try {
      const res = await api("/apps/iam/api/tokens", {
        method: "POST",
        body: JSON.stringify({
          name,
          owner_type: "user",
          scopes: [{ path: "/Routes/sandbox/*" }],
          expires_in_days: 90
        })
      });
      setShownOnce(res.token);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to create token");
    }
  }
  async function revoke(id) {
    try {
      await api(`/apps/iam/api/tokens/${id}`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to revoke token");
    }
  }
  if (error) return /* @__PURE__ */ jsx(ErrorState, { message: error });
  return /* @__PURE__ */ jsxs("div", { className: "gd-stack", children: [
    /* @__PURE__ */ jsx("div", { children: /* @__PURE__ */ jsx(Button, { variant: "primary", onClick: () => void createPat(), children: "Create PAT" }) }),
    shownOnce ? /* @__PURE__ */ jsxs("p", { children: [
      "Token (shown once): ",
      /* @__PURE__ */ jsx("code", { children: shownOnce })
    ] }) : null,
    tokens.length === 0 ? /* @__PURE__ */ jsx(EmptyState, { children: "No API tokens yet." }) : /* @__PURE__ */ jsx(
      DataGrid,
      {
        gridId: "iam.tokens",
        exportCsv: { filename: "iam-tokens.csv" },
        columns: [
          { id: "name", header: "Name", value: "name" },
          { id: "prefix", header: "Prefix", value: "prefix" },
          { id: "created", header: "Created", value: "created_at" },
          {
            id: "actions",
            header: "Actions",
            value: () => null,
            sortable: false,
            filterable: false,
            cell: (t) => /* @__PURE__ */ jsx(
              Button,
              {
                onClick: (e) => {
                  e.stopPropagation();
                  void revoke(t.id);
                },
                children: "Revoke"
              }
            )
          }
        ],
        rows: tokens,
        rowKey: (t) => t.id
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
const TABS = [
  "Users",
  "Groups",
  "Roles",
  "Grants",
  "Explore Permissions",
  "API Tokens",
  "Signing keys"
];
function IamApp({ context }) {
  const [tab, setTab] = useState(0);
  const holdersPath = permissionPathFromContext(context.path || "/");
  const onHoldersPage = (context.path || "").split("?")[0] === "/permissions";
  if (onHoldersPage) {
    if (!holdersPath) {
      return /* @__PURE__ */ jsx("div", { className: "gd-app", children: /* @__PURE__ */ jsx(PageHeader, { title: "Permission holders", description: "Add a path query parameter to inspect one permission." }) });
    }
    return /* @__PURE__ */ jsx(PermissionPrincipalsPage, { context, permissionPath: holdersPath });
  }
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(PageHeader, { title: "Users & Permissions" }),
    /* @__PURE__ */ jsx(Tabs, { labels: TABS, active: tab, onChange: setTab }),
    /* @__PURE__ */ jsxs(Panel, { children: [
      tab === 0 ? /* @__PURE__ */ jsx(UsersTab, {}) : null,
      tab === 1 ? /* @__PURE__ */ jsx(GroupsTab, {}) : null,
      tab === 2 ? /* @__PURE__ */ jsx(RolesTab, {}) : null,
      tab === 3 ? /* @__PURE__ */ jsx(GrantsTab, {}) : null,
      tab === 4 ? /* @__PURE__ */ jsx(ExplorePermissionsTab, { context }) : null,
      tab === 5 ? /* @__PURE__ */ jsx(TokensTab, {}) : null,
      tab === 6 ? /* @__PURE__ */ jsx(SigningKeysTab, {}) : null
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
