import { useCallback, useEffect, useState } from "react";
import { api } from "../api";
import type { DiscoveryDoc, DockedApp } from "../types";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { Badge, DataGrid } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextInput } from "../shared/Field";
import { Panel } from "../shared/Panel";

function parseDiscovery(raw: string): DiscoveryDoc {
  try {
    return JSON.parse(raw || "{}") as DiscoveryDoc;
  } catch {
    return {};
  }
}

function defaultMetadataPlaceholder(baseURL: string): string {
  const base = baseURL.trim().replace(/\/+$/, "") || "<base URL>";
  return `${base}/.well-known/gatedock/metadata.json`;
}

type AppFormProps = {
  id: string;
  idLocked?: boolean;
  baseURL: string;
  metadataURL: string;
  navPrefix: string;
  advancedOpen: boolean;
  busy: boolean;
  submitLabel: string;
  onId: (value: string) => void;
  onBaseURL: (value: string) => void;
  onMetadataURL: (value: string) => void;
  onNavPrefix: (value: string) => void;
  onAdvancedOpen: (open: boolean) => void;
  onSubmit: () => void;
  onCancel?: () => void;
};

function AppForm({
  id,
  idLocked,
  baseURL,
  metadataURL,
  navPrefix,
  advancedOpen,
  busy,
  submitLabel,
  onId,
  onBaseURL,
  onMetadataURL,
  onNavPrefix,
  onAdvancedOpen,
  onSubmit,
  onCancel,
}: AppFormProps) {
  return (
    <div className="gd-inline-form">
      <Field label="Instance id">
        <TextInput value={id} disabled={idLocked} onChange={(e) => onId(e.target.value)} />
      </Field>
      <Field label="Base URL">
        <TextInput value={baseURL} onChange={(e) => onBaseURL(e.target.value)} />
      </Field>
      <details
        className="gd-advanced"
        open={advancedOpen}
        onToggle={(e) => onAdvancedOpen(e.currentTarget.open)}
      >
        <summary>Advanced</summary>
        <Field
          label="Metadata URL"
          hint="Optional. Leave empty to use the default path. It can be any same-origin URL, such as a PHP script."
        >
          <TextInput
            value={metadataURL}
            onChange={(e) => onMetadataURL(e.target.value)}
            placeholder={defaultMetadataPlaceholder(baseURL)}
          />
        </Field>
      </details>
      <Field label="Optional nav_prefix">
        <TextInput value={navPrefix} onChange={(e) => onNavPrefix(e.target.value)} />
      </Field>
      <Button variant="primary" disabled={busy} onClick={onSubmit}>
        {submitLabel}
      </Button>
      {onCancel ? (
        <Button disabled={busy} onClick={onCancel}>
          Cancel
        </Button>
      ) : null}
    </div>
  );
}

/** App Inventory: list, refresh, add, edit, and remove Docked Apps. */
export function InventoryApp() {
  const [apps, setApps] = useState<DockedApp[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [newId, setNewId] = useState("sandbox");
  const [newBase, setNewBase] = useState("http://localhost:9090");
  const [newMetadata, setNewMetadata] = useState("");
  const [newNav, setNewNav] = useState("");
  const [addAdvanced, setAddAdvanced] = useState(false);
  const [editBase, setEditBase] = useState("");
  const [editMetadata, setEditMetadata] = useState("");
  const [editNav, setEditNav] = useState("");
  const [editAdvanced, setEditAdvanced] = useState(false);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    const list = await api<DockedApp[]>("/apps/inventory/api/apps");
    setApps(list ?? []);
  }, []);

  useEffect(() => {
    load().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load Docked Apps");
    });
  }, [load]);

  function startAdd() {
    setEditingId(null);
    setAdding((v) => !v);
    setAddAdvanced(false);
    setNewMetadata("");
  }

  function startEdit(app: DockedApp) {
    setAdding(false);
    setEditingId(app.id);
    setEditBase(app.base_url || "");
    setEditMetadata(app.metadata_url || "");
    setEditNav(app.nav_prefix || "");
    setEditAdvanced(Boolean(app.metadata_url?.trim()));
  }

  async function refreshOne(id: string) {
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${id}/refresh`, { method: "POST" });
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Refresh failed");
    } finally {
      setBusy(false);
    }
  }

  async function refreshAll() {
    setBusy(true);
    try {
      for (const app of apps) {
        try {
          await api(`/apps/inventory/api/apps/${app.id}/refresh`, { method: "POST" });
        } catch {
          /* keep going so one bad app does not block the rest */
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
          metadata_url: addAdvanced ? newMetadata.trim() : "",
          nav_prefix: newNav || "",
        }),
      });
      setAdding(false);
      setAddAdvanced(false);
      setNewMetadata("");
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to add Docked App");
    } finally {
      setBusy(false);
    }
  }

  async function saveEdit() {
    if (!editingId || !editBase) return;
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${encodeURIComponent(editingId)}`, {
        method: "PATCH",
        body: JSON.stringify({
          base_url: editBase,
          metadata_url: editMetadata.trim(),
          nav_prefix: editNav || "",
        }),
      });
      setEditingId(null);
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to update Docked App");
    } finally {
      setBusy(false);
    }
  }

  async function removeApp(id: string) {
    if (!window.confirm("Remove?")) return;
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${id}`, { method: "DELETE" });
      if (editingId === id) setEditingId(null);
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to remove Docked App");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="gd-app">
      <PageHeader title="Docked Apps" />
      <Panel>
        <div className="gd-toolbar">
          <Button variant="primary" disabled={busy} onClick={() => void refreshAll()}>
            Refresh Discovery
          </Button>
          <Button disabled={busy} onClick={startAdd}>
            Add Docked App
          </Button>
        </div>
        {adding ? (
          <AppForm
            id={newId}
            baseURL={newBase}
            metadataURL={newMetadata}
            navPrefix={newNav}
            advancedOpen={addAdvanced}
            busy={busy}
            submitLabel="Add"
            onId={setNewId}
            onBaseURL={setNewBase}
            onMetadataURL={setNewMetadata}
            onNavPrefix={setNewNav}
            onAdvancedOpen={setAddAdvanced}
            onSubmit={() => void addApp()}
          />
        ) : null}
        {editingId ? (
          <AppForm
            id={editingId}
            idLocked
            baseURL={editBase}
            metadataURL={editMetadata}
            navPrefix={editNav}
            advancedOpen={editAdvanced}
            busy={busy}
            submitLabel="Save"
            onId={() => undefined}
            onBaseURL={setEditBase}
            onMetadataURL={setEditMetadata}
            onNavPrefix={setEditNav}
            onAdvancedOpen={setEditAdvanced}
            onSubmit={() => void saveEdit()}
            onCancel={() => setEditingId(null)}
          />
        ) : null}
        {error ? <ErrorState message={error} /> : null}
        {apps.length === 0 && !error ? (
          <EmptyState>No Docked Apps in the inventory.</EmptyState>
        ) : (
          <DataGrid
            gridId="inventory.apps"
            exportCsv={{ filename: "inventory-apps.csv" }}
            columns={[
              { id: "id", header: "ID", value: "id" },
              {
                id: "name",
                header: "Name",
                value: (a) => parseDiscovery(a.discovery_json).name || a.id,
              },
              {
                id: "version",
                header: "Version",
                value: (a) => a.version || parseDiscovery(a.discovery_json).version || "—",
              },
              {
                id: "ui_mode",
                header: "UI Mode",
                value: (a) =>
                  a.default_ui_mode ||
                  parseDiscovery(a.discovery_json).defaultUIMode ||
                  parseDiscovery(a.discovery_json).uiMode ||
                  "—",
                filter: { type: "select" },
              },
              {
                id: "health",
                header: "Health",
                value: (a) => (a.healthy ? "healthy" : "down"),
                filter: { type: "select", options: ["healthy", "down"] },
                cell: (a) => (
                  <Badge tone={a.healthy ? "success" : "danger"}>
                    {a.healthy ? "healthy" : "down"}
                  </Badge>
                ),
              },
              {
                id: "stale",
                header: "Stale",
                value: (a) => (a.stale ? "stale" : "fresh"),
                cell: (a) => (
                  <Badge tone={a.stale ? "warning" : "success"}>{a.stale ? "stale" : "fresh"}</Badge>
                ),
              },
              { id: "core", header: "Core", value: (a) => (a.core ? "yes" : "no") },
              {
                id: "actions",
                header: "Actions",
                value: () => null,
                sortable: false,
                filterable: false,
                cell: (a) => (
                  <>
                    <Button disabled={busy} onClick={() => void refreshOne(a.id)}>
                      Refresh
                    </Button>{" "}
                    {a.core ? null : (
                      <>
                        <Button disabled={busy} onClick={() => startEdit(a)}>
                          Edit
                        </Button>{" "}
                        <Button disabled={busy} onClick={() => void removeApp(a.id)}>
                          Remove
                        </Button>
                      </>
                    )}
                  </>
                ),
              },
            ]}
            rows={apps}
            rowKey={(a) => a.id}
          />
        )}
      </Panel>
    </div>
  );
}
