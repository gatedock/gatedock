import { useEffect, useMemo, useState } from "react";
import { Badge, Dialog, IconButton } from "@gatedock/ui";
import { X } from "lucide-react";
import { api } from "../api";
import type { Group, Principal, Role, RoleMember, User } from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextInput } from "../shared/Field";
import { FilterCombobox } from "./FilterCombobox";
import {
  isBuiltInRole,
  isComputedBuiltInRole,
  isAppAdminRole,
  isAssignableBuiltInRole,
  isGlobalAdminRole,
  isManagedRole,
  principalInfoChanged,
  principalInfoSnapshot,
  typeLabel,
  type PrincipalInfoFields,
} from "./principals";
import {
  isNameServerError,
  nameErrorFromServer,
  serverErrorTargetsLabel,
  validatePrincipalName,
  type PrincipalNameKind,
} from "./nameRules";
import { canManageGroupMembers, type IAMAccess } from "./access";
import { PrincipalTokensSection } from "./PrincipalTokensSection";
import { UserTokensSection } from "./UserTokensSection";

type MembershipRow = {
  key: string;
  id: string;
  label: string;
  kind: string;
};

type PrincipalDialogProps = {
  principal: Principal | null;
  principals: Principal[];
  access: IAMAccess;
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

export function PrincipalDialog({ principal, principals, access, anchor, onClose, onChanged }: PrincipalDialogProps) {
  const [error, setError] = useState<string | null>(null);
  const [nameServerError, setNameServerError] = useState<string | null>(null);
  const [labelServerError, setLabelServerError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [enabled, setEnabled] = useState(true);
  const [name, setName] = useState("");
  const [label, setLabel] = useState("");
  const [description, setDescription] = useState("");
  const [loadedInfo, setLoadedInfo] = useState<PrincipalInfoFields | null>(null);
  const [memberFilter, setMemberFilter] = useState("");
  const [memberChoice, setMemberChoice] = useState("");
  const [memberOfFilter, setMemberOfFilter] = useState("");
  const [memberOfChoice, setMemberOfChoice] = useState("");
  const [members, setMembers] = useState<MembershipRow[]>([]);
  const [memberOf, setMemberOf] = useState<MembershipRow[]>([]);

  const managed = principal ? isManagedRole(principal) : false;
  const builtIn = principal ? principal.type === "role" && isBuiltInRole(principal) : false;
  const computedBuiltIn = Boolean(principal && principal.type === "role" && isComputedBuiltInRole(principal));
  const globalAdmin = Boolean(principal && principal.type === "role" && isGlobalAdminRole(principal));
  const appAdmin = Boolean(principal && principal.type === "role" && isAppAdminRole(principal));
  const assignableBuiltIn = Boolean(principal && principal.type === "role" && isAssignableBuiltInRole(principal));
  const anonymous = Boolean(principal && (principal.slug === "system:anonymous" || principal.name === "anonymous"));
  const readOnlyInfo = !principal || principal.type === "app" || managed || builtIn;
  const canToggleEnabled =
    (principal?.type === "user" && access.permissions.users_disable) ||
    (principal?.type === "service_account" && access.permissions.service_accounts_edit);
  const canEditInfo =
    (principal?.type === "user" && (access.permissions.users_edit || canToggleEnabled)) ||
    (principal?.type === "group" && access.permissions.groups_edit) ||
    (principal?.type === "role" && access.permissions.roles_edit && !managed && !builtIn) ||
    (principal?.type === "service_account" && access.permissions.service_accounts_edit);
  const canDelete =
    (principal?.type === "user" && access.permissions.users_delete && principal.id !== access.user_id) ||
    (principal?.type === "group" && access.permissions.groups_delete) ||
    (principal?.type === "role" && access.permissions.roles_delete && !managed && !builtIn) ||
    (principal?.type === "service_account" && access.permissions.service_accounts_delete);
  const canModifyMembers =
    (principal?.type === "group" && canManageGroupMembers(access, principal.id)) ||
    (principal?.type === "role" &&
      (access.permissions.roles_modify_members ||
        access.permissions.users_modify_roles ||
        access.permissions.groups_modify_roles) &&
      !managed &&
      !computedBuiltIn);
  const canModifyMemberOf =
    (principal?.type === "user" && (access.permissions.users_modify_groups || access.permissions.users_modify_roles || access.permissions.groups_modify_members || access.permissions.roles_modify_members)) ||
    (principal?.type === "group" && (access.permissions.groups_modify_roles || access.permissions.roles_modify_members)) ||
    (principal?.type === "service_account" && (access.permissions.roles_modify_members || access.permissions.groups_modify_members || access.permissions.users_modify_groups)) ||
    (principal?.type === "app" && access.permissions.roles_modify_members) ||
    (principal?.type === "role" && access.permissions.roles_modify_members && !managed && !assignableBuiltIn);
  const showMembers = principal?.type === "group" || principal?.type === "role";
  const showMemberOf =
    principal?.type === "user" ||
    principal?.type === "service_account" ||
    principal?.type === "app" ||
    principal?.type === "group" ||
    principal?.type === "role";

  useEffect(() => {
    if (!principal) return;
    setEmail(principal.email ?? "");
    setDisplayName(principal.display_name ?? "");
    setEnabled(principal.enabled !== false);
    setName(principal.name);
    setLabel(principal.label || principal.display_name);
    setDescription(principal.description ?? "");
    setLoadedInfo(principalInfoSnapshot(principal));
    setMemberFilter("");
    setMemberChoice("");
    setMemberOfFilter("");
    setMemberOfChoice("");
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
    void reload(principal);
  }, [principal]);

  async function reload(row: Principal) {
    try {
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
    if (row.type === "service_account" || row.type === "app") {
      const base =
        row.type === "app"
          ? `/apps/iam/api/apps/${encodeURIComponent(row.id)}`
          : `/apps/iam/api/service-accounts/${encodeURIComponent(row.id)}`;
      const [groups, roles] = await Promise.all([
        api<Group[]>(`${base}/groups`),
        api<Role[]>(`${base}/roles`),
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
        .filter((p) => p.id !== principal.id && p.type !== "role" && !taken.has(p.id))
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
      .filter((p) => {
        if (p.type !== "role" || p.id === principal.id || taken.has(`role:${p.id}`)) return false;
        if (isComputedBuiltInRole(p)) return false;
        if (principal.type === "role" && isAssignableBuiltInRole(p)) return false;
        if (isBuiltInRole(p) && !isAssignableBuiltInRole(p)) return false;
        return true;
      })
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

  const appIds = principals.filter((row) => row.type === "app").map((row) => row.id);
  const nameKind: PrincipalNameKind =
    principal?.type === "role" ? "custom-role" : "principal";
  const nameClientError =
    principal && (principal.type === "group" || principal.type === "role" || principal.type === "service_account") && !readOnlyInfo
      ? validatePrincipalName(name, { kind: nameKind, appIds })
      : null;
  const labelClientError =
    principal?.type === "role" && !readOnlyInfo && label.trim()
      ? validatePrincipalName(label, { kind: "role-label" })
      : null;
  const nameFieldError = nameClientError || nameServerError;
  const labelFieldError = labelClientError || labelServerError;
  const namesValid = !nameClientError && !labelClientError;

  async function saveInfo() {
    if (!principal || readOnlyInfo || !canEditInfo || !namesValid) return;
    setBusy(true);
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
    try {
      if (principal.type === "user") {
        const body: { email?: string; display_name?: string; enabled?: boolean } = {};
        if (access.permissions.users_edit) {
          body.email = email;
          body.display_name = displayName;
        }
        if (canToggleEnabled) body.enabled = enabled;
        await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}`, {
          method: "PATCH",
          body: JSON.stringify(body),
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
          body: JSON.stringify({ name, description, enabled }),
        });
      }
      setLoadedInfo({ email, displayName, enabled, name, label, description });
      onChanged();
    } catch (e: unknown) {
      const message = errorText(e);
      if (isNameServerError(message)) {
        const mapped = nameErrorFromServer(
          message,
          serverErrorTargetsLabel(message) ? "role-label" : nameKind,
        );
        if (serverErrorTargetsLabel(message)) setLabelServerError(mapped);
        else setNameServerError(mapped);
      } else {
        setError(message);
      }
    } finally {
      setBusy(false);
    }
  }

  async function deletePrincipal() {
    if (!principal || !canDelete) return;
    try {
      if (principal.type === "user") {
        if (!window.confirm(`Delete user ${principal.name}?`)) return;
        await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else if (principal.type === "group") {
        if (!window.confirm(`Delete group ${principal.name}?`)) return;
        await api(`/apps/iam/api/groups/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else if (principal.type === "role" && !managed && !builtIn) {
        if (!window.confirm(`Delete role ${principal.display_name || principal.name}?`)) return;
        await api(`/apps/iam/api/roles/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else if (principal.type === "service_account") {
        if (!window.confirm(`Delete service account ${principal.name}?`)) return;
        await api(`/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`, { method: "DELETE" });
      } else {
        return;
      }
      onChanged();
      onClose();
    } catch (e: unknown) {
      setError(errorText(e));
    }
  }

  async function resetPassword() {
    if (!principal || principal.type !== "user" || !access.permissions.users_reset_password) return;
    const password = window.prompt(`New password for ${principal.name}`);
    if (!password) return;
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/users/${encodeURIComponent(principal.id)}/password`, {
        method: "POST",
        body: JSON.stringify({ password }),
      });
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
      } else if (principal.type === "service_account" || principal.type === "app") {
        const base =
          principal.type === "app"
            ? `/apps/iam/api/apps/${encodeURIComponent(principal.id)}`
            : `/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`;
        if (kind === "group") {
          await api(`${base}/groups`, {
            method: "POST",
            body: JSON.stringify({ group_id: id }),
          });
        } else {
          await api(`${base}/roles`, {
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
      } else if (principal.type === "service_account" || principal.type === "app") {
        const base =
          principal.type === "app"
            ? `/apps/iam/api/apps/${encodeURIComponent(principal.id)}`
            : `/apps/iam/api/service-accounts/${encodeURIComponent(principal.id)}`;
        if (row.kind === "group") {
          await api(`${base}/groups?group_id=${encodeURIComponent(row.id)}`, { method: "DELETE" });
        } else {
          await api(`${base}/roles?role_id=${encodeURIComponent(row.id)}`, { method: "DELETE" });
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
  const infoDirty =
    Boolean(principal && loadedInfo) &&
    principalInfoChanged(
      principal?.type ?? "",
      { email, displayName, enabled, name, label, description },
      loadedInfo ?? principalInfoSnapshot({ type: "", name: "", display_name: "", enabled: true }),
    );

  return (
    <Dialog
      open={Boolean(principal)}
      title={title}
      anchor={anchor}
      wide
      onClose={onClose}
      footer={
        <>
          {canDelete ? (
            <Button disabled={busy} onClick={() => void deletePrincipal()}>
              Delete
            </Button>
          ) : null}
          {principal?.type === "user" && access.permissions.users_reset_password ? (
            <Button disabled={busy} onClick={() => void resetPassword()}>
              Reset password
            </Button>
          ) : null}
          <Button onClick={onClose}>Close</Button>
          {!readOnlyInfo && canEditInfo ? (
            <Button variant="primary" disabled={busy || !infoDirty || !namesValid} onClick={() => void saveInfo()}>
              Save
            </Button>
          ) : null}
        </>
      }
    >
      {error ? <ErrorState message={error} /> : null}
      {principal ? (
        <div className="gd-stack gd-principal-dialog">
          <section className="gd-stack">
            <h3>Info</h3>
            {principal.type === "app" ? (
              <>
                <p>
                  App ID: <code>{principal.id}</code>
                </p>
                <p className="gd-muted">{principal.description || "Docked App"}</p>
                {principal.status_note ? (
                  <Badge tone="warning">{principal.status_note}</Badge>
                ) : null}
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
                  <TextInput value={email} disabled={!access.permissions.users_edit} onChange={(e) => setEmail(e.target.value)} />
                </Field>
                <Field label="Display name">
                  <TextInput value={displayName} disabled={!access.permissions.users_edit} onChange={(e) => setDisplayName(e.target.value)} />
                </Field>
                <button
                  type="button"
                  className="gd-switch"
                  role="switch"
                  aria-checked={enabled}
                  aria-label="Enabled"
                  disabled={!canToggleEnabled}
                  onClick={() => {
                    if (!canToggleEnabled) return;
                    setEnabled((on) => !on);
                  }}
                >
                  <span className="gd-switch-track" aria-hidden="true">
                    <span className="gd-switch-thumb" />
                  </span>
                  Enabled
                </button>
              </>
            ) : null}
            {principal.type === "group" ? (
              <>
                <Field label="Name" error={nameFieldError ?? undefined}>
                  <TextInput
                    value={name}
                    disabled={!access.permissions.groups_edit}
                    onChange={(e) => {
                      setName(e.target.value);
                      setNameServerError(null);
                    }}
                  />
                </Field>
                <Field label="Description">
                  <TextInput value={description} disabled={!access.permissions.groups_edit} onChange={(e) => setDescription(e.target.value)} />
                </Field>
              </>
            ) : null}
            {principal.type === "role" ? (
              <>
                {builtIn ? <Badge>built-in</Badge> : null}
                {managed ? <Badge tone="warning">managed by {principal.managed_by}</Badge> : null}
                {principal.status_note ? (
                  <Badge tone="warning">{principal.status_note}</Badge>
                ) : null}
                {computedBuiltIn ? (
                  <p className="gd-muted">
                    This built-in role cannot be renamed, deleted, assigned, or inherited by another role.
                    Membership is computed.
                  </p>
                ) : null}
                {globalAdmin ? (
                  <p className="gd-muted">
                    This built-in role holds /* and cannot be renamed, deleted, or have its grants edited.
                    It can be assigned to users, groups, and service accounts. No role may inherit it.
                  </p>
                ) : null}
                {appAdmin ? (
                  <p className="gd-muted">
                    This built-in role docks and manages apps and hands out Docked App access. It cannot be
                    renamed, deleted, or have its grants edited. It can be assigned to users, groups, and
                    service accounts. No role may inherit it.
                  </p>
                ) : null}
                {anonymous ? (
                  <p className="gd-muted">Warning: grants or inherited roles on Anonymous are public to signed-out visitors.</p>
                ) : null}
                <Field label="Name" error={managed || builtIn ? undefined : nameFieldError ?? undefined}>
                  <TextInput
                    value={name}
                    disabled={readOnlyInfo || builtIn}
                    onChange={(e) => {
                      setName(e.target.value);
                      setNameServerError(null);
                    }}
                  />
                </Field>
                <Field label="Label" error={managed || builtIn ? undefined : labelFieldError ?? undefined}>
                  <TextInput
                    value={label}
                    disabled={readOnlyInfo || builtIn}
                    onChange={(e) => {
                      setLabel(e.target.value);
                      setLabelServerError(null);
                    }}
                  />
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
                <Field label="Name" error={nameFieldError ?? undefined}>
                  <TextInput
                    value={name}
                    disabled={!access.permissions.service_accounts_edit}
                    onChange={(e) => {
                      setName(e.target.value);
                      setNameServerError(null);
                    }}
                  />
                </Field>
                <Field label="Description">
                  <TextInput value={description} disabled={!access.permissions.service_accounts_edit} onChange={(e) => setDescription(e.target.value)} />
                </Field>
                <button
                  type="button"
                  className="gd-switch"
                  role="switch"
                  aria-checked={enabled}
                  aria-label="Enabled"
                  disabled={!canToggleEnabled}
                  onClick={() => {
                    if (!canToggleEnabled) return;
                    setEnabled((on) => !on);
                  }}
                >
                  <span className="gd-switch-track" aria-hidden="true">
                    <span className="gd-switch-thumb" />
                  </span>
                  Enabled
                </button>
              </>
            ) : null}
          </section>

          {showMembers ? (
            <section className="gd-stack">
              <h3>Members</h3>
              {computedBuiltIn ? (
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
                                {managed || !canModifyMembers ? null : (
                                  <IconButton label={`Remove ${m.label}`} disabled={busy} onClick={() => void deleteMember(m)}>
                                    <X size={16} aria-hidden="true" />
                                  </IconButton>
                                )}
                              </td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                  {!managed && canModifyMembers ? (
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

          {principal.type === "service_account" || principal.type === "app" ? (
            <PrincipalTokensSection principal={principal} access={access} />
          ) : null}

          {principal.type === "user" ? (
            <UserTokensSection principal={principal} access={access} anchor={anchor} />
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
                            {managed || !canModifyMemberOf ? null : (
                              <IconButton label={`Remove from ${m.label}`} disabled={busy} onClick={() => void deleteMemberOf(m)}>
                                <X size={16} aria-hidden="true" />
                              </IconButton>
                            )}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
              {!managed && canModifyMemberOf ? (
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
