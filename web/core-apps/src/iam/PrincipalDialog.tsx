import { useEffect, useMemo, useState } from "react";
import { Badge, Dialog } from "@gatedock/ui";
import { api } from "../api";
import type {
  AssignablePermission,
  EffectiveGrant,
  Grant,
  Group,
  Principal,
  Role,
  RoleMember,
  User,
} from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextInput } from "../shared/Field";
import { FilterCombobox } from "./FilterCombobox";
import { catalogPaths, grantStatusNote, isBuiltInRole, isManagedRole, typeLabel } from "./principals";

type GrantRow = {
  key: string;
  path: string;
  grantId?: string;
  inherited?: boolean;
  inheritedFrom?: string;
  status?: string;
  statusNote?: string;
};

type MembershipRow = {
  key: string;
  id: string;
  label: string;
  kind: string;
};

type PrincipalDialogProps = {
  principal: Principal | null;
  principals: Principal[];
  anchor: HTMLElement | null;
  onClose: () => void;
  onChanged: () => void;
};

function errorText(err: unknown): string {
  const raw = err instanceof Error ? err.message : "Request failed";
  try {
    const parsed = JSON.parse(raw) as { error?: string };
    if (parsed.error) return parsed.error;
  } catch {
    /* plain text */
  }
  return raw;
}

export function PrincipalDialog({ principal, principals, anchor, onClose, onChanged }: PrincipalDialogProps) {
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [disabled, setDisabled] = useState(false);
  const [name, setName] = useState("");
  const [label, setLabel] = useState("");
  const [description, setDescription] = useState("");
  const [grants, setGrants] = useState<GrantRow[]>([]);
  const [grantFilter, setGrantFilter] = useState("");
  const [grantChoice, setGrantChoice] = useState("");
  const [catalog, setCatalog] = useState<string[]>([]);
  const [memberFilter, setMemberFilter] = useState("");
  const [memberChoice, setMemberChoice] = useState("");
  const [memberOfFilter, setMemberOfFilter] = useState("");
  const [memberOfChoice, setMemberOfChoice] = useState("");
  const [members, setMembers] = useState<MembershipRow[]>([]);
  const [memberOf, setMemberOf] = useState<MembershipRow[]>([]);

  const managed = principal ? isManagedRole(principal) : false;
  const builtIn = principal ? principal.type === "role" && isBuiltInRole(principal) : false;
  const anonymous = Boolean(principal && (principal.slug === "system:anonymous" || principal.name === "anonymous"));
  const readOnlyInfo = !principal || principal.type === "app" || managed || builtIn;
  const canEditGrants = Boolean(principal && principal.type !== "app" && !managed);
  const showMembers = principal?.type === "group" || principal?.type === "role";
  const showMemberOf =
    principal?.type === "user" ||
    principal?.type === "service_account" ||
    principal?.type === "group" ||
    principal?.type === "role";

  useEffect(() => {
    if (!principal) return;
    setEmail(principal.email ?? "");
    setDisplayName(principal.display_name ?? "");
    setDisabled(principal.status === "disabled");
    setName(principal.name);
    setLabel(principal.label || principal.display_name);
    setDescription(principal.description ?? "");
    setGrantFilter("");
    setGrantChoice("");
    setMemberFilter("");
    setMemberChoice("");
    setMemberOfFilter("");
    setMemberOfChoice("");
    setError(null);
    void reload(principal);
  }, [principal]);

  async function reload(row: Principal) {
    try {
      const catalogRes = await api<{ permissions: AssignablePermission[] }>("/apps/iam/api/permissions");
      setCatalog(catalogPaths(catalogRes?.permissions ?? []));
      if (row.type === "app") {
        setGrants([]);
        setMembers([]);
        setMemberOf([]);
        return;
      }
      const [direct, effective] = await Promise.all([
        api<Grant[]>(
          `/apps/iam/api/grants?principal_type=${encodeURIComponent(row.type)}&principal_id=${encodeURIComponent(row.id)}`,
        ),
        api<EffectiveGrant[]>(
          `/apps/iam/api/grants?principal_id=${encodeURIComponent(row.id)}&effective=1`,
        ),
      ]);
      const directList = direct ?? [];
      const inherited = (effective ?? []).filter((g) => g.inherited);
      const nextGrants: GrantRow[] = [
        ...directList.map((g) => ({
          key: g.id,
          path: g.path,
          grantId: g.id,
          status: g.status,
          statusNote: grantStatusNote(g),
        })),
        ...inherited
          .filter((g) => !directList.some((d) => d.path === g.path))
          .map((g, i) => ({
            key: `inh:${g.path}:${i}`,
            path: g.path,
            inherited: true,
            inheritedFrom: g.inherited_from || g.source_name,
            status: g.status,
            statusNote: grantStatusNote(g),
          })),
      ];
      setGrants(nextGrants);
      await loadMembership(row);
    } catch (e: unknown) {
      setError(errorText(e));
    }
  }

  async function loadMembership(row: Principal) {
    if (row.type === "group") {
      const [users, roles] = await Promise.all([
        api<User[]>(`/apps/iam/api/groups/${encodeURIComponent(row.id)}/members`),
        api<Role[]>(`/apps/iam/api/groups/${encodeURIComponent(row.id)}/roles`),
      ]);
      setMembers(
        (users ?? []).map((u) => ({
          key: u.id,
          id: u.id,
          label: u.username,
          kind: "user",
        })),
      );
      setMemberOf(
        (roles ?? []).map((r) => ({
          key: r.id,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role",
        })),
      );
      return;
    }
    if (row.type === "role") {
      const [assignees, inherited] = await Promise.all([
        api<RoleMember[]>(`/apps/iam/api/roles/${encodeURIComponent(row.id)}/members`),
        api<Role[]>(`/apps/iam/api/roles/${encodeURIComponent(row.id)}/inherits`),
      ]);
      setMembers(
        (assignees ?? []).map((m) => ({
          key: m.principal_id,
          id: m.principal_id,
          label: m.display_name || m.name,
          kind: m.principal_type,
        })),
      );
      setMemberOf(
        (inherited ?? []).map((r) => ({
          key: r.id,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role",
        })),
      );
      return;
    }
    if (row.type === "user") {
      const [groups, roles] = await Promise.all([
        api<Group[]>(`/apps/iam/api/users/${encodeURIComponent(row.id)}/groups`),
        api<Role[]>(`/apps/iam/api/users/${encodeURIComponent(row.id)}/roles`),
      ]);
      setMemberOf([
        ...(groups ?? []).map((g) => ({ key: `g:${g.id}`, id: g.id, label: g.name, kind: "group" })),
        ...(roles ?? []).map((r) => ({
          key: `r:${r.id}`,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role",
        })),
      ]);
      setMembers([]);
      return;
    }
    if (row.type === "service_account") {
      const [groups, roles] = await Promise.all([
        api<Group[]>(`/apps/iam/api/service-accounts/${encodeURIComponent(row.id)}/groups`),
        api<Role[]>(`/apps/iam/api/service-accounts/${encodeURIComponent(row.id)}/roles`),
      ]);
      setMemberOf([
        ...(groups ?? []).map((g) => ({ key: `g:${g.id}`, id: g.id, label: g.name, kind: "group" })),
        ...(roles ?? []).map((r) => ({
          key: `r:${r.id}`,
          id: r.id,
          label: r.slug || r.label || r.name,
          kind: "role",
        })),
      ]);
      setMembers([]);
    }
  }

  const visibleGrants = useMemo(() => {
    const q = grantFilter.trim().toLowerCase();
    if (!q) return grants;
    return grants.filter((g) => g.path.toLowerCase().includes(q));
  }, [grants, grantFilter]);

  const grantOptions = useMemo(() => {
    const held = new Set(grants.filter((g) => !g.inherited).map((g) => g.path));
    return catalog.filter((path) => !held.has(path)).map((path) => ({ id: path, label: path }));
  }, [catalog, grants]);

  const memberOptions = useMemo(() => {
    if (!principal) return [];
    const taken = new Set(members.map((m) => m.id));
    if (principal.type === "group") {
      return principals
        .filter((p) => p.type === "user" && !taken.has(p.id))
        .map((p) => ({ id: p.id, label: p.name }));
    }
    if (principal.type === "role") {
      return principals
        .filter((p) => p.id !== principal.id && p.type !== "app" && p.type !== "role" && !taken.has(p.id))
        .map((p) => ({
        id: `${p.type}:${p.id}`,
        label: `${typeLabel(p.type)} ${p.slug || p.display_name || p.name}`,
      }));
    }
    return [];
  }, [principal, principals, members]);

  const memberOfOptions = useMemo(() => {
    if (!principal) return [];
    const taken = new Set(memberOf.map((m) => `${m.kind}:${m.id}`));
    const roles = principals
      .filter((p) => p.type === "role" && !isBuiltInRole(p) && p.id !== principal.id && !taken.has(`role:${p.id}`))
      .map((p) => ({ id: `role:${p.id}`, label: `Role ${p.slug || p.display_name || p.name}` }));
    if (principal.type === "role") return roles;
    const groups = principals
      .filter((p) => p.type === "group" && !taken.has(`group:${p.id}`))
      .map((p) => ({ id: `group:${p.id}`, label: `Group ${p.name}` }));
    return [...groups, ...roles];
  }, [principal, principals, memberOf]);

  const visibleMembers = members.filter((m) => m.label.toLowerCase().includes(memberFilter.trim().toLowerCase()));
  const visibleMemberOf = memberOf.filter((m) =>
    `${m.kind} ${m.label}`.toLowerCase().includes(memberOfFilter.trim().toLowerCase()),
  );

  async function saveInfo() {
    if (!principal || readOnlyInfo) return;
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "user") {
        await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify({ email, display_name: displayName, disabled }),
        });
      } else if (principal.type === "group") {
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify({ name, description }),
        });
      } else if (principal.type === "role") {
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify({ name, label, description }),
        });
      } else if (principal.type === "service_account") {
        await api(`/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify({ name, description, disabled }),
        });
      }
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function deletePrincipal() {
    if (!principal) return;
    if (principal.type === "group") {
      if (!window.confirm(`Delete group ${principal.name}?`)) return;
      await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
    } else if (principal.type === "role" && !managed && !builtIn) {
      if (!window.confirm(`Delete role ${principal.display_name || principal.name}?`)) return;
      await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
    } else {
      return;
    }
    onChanged();
    onClose();
  }

  async function addGrant() {
    if (!principal || !canEditGrants || !grantChoice) return;
    setBusy(true);
    setError(null);
    try {
      await api("/apps/iam/api/grants", {
        method: "POST",
        body: JSON.stringify({
          principal_type: principal.type,
          principal_id: principal.id,
          path: grantChoice,
        }),
      });
      setGrantChoice("");
      await reload(principal);
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function deleteGrant(row: GrantRow) {
    if (!principal || !row.grantId || row.inherited) return;
    if (!window.confirm(`Delete grant ${row.path}?`)) return;
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/grants?id=${encodeURIComponent(row.grantId)}`, { method: "DELETE" });
      await reload(principal);
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function addMember() {
    if (!principal || !memberChoice) return;
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "group") {
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}/members`, {
          method: "POST",
          body: JSON.stringify({ user_id: memberChoice }),
        });
      } else if (principal.type === "role") {
        const [ptype, pid] = memberChoice.split(":");
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}/members`, {
          method: "POST",
          body: JSON.stringify({ principal_type: ptype, principal_id: pid }),
        });
      }
      setMemberChoice("");
      await loadMembership(principal);
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function deleteMember(row: MembershipRow) {
    if (!principal) return;
    if (!window.confirm(`Remove ${row.label}?`)) return;
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "group") {
        await api(
          `/apps/iam/api/groups/${encodeURIComponent(principal.id)}/members?user_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" },
        );
      } else if (principal.type === "role") {
        await api(
          `/apps/iam/api/roles/${encodeURIComponent(principal.id)}/members?principal_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" },
        );
      }
      await loadMembership(principal);
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function addMemberOf() {
    if (!principal || !memberOfChoice) return;
    const [kind, id] = memberOfChoice.split(":");
    if (principal.type === "role" && anonymous) {
      if (!window.confirm(`Anonymous will inherit ${id}. Those permissions become public to signed-out visitors. Continue?`)) {
        return;
      }
    }
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "user") {
        if (kind === "group") {
          await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}/groups`, {
            method: "POST",
            body: JSON.stringify({ group_id: id }),
          });
        } else {
          await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}/roles`, {
            method: "POST",
            body: JSON.stringify({ role_id: id }),
          });
        }
      } else if (principal.type === "service_account") {
        if (kind === "group") {
          await api(`/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}/groups`, {
            method: "POST",
            body: JSON.stringify({ group_id: id }),
          });
        } else {
          await api(`/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}/roles`, {
            method: "POST",
            body: JSON.stringify({ role_id: id }),
          });
        }
      } else if (principal.type === "group") {
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}/roles`, {
          method: "POST",
          body: JSON.stringify({ role_id: id }),
        });
      } else if (principal.type === "role") {
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}/inherits`, {
          method: "POST",
          body: JSON.stringify({ role_id: id }),
        });
      }
      setMemberOfChoice("");
      await loadMembership(principal);
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function deleteMemberOf(row: MembershipRow) {
    if (!principal) return;
    if (!window.confirm(`Remove ${row.label}?`)) return;
    setBusy(true);
    setError(null);
    try {
      if (principal.type === "user") {
        if (row.kind === "group") {
          await api(
            `/apps/iam/api/users/${encodeURIComponent(principal.id)}/groups?group_id=${encodeURIComponent(row.id)}`,
            { method: "DELETE" },
          );
        } else {
          await api(
            `/apps/iam/api/users/${encodeURIComponent(principal.id)}/roles?role_id=${encodeURIComponent(row.id)}`,
            { method: "DELETE" },
          );
        }
      } else if (principal.type === "service_account") {
        if (row.kind === "group") {
          await api(
            `/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}/groups?group_id=${encodeURIComponent(row.id)}`,
            { method: "DELETE" },
          );
        } else {
          await api(
            `/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}/roles?role_id=${encodeURIComponent(row.id)}`,
            { method: "DELETE" },
          );
        }
      } else if (principal.type === "group") {
        await api(
          `/apps/iam/api/groups/${encodeURIComponent(principal.id)}/roles?role_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" },
        );
      } else if (principal.type === "role") {
        await api(
          `/apps/iam/api/roles/${encodeURIComponent(principal.id)}/inherits?role_id=${encodeURIComponent(row.id)}`,
          { method: "DELETE" },
        );
      }
      await loadMembership(principal);
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const title = principal ? `${typeLabel(principal.type)} ${principal.display_name || principal.name}` : "Principal";

  return (
    <Dialog
      open={Boolean(principal)}
      title={title}
      anchor={anchor}
      wide
      onClose={onClose}
      footer={
        <>
          {principal && (principal.type === "group" || (principal.type === "role" && !managed && !builtIn)) ? (
            <Button disabled={busy} onClick={() => void deletePrincipal()}>
              Delete
            </Button>
          ) : null}
          <Button onClick={onClose}>Close</Button>
          {!readOnlyInfo ? (
            <Button variant="primary" disabled={busy} onClick={() => void saveInfo()}>
              Save
            </Button>
          ) : null}
        </>
      }
    >
      {error ? <ErrorState message={error} /> : null}
      {principal ? (
        <div className="gd-stack">
          <section className="gd-stack">
            <h3>Info</h3>
            {principal.type === "app" ? (
              <>
                <p>
                  App ID: <code>{principal.id}</code>
                </p>
                <p className="gd-muted">{principal.description || "Docked App"}</p>
                <p>
                  <a href="/apps/inventory/">Open App Inventory</a>
                </p>
              </>
            ) : null}
            {principal.type === "user" ? (
              <>
                <p>
                  Username: <code>{principal.name}</code>
                </p>
                <Field label="Email">
                  <TextInput value={email} onChange={(e) => setEmail(e.target.value)} />
                </Field>
                <Field label="Display name">
                  <TextInput value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
                </Field>
                <label>
                  <input type="checkbox" checked={disabled} onChange={(e) => setDisabled(e.target.checked)} /> Disabled
                </label>
              </>
            ) : null}
            {principal.type === "group" ? (
              <>
                <Field label="Name">
                  <TextInput value={name} onChange={(e) => setName(e.target.value)} />
                </Field>
                <Field label="Description">
                  <TextInput value={description} onChange={(e) => setDescription(e.target.value)} />
                </Field>
              </>
            ) : null}
            {principal.type === "role" ? (
              <>
                {builtIn ? <Badge>built-in</Badge> : null}
                {managed ? <Badge tone="warning">managed by {principal.managed_by}</Badge> : null}
                {principal.status === "inactive" || principal.status_note ? (
                  <Badge tone="warning">{principal.status_note || "provider app disabled"}</Badge>
                ) : null}
                {builtIn ? (
                  <p className="gd-muted">
                    This built-in role cannot be renamed, deleted, assigned, or inherited by another role.
                    Membership is computed.
                  </p>
                ) : null}
                {anonymous ? (
                  <p className="gd-muted">Warning: grants or inherited roles on Anonymous are public to signed-out visitors.</p>
                ) : null}
                <Field label="Name">
                  <TextInput value={name} disabled={readOnlyInfo || builtIn} onChange={(e) => setName(e.target.value)} />
                </Field>
                <Field label="Label">
                  <TextInput value={label} disabled={readOnlyInfo || builtIn} onChange={(e) => setLabel(e.target.value)} />
                </Field>
                <Field label="Description">
                  <TextInput
                    value={description}
                    disabled={readOnlyInfo || builtIn}
                    onChange={(e) => setDescription(e.target.value)}
                  />
                </Field>
              </>
            ) : null}
            {principal.type === "service_account" ? (
              <>
                <Field label="Name">
                  <TextInput value={name} onChange={(e) => setName(e.target.value)} />
                </Field>
                <Field label="Description">
                  <TextInput value={description} onChange={(e) => setDescription(e.target.value)} />
                </Field>
                <label>
                  <input type="checkbox" checked={disabled} onChange={(e) => setDisabled(e.target.checked)} /> Disabled
                </label>
              </>
            ) : null}
          </section>

          {principal.type !== "app" ? (
            <section className="gd-stack">
              <h3>Grants</h3>
              <input
                aria-label="Filter grants"
                placeholder="Filter grants"
                value={grantFilter}
                onChange={(e) => setGrantFilter(e.target.value)}
              />
              <div className="gd-scroll-table">
                <table className="gd-table">
                  <thead>
                    <tr>
                      <th>Path</th>
                      <th>Source</th>
                      <th> </th>
                    </tr>
                  </thead>
                  <tbody>
                    {visibleGrants.length === 0 ? (
                      <tr>
                        <td colSpan={3}>
                          <EmptyState>No grants match this filter.</EmptyState>
                        </td>
                      </tr>
                    ) : (
                      visibleGrants.map((g) => (
                        <tr
                          key={g.key}
                          className={[g.inherited ? "gd-inherited" : "", g.status ? "gd-grant-inactive" : ""]
                            .filter(Boolean)
                            .join(" ") || undefined}
                        >
                          <td>
                            {g.path}
                            {g.statusNote ? (
                              <>
                                {" "}
                                <Badge tone={g.status === "orphaned" ? "warning" : "neutral"}>{g.statusNote}</Badge>
                              </>
                            ) : null}
                          </td>
                          <td title={g.inherited ? `Inherited from ${g.inheritedFrom}` : undefined}>
                            {g.inherited ? g.inheritedFrom || "inherited" : "direct"}
                          </td>
                          <td>
                            {g.inherited || !canEditGrants ? null : (
                              <Button onClick={() => void deleteGrant(g)}>Delete</Button>
                            )}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
              {canEditGrants ? (
                <div className="gd-add-row">
                  <FilterCombobox
                    label="Add New"
                    options={grantOptions}
                    value={grantChoice}
                    onChange={setGrantChoice}
                    placeholder="Filter permissions"
                    disabled={busy}
                  />
                  <Button variant="primary" disabled={busy || !grantChoice} onClick={() => void addGrant()}>
                    Add
                  </Button>
                </div>
              ) : (
                <p className="gd-muted">Grants on this role are managed by {principal.managed_by}.</p>
              )}
            </section>
          ) : (
            <p className="gd-muted">Apps are not IAM grant principals. Manage Docked Apps in App Inventory.</p>
          )}

          {showMembers ? (
            <section className="gd-stack">
              <h3>Members</h3>
              {builtIn ? (
                <p className="gd-muted">Membership is computed. Anonymous covers signed-out requests; Authenticated covers every signed-in user and service account.</p>
              ) : (
                <>
                  <input
                    aria-label="Filter members"
                    placeholder="Filter members"
                    value={memberFilter}
                    onChange={(e) => setMemberFilter(e.target.value)}
                  />
                  <div className="gd-scroll-table">
                    <table className="gd-table">
                      <thead>
                        <tr>
                          <th>Member</th>
                          <th>Type</th>
                          <th> </th>
                        </tr>
                      </thead>
                      <tbody>
                        {visibleMembers.length === 0 ? (
                          <tr>
                            <td colSpan={3}>
                              <EmptyState>No members match this filter.</EmptyState>
                            </td>
                          </tr>
                        ) : (
                          visibleMembers.map((m) => (
                            <tr key={m.key}>
                              <td>{m.label}</td>
                              <td>{typeLabel(m.kind)}</td>
                              <td>
                                {managed ? null : (
                                  <Button onClick={() => void deleteMember(m)}>Delete</Button>
                                )}
                              </td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                  {!managed && !builtIn ? (
                    <div className="gd-add-row">
                      <FilterCombobox
                        label="Add member"
                        options={memberOptions}
                        value={memberChoice}
                        onChange={setMemberChoice}
                        placeholder="Filter principals"
                        disabled={busy}
                      />
                      <Button variant="primary" disabled={busy || !memberChoice} onClick={() => void addMember()}>
                        Add
                      </Button>
                    </div>
                  ) : null}
                </>
              )}
            </section>
          ) : null}

          {showMemberOf ? (
            <section className="gd-stack">
              <h3>{principal.type === "role" ? "Inherited roles" : "Member of"}</h3>
              <input
                aria-label={principal.type === "role" ? "Filter inherited roles" : "Filter membership"}
                placeholder="Filter"
                value={memberOfFilter}
                onChange={(e) => setMemberOfFilter(e.target.value)}
              />
              <div className="gd-scroll-table">
                <table className="gd-table">
                  <thead>
                    <tr>
                      <th>Name</th>
                      <th>Type</th>
                      <th> </th>
                    </tr>
                  </thead>
                  <tbody>
                    {visibleMemberOf.length === 0 ? (
                      <tr>
                        <td colSpan={3}>
                          <EmptyState>No memberships match this filter.</EmptyState>
                        </td>
                      </tr>
                    ) : (
                      visibleMemberOf.map((m) => (
                        <tr key={m.key}>
                          <td>{m.label}</td>
                          <td>{typeLabel(m.kind)}</td>
                          <td>
                            {managed ? null : (
                              <Button onClick={() => void deleteMemberOf(m)}>Delete</Button>
                            )}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
              {!managed ? (
                <div className="gd-add-row">
                  <FilterCombobox
                    label={principal.type === "role" ? "Add inherited role" : "Add membership"}
                    options={memberOfOptions}
                    value={memberOfChoice}
                    onChange={setMemberOfChoice}
                    placeholder="Filter"
                    disabled={busy}
                  />
                  <Button variant="primary" disabled={busy || !memberOfChoice} onClick={() => void addMemberOf()}>
                    Add
                  </Button>
                </div>
              ) : null}
            </section>
          ) : null}
        </div>
      ) : null}
    </Dialog>
  );
}
