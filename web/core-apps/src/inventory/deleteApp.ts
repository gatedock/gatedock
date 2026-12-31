import type { SoleGrant } from "../types";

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
