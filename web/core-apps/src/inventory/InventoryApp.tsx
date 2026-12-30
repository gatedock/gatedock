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

/** App Inventory: list, refresh, add, and remove Docked Apps. */
export function InventoryApp() {
  const [apps, setApps] = useState<DockedApp[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [newId, setNewId] = useState("sandbox");
  const [newBase, setNewBase] = useState("http://localhost:9090");
  const [newMetadata, setNewMetadata] = useState("");
  const [newNav, setNewNav] = useState("");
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
          metadata_url: newMetadata.trim(),
          nav_prefix: newNav || "",
        }),
      });
      setAdding(false);
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to add Docked App");
    } finally {
      setBusy(false);
    }
  }

  async function removeApp(id: string) {
    if (!window.confirm("Remove?")) return;
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${id}`, { method: "DELETE" });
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
          <Button disabled={busy} onClick={() => setAdding((v) => !v)}>
            Add Docked App
          </Button>
        </div>
        {adding ? (
          <div className="gd-inline-form">
            <Field label="Instance id">
              <TextInput value={newId} onChange={(e) => setNewId(e.target.value)} />
            </Field>
            <Field label="Base URL">
              <TextInput value={newBase} onChange={(e) => setNewBase(e.target.value)} />
            </Field>
            <Field
              label="Metadata URL"
              hint="Optional. Leave empty to use the default path. It can be any same-origin URL, such as a PHP script."
            >
              <TextInput
                value={newMetadata}
                onChange={(e) => setNewMetadata(e.target.value)}
                placeholder={`${newBase.replace(/\/$/, "") || "<base>"}/.well-known/gatedock/metadata.json`}
              />
            </Field>
            <Field label="Optional nav_prefix">
              <TextInput value={newNav} onChange={(e) => setNewNav(e.target.value)} />
            </Field>
            <Button variant="primary" disabled={busy} onClick={() => void addApp()}>
              Add
            </Button>
          </div>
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
                      <Button disabled={busy} onClick={() => void removeApp(a.id)}>
                        Remove
                      </Button>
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
