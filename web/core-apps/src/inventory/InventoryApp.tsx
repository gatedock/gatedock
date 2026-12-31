import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from "react";
import { api, ApiError } from "../api";
import type { DiscoveryDoc, DockedApp } from "../types";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { Badge, DataGrid, Dialog, IconButton } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextInput } from "../shared/Field";
import { Panel } from "../shared/Panel";
import { prettyJSON, tokenizeJSON } from "./highlightJSON";
import { appFormErrors, appFormValid, type AppFormErrors } from "./appForm";

type MetadataView = {
  id: string;
  metadata_url: string;
  last_fetched_at?: string | null;
  etag?: string;
  document?: unknown;
  error?: string;
};

type AppFormState = {
  id: string;
  baseURL: string;
  metadataURL: string;
  navPrefix: string;
  enabled: boolean;
};

const emptyForm: AppFormState = {
  id: "sandbox",
  baseURL: "http://localhost:9090",
  metadataURL: "",
  navPrefix: "",
  enabled: true,
};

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

function ViewMetadataIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M8 6h13" />
      <path d="M8 12h13" />
      <path d="M8 18h13" />
      <path d="M3 6h.01" />
      <path d="M3 12h.01" />
      <path d="M3 18h.01" />
    </svg>
  );
}

function EditDockedAppIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M12 20h9" />
      <path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z" />
    </svg>
  );
}

function RefreshMetadataIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8" />
      <path d="M21 3v5h-5" />
      <path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16" />
      <path d="M8 16H3v5" />
    </svg>
  );
}

function RemoveDockedAppIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M4 7h16" />
      <path d="M9 7V5h6v2" />
      <path d="M7 7l1 13h8l1-13" />
    </svg>
  );
}

function formatFetchedAt(value: string | null | undefined): string {
  if (!value) return "Never";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

function HighlightedJSON({ source }: { source: string }) {
  return (
    <pre className="gd-json" tabIndex={0}>
      {tokenizeJSON(source).map((token, index) =>
        token.kind === "space" ? (
          token.text
        ) : (
          <span key={index} className={`gd-json-${token.kind}`}>
            {token.text}
          </span>
        ),
      )}
    </pre>
  );
}

/** App Inventory: list, refresh, add, edit, and remove Docked Apps. */
export function InventoryApp() {
  const rootRef = useRef<HTMLDivElement>(null);
  const addRef = useRef<HTMLButtonElement>(null);
  const editRefs = useRef(new Map<string, HTMLButtonElement>());
  const viewButtonRef = useRef<HTMLButtonElement | null>(null);
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const [apps, setApps] = useState<DockedApp[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [editing, setEditing] = useState<string | null>(null);
  const [returnFocus, setReturnFocus] = useState<HTMLElement | null>(null);
  const [form, setForm] = useState<AppFormState>(emptyForm);
  const [advancedOpen, setAdvancedOpen] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<AppFormErrors & { form?: string }>({});
  const [saveFailed, setSaveFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [viewId, setViewId] = useState<string | null>(null);
  const [metadata, setMetadata] = useState<MetadataView | null>(null);
  const [metadataError, setMetadataError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const load = useCallback(async () => {
    const list = await api<DockedApp[]>("/apps/inventory/api/apps");
    setApps(list ?? []);
  }, []);

  useEffect(() => {
    setAnchor(rootRef.current);
  }, []);

  useEffect(() => {
    load().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load Docked Apps");
    });
  }, [load]);

  function closeForm() {
    setEditing(null);
    setFieldErrors({});
    setSaveFailed(false);
  }

  function patchForm(patch: Partial<AppFormState>) {
    setForm((prev) => ({ ...prev, ...patch }));
    setFieldErrors({});
    setSaveFailed(false);
  }

  function startAdd() {
    closeMetadata();
    setReturnFocus(addRef.current);
    setEditing("new");
    setForm(emptyForm);
    setAdvancedOpen(false);
    setFieldErrors({});
    setSaveFailed(false);
    setError(null);
  }

  function startEdit(app: DockedApp) {
    closeMetadata();
    setReturnFocus(editRefs.current.get(app.id) ?? null);
    setEditing(app.id);
    setForm({
      id: app.id,
      baseURL: app.base_url || "",
      metadataURL: app.metadata_url || "",
      navPrefix: app.nav_prefix || "",
      enabled: app.enabled !== false,
    });
    setAdvancedOpen(Boolean(app.metadata_url?.trim() || app.nav_prefix?.trim()));
    setFieldErrors({});
    setSaveFailed(false);
    setError(null);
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
    const problem =
      body.querySelector<HTMLElement>(".gd-field-error") ?? body.querySelector<HTMLElement>(".gd-error");
    problem?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    if (!focusField || !problem) return;
    const field = problem.closest("label")?.querySelector<HTMLElement>("input, select, textarea");
    field?.focus();
  }

  useEffect(() => {
    if (!saveFailed) return;
    const frame = requestAnimationFrame(() => revealSaveError(false));
    return () => cancelAnimationFrame(frame);
  }, [saveFailed, fieldErrors]);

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
            enabled: form.enabled,
          }),
        });
      } else if (editing) {
        await api(`/apps/inventory/api/apps/${encodeURIComponent(editing)}`, {
          method: "PATCH",
          body: JSON.stringify({
            base_url: form.baseURL.trim(),
            metadata_url: form.metadataURL.trim(),
            nav_prefix: form.navPrefix || "",
            enabled: form.enabled,
          }),
        });
      }
      closeForm();
      await load();
    } catch (e: unknown) {
      const message = errorText(e);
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

  function onFormKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key !== "Enter") return;
    event.preventDefault();
    void saveForm();
  }

  async function removeApp(id: string) {
    if (!window.confirm("Remove?")) return;
    setBusy(true);
    try {
      await api(`/apps/inventory/api/apps/${id}`, { method: "DELETE" });
      if (editing === id) closeForm();
      if (viewId === id) closeMetadata();
      await load();
    } catch (e: unknown) {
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

  async function openMetadata(id: string, button: HTMLButtonElement) {
    closeForm();
    viewButtonRef.current = button;
    setViewId(id);
    setCopied(false);
    setMetadataError(null);
    setBusy(true);
    try {
      const view = await api<MetadataView>(`/apps/inventory/api/apps/${encodeURIComponent(id)}/metadata`);
      setMetadata(view);
      setMetadataError(view.error?.trim() ? view.error : null);
    } catch (e: unknown) {
      setMetadata(null);
      setMetadataError(e instanceof Error ? e.message : "Failed to load metadata");
    } finally {
      setBusy(false);
    }
  }

  async function refreshMetadata() {
    if (!viewId) return;
    setBusy(true);
    setCopied(false);
    try {
      await api(`/apps/inventory/api/apps/${encodeURIComponent(viewId)}/refresh`, { method: "POST" });
      const view = await api<MetadataView>(`/apps/inventory/api/apps/${encodeURIComponent(viewId)}/metadata`);
      setMetadata(view);
      setMetadataError(view.error?.trim() ? view.error : null);
      await load();
    } catch (e: unknown) {
      setMetadataError(e instanceof Error ? e.message : "Refresh failed");
      await load().catch(() => undefined);
    } finally {
      setBusy(false);
    }
  }

  async function copyMetadata() {
    if (metadata?.document == null) return;
    try {
      await navigator.clipboard.writeText(prettyJSON(metadata.document));
      setCopied(true);
    } catch (e: unknown) {
      setMetadataError(e instanceof Error ? e.message : "Copy failed");
    }
  }

  const metadataJSON = metadata?.document == null ? "" : prettyJSON(metadata.document);
  const idLocked = editing !== null && editing !== "new";
  const formTitle = editing === "new" ? "Add Docked App" : "Edit Docked App";

  return (
    <div className="gd-app" ref={rootRef}>
      <PageHeader title="Docked Apps" />
      <Panel>
        <div className="gd-toolbar">
          <Button variant="primary" disabled={busy} onClick={() => void refreshAll()}>
            Refresh Discovery
          </Button>
          <Button ref={addRef} disabled={busy} onClick={startAdd}>
            Add Docked App
          </Button>
        </div>
        {error ? <ErrorState message={error} /> : null}
        {apps.length === 0 && !error ? (
          <EmptyState>No Docked Apps in the inventory.</EmptyState>
        ) : (
          <DataGrid
            gridId="inventory.apps"
            exportCsv={{ filename: "inventory-apps.csv" }}
            columns={[
              { id: "id", header: "App ID", value: "id" },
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
                  <span className="gd-row-actions">
                    <IconButton
                      label="View metadata"
                      disabled={busy}
                      onClick={(event) => void openMetadata(a.id, event.currentTarget)}
                    >
                      <ViewMetadataIcon />
                    </IconButton>
                    <IconButton label="Refresh metadata" disabled={busy} onClick={() => void refreshOne(a.id)}>
                      <RefreshMetadataIcon />
                    </IconButton>
                    {a.core ? null : (
                      <>
                        <IconButton
                          ref={(node) => {
                            if (node) editRefs.current.set(a.id, node);
                            else editRefs.current.delete(a.id);
                          }}
                          label="Edit Docked App"
                          disabled={busy}
                          onClick={() => startEdit(a)}
                        >
                          <EditDockedAppIcon />
                        </IconButton>
                        <IconButton label="Remove Docked App" disabled={busy} onClick={() => void removeApp(a.id)}>
                          <RemoveDockedAppIcon />
                        </IconButton>
                      </>
                    )}
                  </span>
                ),
              },
            ]}
            rows={apps}
            rowKey={(a) => a.id}
          />
        )}
      </Panel>
      <Dialog
        open={editing !== null}
        title={formTitle}
        anchor={anchor}
        returnFocus={returnFocus}
        wide
        onClose={closeForm}
        footerError={
          saveFailed ? (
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
          <>
            <Button disabled={busy} onClick={closeForm}>
              Cancel
            </Button>
            <Button variant="primary" disabled={busy} onClick={() => void saveForm()}>
              Save
            </Button>
          </>
        }
      >
        {fieldErrors.form ? <ErrorState message={fieldErrors.form} /> : null}
        <fieldset className="gd-form-section">
          <legend>General</legend>
          <Field label="App ID" error={fieldErrors.id}>
            <TextInput
              value={form.id}
              disabled={idLocked}
              onChange={(e) => patchForm({ id: e.target.value })}
              onKeyDown={onFormKeyDown}
            />
          </Field>
          <Field label="Base URL" error={fieldErrors.baseURL}>
            <TextInput
              value={form.baseURL}
              onChange={(e) => patchForm({ baseURL: e.target.value })}
              onKeyDown={onFormKeyDown}
            />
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
          <span className="gd-field-hint">Disabled Docked Apps stay in the inventory and drop out of navigation.</span>
        </fieldset>
        <details
          className="gd-advanced"
          open={advancedOpen}
          onToggle={(e) => setAdvancedOpen(e.currentTarget.open)}
        >
          <summary>Advanced</summary>
          <Field
            label="Metadata URL"
            hint="Optional. Leave empty to use the default metadata path. It can be any same-origin URL that returns gatedock metadata json."
            error={fieldErrors.metadataURL}
          >
            <TextInput
              value={form.metadataURL}
              onChange={(e) => patchForm({ metadataURL: e.target.value })}
              onKeyDown={onFormKeyDown}
              placeholder={defaultMetadataPlaceholder(form.baseURL)}
            />
          </Field>
          <Field label="Optional nav_prefix">
            <TextInput
              value={form.navPrefix}
              onChange={(e) => patchForm({ navPrefix: e.target.value })}
              onKeyDown={onFormKeyDown}
            />
          </Field>
        </details>
      </Dialog>
      <Dialog
        open={viewId !== null}
        title={viewId ? `Metadata for ${viewId}` : "Metadata"}
        anchor={anchor}
        returnFocus={viewButtonRef.current}
        wide
        onClose={closeMetadata}
        footer={
          <>
            <Button disabled={busy || metadata?.document == null} onClick={() => void copyMetadata()}>
              {copied ? "Copied" : "Copy"}
            </Button>
            <Button variant="primary" disabled={busy || !viewId} onClick={() => void refreshMetadata()}>
              Refresh
            </Button>
          </>
        }
      >
        {metadataError ? <ErrorState message={metadataError} /> : null}
        <dl className="gd-meta-facts">
          <div>
            <dt>Metadata URL</dt>
            <dd>{metadata?.metadata_url || (apps.find((app) => app.id === viewId)?.core ? "Built-In" : "—")}</dd>
          </div>
          <div>
            <dt>Last fetched</dt>
            <dd>{formatFetchedAt(metadata?.last_fetched_at)}</dd>
          </div>
          {metadata?.etag ? (
            <div>
              <dt>ETag</dt>
              <dd>{metadata.etag}</dd>
            </div>
          ) : null}
        </dl>
        {metadataJSON ? (
          <HighlightedJSON source={metadataJSON} />
        ) : (
          <EmptyState>No metadata document stored yet.</EmptyState>
        )}
      </Dialog>
    </div>
  );
}
