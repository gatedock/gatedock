var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx, Fragment } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { useState, useCallback, useEffect } from "react";
import { DataGrid, Badge } from "@gatedock/ui";
const css = '/* Shared look for Core Docked Apps. Colors match the Console content pane. */\n:host {\n  display: block;\n  min-height: 100%;\n}\n\n.gd-app {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  box-sizing: border-box;\n  padding: 1rem 1.25rem 2rem;\n  color: var(--gd-slate);\n  background: var(--gd-bg);\n  font-family: "IBM Plex Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 14px;\n  line-height: 1.45;\n  min-height: 100%;\n}\n\n.gd-app *,\n.gd-app *::before,\n.gd-app *::after {\n  box-sizing: border-box;\n}\n\n.gd-page-header {\n  margin: 0 0 1rem;\n}\n\n.gd-page-header h1 {\n  font-family: "DM Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 1.25rem;\n  font-weight: 650;\n  margin: 0 0 0.35rem;\n}\n\n.gd-page-header p {\n  margin: 0;\n  color: var(--gd-muted);\n}\n\n.gd-tabs {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 1rem;\n}\n\n.gd-tabs button {\n  border: 1px solid var(--gd-line);\n  background: #fff;\n  padding: 0.4rem 0.75rem;\n  border-radius: 6px;\n  cursor: pointer;\n  font: inherit;\n  font-weight: 600;\n  color: var(--gd-slate);\n}\n\n.gd-tabs button.active {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-panel {\n  background: #fff;\n  border: 1px solid var(--gd-line);\n  border-radius: 8px;\n  padding: 1rem;\n}\n\n.gd-toolbar {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 0.75rem;\n  align-items: center;\n}\n\n.gd-row {\n  display: flex;\n  gap: 1rem;\n  flex-wrap: wrap;\n}\n\n.gd-col {\n  flex: 1;\n  min-width: 240px;\n}\n\n.gd-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #fff;\n  color: var(--gd-slate);\n  cursor: pointer;\n}\n\n.gd-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-btn-primary {\n  background: var(--gd-sky);\n  color: #fff;\n  border-color: var(--gd-sky);\n}\n\n.gd-btn-primary:hover:not(:disabled) {\n  background: var(--gd-sky-dim);\n  border-color: var(--gd-sky-dim);\n}\n\n.gd-btn.active,\n.gd-btn.active:hover:not(:disabled) {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-audit-toolbar {\n  display: flex;\n  gap: 0.65rem;\n  flex-wrap: wrap;\n  align-items: center;\n}\n\n.gd-audit-refresh {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.35rem;\n  font-size: 0.75rem;\n  padding: 0.3rem 0.55rem;\n}\n\n.gd-audit-principal {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.4rem;\n  min-width: 0;\n}\n\n.gd-audit-token {\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.8em;\n}\n\n.gd-switch {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.4rem;\n  border: 0;\n  background: transparent;\n  color: var(--gd-slate);\n  font: inherit;\n  font-size: 0.75rem;\n  font-weight: 600;\n  cursor: pointer;\n  padding: 0.15rem 0.1rem;\n}\n\n.gd-switch:focus-visible {\n  outline: 2px solid var(--gd-sky);\n  outline-offset: 2px;\n}\n\n.gd-switch-track {\n  position: relative;\n  width: 1.85rem;\n  height: 1.05rem;\n  border-radius: 999px;\n  background: #cbd5e1;\n  transition: background-color 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-track {\n  background: var(--gd-sky);\n}\n\n.gd-switch-thumb {\n  position: absolute;\n  top: 0.12rem;\n  left: 0.12rem;\n  width: 0.8rem;\n  height: 0.8rem;\n  border-radius: 50%;\n  background: #fff;\n  transition: transform 160ms ease;\n}\n\n.gd-switch[aria-checked="true"] .gd-switch-thumb {\n  transform: translateX(0.8rem);\n}\n\n@media (prefers-reduced-motion: reduce) {\n  .gd-switch-track,\n  .gd-switch-thumb {\n    transition: none;\n  }\n}\n\n.gd-field {\n  display: grid;\n  gap: 0.2rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea,\n.gd-toolbar input,\n.gd-toolbar select {\n  padding: 0.45rem 0.6rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  font: inherit;\n  font-weight: 400;\n  color: var(--gd-slate);\n  background: #fff;\n}\n\n.gd-field textarea {\n  width: 100%;\n  min-height: 4.5rem;\n  font-family: ui-monospace, monospace;\n  font-size: 0.8rem;\n}\n\n.gd-table-wrap {\n  overflow: auto;\n}\n\n.gd-table {\n  width: 100%;\n  border-collapse: collapse;\n  font-size: 0.875rem;\n}\n\n.gd-table th,\n.gd-table td {\n  text-align: left;\n  padding: 0.5rem;\n  border-bottom: 1px solid var(--gd-line);\n  vertical-align: top;\n}\n\n.gd-table th {\n  font-size: 0.75rem;\n  text-transform: uppercase;\n  letter-spacing: 0.04em;\n  color: var(--gd-muted);\n}\n\n.gd-table tbody tr.clickable {\n  cursor: pointer;\n}\n\n.gd-table tbody tr.clickable:hover {\n  background: #f8fafc;\n}\n\n.gd-table tbody tr.gd-selected {\n  background: #e0f2fe;\n}\n\n.gd-muted {\n  color: var(--gd-muted);\n}\n\n.gd-inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-tooltip {\n  border-bottom: 1px dotted var(--gd-muted);\n  cursor: help;\n}\n\n.gd-badge {\n  display: inline-block;\n  padding: 0.1rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n  font-size: 0.75rem;\n}\n\n.gd-badge.ok {\n  background: #dcfce7;\n}\n\n.gd-badge.bad {\n  background: #fee2e2;\n}\n\n.gd-badge.warn {\n  background: #fef9c3;\n}\n\n.gd-empty,\n.gd-error {\n  padding: 1rem;\n  border-radius: 8px;\n  border: 1px solid var(--gd-line);\n  background: #fff;\n}\n\n.gd-error {\n  border-color: #fecaca;\n  background: #fef2f2;\n  color: #991b1b;\n}\n\n.gd-listbox {\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  min-height: 180px;\n  max-height: 280px;\n  overflow: auto;\n  background: #fff;\n}\n\n.gd-listbox button {\n  display: block;\n  width: 100%;\n  text-align: left;\n  padding: 0.4rem 0.6rem;\n  cursor: pointer;\n  border: 0;\n  border-bottom: 1px solid #f1f5f9;\n  background: transparent;\n  font: inherit;\n  color: inherit;\n}\n\n.gd-listbox button:hover,\n.gd-listbox button.sel {\n  background: #e0f2fe;\n}\n\n.gd-listbox button.inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-method {\n  font-family: ui-monospace, monospace;\n  font-size: 0.75rem;\n  font-weight: 700;\n  padding: 0.15rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n}\n\n.gd-method.get {\n  background: #dbeafe;\n  color: #1e40af;\n}\n\n.gd-method.post {\n  background: #dcfce7;\n  color: #166534;\n}\n\n.gd-method.put,\n.gd-method.patch {\n  background: #fef9c3;\n  color: #854d0e;\n}\n\n.gd-method.delete {\n  background: #fee2e2;\n  color: #991b1b;\n}\n\n.gd-op-row {\n  display: flex;\n  gap: 0.75rem;\n  align-items: center;\n  flex-wrap: wrap;\n  margin: 0.35rem 0;\n}\n\n.gd-op-path {\n  font-family: ui-monospace, monospace;\n  font-size: 0.875rem;\n}\n\n.gd-try-form {\n  flex-basis: 100%;\n  display: grid;\n  gap: 0.5rem;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #f8fafc;\n}\n\n.gd-try-actions {\n  display: flex;\n  gap: 0.5rem;\n}\n\n.gd-try-out {\n  background: #0f172a;\n  color: #e2e8f0;\n  padding: 0.75rem;\n  border-radius: 6px;\n  overflow: auto;\n  font-size: 0.8rem;\n  max-height: 220px;\n  flex-basis: 100%;\n  white-space: pre-wrap;\n}\n\n.gd-stack {\n  display: grid;\n  gap: 0.75rem;\n}\n\n.gd-inline-form {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  align-items: end;\n  margin-bottom: 0.75rem;\n}\n\n.gd-perm-category {\n  margin: 0.25rem 0 0;\n  font-size: 0.95rem;\n}\n\n.gd-reason-list {\n  margin: 0;\n  padding-left: 1.1rem;\n}\n\n.gd-reason-list li {\n  margin: 0.15rem 0;\n}\n';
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
function Button({
  variant = "default",
  className,
  children,
  type = "button",
  ...rest
}) {
  const classes = ["gd-btn", variant === "primary" ? "gd-btn-primary" : "", className].filter(Boolean).join(" ");
  return /* @__PURE__ */ jsx("button", { type, className: classes, ...rest, children });
}
function EmptyState({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-empty gd-muted", children });
}
function ErrorState({ message }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-error", role: "alert", children: message });
}
function Field({ label, children }) {
  return /* @__PURE__ */ jsxs("label", { className: "gd-field", children: [
    label,
    children
  ] });
}
function TextInput(props) {
  return /* @__PURE__ */ jsx("input", { ...props });
}
function Panel({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-panel", children });
}
function parseDiscovery(raw) {
  try {
    return JSON.parse(raw || "{}");
  } catch {
    return {};
  }
}
function InventoryApp() {
  const [apps, setApps] = useState([]);
  const [error, setError] = useState(null);
  const [adding, setAdding] = useState(false);
  const [newId, setNewId] = useState("sandbox");
  const [newBase, setNewBase] = useState("http://localhost:9090");
  const [newNav, setNewNav] = useState("");
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => {
    const list = await api("/apps/inventory/api/apps");
    setApps(list ?? []);
  }, []);
  useEffect(() => {
    load().catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load Docked Apps");
    });
  }, [load]);
  async function refreshOne(id) {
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
  async function addApp() {
    if (!newId || !newBase) return;
    setBusy(true);
    try {
      await api("/apps/inventory/api/apps", {
        method: "POST",
        body: JSON.stringify({
          id: newId,
          base_url: newBase,
          nav_prefix: newNav || ""
        })
      });
      setAdding(false);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to add Docked App");
    } finally {
      setBusy(false);
    }
  }
  async function removeApp(id) {
    if (!window.confirm("Remove?")) return;
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${id}`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to remove Docked App");
    } finally {
      setBusy(false);
    }
  }
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(PageHeader, { title: "Docked Apps" }),
    /* @__PURE__ */ jsxs(Panel, { children: [
      /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
        /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void refreshAll(), children: "Refresh Discovery" }),
        /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => setAdding((v) => !v), children: "Add Docked App" })
      ] }),
      adding ? /* @__PURE__ */ jsxs("div", { className: "gd-inline-form", children: [
        /* @__PURE__ */ jsx(Field, { label: "Instance id", children: /* @__PURE__ */ jsx(TextInput, { value: newId, onChange: (e) => setNewId(e.target.value) }) }),
        /* @__PURE__ */ jsx(Field, { label: "Base URL", children: /* @__PURE__ */ jsx(TextInput, { value: newBase, onChange: (e) => setNewBase(e.target.value) }) }),
        /* @__PURE__ */ jsx(Field, { label: "Optional nav_prefix", children: /* @__PURE__ */ jsx(TextInput, { value: newNav, onChange: (e) => setNewNav(e.target.value) }) }),
        /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void addApp(), children: "Add" })
      ] }) : null,
      error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
      apps.length === 0 && !error ? /* @__PURE__ */ jsx(EmptyState, { children: "No Docked Apps in the inventory." }) : /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: "inventory.apps",
          exportCsv: { filename: "inventory-apps.csv" },
          columns: [
            { id: "id", header: "ID", value: "id" },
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
              value: (a) => a.default_ui_mode || parseDiscovery(a.discovery_json).defaultUIMode || parseDiscovery(a.discovery_json).uiMode || "—",
              filter: { type: "select" }
            },
            {
              id: "health",
              header: "Health",
              value: (a) => a.healthy ? "healthy" : "down",
              filter: { type: "select", options: ["healthy", "down"] },
              cell: (a) => /* @__PURE__ */ jsx(Badge, { tone: a.healthy ? "success" : "danger", children: a.healthy ? "healthy" : "down" })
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
              cell: (a) => /* @__PURE__ */ jsxs(Fragment, { children: [
                /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => void refreshOne(a.id), children: "Refresh" }),
                " ",
                a.core ? null : /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => void removeApp(a.id), children: "Remove" })
              ] })
            }
          ],
          rows: apps,
          rowKey: (a) => a.id
        }
      )
    ] })
  ] });
}
const emptyForm = {
  id: "ops",
  display_name: "Ops Console",
  prefix: "/ops",
  entrypoint: "",
  css: "",
  nav_tags: [],
  new_tag: "",
  enabled: true,
  allow_anonymous: false,
  fallback_app: "",
  raw_paths: ""
};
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
function WebConsolesApp() {
  const [rows, setRows] = useState([]);
  const [discovered, setDiscovered] = useState([]);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState(emptyForm);
  const load = useCallback(async () => {
    const [list, tagRes] = await Promise.all([
      api("/apps/inventory/api/consoles"),
      api("/apps/inventory/api/nav-tags")
    ]);
    setRows(list ?? []);
    setDiscovered((tagRes == null ? void 0 : tagRes.tags) ?? []);
  }, []);
  useEffect(() => {
    load().catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load Web Consoles");
    });
  }, [load]);
  function startCreate() {
    setEditing("new");
    setForm(emptyForm);
  }
  function startEdit(row) {
    setEditing(row.id);
    setForm({
      id: row.id,
      display_name: row.display_name,
      prefix: row.prefix,
      entrypoint: row.entrypoint,
      css: row.css,
      nav_tags: uniqueTags(row.nav_tags ?? []),
      new_tag: "",
      enabled: row.enabled,
      allow_anonymous: row.allow_anonymous,
      fallback_app: row.fallback_app || "",
      raw_paths: (row.raw_paths ?? []).join("\n")
    });
  }
  function toggleTag(tag) {
    setForm((prev) => {
      const has = prev.nav_tags.includes(tag);
      return {
        ...prev,
        nav_tags: has ? prev.nav_tags.filter((t) => t !== tag) : [...prev.nav_tags, tag]
      };
    });
  }
  function addTypedTag() {
    const tag = form.new_tag.trim();
    if (!tag) return;
    setForm((prev) => ({
      ...prev,
      nav_tags: uniqueTags([...prev.nav_tags, tag]),
      new_tag: ""
    }));
  }
  const pickerTags = uniqueTags([...discovered, ...form.nav_tags]).sort();
  async function save() {
    setBusy(true);
    setError(null);
    try {
      const nav_tags = uniqueTags(form.nav_tags);
      const raw_paths = form.raw_paths.split(/[\n,]/).map((p) => p.trim()).filter(Boolean);
      const payload = {
        display_name: form.display_name,
        prefix: form.prefix,
        entrypoint: form.entrypoint,
        css: form.css,
        enabled: form.enabled,
        allow_anonymous: form.allow_anonymous,
        nav_tags,
        fallback_app: form.fallback_app.trim(),
        raw_paths
      };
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
      setEditing(null);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Save failed");
    } finally {
      setBusy(false);
    }
  }
  async function remove(id) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/inventory/api/consoles/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Delete failed");
    } finally {
      setBusy(false);
    }
  }
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(
      PageHeader,
      {
        title: "Web Consoles",
        description: "Admin-configured Console shells. The built-in Console stays available and can be remounted or pointed at a custom entrypoint."
      }
    ),
    /* @__PURE__ */ jsxs(Panel, { children: [
      /* @__PURE__ */ jsx("div", { className: "gd-toolbar", children: /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: startCreate, children: "Add Web Console" }) }),
      editing ? /* @__PURE__ */ jsxs("div", { className: "gd-inline-form", children: [
        editing === "new" ? /* @__PURE__ */ jsx(Field, { label: "Id", children: /* @__PURE__ */ jsx(TextInput, { value: form.id, onChange: (e) => setForm({ ...form, id: e.target.value }) }) }) : null,
        /* @__PURE__ */ jsx(Field, { label: "Display name", children: /* @__PURE__ */ jsx(
          TextInput,
          {
            value: form.display_name,
            onChange: (e) => setForm({ ...form, display_name: e.target.value })
          }
        ) }),
        /* @__PURE__ */ jsx(Field, { label: "Prefix", children: /* @__PURE__ */ jsx(TextInput, { value: form.prefix, onChange: (e) => setForm({ ...form, prefix: e.target.value }) }) }),
        /* @__PURE__ */ jsx(Field, { label: "Entrypoint (same-origin path; blank keeps the built-in Console)", children: /* @__PURE__ */ jsx(
          TextInput,
          {
            value: form.entrypoint,
            onChange: (e) => setForm({ ...form, entrypoint: e.target.value })
          }
        ) }),
        /* @__PURE__ */ jsx(Field, { label: "CSS (optional same-origin path)", children: /* @__PURE__ */ jsx(TextInput, { value: form.css, onChange: (e) => setForm({ ...form, css: e.target.value }) }) }),
        /* @__PURE__ */ jsx(Field, { label: "Nav tags (blank shows every permitted entry)", children: /* @__PURE__ */ jsxs("div", { children: [
          pickerTags.length === 0 ? /* @__PURE__ */ jsx("p", { children: "No tags discovered yet. Type a tag to create one." }) : pickerTags.map((tag) => /* @__PURE__ */ jsxs("label", { style: { display: "inline-block", marginRight: "0.75rem" }, children: [
            /* @__PURE__ */ jsx(
              "input",
              {
                type: "checkbox",
                checked: form.nav_tags.includes(tag),
                onChange: () => toggleTag(tag)
              }
            ),
            " ",
            tag
          ] }, tag)),
          /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
            /* @__PURE__ */ jsx(
              TextInput,
              {
                value: form.new_tag,
                placeholder: "new-tag",
                onChange: (e) => setForm({ ...form, new_tag: e.target.value }),
                onKeyDown: (e) => {
                  if (e.key === "Enter") {
                    e.preventDefault();
                    addTypedTag();
                  }
                }
              }
            ),
            /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: addTypedTag, children: "Add tag" })
          ] })
        ] }) }),
        /* @__PURE__ */ jsxs("label", { children: [
          /* @__PURE__ */ jsx(
            "input",
            {
              type: "checkbox",
              checked: form.enabled,
              onChange: (e) => setForm({ ...form, enabled: e.target.checked })
            }
          ),
          " ",
          "Enabled"
        ] }),
        /* @__PURE__ */ jsxs("label", { children: [
          /* @__PURE__ */ jsx(
            "input",
            {
              type: "checkbox",
              checked: form.allow_anonymous,
              onChange: (e) => setForm({ ...form, allow_anonymous: e.target.checked })
            }
          ),
          " ",
          "Allow anonymous"
        ] }),
        /* @__PURE__ */ jsx(Field, { label: "Fallback app (optional Docked App id)", children: /* @__PURE__ */ jsx(
          TextInput,
          {
            value: form.fallback_app,
            placeholder: "legacy-app",
            onChange: (e) => setForm({ ...form, fallback_app: e.target.value })
          }
        ) }),
        /* @__PURE__ */ jsx(Field, { label: "Raw paths (optional, comma-separated patterns)", children: /* @__PURE__ */ jsx(
          TextInput,
          {
            value: form.raw_paths,
            placeholder: "/download/*, *.csv",
            onChange: (e) => setForm({ ...form, raw_paths: e.target.value })
          }
        ) }),
        /* @__PURE__ */ jsx(Button, { variant: "primary", disabled: busy, onClick: () => void save(), children: "Save" }),
        /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => setEditing(null), children: "Cancel" })
      ] }) : null,
      error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
      rows.length === 0 && !error ? /* @__PURE__ */ jsx(EmptyState, { children: "No Web Consoles configured." }) : /* @__PURE__ */ jsx(
        DataGrid,
        {
          gridId: "inventory.consoles",
          columns: [
            { id: "id", header: "ID", value: "id" },
            { id: "display_name", header: "Name", value: "display_name" },
            { id: "prefix", header: "Prefix", value: "prefix" },
            {
              id: "entrypoint",
              header: "Entrypoint",
              value: (c) => c.entrypoint || "(built-in)"
            },
            {
              id: "enabled",
              header: "Enabled",
              value: (c) => c.enabled ? "yes" : "no",
              cell: (c) => /* @__PURE__ */ jsx(Badge, { tone: c.enabled ? "success" : "danger", children: c.enabled ? "yes" : "no" })
            },
            {
              id: "allow_anonymous",
              header: "Anonymous",
              value: (c) => c.allow_anonymous ? "yes" : "no"
            },
            {
              id: "nav",
              header: "Nav tags",
              value: (c) => (c.nav_tags ?? []).length ? c.nav_tags.join(", ") : "all"
            },
            {
              id: "fallback_app",
              header: "Fallback",
              value: (c) => c.fallback_app || ""
            },
            {
              id: "actions",
              header: "Actions",
              value: () => null,
              sortable: false,
              filterable: false,
              cell: (c) => /* @__PURE__ */ jsxs(Fragment, { children: [
                /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => startEdit(c), children: "Edit" }),
                " ",
                c.builtin ? null : /* @__PURE__ */ jsx(Button, { disabled: busy, onClick: () => void remove(c.id), children: "Delete" })
              ] })
            }
          ],
          rows,
          rowKey: (c) => c.id
        }
      )
    ] })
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
