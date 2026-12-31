import type { ManagedRoleDelete } from "../types";

export function alsoDeleteRoutesGrantsLabel(appId: string, count: number): string {
  return `Also delete ${count} grants under /Routes/${appId}/`;
}

export function deleteAppQuery(deleteGrants: boolean): string {
  return deleteGrants ? "?delete_grants=true" : "?delete_grants=false";
}

export function managedRoleDeleteLabel(role: ManagedRoleDelete): string {
  const name = role.slug || role.name || role.id;
  const n = role.assignee_count || 0;
  const who = n === 1 ? "1 principal" : `${n} principals`;
  return `${name} — ${who} assigned or inheriting`;
}
