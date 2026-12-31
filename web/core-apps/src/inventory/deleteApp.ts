import type { ManagedRoleDelete, SoleGrant } from "../types";

export function alsoDeleteGrantsLabel(count: number): string {
  return `Also delete these ${count} grants`;
}

export function deleteAppQuery(deleteGrants: boolean): string {
  return deleteGrants ? "?delete_grants=true" : "?delete_grants=false";
}

export function soleGrantLabel(grant: SoleGrant): string {
  const who = grant.principal_name || grant.principal_id;
  const kind = grant.principal_type ? `${grant.principal_type} ` : "";
  return `${grant.path} — ${kind}${who}`.trim();
}

export function managedRoleDeleteLabel(role: ManagedRoleDelete): string {
  const name = role.slug || role.name || role.id;
  const n = role.assignee_count || 0;
  const who = n === 1 ? "1 principal" : `${n} principals`;
  return `${name} — ${who} assigned or inheriting`;
}
