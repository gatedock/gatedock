import { useCallback, useEffect, useState } from "react";
import { api } from "../api";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { Badge, DataGrid } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextInput } from "../shared/Field";
import { Panel } from "../shared/Panel";

type WebConsole = {
  id: string;
  display_name: string;
  prefix: string;
  entrypoint: string;
  css: string;
  enabled: boolean;
  nav_tags: string[];
  allow_anonymous: boolean;
  fallback_app: string;
  raw_paths: string[];
  builtin: boolean;
};

const emptyForm = {
  id: "ops",
  display_name: "Ops Console",
  prefix: "/ops",
  entrypoint: "",
  css: "",
  nav_tags: [] as string[],
  new_tag: "",
  enabled: true,
  allow_anonymous: false,
  fallback_app: "",
  raw_paths: "",
};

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

/** Admin page for Gateway Web Consoles. Lives with App Inventory, not IAM Admin. */
export function WebConsolesApp() {
  const [rows, setRows] = useState<WebConsole[]>([]);
  const [discovered, setDiscovered] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState<string | null>(null);
  const [form, setForm] = useState(emptyForm);

  const load = useCallback(async () => {
    const [list, tagRes] = await Promise.all([
      api<WebConsole[]>("/apps/inventory/api/consoles"),
      api<{ tags: string[] }>("/apps/inventory/api/nav-tags"),
    ]);
    setRows(list ?? []);
    setDiscovered(tagRes?.tags ?? []);
  }, []);

  useEffect(() => {
    load().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load Web Consoles");
    });
  }, [load]);

  function startCreate() {
    setEditing("new");
    setForm(emptyForm);
  }

  function startEdit(row: WebConsole) {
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
      raw_paths: (row.raw_paths ?? []).join("\n"),
    });
  }

  function toggleTag(tag: string) {
    setForm((prev) => {
      const has = prev.nav_tags.includes(tag);
      return {
        ...prev,
        nav_tags: has ? prev.nav_tags.filter((t) => t !== tag) : [...prev.nav_tags, tag],
      };
    });
  }

  function addTypedTag() {
    const tag = form.new_tag.trim();
    if (!tag) return;
    setForm((prev) => ({
      ...prev,
      nav_tags: uniqueTags([...prev.nav_tags, tag]),
      new_tag: "",
    }));
  }

  const pickerTags = uniqueTags([...discovered, ...form.nav_tags]).sort();

  async function save() {
    setBusy(true);
    setError(null);
    try {
      const nav_tags = uniqueTags(form.nav_tags);
      const raw_paths = form.raw_paths
        .split(/[\n,]/)
        .map((p) => p.trim())
        .filter(Boolean);
      const payload = {
        display_name: form.display_name,
        prefix: form.prefix,
        entrypoint: form.entrypoint,
        css: form.css,
        enabled: form.enabled,
        allow_anonymous: form.allow_anonymous,
        nav_tags,
        fallback_app: form.fallback_app.trim(),
        raw_paths,
      };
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
      setEditing(null);
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Save failed");
    } finally {
      setBusy(false);
    }
  }

  async function remove(id: string) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/inventory/api/consoles/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Delete failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="gd-app">
      <PageHeader
        title="Web Consoles"
        description="Admin-configured Console shells. The built-in Console stays available and can be remounted or pointed at a custom entrypoint."
      />
      <Panel>
        <div className="gd-toolbar">
          <Button variant="primary" disabled={busy} onClick={startCreate}>
            Add Web Console
          </Button>
        </div>
        {editing ? (
          <div className="gd-inline-form">
            {editing === "new" ? (
              <Field label="Id">
                <TextInput value={form.id} onChange={(e) => setForm({ ...form, id: e.target.value })} />
              </Field>
            ) : null}
            <Field label="Display name">
              <TextInput
                value={form.display_name}
                onChange={(e) => setForm({ ...form, display_name: e.target.value })}
              />
            </Field>
            <Field label="Prefix">
              <TextInput value={form.prefix} onChange={(e) => setForm({ ...form, prefix: e.target.value })} />
            </Field>
            <Field label="Entrypoint (same-origin path; blank keeps the built-in Console)">
              <TextInput
                value={form.entrypoint}
                onChange={(e) => setForm({ ...form, entrypoint: e.target.value })}
              />
            </Field>
            <Field label="CSS (optional same-origin path)">
              <TextInput value={form.css} onChange={(e) => setForm({ ...form, css: e.target.value })} />
            </Field>
            <Field label="Nav tags (blank shows every permitted entry)">
              <div>
                {pickerTags.length === 0 ? (
                  <p>No tags discovered yet. Type a tag to create one.</p>
                ) : (
                  pickerTags.map((tag) => (
                    <label key={tag} style={{ display: "inline-block", marginRight: "0.75rem" }}>
                      <input
                        type="checkbox"
                        checked={form.nav_tags.includes(tag)}
                        onChange={() => toggleTag(tag)}
                      />{" "}
                      {tag}
                    </label>
                  ))
                )}
                <div className="gd-toolbar">
                  <TextInput
                    value={form.new_tag}
                    placeholder="new-tag"
                    onChange={(e) => setForm({ ...form, new_tag: e.target.value })}
                    onKeyDown={(e) => {
                      if (e.key === "Enter") {
                        e.preventDefault();
                        addTypedTag();
                      }
                    }}
                  />
                  <Button disabled={busy} onClick={addTypedTag}>
                    Add tag
                  </Button>
                </div>
              </div>
            </Field>
            <label>
              <input
                type="checkbox"
                checked={form.enabled}
                onChange={(e) => setForm({ ...form, enabled: e.target.checked })}
              />{" "}
              Enabled
            </label>
            <label>
              <input
                type="checkbox"
                checked={form.allow_anonymous}
                onChange={(e) => setForm({ ...form, allow_anonymous: e.target.checked })}
              />{" "}
              Allow anonymous
            </label>
            <Field label="Fallback app (optional Docked App id)">
              <TextInput
                value={form.fallback_app}
                placeholder="legacy-app"
                onChange={(e) => setForm({ ...form, fallback_app: e.target.value })}
              />
            </Field>
            <Field label="Raw paths (optional, comma-separated patterns)">
              <TextInput
                value={form.raw_paths}
                placeholder="/download/*, *.csv"
                onChange={(e) => setForm({ ...form, raw_paths: e.target.value })}
              />
            </Field>
            <Button variant="primary" disabled={busy} onClick={() => void save()}>
              Save
            </Button>
            <Button disabled={busy} onClick={() => setEditing(null)}>
              Cancel
            </Button>
          </div>
        ) : null}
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
                header: "Entrypoint",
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
                value: (c) => ((c.nav_tags ?? []).length ? c.nav_tags.join(", ") : "all"),
              },
              {
                id: "fallback_app",
                header: "Fallback",
                value: (c) => c.fallback_app || "",
              },
              {
                id: "actions",
                header: "Actions",
                value: () => null,
                sortable: false,
                filterable: false,
                cell: (c) => (
                  <>
                    <Button disabled={busy} onClick={() => startEdit(c)}>
                      Edit
                    </Button>{" "}
                    {c.builtin ? null : (
                      <Button disabled={busy} onClick={() => void remove(c.id)}>
                        Delete
                      </Button>
                    )}
                  </>
                ),
              },
            ]}
            rows={rows}
            rowKey={(c) => c.id}
          />
        )}
      </Panel>
    </div>
  );
}
