import { useEffect, useState } from "react";
import {
  ManageGrantsDialog,
  TokenList,
  tokenScopePaths,
  uncoveredScopePaths,
  type TokenListItem,
} from "@gatedock/ui";
import { api } from "../api";
import type { Principal, Token } from "../types";
import { EmptyState } from "../shared/EmptyState";
import type { IAMAccess } from "./access";

type UserTokensSectionProps = {
  principal: Principal;
  access: IAMAccess;
  anchor: HTMLElement | null;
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

export function UserTokensSection({ principal, access, anchor }: UserTokensSectionProps) {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState<Token | null>(null);
  const [scopeChoices, setScopeChoices] = useState<string[]>([]);
  const [ownerGrants, setOwnerGrants] = useState<string[]>([]);
  const canView = access.permissions.users_tokens_view;
  const canRevoke = access.permissions.users_tokens_revoke;
  const canDelete = access.permissions.users_tokens_delete;
  const canEditScopes = access.permissions.users_tokens_edit_scopes;
  const base = `/apps/iam/api/users/${encodeURIComponent(principal.id)}/tokens`;

  async function load() {
    if (!canView) return;
    const list = await api<Token[]>(base);
    setTokens(list ?? []);
  }

  useEffect(() => {
    setError(null);
    setEditing(null);
    load().catch((e: unknown) => setError(errorText(e)));
  }, [principal.id, canView]);

  async function revoke(id: string) {
    setBusy(true);
    setError(null);
    try {
      await api(`${base}/${encodeURIComponent(id)}/revoke`, { method: "POST" });
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function remove(id: string) {
    setBusy(true);
    setError(null);
    try {
      await api(`${base}/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function openScopes(token: TokenListItem) {
    const match = tokens.find((row) => row.id === token.id);
    if (!match) return;
    setError(null);
    try {
      const options = await api<{ permissions?: string[]; effective?: string[] }>(`${base}/scope-options`);
      setScopeChoices(options.permissions ?? []);
      setOwnerGrants(options.effective ?? []);
      setEditing(match);
    } catch (e: unknown) {
      setError(errorText(e));
    }
  }

  async function saveScopes(next: string[]) {
    if (!editing) return;
    setBusy(true);
    setError(null);
    try {
      await api(`${base}/${encodeURIComponent(editing.id)}`, {
        method: "PATCH",
        body: JSON.stringify({ scopes: next.map((path) => ({ path })) }),
      });
      const list = await api<Token[]>(base);
      setTokens(list ?? []);
      setEditing((current) => (current ? (list ?? []).find((row) => row.id === current.id) ?? null : current));
    } catch (e: unknown) {
      setError(errorText(e));
      throw e;
    } finally {
      setBusy(false);
    }
  }

  if (!canView) return null;

  return (
    <section className="gd-stack">
      {error ? <p className="gd-muted">{error}</p> : null}
      <TokenList
        tokens={tokens}
        busy={busy}
        canRevoke={canRevoke}
        canDelete={canDelete}
        showScopes
        heading="Tokens"
        empty={<EmptyState>No personal access tokens for this user.</EmptyState>}
        onRevoke={(id) => void revoke(id)}
        onDelete={(id) => void remove(id)}
        onEditScopes={canEditScopes ? (token) => void openScopes(token) : undefined}
      />
      <ManageGrantsDialog
        mode="scopes"
        scopesOpen={Boolean(editing)}
        scopeSubject={editing?.name}
        scopes={tokenScopePaths(editing?.scopes)}
        uncoveredScopes={uncoveredScopePaths(editing?.scopes)}
        scopeOptions={scopeChoices}
        effectiveGrants={ownerGrants}
        anchor={anchor}
        onClose={() => setEditing(null)}
        onScopesChange={saveScopes}
      />
    </section>
  );
}
