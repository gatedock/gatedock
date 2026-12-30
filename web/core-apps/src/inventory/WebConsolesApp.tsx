import { useCallback, useEffect, useRef, useState } from "react";
import { Dialog } from "@gatedock/ui";
import { api, ApiError } from "../api";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { Badge, DataGrid } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextArea, TextInput } from "../shared/Field";
import { Panel } from "../shared/Panel";

type WebConsole = {
  id: string;
  display_name: string;
  prefix: string;
  entrypoint: string;
  css: string;
  enabled: boolean;
  nav_tags_include: string[];
  nav_tags_exclude: string[];
  allow_anonymous: boolean;
  fallback_app: string;
  raw_paths: string[];
  builtin: boolean;
};

type DockedAppRow = { id: string };

type FormState = {
  id: string;
  display_name: string;
  prefix: string;
  entrypoint: string;
  css: string;
  nav_tags_include: string[];
  nav_tags_exclude: string[];
  new_include: string;
  new_exclude: string;
  enabled: boolean;
  allow_anonymous: boolean;
  fallback_app: string;
  raw_paths: string;
};

type FieldKey =
  | "id"
  | "display_name"
  | "prefix"
  | "entrypoint"
  | "css"
  | "nav_tags"
  | "fallback_app"
  | "raw_paths"
  | "form";

const emptyForm: FormState = {
  id: "",
  display_name: "",
  prefix: "/",
  entrypoint: "",
  css: "",
  nav_tags_include: [],
  nav_tags_exclude: [],
  new_include: "",
  new_exclude: "",
  enabled: true,
  allow_anonymous: false,
  fallback_app: "",
  raw_paths: "",
};

function TagPicker({
  tags,
  selected,
  draft,
  draftLabel,
  busy,
  onToggle,
  onDraft,
  onAdd,
}: {
  tags: string[];
  selected: string[];
  draft: string;
  draftLabel: string;
  busy: boolean;
  onToggle: (tag: string) => void;
  onDraft: (value: string) => void;
  onAdd: () => void;
}) {
  return (
    <div>
      <div className="gd-chip-row">
        {tags.length === 0 ? <span className="gd-field-hint">No tags yet.</span> : null}
        {tags.map((tag) => {
          const pressed = selected.includes(tag);
          return (
            <button
              key={tag}
              type="button"
              className="gd-grid-chip"
              aria-pressed={pressed}
              onClick={() => onToggle(tag)}
            >
              {tag}
            </button>
          );
        })}
      </div>
      <div className="gd-toolbar">
        <TextInput
          aria-label={draftLabel}
          value={draft}
          placeholder="new-tag"
          onChange={(e) => onDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              onAdd();
            }
          }}
        />
        <Button disabled={busy} onClick={onAdd}>
          Add tag
        </Button>
      </div>
    </div>
  );
}

function uniqueTags(tags: string[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const raw of tags) {
    const tag = raw.trim();
    if (!tag || seen.has(tag)) continue;
    seen.add(tag);
    out.push(tag);
  }
  return out;
}

function errorText(err: unknown): string {
  const raw = err instanceof Error ? err.message : "Save failed";
  const trimmed = raw.trim();
  try {
    const parsed = JSON.parse(trimmed) as { error?: string };
    if (parsed.error) return parsed.error;
  } catch {
    /* plain text */
  }
  return trimmed || (err instanceof ApiError ? err.message : "Save failed");
}

function looksBadPath(value: string): boolean {
  const path = value.trim();
  if (!path) return false;
  return !path.startsWith("/") || path.startsWith("//") || path.includes("..") || path.includes("://");
}

function fieldForError(message: string, form: FormState): FieldKey {
  const text = message.toLowerCase();
  if (text.includes("display_name")) return "display_name";
  if (text.includes("prefix") || text.includes("overlap")) return "prefix";
  if (text.includes("fallback")) return "fallback_app";
  if (text.includes("nav_tags") || text.includes("both") || text.includes("slug")) return "nav_tags";
  if (text.includes("raw_paths")) return "raw_paths";
  if (text.includes("path must") || text.includes("served by gatedock") || text.includes("entrypoint") || text.includes("css")) {
    if (looksBadPath(form.entrypoint)) return "entrypoint";
    if (looksBadPath(form.css)) return "css";
    return form.css.trim() && !form.entrypoint.trim() ? "css" : "entrypoint";
  }
  if (text.includes("id ")) return "id";
  return "form";
}

/** Admin page for Gateway Web Consoles. Lives with App Inventory, not IAM Admin. */
export function WebConsolesApp() {
  const rootRef = useRef<HTMLDivElement>(null);
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const addRef = useRef<HTMLButtonElement>(null);
  const editRefs = useRef(new Map<string, HTMLButtonElement>());
  const [rows, setRows] = useState<WebConsole[]>([]);
  const [apps, setApps] = useState<DockedAppRow[]>([]);
  const [discovered, setDiscovered] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState<string | null>(null);
  const [returnFocus, setReturnFocus] = useState<HTMLElement | null>(null);
  const [form, setForm] = useState(emptyForm);
  const [fieldErrors, setFieldErrors] = useState<Partial<Record<FieldKey, string>>>({});
  const [saveFailed, setSaveFailed] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const load = useCallback(async () => {
    const [list, tagRes, appList] = await Promise.all([
      api<WebConsole[]>("/apps/inventory/api/consoles"),
      api<{ tags: string[] }>("/apps/inventory/api/nav-tags"),
      api<DockedAppRow[]>("/apps/inventory/api/apps"),
    ]);
    setRows(list ?? []);
    setDiscovered(tagRes?.tags ?? []);
    setApps(appList ?? []);
  }, []);

  useEffect(() => {
    setAnchor(rootRef.current);
  }, []);

  useEffect(() => {
    load().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load Web Consoles");
    });
  }, [load]);

  function closeDialog() {
    setEditing(null);
    setConfirmDelete(false);
    setFieldErrors({});
    setSaveFailed(false);
  }

  function clearSaveError() {
    setFieldErrors({});
    setSaveFailed(false);
  }

  function patchForm(patch: Partial<FormState>) {
    setForm((prev) => ({ ...prev, ...patch }));
    clearSaveError();
  }

  function dialogBody(): HTMLElement | null {
    const root = rootRef.current?.getRootNode();
    if (root instanceof ShadowRoot || root instanceof Document) {
      return root.querySelector(".gd-grid-dialog-body");
    }
    return document.querySelector(".gd-grid-dialog-body");
  }

  function revealSaveError(focusField: boolean) {
    const body = dialogBody();
    if (!body) return;
    const error =
      body.querySelector<HTMLElement>(".gd-field-error") ?? body.querySelector<HTMLElement>(".gd-error");
    error?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    if (!focusField || !error) return;
    const field = error.closest("label")?.querySelector<HTMLElement>("input, select, textarea");
    field?.focus();
  }

  function startCreate() {
    setReturnFocus(addRef.current);
    setEditing("new");
    setForm(emptyForm);
    setFieldErrors({});
    setSaveFailed(false);
    setConfirmDelete(false);
    setError(null);
  }

  function startEdit(row: WebConsole) {
    setReturnFocus(editRefs.current.get(row.id) ?? null);
    setEditing(row.id);
    setForm({
      id: row.id,
      display_name: row.display_name,
      prefix: row.prefix,
      entrypoint: row.entrypoint,
      css: row.css,
      nav_tags_include: uniqueTags(row.nav_tags_include ?? []),
      nav_tags_exclude: uniqueTags(row.nav_tags_exclude ?? []),
      new_include: "",
      new_exclude: "",
      enabled: row.enabled,
      allow_anonymous: row.allow_anonymous,
      fallback_app: row.fallback_app || "",
      raw_paths: (row.raw_paths ?? []).join("\n"),
    });
    setFieldErrors({});
    setSaveFailed(false);
    setConfirmDelete(false);
    setError(null);
  }

  function sharedTags(include: string[], exclude: string[]): string[] {
    const other = new Set(exclude);
    return include.filter((tag) => other.has(tag));
  }

  function toggleTag(list: "nav_tags_include" | "nav_tags_exclude", tag: string) {
    setForm((prev) => {
      const current = prev[list];
      const next = current.includes(tag) ? current.filter((item) => item !== tag) : [...current, tag];
      return { ...prev, [list]: next };
    });
    clearSaveError();
  }

  function addTypedTag(list: "nav_tags_include" | "nav_tags_exclude") {
    const draft = list === "nav_tags_include" ? form.new_include : form.new_exclude;
    const tag = draft.trim();
    if (!tag) return;
    setForm((prev) => ({
      ...prev,
      [list]: uniqueTags([...prev[list], tag]),
      new_include: list === "nav_tags_include" ? "" : prev.new_include,
      new_exclude: list === "nav_tags_exclude" ? "" : prev.new_exclude,
    }));
    clearSaveError();
  }

  const current = rows.find((row) => row.id === editing) ?? null;
  const builtin = current?.builtin === true;
  const idLocked = editing !== "new";
  const pickerTags = uniqueTags([
    ...discovered,
    ...form.nav_tags_include,
    ...form.nav_tags_exclude,
  ]).sort();
  const overlap = sharedTags(uniqueTags(form.nav_tags_include), uniqueTags(form.nav_tags_exclude));
  const overlapError =
    overlap.length > 0 ? `A tag cannot be in both lists: ${overlap.join(", ")}` : fieldErrors.nav_tags;

  async function save() {
    setBusy(true);
    setError(null);
    setFieldErrors({});
    setSaveFailed(false);
    const nav_tags_include = uniqueTags(form.nav_tags_include);
    const nav_tags_exclude = uniqueTags(form.nav_tags_exclude);
    const overlap = sharedTags(nav_tags_include, nav_tags_exclude);
    if (overlap.length > 0) {
      setFieldErrors({ nav_tags: `A tag cannot be in both lists: ${overlap.join(", ")}` });
      setSaveFailed(true);
      setBusy(false);
      return;
    }
    const raw_paths = form.raw_paths
      .split(/[\n,]/)
      .map((path) => path.trim())
      .filter(Boolean);
    const payload = {
      display_name: form.display_name,
      prefix: form.prefix,
      entrypoint: form.entrypoint,
      css: form.css,
      enabled: form.enabled,
      allow_anonymous: form.allow_anonymous,
      nav_tags_include,
      nav_tags_exclude,
      fallback_app: form.fallback_app.trim(),
      raw_paths,
    };
    try {
      if (editing === "new") {
        await api("/apps/inventory/api/consoles", {
          method: "POST",
          body: JSON.stringify({ id: form.id, ...payload }),
        });
      } else if (editing) {
        await api(`/apps/inventory/api/consoles/${encodeURIComponent(editing)}`, {
          method: "PATCH",
          body: JSON.stringify(payload),
        });
      }
      closeDialog();
      await load();
    } catch (e: unknown) {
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
    } catch (e: unknown) {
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

  const title = editing === "new" ? "Add Web Console" : `Edit ${current?.display_name || editing || "Web Console"}`;

  return (
    <div className="gd-app" ref={rootRef}>
      <PageHeader
        title="Web Consoles"
        description="Admin-configured Console shells. Add or edit a Console in the dialog."
      />
      <Panel>
        <div className="gd-toolbar">
          <Button ref={addRef} variant="primary" disabled={busy} onClick={startCreate}>
            Add Web Console
          </Button>
        </div>
        {error ? <ErrorState message={error} /> : null}
        {rows.length === 0 && !error ? (
          <EmptyState>No Web Consoles configured.</EmptyState>
        ) : (
          <DataGrid
            gridId="inventory.consoles"
            columns={[
              { id: "id", header: "ID", value: "id" },
              { id: "display_name", header: "Name", value: "display_name" },
              { id: "prefix", header: "Prefix", value: "prefix" },
              {
                id: "entrypoint",
                header: "Script Module",
                value: (c) => c.entrypoint || "(built-in)",
              },
              {
                id: "enabled",
                header: "Enabled",
                value: (c) => (c.enabled ? "yes" : "no"),
                cell: (c) => <Badge tone={c.enabled ? "success" : "danger"}>{c.enabled ? "yes" : "no"}</Badge>,
              },
              {
                id: "allow_anonymous",
                header: "Anonymous",
                value: (c) => (c.allow_anonymous ? "yes" : "no"),
              },
              {
                id: "nav",
                header: "Nav tags",
                value: (c) => {
                  const include = (c.nav_tags_include ?? []).join(", ") || "all";
                  const exclude = (c.nav_tags_exclude ?? []).join(", ");
                  return exclude ? `include ${include}; exclude ${exclude}` : include;
                },
              },
              {
                id: "fallback_app",
                header: "Default Docked App",
                value: (c) => c.fallback_app || "",
              },
              {
                id: "actions",
                header: "Actions",
                value: () => null,
                sortable: false,
                filterable: false,
                cell: (c) => (
                  <Button
                    ref={(node) => {
                      if (node) editRefs.current.set(c.id, node);
                      else editRefs.current.delete(c.id);
                    }}
                    disabled={busy}
                    onClick={() => startEdit(c)}
                  >
                    Edit
                  </Button>
                ),
              },
            ]}
            rows={rows}
            rowKey={(c) => c.id}
          />
        )}
      </Panel>
      <Dialog
        open={editing !== null}
        title={title}
        anchor={anchor}
        returnFocus={returnFocus}
        wide
        onClose={closeDialog}
        footerError={
          saveFailed && !confirmDelete ? (
            <button
              type="button"
              className="gd-grid-dialog-footer-error"
              role="alert"
              aria-live="assertive"
              onClick={() => revealSaveError(true)}
            >
              <svg width="14" height="14" viewBox="0 0 16 16" aria-hidden="true">
                <circle cx="8" cy="8" r="7" fill="none" stroke="currentColor" strokeWidth="1.5" />
                <path d="M8 4.2v5" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
                <circle cx="8" cy="11.4" r="0.8" fill="currentColor" />
              </svg>
              Couldn't save — see error above
            </button>
          ) : null
        }
        footer={
          confirmDelete ? (
            <>
              <Button disabled={busy} onClick={() => setConfirmDelete(false)}>
                Back
              </Button>
              <Button variant="primary" disabled={busy} onClick={() => void remove()}>
                Delete Console
              </Button>
            </>
          ) : (
            <>
              {!builtin && editing !== "new" ? (
                <Button disabled={busy} onClick={() => setConfirmDelete(true)}>
                  Delete
                </Button>
              ) : null}
              <Button disabled={busy} onClick={closeDialog}>
                Cancel
              </Button>
              <Button variant="primary" disabled={busy} onClick={() => void save()}>
                Save
              </Button>
            </>
          )
        }
      >
        {confirmDelete ? (
          <p role="alert">Delete this Web Console? This cannot be undone.</p>
        ) : (
          <>
            {fieldErrors.form ? <ErrorState message={fieldErrors.form} /> : null}
            <fieldset className="gd-form-section">
              <legend>Basics</legend>
              <Field label="Id" hint="Lowercase slug. The built-in id cannot change." error={fieldErrors.id}>
                <TextInput
                  value={form.id}
                  disabled={idLocked}
                  onChange={(e) => patchForm({ id: e.target.value })}
                />
              </Field>
              <Field label="Display name" hint="Shown in the document title." error={fieldErrors.display_name}>
                <TextInput
                  value={form.display_name}
                  onChange={(e) => patchForm({ display_name: e.target.value })}
                />
              </Field>
              <Field
                label="Prefix"
                hint="Use / or a path such as /ops. Reserved and overlapping prefixes are rejected."
                error={fieldErrors.prefix}
              >
                <TextInput value={form.prefix} onChange={(e) => patchForm({ prefix: e.target.value })} />
              </Field>
              <button
                type="button"
                className="gd-switch"
                role="switch"
                aria-checked={form.enabled}
                onClick={() => patchForm({ enabled: !form.enabled })}
              >
                <span className="gd-switch-track" aria-hidden="true">
                  <span className="gd-switch-thumb" />
                </span>
                Enabled
              </button>
              <span className="gd-field-hint">Disabled Consoles are not served.</span>
              <button
                type="button"
                className="gd-switch"
                role="switch"
                aria-checked={form.allow_anonymous}
                onClick={() => patchForm({ allow_anonymous: !form.allow_anonymous })}
              >
                <span className="gd-switch-track" aria-hidden="true">
                  <span className="gd-switch-thumb" />
                </span>
                Allow anonymous
              </button>
              <span className="gd-field-hint">Visitors without a session can open this Console.</span>
            </fieldset>
            <fieldset className="gd-form-section">
              <legend>Custom Implementation</legend>
              <Field
                label="Script Module"
                hint="JS module served through GateDock. Leave blank to use the built-in Console."
                error={fieldErrors.entrypoint}
              >
                <TextInput
                  value={form.entrypoint}
                  placeholder="/apps/my-console/console.js"
                  onChange={(e) => patchForm({ entrypoint: e.target.value })}
                />
              </Field>
              <Field
                label="Stylesheet"
                hint="Optional stylesheet served through GateDock, loaded before the script module."
                error={fieldErrors.css}
              >
                <TextInput
                  value={form.css}
                  placeholder="/apps/my-console/theme.css"
                  onChange={(e) => patchForm({ css: e.target.value })}
                />
              </Field>
            </fieldset>
            <fieldset className="gd-form-section">
              <legend>Navigation Tags</legend>
              {overlapError ? (
                <span className="gd-field-error" role="alert">
                  {overlapError}
                </span>
              ) : null}
              <div className="gd-tag-columns">
                <div className="gd-field">
                  <span>Include only</span>
                  <TagPicker
                    tags={pickerTags}
                    selected={form.nav_tags_include}
                    draft={form.new_include}
                    draftLabel="New include tag"
                    busy={busy}
                    onToggle={(tag) => toggleTag("nav_tags_include", tag)}
                    onDraft={(value) => patchForm({ new_include: value })}
                    onAdd={() => addTypedTag("nav_tags_include")}
                  />
                  <span className="gd-field-hint">Only show nav items with these tags. Leave empty to show all.</span>
                </div>
                <div className="gd-field">
                  <span>Exclude</span>
                  <TagPicker
                    tags={pickerTags}
                    selected={form.nav_tags_exclude}
                    draft={form.new_exclude}
                    draftLabel="New exclude tag"
                    busy={busy}
                    onToggle={(tag) => toggleTag("nav_tags_exclude", tag)}
                    onDraft={(value) => patchForm({ new_exclude: value })}
                    onAdd={() => addTypedTag("nav_tags_exclude")}
                  />
                  <span className="gd-field-hint">Hide nav items with these tags.</span>
                </div>
              </div>
            </fieldset>
            <fieldset className="gd-form-section">
              <legend>Navigation & legacy</legend>
              <Field
                label="Default Docked App"
                hint="Docked App that serves any path under this console's prefix that isn't a console page."
                error={fieldErrors.fallback_app}
              >
                <select
                  value={form.fallback_app}
                  onChange={(e) => patchForm({ fallback_app: e.target.value })}
                >
                  <option value="">None</option>
                  {apps.map((app) => (
                    <option key={app.id} value={app.id}>
                      {app.id}
                    </option>
                  ))}
                </select>
              </Field>
              <Field
                label="Direct Paths"
                hint="Paths served directly by the Default Docked App, without the console frame. Sign-in, permissions, and audit still apply."
                error={fieldErrors.raw_paths}
              >
                <TextArea
                  value={form.raw_paths}
                  onChange={(e) => patchForm({ raw_paths: e.target.value })}
                />
              </Field>
            </fieldset>
          </>
        )}
      </Dialog>
    </div>
  );
}
