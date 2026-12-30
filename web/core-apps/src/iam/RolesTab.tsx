import { useEffect, useMemo, useState } from "react";
import { api } from "../api";
import type { Role } from "../types";
import { Badge } from "@gatedock/ui";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, Select, TextInput } from "../shared/Field";
import { DataGrid } from "@gatedock/ui";

function isBuiltIn(role: Role): boolean {
  return Boolean(role.built_in || role.managed_by === "system");
}

function isManaged(role: Role): boolean {
  return !isBuiltIn(role) && Boolean(role.managed_by || role.app_id || role.is_preset);
}

function managedBy(role: Role): string {
  return role.managed_by || role.app_id || "";
}

function roleLabel(role: Role): string {
  return role.label || role.name;
}

export function RolesTab() {
  const [roles, setRoles] = useState<Role[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [selectedId, setSelectedId] = useState("");
  const [inherited, setInherited] = useState<Role[]>([]);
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
    [roles, selectedId],
  );

  useEffect(() => {
    let cancelled = false;
    api<Role[]>("/apps/iam/api/roles")
      .then((list) => {
        if (cancelled) return;
        const next = list ?? [];
        setRoles(next);
        setError(null);
        if (selectedId && !next.some((r) => r.id === selectedId)) {
          setSelectedId("");
        }
      })
      .catch((e: unknown) => {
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
    api<Role[]>(`/apps/iam/api/roles/${encodeURIComponent(selected.id)}/inherits`)
      .then((list) => {
        if (!cancelled) setInherited(list ?? []);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load inherited roles");
      });
    return () => {
      cancelled = true;
    };
  }, [selected, reload]);

  async function createRole() {
    try {
      const created = await api<Role>("/apps/iam/api/roles", {
        method: "POST",
        body: JSON.stringify({ name, label: label || name, description }),
      });
      setName("");
      setLabel("");
      setDescription("");
      setSelectedId(created.id);
      setReload((n) => n + 1);
      setError(null);
    } catch (e: unknown) {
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
          description: editDescription,
        }),
      });
      setReload((n) => n + 1);
      setError(null);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to update role");
    }
  }

  async function deleteRole() {
    if (!selected || isManaged(selected) || isBuiltIn(selected)) return;
    try {
      await api(`/apps/iam/api/roles/${encodeURIComponent(selected.id)}`, {
        method: "DELETE",
      });
      setSelectedId("");
      setReload((n) => n + 1);
      setError(null);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to delete role");
    }
  }

  async function addInheritance() {
    if (!selected || isManaged(selected) || !inheritId) return;
    if (selected.slug === "system:anonymous" || selected.name === "anonymous") {
      const inheritedRole = roles.find((r) => r.id === inheritId);
      const label = inheritedRole ? inheritedRole.slug || inheritedRole.name : inheritId;
      if (
        !window.confirm(
          `Anonymous will inherit ${label}. Those permissions become public to signed-out visitors. Continue?`,
        )
      ) {
        return;
      }
    }
    try {
      await api(`/apps/iam/api/roles/${encodeURIComponent(selected.id)}/inherits`, {
        method: "POST",
        body: JSON.stringify({ role_id: inheritId }),
      });
      setInheritId("");
      setReload((n) => n + 1);
      setError(null);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to add inherited role");
    }
  }

  async function removeInheritance(roleId: string) {
    if (!selected || isManaged(selected)) return;
    try {
      await api(
        `/apps/iam/api/roles/${encodeURIComponent(selected.id)}/inherits?role_id=${encodeURIComponent(roleId)}`,
        { method: "DELETE" },
      );
      setReload((n) => n + 1);
      setError(null);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to remove inherited role");
    }
  }

  const inheritChoices = roles.filter(
    (r) => r.id !== selectedId && !isBuiltIn(r) && !inherited.some((inh) => inh.id === r.id),
  );

  return (
    <div className="gd-stack">
      <p className="gd-muted">
        Built-in Anonymous and Authenticated roles always exist. Membership is
        computed. Admins can grant permissions on them and let them inherit custom
        or app-provided roles. No role may inherit a built-in role. Grants or
        inheritance on Anonymous make those permissions public. App-provided
        roles are live-synced from Docked Apps and cannot be edited. Custom roles
        can inherit one or more roles and hold extra grants.
      </p>
      {error ? <ErrorState message={error} /> : null}
      <div className="gd-inline-form">
        <Field label="Name">
          <TextInput
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="helpdesk-tier-1"
          />
        </Field>
        <Field label="Label">
          <TextInput
            value={label}
            onChange={(e) => setLabel(e.target.value)}
            placeholder="Helpdesk Tier 1"
          />
        </Field>
        <Field label="Description">
          <TextInput
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </Field>
        <Button variant="primary" onClick={() => void createRole()} disabled={!name.trim()}>
          Create custom role
        </Button>
      </div>
      {roles.length === 0 ? (
        <EmptyState>No roles yet.</EmptyState>
      ) : (
        <DataGrid
          gridId="iam.roles"
          exportCsv={{ filename: "iam-roles.csv" }}
          columns={[
            { id: "name", header: "Name", value: (r) => r.slug || r.name },
            { id: "label", header: "Label", value: "label" },
            {
              id: "kind",
              header: "Kind",
              value: (r) => (isBuiltIn(r) ? "built-in" : isManaged(r) ? `managed by ${managedBy(r)}` : "custom"),
              filter: { type: "select" },
              cell: (r) =>
                isBuiltIn(r) ? (
                  <Badge>built-in</Badge>
                ) : isManaged(r) ? (
                  <Badge tone="warning">managed by {managedBy(r)}</Badge>
                ) : (
                  <Badge>custom</Badge>
                ),
            },
            {
              id: "access",
              header: "Access",
              value: (r) =>
                isBuiltIn(r) ? "grants and inheritance editable" : isManaged(r) ? "read-only" : "editable",
            },
          ]}
          rows={roles}
          rowKey={(r) => r.id}
          onRowClick={(r) => setSelectedId(r.id)}
          rowClassName={(r) => (r.id === selectedId ? "gd-selected" : undefined)}
        />
      )}
      {selected ? (
        <div className="gd-stack">
          <h3>
            {roleLabel(selected)}{" "}
            {isBuiltIn(selected) ? (
              <Badge>built-in</Badge>
            ) : isManaged(selected) ? (
              <Badge tone="warning">managed by {managedBy(selected)} · read-only</Badge>
            ) : (
              <Badge>custom</Badge>
            )}
          </h3>
          {isBuiltIn(selected) ? (
            <>
              <p className="gd-muted">
                This built-in role cannot be renamed, deleted, assigned, or
                inherited by another role. Membership is computed: Anonymous
                covers signed-out requests, and Authenticated covers every
                signed-in user and service account. Signed-in callers also
                receive Anonymous grants. This role can inherit custom or
                app-provided roles. Edit direct grants on the Grants tab.
              </p>
              {selected.slug === "system:anonymous" ? (
                <p className="gd-muted">
                  Warning: grants or inherited roles on Anonymous are public to
                  signed-out visitors.
                </p>
              ) : null}
              <div className="gd-inline-form">
                <Field label="Inherit role">
                  <Select value={inheritId} onChange={(e) => setInheritId(e.target.value)}>
                    <option value="">Select a role…</option>
                    {inheritChoices.map((r) => (
                      <option key={r.id} value={r.id}>
                        {r.slug || r.name} ({roleLabel(r)})
                      </option>
                    ))}
                  </Select>
                </Field>
                <Button variant="primary" onClick={() => void addInheritance()} disabled={!inheritId}>
                  Add inheritance
                </Button>
              </div>
            </>
          ) : isManaged(selected) ? (
            <p className="gd-muted">
              This role is provided by {managedBy(selected)}. Name, grants, and
              inheritance are managed by that Docked App.
            </p>
          ) : (
            <>
              <div className="gd-inline-form">
                <Field label="Name">
                  <TextInput value={editName} onChange={(e) => setEditName(e.target.value)} />
                </Field>
                <Field label="Label">
                  <TextInput value={editLabel} onChange={(e) => setEditLabel(e.target.value)} />
                </Field>
                <Field label="Description">
                  <TextInput
                    value={editDescription}
                    onChange={(e) => setEditDescription(e.target.value)}
                  />
                </Field>
                <Button onClick={() => void saveRole()}>Save</Button>
                <Button onClick={() => void deleteRole()}>Delete custom role</Button>
              </div>
              <div className="gd-inline-form">
                <Field label="Inherit role">
                  <Select value={inheritId} onChange={(e) => setInheritId(e.target.value)}>
                    <option value="">Select a role…</option>
                    {inheritChoices.map((r) => (
                      <option key={r.id} value={r.id}>
                        {r.slug || r.name} ({roleLabel(r)})
                      </option>
                    ))}
                  </Select>
                </Field>
                <Button variant="primary" onClick={() => void addInheritance()} disabled={!inheritId}>
                  Add inheritance
                </Button>
              </div>
            </>
          )}
          <h4>Inherited roles</h4>
          {inherited.length === 0 ? (
            <EmptyState>This role does not inherit another role.</EmptyState>
          ) : (
            <DataGrid
              gridId="iam.roles.inherited"
              columns={[
                { id: "name", header: "Name", value: (r) => r.slug || r.name },
                { id: "label", header: "Label", value: "label" },
                {
                  id: "kind",
                  header: "Kind",
                  value: (r) =>
                    isBuiltIn(r) ? "built-in" : isManaged(r) ? `managed by ${managedBy(r)}` : "custom",
                  filter: { type: "select" },
                  cell: (r) =>
                    isBuiltIn(r) ? (
                      <Badge>built-in</Badge>
                    ) : isManaged(r) ? (
                      <Badge tone="warning">managed by {managedBy(r)}</Badge>
                    ) : (
                      <Badge>custom</Badge>
                    ),
                },
                {
                  id: "actions",
                  header: "Actions",
                  value: () => null,
                  sortable: false,
                  filterable: false,
                  cell: (r) =>
                    isManaged(selected) ? (
                      "—"
                    ) : (
                      <Button onClick={() => void removeInheritance(r.id)}>Remove</Button>
                    ),
                },
              ]}
              rows={inherited}
              rowKey={(r) => r.id}
            />
          )}
        </div>
      ) : null}
    </div>
  );
}
