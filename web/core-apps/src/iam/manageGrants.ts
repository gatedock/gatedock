import type { EffectiveGrant, Grant, Principal } from "../types";

export type DirectGrantRef = {
  id: string;
  path: string;
  principalId: string;
};

export type GrantUnionRow = {
  path: string;
  count: number;
  grants: DirectGrantRef[];
};

export function principalKey(row: Principal): string {
  return `${row.type}:${row.id}`;
}

export function principalLabel(row: Principal): string {
  return row.display_name || row.name;
}

export function directGrantRefs(principalId: string, grants: Grant[]): DirectGrantRef[] {
  return grants.map((grant) => ({ id: grant.id, path: grant.path, principalId }));
}

/** Union of direct grants. `count` is how many selected principals hold the path. */
export function unionDirectGrants(byPrincipal: Iterable<DirectGrantRef[]>): GrantUnionRow[] {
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

export function inheritedSource(grant: EffectiveGrant): string {
  const name = grant.source_name || grant.inherited_from || "";
  if (grant.source_type && name && !name.startsWith(`${grant.source_type}:`)) {
    return `${grant.source_type}:${name}`;
  }
  return name || "inherited";
}

export function inheritedGrantRows(directPaths: Set<string>, effective: EffectiveGrant[]) {
  const seen = new Set<string>();
  const rows: { path: string; source: string }[] = [];
  for (const grant of effective) {
    if (!grant.inherited || directPaths.has(grant.path) || seen.has(grant.path)) continue;
    seen.add(grant.path);
    rows.push({ path: grant.path, source: inheritedSource(grant) });
  }
  return rows.sort((a, b) => a.path.localeCompare(b.path));
}
