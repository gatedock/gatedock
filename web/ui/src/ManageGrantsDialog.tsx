import { useEffect, useMemo, useState } from "react";
import { X } from "lucide-react";
import { Dialog } from "./Dialog";
import { FilterCombobox } from "./FilterCombobox";
import { IconButton } from "./IconButton";
import { canDelegateGrant, coveredByGrants } from "./matchPath";
import { ensureGridStyles } from "./styles";
import { UNCOVERED_SCOPE_NOTE } from "./tokenScopes";

export type ManageGrantsPrincipal = {
  type: string;
  id: string;
  name: string;
  display_name: string;
  built_in?: boolean;
  managed_by?: string;
  slug?: string;
};

export type ManageGrantsAccess = {
  full?: boolean;
  effective?: string[];
};

export type ManageGrantsDialogProps = {
  mode?: "grants" | "scopes";
  principals?: ManageGrantsPrincipal[];
  access?: ManageGrantsAccess;
  anchor: HTMLElement | null;
  onClose: () => void;
  onChanged?: () => void;
  scopesOpen?: boolean;
  scopeSubject?: string;
  scopes?: readonly string[];
  uncoveredScopes?: readonly string[];
  scopeOptions?: readonly string[];
  effectiveGrants?: readonly string[];
  onScopesChange?: (scopes: string[]) => void | Promise<void>;
};

type DirectGrantRef = {
  id: string;
  path: string;
  principalId: string;
};

type GrantUnionRow = {
  path: string;
  count: number;
  grants: DirectGrantRef[];
};

type AssignablePermission = { path: string };
type Grant = { id: string; path: string };
type EffectiveGrant = {
  path: string;
  inherited: boolean;
  inherited_from?: string;
  source_type: string;
  source_name: string;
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

async function uiApi<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (init?.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json");
  }
  const res = await fetch(path, { credentials: "same-origin", ...init, headers });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || res.statusText);
  }
  const text = await res.text();
  if (!text) return null as T;
  return JSON.parse(text) as T;
}

function principalLabel(row: ManageGrantsPrincipal): string {
  return row.display_name || row.name;
}

function isBuiltInRole(row: { built_in?: boolean; managed_by?: string }): boolean {
  return Boolean(row.built_in || row.managed_by === "system");
}

function isGlobalAdminRole(row: { slug?: string; name?: string; id?: string }): boolean {
  return row.slug === "system:global-admin" || row.name === "global-admin" || row.id === "rol_system_global_admin";
}

function isAppAdminRole(row: { slug?: string; name?: string; id?: string }): boolean {
  return row.slug === "system:app-admin" || row.name === "app-admin" || row.id === "rol_system_app_admin";
}

function isImmutableGrantRole(row: { slug?: string; name?: string; id?: string }): boolean {
  return isGlobalAdminRole(row) || isAppAdminRole(row);
}

function isManagedRole(row: { built_in?: boolean; managed_by?: string; type?: string }): boolean {
  return row.type === "role" && !isBuiltInRole(row) && Boolean(row.managed_by);
}

function catalogPaths(permissions: AssignablePermission[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const perm of permissions) {
    const path = (perm.path || "").trim();
    if (!path || seen.has(path)) continue;
    seen.add(path);
    out.push(path);
  }
  return out;
}

function directGrantRefs(principalId: string, grants: Grant[]): DirectGrantRef[] {
  return grants.map((grant) => ({ id: grant.id, path: grant.path, principalId }));
}

function unionDirectGrants(byPrincipal: Iterable<DirectGrantRef[]>): GrantUnionRow[] {
  const map = new Map<string, DirectGrantRef[]>();
  for (const grants of byPrincipal) {
    const seen = new Set<string>();
    for (const grant of grants) {
      if (seen.has(grant.path)) continue;
      seen.add(grant.path);
      const list = map.get(grant.path) ?? [];
      list.push(grant);
      map.set(grant.path, list);
    }
  }
  return [...map.entries()]
    .map(([path, grants]) => ({ path, count: grants.length, grants }))
    .sort((a, b) => a.path.localeCompare(b.path));
}

function inheritedSource(grant: EffectiveGrant): string {
  const name = grant.source_name || grant.inherited_from || "";
  if (grant.source_type && name && !name.startsWith(`${grant.source_type}:`)) {
    return `${grant.source_type}:${name}`;
  }
  return name || "inherited";
}

function inheritedGrantRows(directPaths: Set<string>, effective: EffectiveGrant[]) {
  const seen = new Set<string>();
  const rows: { path: string; source: string }[] = [];
  for (const grant of effective) {
    if (!grant.inherited || directPaths.has(grant.path) || seen.has(grant.path)) continue;
    seen.add(grant.path);
    rows.push({ path: grant.path, source: inheritedSource(grant) });
  }
  return rows.sort((a, b) => a.path.localeCompare(b.path));
}

function uniquePaths(paths: readonly string[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const path of paths) {
    const trimmed = path.trim();
    if (!trimmed || seen.has(trimmed)) continue;
    seen.add(trimmed);
    out.push(trimmed);
  }
  return out.sort((a, b) => a.localeCompare(b));
}

/** Add and remove direct grants, or PAT scopes when mode is scopes. */
export function ManageGrantsDialog({
  mode = "grants",
  principals = [],
  access = {},
  anchor,
  onClose,
  onChanged,
  scopesOpen = false,
  scopeSubject = "",
  scopes = [],
  uncoveredScopes = [],
  scopeOptions,
  effectiveGrants = [],
  onScopesChange,
}: ManageGrantsDialogProps) {
  const scopesMode = mode === "scopes";
  const open = scopesMode ? scopesOpen : principals.length > 0;
  const single = principals.length === 1 ? principals[0] : null;
  const [catalog, setCatalog] = useState<string[]>([]);
  const [direct, setDirect] = useState<GrantUnionRow[]>([]);
  const [inherited, setInherited] = useState<{ path: string; source: string }[]>([]);
  const [liveGrants, setLiveGrants] = useState<string[]>([...effectiveGrants]);
  const [filter, setFilter] = useState("");
  const [choice, setChoice] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [expanded, setExpanded] = useState(false);

  const editable = principals.filter((row) => !isManagedRole(row) && !isImmutableGrantRole(row));

  async function reloadGrants() {
    const catalogRes = await uiApi<{ permissions: AssignablePermission[] }>("/apps/iam/api/permissions");
    setCatalog(catalogPaths(catalogRes?.permissions ?? []));
    const loaded = await Promise.all(
      principals.map(async (row) => {
        const grants = await uiApi<Grant[]>(
          `/apps/iam/api/grants?principal_type=${encodeURIComponent(row.type)}&principal_id=${encodeURIComponent(row.id)}`,
        );
        return [row.id, directGrantRefs(row.id, grants ?? [])] as const;
      }),
    );
    const byPrincipal = new Map<string, DirectGrantRef[]>(loaded);
    setDirect(unionDirectGrants(byPrincipal.values()));
    if (principals.length === 1) {
      const only = principals[0];
      const effective = await uiApi<EffectiveGrant[]>(
        `/apps/iam/api/grants?principal_id=${encodeURIComponent(only.id)}&effective=1`,
      );
      const directPaths = new Set((byPrincipal.get(only.id) ?? []).map((grant) => grant.path));
      setInherited(inheritedGrantRows(directPaths, effective ?? []));
    } else {
      setInherited([]);
    }
  }

  async function reloadScopes() {
    let options = scopeOptions ? uniquePaths(scopeOptions) : [];
    let grants = uniquePaths(effectiveGrants);
    if (!scopeOptions || scopeOptions.length === 0) {
      const res = await uiApi<{ permissions?: string[]; effective?: string[] }>("/api/me/scope-options");
      options = uniquePaths(res?.permissions ?? []);
      if (grants.length === 0) grants = uniquePaths(res?.effective ?? []);
    }
    setCatalog(uniquePaths([...options, ...grants]));
    setLiveGrants(grants);
    setDirect(
      uniquePaths(scopes).map((path) => ({
        path,
        count: 1,
        grants: [{ id: path, path, principalId: "token" }],
      })),
    );
    setInherited([]);
  }

  useEffect(() => {
    if (!open) return;
    setFilter("");
    setChoice("");
    setError(null);
    setExpanded(false);
    const load = scopesMode ? reloadScopes : reloadGrants;
    load().catch((e: unknown) => setError(errorText(e)));
    // Reload when the selected principal ids or current scopes change.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, scopesMode, principals.map((row) => `${row.type}:${row.id}`).join("|"), scopes.join("|")]);

  useEffect(() => {
    ensureGridStyles(anchor ?? document.body);
  }, [anchor, open]);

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
    const total = scopesMode ? 1 : principals.length;
    return new Set(direct.filter((row) => row.count === total).map((row) => row.path));
  }, [direct, principals.length, scopesMode]);

  const uncovered = useMemo(() => new Set(uncoveredScopes), [uncoveredScopes]);

  const grantOptions = useMemo(() => {
    if (scopesMode) {
      return catalog
        .filter((path) => !heldByAll.has(path) && !uncovered.has(path) && coveredByGrants(path, liveGrants))
        .map((path) => ({ id: path, label: path }));
    }
    return catalog
      .filter((path) => !heldByAll.has(path) && canDelegateGrant(access, path))
      .map((path) => ({ id: path, label: path }));
  }, [catalog, heldByAll, access, scopesMode, liveGrants, uncovered]);

  async function addGrant() {
    if (!choice) return;
    if (scopesMode) {
      if (!coveredByGrants(choice, liveGrants)) return;
      setBusy(true);
      setError(null);
      try {
        const next = uniquePaths([...scopes, choice]);
        await onScopesChange?.(next);
        setChoice("");
      } catch (e: unknown) {
        setError(errorText(e));
      } finally {
        setBusy(false);
      }
      return;
    }
    if (editable.length === 0) return;
    setBusy(true);
    setError(null);
    try {
      for (const row of editable) {
        const held = direct.find((grant) => grant.path === choice)?.grants.some((grant) => grant.principalId === row.id);
        if (held) continue;
        await uiApi("/apps/iam/api/grants", {
          method: "POST",
          body: JSON.stringify({
            principal_type: row.type,
            principal_id: row.id,
            path: choice,
          }),
        });
      }
      setChoice("");
      await reloadGrants();
      onChanged?.();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function removeGrant(row: GrantUnionRow) {
    if (scopesMode) {
      if (!window.confirm(`Remove scope ${row.path}?`)) return;
      setBusy(true);
      setError(null);
      try {
        await onScopesChange?.(scopes.filter((path) => path !== row.path));
      } catch (e: unknown) {
        setError(errorText(e));
      } finally {
        setBusy(false);
      }
      return;
    }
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
        await uiApi(`/apps/iam/api/grants?id=${encodeURIComponent(grant.id)}`, { method: "DELETE" });
      }
      await reloadGrants();
      onChanged?.();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const names = principals.map(principalLabel);
  const header = scopesMode
    ? scopeSubject || "Personal access token"
    : principals.length <= 3
      ? names.join(", ")
      : `${principals.length} principals`;
  const canEdit = scopesMode || editable.length > 0;
  const title = scopesMode ? "Manage scopes" : "Manage Grants";
  const listHeading = scopesMode ? "Scopes" : "Grants";
  const filterLabel = scopesMode ? "Filter scopes" : "Filter grants";
  const emptyLabel = scopesMode ? "No scopes match this filter." : "No grants match this filter.";
  const removeLabel = (path: string) => (scopesMode ? `Remove scope ${path}` : `Remove grant ${path}`);

  return (
    <Dialog
      open={open}
      title={title}
      anchor={anchor}
      large
      onClose={onClose}
      footer={
        <button type="button" className="gd-btn" onClick={onClose}>
          Close
        </button>
      }
    >
      {error ? (
        <div className="gd-error" role="alert">
          {error}
        </div>
      ) : null}
      <div className="gd-manage-grants">
        <div className="gd-manage-grants-who">
          <p>
            {header}
            {!scopesMode && principals.length > 3 ? (
              <>
                {" "}
                <button type="button" className="gd-link-btn" onClick={() => setExpanded((on) => !on)}>
                  {expanded ? "Hide list" : "Show list"}
                </button>
              </>
            ) : null}
          </p>
          {!scopesMode && expanded ? (
            <ul>
              {principals.map((row) => (
                <li key={`${row.type}:${row.id}`}>{principalLabel(row)}</li>
              ))}
            </ul>
          ) : null}
        </div>
        <h3>{listHeading}</h3>
        <input
          aria-label={filterLabel}
          placeholder={filterLabel}
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
        <div className="gd-scroll-table gd-manage-grants-table">
          <table className="gd-table">
            <thead>
              <tr>
                <th>Path</th>
                {scopesMode ? <th> </th> : single ? <th>Source</th> : <th>Principals</th>}
                {scopesMode ? null : <th> </th>}
              </tr>
            </thead>
            <tbody>
              {visibleDirect.length === 0 && visibleInherited.length === 0 ? (
                <tr>
                  <td colSpan={scopesMode ? 2 : 3}>
                    <div className="gd-empty gd-muted">{emptyLabel}</div>
                  </td>
                </tr>
              ) : null}
              {visibleDirect.map((row) => {
                const stale = scopesMode && uncovered.has(row.path);
                return (
                  <tr key={row.path} className={stale ? "gd-scope-uncovered" : undefined}>
                    <td>
                      {row.path}
                      {stale ? <div className="gd-scope-uncovered-note">{UNCOVERED_SCOPE_NOTE}</div> : null}
                    </td>
                    {scopesMode ? null : <td>{single ? "direct" : `${row.count} of ${principals.length}`}</td>}
                    <td>
                      {scopesMode || (editable.length > 0 && canDelegateGrant(access, row.path)) ? (
                        <IconButton
                          label={removeLabel(row.path)}
                          disabled={busy}
                          onClick={() => void removeGrant(row)}
                        >
                          <X size={16} aria-hidden="true" />
                        </IconButton>
                      ) : null}
                    </td>
                  </tr>
                );
              })}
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
        {canEdit && grantOptions.length > 0 ? (
          <div className="gd-add-row">
            <FilterCombobox
              label="Add New"
              options={grantOptions}
              value={choice}
              onChange={setChoice}
              placeholder="Search Permissions"
              disabled={busy}
            />
            <button type="button" className="gd-btn gd-btn-primary" disabled={busy || !choice} onClick={() => void addGrant()}>
              Add
            </button>
          </div>
        ) : scopesMode ? (
          <p className="gd-muted">
            {liveGrants.length === 0
              ? "You have no effective permissions to scope."
              : "No more permissions to add."}
          </p>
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
