import { useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react";
import { api, ApiError } from "../api";
import type { DockedApp, ManagedRoleDelete } from "../types";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { Badge, DataGrid, Dialog, IconButton } from "@gatedock/ui";
import { CircleAlert, Lightbulb, Pencil, Plus, RefreshCw, Trash2 } from "lucide-react";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextInput } from "../shared/Field";
import { Panel } from "../shared/Panel";
import { prettyJSON, tokenizeJSON } from "./highlightJSON";
import { displayMetadataDocument } from "./rewriteCoreMetadata";
import { appFormErrors, appFormValid, type AppFormErrors } from "./appForm";
import { validateAppId } from "../slug.ts";
import { formatDependents, formatProvides, formatRequires, healthLabel } from "./health";
import { DISABLED_REFRESH_TITLE, appIsEnabled, refreshMetadataTitle } from "./refresh";
import { applyNavLabelOverride, NAV_LABEL_MAX_LEN } from "../navLabel";
import { alsoDeleteRoutesGrantsLabel, deleteAppQuery, managedRoleDeleteLabel } from "./deleteApp";
import {
  filterInventoryApps,
  inventoryAppName,
  inventoryAppUIMode,
  inventoryAppVersion,
} from "./filterApps";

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
  navLabelOverride: string;
  enabled: boolean;
};

const emptyForm: AppFormState = {
  id: "sandbox",
  baseURL: "http://localhost:9090",
  metadataURL: "",
  navLabelOverride: "",
  enabled: true,
};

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
  const removeRefs = useRef(new Map<string, HTMLButtonElement>());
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
  const [refreshing, setRefreshing] = useState(false);
  const [query, setQuery] = useState("");
  const [viewId, setViewId] = useState<string | null>(null);
  const [metadata, setMetadata] = useState<MetadataView | null>(null);
  const [metadataError, setMetadataError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [deleteId, setDeleteId] = useState<string | null>(null);
  const [routesGrantCount, setRoutesGrantCount] = useState(0);
  const [managedRoles, setManagedRoles] = useState<ManagedRoleDelete[]>([]);
  const [deleteGrants, setDeleteGrants] = useState(true);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [disableWarn, setDisableWarn] = useState<string[] | null>(null);
  const [overlapWarn, setOverlapWarn] = useState<Array<{ type: string; providers: string[] }> | null>(null);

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
      navLabelOverride: app.nav_label_override || "",
      enabled: app.enabled !== false,
    });
    setAdvancedOpen(Boolean(app.metadata_url?.trim() || app.nav_label_override?.trim()));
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
    const field = problem.closest(".gd-field")?.querySelector<HTMLElement>("input, select, textarea");
    field?.focus();
  }

  useEffect(() => {
    if (!saveFailed) return;
    const frame = requestAnimationFrame(() => revealSaveError(false));
    return () => cancelAnimationFrame(frame);
  }, [saveFailed, fieldErrors]);

  async function refreshOne(id: string) {
    const app = apps.find((row) => row.id === id);
    if (!appIsEnabled(app)) return;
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
    setRefreshing(true);
    try {
      for (const app of apps) {
        if (!appIsEnabled(app)) continue;
        try {
          await api(`/apps/inventory/api/apps/${app.id}/refresh`, { method: "POST" });
        } catch {
          /* keep going so one bad app does not block the rest */
        }
      }
      await load();
    } finally {
      setRefreshing(false);
      setBusy(false);
    }
  }

  async function saveForm(skipDisableWarn = false, skipOverlapWarn = false) {
    const errors = appFormErrors(form);
    if (!appFormValid(form)) {
      setFieldErrors(errors);
      setSaveFailed(true);
      if (errors.metadataURL) setAdvancedOpen(true);
      return;
    }
    if (!skipDisableWarn && editing && editing !== "new" && !form.enabled) {
      const current = apps.find((app) => app.id === editing);
      if (current && current.enabled !== false && (current.last_provider_dependents?.length ?? 0) > 0) {
        setDisableWarn(current.last_provider_dependents ?? []);
        return;
      }
    }
    const current = editing && editing !== "new" ? apps.find((app) => app.id === editing) : undefined;
    const dockingEnabled = editing === "new" && form.enabled;
    const enabling = Boolean(editing && editing !== "new" && form.enabled && current?.enabled === false);
    if (!skipOverlapWarn && (dockingEnabled || enabling)) {
      setBusy(true);
      setFieldErrors({});
      setSaveFailed(false);
      try {
        const preview = await api<{ warnings?: Array<{ type: string; providers: string[] }> }>(
          "/apps/inventory/api/apps/preview",
          {
            method: "POST",
            body: JSON.stringify({
              id: form.id.trim(),
              base_url: form.baseURL.trim(),
              metadata_url: form.metadataURL.trim(),
              enabled: true,
            }),
          },
        );
        const warnings = preview.warnings ?? [];
        if (warnings.length > 0) {
          setOverlapWarn(warnings);
          return;
        }
      } catch (e: unknown) {
        const message = errorText(e);
        setFieldErrors({ form: message });
        setSaveFailed(true);
        return;
      } finally {
        setBusy(false);
      }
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
            nav_label_override: form.navLabelOverride || "",
            enabled: form.enabled,
          }),
        });
      } else if (editing) {
        await api(`/apps/inventory/api/apps/${encodeURIComponent(editing)}`, {
          method: "PATCH",
          body: JSON.stringify({
            base_url: form.baseURL.trim(),
            metadata_url: form.metadataURL.trim(),
            nav_label_override: form.navLabelOverride || "",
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

  async function openDelete(id: string, trigger: HTMLElement | null) {
    setReturnFocus(trigger);
    setDeleteError(null);
    setDeleteGrants(true);
    setRoutesGrantCount(0);
    setManagedRoles([]);
    setDeleteId(id);
    try {
      const res = await api<{ managed_roles: ManagedRoleDelete[]; routes_grant_count: number }>(
        `/apps/inventory/api/apps/${encodeURIComponent(id)}/delete-preview`,
      );
      setManagedRoles(res?.managed_roles ?? []);
      setRoutesGrantCount(res?.routes_grant_count ?? 0);
    } catch (e: unknown) {
      setDeleteError(e instanceof Error ? e.message : "Failed to load delete preview for this Docked App");
    }
  }

  function closeDelete() {
    setDeleteId(null);
    setRoutesGrantCount(0);
    setManagedRoles([]);
    setDeleteError(null);
    setDeleteGrants(true);
  }

  async function confirmDelete() {
    if (!deleteId) return;
    setBusy(true);
    setDeleteError(null);
    try {
      await api(`/apps/inventory/api/apps/${encodeURIComponent(deleteId)}${deleteAppQuery(deleteGrants)}`, {
        method: "DELETE",
      });
      if (editing === deleteId) closeForm();
      if (viewId === deleteId) closeMetadata();
      closeDelete();
      await load();
    } catch (e: unknown) {
      setDeleteError(e instanceof Error ? e.message : "Failed to remove Docked App");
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
    if (!appIsEnabled(apps.find((app) => app.id === viewId))) return;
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

  const filteredApps = useMemo(() => filterInventoryApps(apps, query), [apps, query]);
  const viewingCore = apps.find((app) => app.id === viewId)?.core ?? false;
  const displayDocument =
    metadata?.document == null ? null : displayMetadataDocument(metadata.document, viewingCore);

  async function copyMetadata() {
    if (displayDocument == null) return;
    try {
      await navigator.clipboard.writeText(prettyJSON(displayDocument));
      setCopied(true);
    } catch (e: unknown) {
      setMetadataError(e instanceof Error ? e.message : "Copy failed");
    }
  }

  const metadataJSON = displayDocument == null ? "" : prettyJSON(displayDocument);
  const idLocked = editing !== null && editing !== "new";
  const formTitle = editing === "new" ? "Add Docked App" : "Edit Docked App";
  const viewDisabled = viewId !== null && !appIsEnabled(apps.find((app) => app.id === viewId));

  return (
    <div className="gd-app" ref={rootRef}>
      <PageHeader title="Docked Apps" />
      <Panel>
        <div className="gd-toolbar">
          <input
            aria-label="Search Docked Apps"
            placeholder="Search..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
          <div className="gd-toolbar-end gd-toolbar-actions">
            <IconButton label="Refresh discovery" disabled={busy} onClick={() => void refreshAll()}>
              <RefreshCw size={16} aria-hidden="true" className={refreshing ? "gd-spin" : undefined} />
            </IconButton>
            <Button ref={addRef} variant="primary" disabled={busy} onClick={startAdd}>
              <Plus size={16} aria-hidden="true" />
              Add Docked App
            </Button>
          </div>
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
                value: (a) => inventoryAppName(a),
              },
              {
                id: "version",
                header: "Version",
                value: (a) => inventoryAppVersion(a),
              },
              {
                id: "ui_mode",
                header: "UI Mode",
                value: (a) => inventoryAppUIMode(a),
                filter: { type: "select" },
              },
              {
                id: "health",
                header: "Health",
                value: (a) => healthLabel(a),
                filter: { type: "select", options: ["healthy", "degraded", "down", "disabled"] },
                cell: (a) => {
                  const label = healthLabel(a);
                  const tone =
                    label === "disabled" ? "neutral" : label === "healthy" ? "success" : label === "degraded" ? "warning" : "danger";
                  return (
                    <Badge tone={tone}>
                      <span title={a.degraded_reason || undefined}>{label}</span>
                    </Badge>
                  );
                },
              },
              {
                id: "provides",
                header: "Provides",
                value: (a) => formatProvides(a),
              },
              {
                id: "requires",
                header: "Requires",
                value: (a) => formatRequires(a),
              },
              {
                id: "dependents",
                header: "Dependents",
                value: (a) => formatDependents(a),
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
                      <Lightbulb size={16} aria-hidden="true" />
                    </IconButton>
                    <IconButton
                      label="Refresh metadata"
                      title={refreshMetadataTitle(a.enabled)}
                      disabled={busy || !appIsEnabled(a)}
                      onClick={() => void refreshOne(a.id)}
                    >
                      <RefreshCw size={16} aria-hidden="true" />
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
                          <Pencil size={16} aria-hidden="true" />
                        </IconButton>
                        <IconButton
                          ref={(node) => {
                            if (node) removeRefs.current.set(a.id, node);
                            else removeRefs.current.delete(a.id);
                          }}
                          label="Remove Docked App"
                          disabled={busy}
                          onClick={(event) => void openDelete(a.id, event.currentTarget)}
                        >
                          <Trash2 size={16} aria-hidden="true" />
                        </IconButton>
                      </>
                    )}
                  </span>
                ),
              },
            ]}
            rows={filteredApps}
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
              <CircleAlert size={14} aria-hidden="true" />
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
          <Field
            label="App ID"
            error={fieldErrors.id || (!idLocked && form.id.trim() ? validateAppId(form.id) ?? undefined : undefined)}
          >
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
          {editing && editing !== "new" && apps.find((app) => app.id === editing)?.degraded ? (
            <p className="gd-field-hint" role="status">
              Degraded: {apps.find((app) => app.id === editing)?.degraded_reason}
            </p>
          ) : null}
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
          <Field
            label="Nav Link Label Override"
            hint={
              <>
                Optional. <code>{"{label}"}</code> is replaced by the nav link&apos;s label, so you can add a
                prefix, a suffix, or both. Basic HTML with inline styles is allowed, e.g.{" "}
                <code>{`{label}<sup style="color: red;">dev</sup>`}</code>.
                <span className="gd-nav-label-preview">
                  Preview:{" "}
                  <span
                    className="gd-nav-label-preview-value"
                    dangerouslySetInnerHTML={{
                      __html: applyNavLabelOverride(form.navLabelOverride, "Nav Link").html,
                    }}
                  />
                </span>
              </>
            }
          >
            <TextInput
              value={form.navLabelOverride}
              onChange={(e) => patchForm({ navLabelOverride: e.target.value })}
              onKeyDown={onFormKeyDown}
              placeholder={`{label}<sup style="color: red;">dev</sup>`}
              maxLength={NAV_LABEL_MAX_LEN}
            />
          </Field>
        </details>
      </Dialog>
      <Dialog
        open={overlapWarn !== null}
        title={editing === "new" ? "Additional provider" : `Enable ${editing ?? "Docked App"}`}
        anchor={anchor}
        returnFocus={returnFocus}
        onClose={() => setOverlapWarn(null)}
        footer={
          <>
            <Button disabled={busy} onClick={() => setOverlapWarn(null)}>
              Cancel
            </Button>
            <Button
              variant="primary"
              disabled={busy}
              onClick={() => {
                setOverlapWarn(null);
                void saveForm(true, true);
              }}
            >
              Confirm
            </Button>
          </>
        }
      >
        <p>
          {editing === "new" ? "This Docked App provides" : "Enabling this Docked App provides"} capability
          types that other enabled Docked Apps already provide:
        </p>
        <ul>
          {(overlapWarn ?? []).map((warning) => (
            <li key={warning.type}>
              {warning.type}: {warning.providers.join(", ")}
            </li>
          ))}
        </ul>
      </Dialog>
      <Dialog
        open={disableWarn !== null}
        title={editing ? `Disable ${editing}` : "Disable Docked App"}
        anchor={anchor}
        returnFocus={returnFocus}
        onClose={() => setDisableWarn(null)}
        footer={
          <>
            <Button disabled={busy} onClick={() => setDisableWarn(null)}>
              Cancel
            </Button>
            <Button
              variant="primary"
              disabled={busy}
              onClick={() => {
                setDisableWarn(null);
                void saveForm(true);
              }}
            >
              Disable
            </Button>
          </>
        }
      >
        <p>
          Disabling this provider will degrade Docked Apps that hard-require its capabilities:{" "}
          {(disableWarn ?? []).join(", ")}. Those apps stay registered, and their routes return 503 until a
          provider is available again.
        </p>
      </Dialog>
      <Dialog
        open={deleteId !== null}
        title={deleteId ? `Remove ${deleteId}` : "Remove Docked App"}
        anchor={anchor}
        returnFocus={deleteId ? (removeRefs.current.get(deleteId) ?? returnFocus) : returnFocus}
        onClose={closeDelete}
        footer={
          <>
            <Button disabled={busy} onClick={closeDelete}>
              Cancel
            </Button>
            <Button variant="primary" disabled={busy} onClick={() => void confirmDelete()}>
              Remove
            </Button>
          </>
        }
      >
        {deleteError ? <ErrorState message={deleteError} /> : null}
        <p>Remove Docked App {deleteId}? This stops proxying and drops it from inventory.</p>
        {managedRoles.length > 0 ? (
          <>
            <p>These app-managed roles are removed with this app:</p>
            <ul className="gd-delete-roles">
              {managedRoles.map((role) => (
                <li key={role.id}>{managedRoleDeleteLabel(role)}</li>
              ))}
            </ul>
          </>
        ) : null}
        {routesGrantCount > 0 ? (
          <label>
            <input
              type="checkbox"
              checked={deleteGrants}
              onChange={(e) => setDeleteGrants(e.target.checked)}
            />{" "}
            {alsoDeleteRoutesGrantsLabel(deleteId ?? "", routesGrantCount)}
          </label>
        ) : null}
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
            <Button disabled={busy || displayDocument == null} onClick={() => void copyMetadata()}>
              {copied ? "Copied" : "Copy"}
            </Button>
            <Button
              variant="primary"
              disabled={busy || !viewId || viewDisabled}
              title={viewDisabled ? DISABLED_REFRESH_TITLE : undefined}
              onClick={() => void refreshMetadata()}
            >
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
