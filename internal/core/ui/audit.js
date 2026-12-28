var __defProp = Object.defineProperty;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __publicField = (obj, key, value) => __defNormalProp(obj, typeof key !== "symbol" ? key + "" : key, value);
import { jsxs, jsx } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";
import { useState, useCallback, useEffect } from "react";
const css = '/* Shared look for Core Docked Apps. Colors match the Console content pane. */\n:host {\n  display: block;\n  min-height: 100%;\n}\n\n.gd-app {\n  --gd-slate: #0f172a;\n  --gd-sky: #0ea5e9;\n  --gd-sky-dim: #0284c7;\n  --gd-muted: #64748b;\n  --gd-line: #e2e8f0;\n  --gd-bg: #f8fafc;\n  box-sizing: border-box;\n  padding: 1rem 1.25rem 2rem;\n  color: var(--gd-slate);\n  background: var(--gd-bg);\n  font-family: "IBM Plex Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 14px;\n  line-height: 1.45;\n  min-height: 100%;\n}\n\n.gd-app *,\n.gd-app *::before,\n.gd-app *::after {\n  box-sizing: border-box;\n}\n\n.gd-page-header {\n  margin: 0 0 1rem;\n}\n\n.gd-page-header h1 {\n  font-family: "DM Sans", ui-sans-serif, system-ui, sans-serif;\n  font-size: 1.25rem;\n  font-weight: 650;\n  margin: 0 0 0.35rem;\n}\n\n.gd-page-header p {\n  margin: 0;\n  color: var(--gd-muted);\n}\n\n.gd-tabs {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 1rem;\n}\n\n.gd-tabs button {\n  border: 1px solid var(--gd-line);\n  background: #fff;\n  padding: 0.4rem 0.75rem;\n  border-radius: 6px;\n  cursor: pointer;\n  font: inherit;\n  font-weight: 600;\n  color: var(--gd-slate);\n}\n\n.gd-tabs button.active {\n  background: var(--gd-slate);\n  color: #fff;\n  border-color: var(--gd-slate);\n}\n\n.gd-panel {\n  background: #fff;\n  border: 1px solid var(--gd-line);\n  border-radius: 8px;\n  padding: 1rem;\n}\n\n.gd-toolbar {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  margin-bottom: 0.75rem;\n  align-items: center;\n}\n\n.gd-row {\n  display: flex;\n  gap: 1rem;\n  flex-wrap: wrap;\n}\n\n.gd-col {\n  flex: 1;\n  min-width: 240px;\n}\n\n.gd-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #fff;\n  color: var(--gd-slate);\n  cursor: pointer;\n}\n\n.gd-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-btn-primary {\n  background: var(--gd-sky);\n  color: #fff;\n  border-color: var(--gd-sky);\n}\n\n.gd-btn-primary:hover:not(:disabled) {\n  background: var(--gd-sky-dim);\n  border-color: var(--gd-sky-dim);\n}\n\n.gd-field {\n  display: grid;\n  gap: 0.2rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea,\n.gd-toolbar input,\n.gd-toolbar select {\n  padding: 0.45rem 0.6rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  font: inherit;\n  font-weight: 400;\n  color: var(--gd-slate);\n  background: #fff;\n}\n\n.gd-field textarea {\n  width: 100%;\n  min-height: 4.5rem;\n  font-family: ui-monospace, monospace;\n  font-size: 0.8rem;\n}\n\n.gd-table-wrap {\n  overflow: auto;\n}\n\n.gd-table {\n  width: 100%;\n  border-collapse: collapse;\n  font-size: 0.875rem;\n}\n\n.gd-table th,\n.gd-table td {\n  text-align: left;\n  padding: 0.5rem;\n  border-bottom: 1px solid var(--gd-line);\n  vertical-align: top;\n}\n\n.gd-table th {\n  font-size: 0.75rem;\n  text-transform: uppercase;\n  letter-spacing: 0.04em;\n  color: var(--gd-muted);\n}\n\n.gd-table tbody tr.clickable {\n  cursor: pointer;\n}\n\n.gd-table tbody tr.clickable:hover {\n  background: #f8fafc;\n}\n\n.gd-table tbody tr.gd-selected {\n  background: #e0f2fe;\n}\n\n.gd-muted {\n  color: var(--gd-muted);\n}\n\n.gd-inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-tooltip {\n  border-bottom: 1px dotted var(--gd-muted);\n  cursor: help;\n}\n\n.gd-badge {\n  display: inline-block;\n  padding: 0.1rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n  font-size: 0.75rem;\n}\n\n.gd-badge.ok {\n  background: #dcfce7;\n}\n\n.gd-badge.bad {\n  background: #fee2e2;\n}\n\n.gd-badge.warn {\n  background: #fef9c3;\n}\n\n.gd-empty,\n.gd-error {\n  padding: 1rem;\n  border-radius: 8px;\n  border: 1px solid var(--gd-line);\n  background: #fff;\n}\n\n.gd-error {\n  border-color: #fecaca;\n  background: #fef2f2;\n  color: #991b1b;\n}\n\n.gd-listbox {\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  min-height: 180px;\n  max-height: 280px;\n  overflow: auto;\n  background: #fff;\n}\n\n.gd-listbox button {\n  display: block;\n  width: 100%;\n  text-align: left;\n  padding: 0.4rem 0.6rem;\n  cursor: pointer;\n  border: 0;\n  border-bottom: 1px solid #f1f5f9;\n  background: transparent;\n  font: inherit;\n  color: inherit;\n}\n\n.gd-listbox button:hover,\n.gd-listbox button.sel {\n  background: #e0f2fe;\n}\n\n.gd-listbox button.inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-method {\n  font-family: ui-monospace, monospace;\n  font-size: 0.75rem;\n  font-weight: 700;\n  padding: 0.15rem 0.4rem;\n  border-radius: 4px;\n  background: #e2e8f0;\n}\n\n.gd-method.get {\n  background: #dbeafe;\n  color: #1e40af;\n}\n\n.gd-method.post {\n  background: #dcfce7;\n  color: #166534;\n}\n\n.gd-method.put,\n.gd-method.patch {\n  background: #fef9c3;\n  color: #854d0e;\n}\n\n.gd-method.delete {\n  background: #fee2e2;\n  color: #991b1b;\n}\n\n.gd-op-row {\n  display: flex;\n  gap: 0.75rem;\n  align-items: center;\n  flex-wrap: wrap;\n  margin: 0.35rem 0;\n}\n\n.gd-op-path {\n  font-family: ui-monospace, monospace;\n  font-size: 0.875rem;\n}\n\n.gd-try-form {\n  flex-basis: 100%;\n  display: grid;\n  gap: 0.5rem;\n  padding: 0.75rem;\n  border: 1px solid var(--gd-line);\n  border-radius: 6px;\n  background: #f8fafc;\n}\n\n.gd-try-actions {\n  display: flex;\n  gap: 0.5rem;\n}\n\n.gd-try-out {\n  background: #0f172a;\n  color: #e2e8f0;\n  padding: 0.75rem;\n  border-radius: 6px;\n  overflow: auto;\n  font-size: 0.8rem;\n  max-height: 220px;\n  flex-basis: 100%;\n  white-space: pre-wrap;\n}\n\n.gd-stack {\n  display: grid;\n  gap: 0.75rem;\n}\n\n.gd-inline-form {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  align-items: end;\n  margin-bottom: 0.75rem;\n}\n';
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
function Table({
  columns,
  rows,
  rowKey,
  onRowClick,
  rowClassName
}) {
  return /* @__PURE__ */ jsx("div", { className: "gd-table-wrap", children: /* @__PURE__ */ jsxs("table", { className: "gd-table", children: [
    /* @__PURE__ */ jsx("thead", { children: /* @__PURE__ */ jsx("tr", { children: columns.map((col) => /* @__PURE__ */ jsx("th", { children: col.header }, col.header)) }) }),
    /* @__PURE__ */ jsx("tbody", { children: rows.map((row, index) => {
      const extra = rowClassName == null ? void 0 : rowClassName(row);
      const clickable = Boolean(onRowClick);
      const className = [clickable ? "clickable" : "", extra].filter(Boolean).join(" ");
      return /* @__PURE__ */ jsx(
        "tr",
        {
          className: className || void 0,
          onClick: onRowClick ? () => onRowClick(row) : void 0,
          children: columns.map((col) => /* @__PURE__ */ jsx("td", { children: col.cell(row) }, col.header))
        },
        rowKey(row, index)
      );
    }) })
  ] }) });
}
function EmptyState({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-empty gd-muted", children });
}
function ErrorState({ message }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-error", role: "alert", children: message });
}
function Select(props) {
  return /* @__PURE__ */ jsx("select", { ...props });
}
function Panel({ children }) {
  return /* @__PURE__ */ jsx("div", { className: "gd-panel", children });
}
function AuditApp() {
  const [userId, setUserId] = useState("");
  const [appId, setAppId] = useState("");
  const [decision, setDecision] = useState("");
  const [path, setPath] = useState("");
  const [note, setNote] = useState("");
  const [events, setEvents] = useState([]);
  const [error, setError] = useState(null);
  const run = useCallback(async () => {
    const q = new URLSearchParams();
    if (userId) q.set("user_id", userId);
    if (appId) q.set("app_id", appId);
    if (decision) q.set("decision", decision);
    if (path) q.set("path", path);
    if (note) q.set("audit_note", note);
    const list = await api(`/apps/audit/api/events?${q.toString()}`);
    setEvents(list ?? []);
  }, [userId, appId, decision, path, note]);
  useEffect(() => {
    run().catch((e) => {
      setError(e instanceof Error ? e.message : "Failed to load audit log");
    });
  }, []);
  return /* @__PURE__ */ jsxs("div", { className: "gd-app", children: [
    /* @__PURE__ */ jsx(PageHeader, { title: "Audit Log" }),
    /* @__PURE__ */ jsxs(Panel, { children: [
      /* @__PURE__ */ jsxs("div", { className: "gd-toolbar", children: [
        /* @__PURE__ */ jsx(
          "input",
          {
            placeholder: "user id",
            value: userId,
            onChange: (e) => setUserId(e.target.value)
          }
        ),
        /* @__PURE__ */ jsx(
          "input",
          {
            placeholder: "app id",
            value: appId,
            onChange: (e) => setAppId(e.target.value)
          }
        ),
        /* @__PURE__ */ jsxs(Select, { value: decision, onChange: (e) => setDecision(e.target.value), children: [
          /* @__PURE__ */ jsx("option", { value: "", children: "any decision" }),
          /* @__PURE__ */ jsx("option", { value: "allow", children: "allow" }),
          /* @__PURE__ */ jsx("option", { value: "deny", children: "deny" })
        ] }),
        /* @__PURE__ */ jsx(
          "input",
          {
            placeholder: "path contains",
            value: path,
            onChange: (e) => setPath(e.target.value)
          }
        ),
        /* @__PURE__ */ jsx(
          "input",
          {
            placeholder: "audit note contains",
            value: note,
            onChange: (e) => setNote(e.target.value)
          }
        ),
        /* @__PURE__ */ jsx(
          Button,
          {
            variant: "primary",
            onClick: () => {
              setError(null);
              run().catch((e) => {
                setError(e instanceof Error ? e.message : "Filter failed");
              });
            },
            children: "Filter"
          }
        )
      ] }),
      error ? /* @__PURE__ */ jsx(ErrorState, { message: error }) : null,
      events.length === 0 && !error ? /* @__PURE__ */ jsx(EmptyState, { children: "No audit events match these filters." }) : /* @__PURE__ */ jsx(
        Table,
        {
          columns: [
            { header: "Time", cell: (e) => String(e.timestamp ?? "") },
            { header: "Type", cell: (e) => e.event_type || "" },
            { header: "User", cell: (e) => e.actor_username || "" },
            { header: "App", cell: (e) => e.app_id || "" },
            { header: "Method", cell: (e) => e.method || "" },
            { header: "Path", cell: (e) => e.path || "" },
            { header: "Status", cell: (e) => String(e.status ?? "") },
            { header: "Decision", cell: (e) => e.decision || "" },
            { header: "Deny", cell: (e) => e.deny_reason || "" },
            { header: "Note", cell: (e) => e.audit_note || "" }
          ],
          rows: events,
          rowKey: (e, i) => `${e.timestamp}:${e.path}:${i}`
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
