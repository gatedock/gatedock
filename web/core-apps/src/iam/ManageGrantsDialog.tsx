import { useEffect, useMemo, useState } from "react";
import { Dialog, IconButton } from "@gatedock/ui";
import { X } from "lucide-react";
import { api } from "../api";
import type { AssignablePermission, EffectiveGrant, Grant, Principal } from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { FilterCombobox } from "./FilterCombobox";
import {
  directGrantRefs,
  inheritedGrantRows,
  principalLabel,
  unionDirectGrants,
  type DirectGrantRef,
  type GrantUnionRow,
} from "./manageGrants";
import { catalogPaths, isGlobalAdminRole, isManagedRole } from "./principals";
import { canDelegate, type IAMAccess } from "./access";

type ManageGrantsDialogProps = {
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

/** Add and remove direct grants for one or more selected principals. */
export function ManageGrantsDialog({ principals, access, anchor, onClose, onChanged }: ManageGrantsDialogProps) {
  const open = principals.length > 0;
  const single = principals.length === 1 ? principals[0] : null;
  const [catalog, setCatalog] = useState<string[]>([]);
  const [direct, setDirect] = useState<GrantUnionRow[]>([]);
  const [inherited, setInherited] = useState<{ path: string; source: string }[]>([]);
  const [filter, setFilter] = useState("");
  const [choice, setChoice] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [expanded, setExpanded] = useState(false);

  const editable = principals.filter((row) => !isManagedRole(row) && !isGlobalAdminRole(row));

  async function reload() {
    const catalogRes = await api<{ permissions: AssignablePermission[] }>("/apps/iam/api/permissions");
    setCatalog(catalogPaths(catalogRes?.permissions ?? []));
    const loaded = await Promise.all(
      principals.map(async (row) => {
        const grants = await api<Grant[]>(
          `/apps/iam/api/grants?principal_type=${encodeURIComponent(row.type)}&principal_id=${encodeURIComponent(row.id)}`,
        );
        return [row.id, directGrantRefs(row.id, grants ?? [])] as const;
      }),
    );
    const byPrincipal = new Map<string, DirectGrantRef[]>(loaded);
    setDirect(unionDirectGrants(byPrincipal.values()));
    if (principals.length === 1) {
      const only = principals[0];
      const effective = await api<EffectiveGrant[]>(
        `/apps/iam/api/grants?principal_id=${encodeURIComponent(only.id)}&effective=1`,
      );
      const directPaths = new Set((byPrincipal.get(only.id) ?? []).map((grant) => grant.path));
      setInherited(inheritedGrantRows(directPaths, effective ?? []));
    } else {
      setInherited([]);
    }
  }

  useEffect(() => {
    if (!open) return;
    setFilter("");
    setChoice("");
    setError(null);
    setExpanded(false);
    reload().catch((e: unknown) => setError(errorText(e)));
    // Reload when the selected principal ids change.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, principals.map((row) => `${row.type}:${row.id}`).join("|")]);

  const visibleDirect = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return direct;
    return direct.filter((row) => row.path.toLowerCase().includes(q));
  }, [direct, filter]);

  const visibleInherited = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return inherited;
    return inherited.filter((row) => row.path.toLowerCase().includes(q) || row.source.toLowerCase().includes(q));
  }, [inherited, filter]);

  const heldByAll = useMemo(() => {
    const total = principals.length;
    return new Set(direct.filter((row) => row.count === total).map((row) => row.path));
  }, [direct, principals.length]);

  const grantOptions = useMemo(
    () =>
      catalog
        .filter((path) => !heldByAll.has(path) && canDelegate(access, path))
        .map((path) => ({ id: path, label: path })),
    [catalog, heldByAll, access],
  );

  async function addGrant() {
    if (!choice || editable.length === 0) return;
    setBusy(true);
    setError(null);
    try {
      for (const row of editable) {
        const held = direct.find((grant) => grant.path === choice)?.grants.some((grant) => grant.principalId === row.id);
        if (held) continue;
        await api("/apps/iam/api/grants", {
          method: "POST",
          body: JSON.stringify({
            principal_type: row.type,
            principal_id: row.id,
            path: choice,
          }),
        });
      }
      setChoice("");
      await reload();
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function removeGrant(row: GrantUnionRow) {
    const targets = row.grants.filter((grant) => editable.some((principal) => principal.id === grant.principalId));
    if (targets.length === 0) return;
    const message =
      principals.length === 1
        ? `Delete grant ${row.path}?`
        : `Remove grant ${row.path} from ${targets.length} principal${targets.length === 1 ? "" : "s"}?`;
    if (!window.confirm(message)) return;
    setBusy(true);
    setError(null);
    try {
      for (const grant of targets) {
        await api(`/apps/iam/api/grants?id=${encodeURIComponent(grant.id)}`, { method: "DELETE" });
      }
      await reload();
      onChanged();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const names = principals.map(principalLabel);
  const header =
    principals.length <= 3 ? names.join(", ") : `${principals.length} principals`;

  return (
    <Dialog
      open={open}
      title="Manage Grants"
      anchor={anchor}
      large
      onClose={onClose}
      footer={<Button onClick={onClose}>Close</Button>}
    >
      {error ? <ErrorState message={error} /> : null}
      <div className="gd-manage-grants">
        <div className="gd-manage-grants-who">
          <p>
            {header}
            {principals.length > 3 ? (
              <>
                {" "}
                <button type="button" className="gd-link-btn" onClick={() => setExpanded((on) => !on)}>
                  {expanded ? "Hide list" : "Show list"}
                </button>
              </>
            ) : null}
          </p>
          {expanded ? (
            <ul>
              {principals.map((row) => (
                <li key={`${row.type}:${row.id}`}>{principalLabel(row)}</li>
              ))}
            </ul>
          ) : null}
        </div>
        <h3>Grants</h3>
        <input
          aria-label="Filter grants"
          placeholder="Filter grants"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
        <div className="gd-scroll-table gd-manage-grants-table">
          <table className="gd-table">
            <thead>
              <tr>
                <th>Path</th>
                {single ? <th>Source</th> : <th>Principals</th>}
                <th> </th>
              </tr>
            </thead>
            <tbody>
              {visibleDirect.length === 0 && visibleInherited.length === 0 ? (
                <tr>
                  <td colSpan={3}>
                    <EmptyState>No grants match this filter.</EmptyState>
                  </td>
                </tr>
              ) : null}
              {visibleDirect.map((row) => (
                <tr key={row.path}>
                  <td>{row.path}</td>
                  <td>{single ? "direct" : `${row.count} of ${principals.length}`}</td>
                  <td>
                    {editable.length === 0 || !canDelegate(access, row.path) ? null : (
                      <IconButton
                        label={`Remove grant ${row.path}`}
                        disabled={busy}
                        onClick={() => void removeGrant(row)}
                      >
                        <X size={16} aria-hidden="true" />
                      </IconButton>
                    )}
                  </td>
                </tr>
              ))}
              {visibleInherited.map((row) => (
                <tr key={`inh:${row.path}`} className="gd-inherited">
                  <td>{row.path}</td>
                  <td title={`Inherited from ${row.source}`}>{row.source}</td>
                  <td />
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        {editable.length > 0 && grantOptions.length > 0 ? (
          <div className="gd-add-row">
            <FilterCombobox
              label="Add New"
              options={grantOptions}
              value={choice}
              onChange={setChoice}
              placeholder="Search Permissions"
              disabled={busy}
            />
            <Button variant="primary" disabled={busy || !choice} onClick={() => void addGrant()}>
              Add
            </Button>
          </div>
        ) : editable.length === 0 ? (
          <p className="gd-muted">
            {principals.every((row) => isManagedRole(row))
              ? "Grants on the selected roles are managed by their apps."
              : "Grants on the selected principals cannot be edited here."}
          </p>
        ) : (
          <p className="gd-muted">You can view these grants. Adding or removing a grant requires a permission you can delegate.</p>
        )}
      </div>
    </Dialog>
  );
}
