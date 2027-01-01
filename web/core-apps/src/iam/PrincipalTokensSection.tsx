import { useEffect, useState } from "react";
import { TokenCreate, TokenList, type TokenCreateBody } from "@gatedock/ui";
import { api } from "../api";
import type { MintedToken, Principal, Token } from "../types";
import { EmptyState } from "../shared/EmptyState";
import type { IAMAccess } from "./access";

type PrincipalTokensSectionProps = {
  principal: Principal;
  access: IAMAccess;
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

function canCreateFor(principal: Principal, access: IAMAccess): boolean {
  if (principal.type === "service_account") return access.permissions.service_accounts_manage_tokens;
  if (principal.type === "app") return access.permissions.tokens_create;
  return false;
}

function canListFor(principal: Principal, access: IAMAccess): boolean {
  if (access.permissions.tokens_read) return true;
  return canCreateFor(principal, access);
}

export function PrincipalTokensSection({ principal, access }: PrincipalTokensSectionProps) {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [creating, setCreating] = useState(false);
  const canList = canListFor(principal, access);
  const canCreate = canCreateFor(principal, access);
  const ownerType = principal.type === "app" ? "app" : "service_account";

  async function load() {
    if (!canList) return;
    const list = await api<Token[]>(
      `/apps/iam/api/tokens?owner_type=${encodeURIComponent(ownerType)}&owner_id=${encodeURIComponent(principal.id)}`,
    );
    setTokens(list ?? []);
  }

  useEffect(() => {
    setError(null);
    setCreating(false);
    load().catch((e: unknown) => setError(errorText(e)));
  }, [principal.id, principal.type, canList]);

  async function createToken(body: TokenCreateBody) {
    setError(null);
    try {
      const minted = await api<MintedToken>("/apps/iam/api/tokens", {
        method: "POST",
        body: JSON.stringify({
          name: body.name,
          description: body.description,
          expires_in_days: body.expires_in_days,
          owner_type: ownerType,
          owner_id: principal.id,
        }),
      });
      await load();
      return minted.token;
    } catch (e: unknown) {
      setError(errorText(e));
      throw e;
    }
  }

  async function revoke(id: string) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}`, { method: "DELETE" });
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
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}/delete`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  if (!canList && !canCreate) return null;

  return (
    <section className="gd-stack">
      {error ? <p className="gd-muted">{error}</p> : null}
      <TokenList
        tokens={tokens}
        busy={busy}
        canAct={access.permissions.tokens_revoke}
        heading="Tokens"
        canCreate={canCreate && !creating}
        onCreate={() => setCreating(true)}
        createPanel={
          <TokenCreate
            key={principal.id}
            kind={ownerType}
            creating={creating}
            onCreatingChange={setCreating}
            onCreate={createToken}
          />
        }
        empty={<EmptyState>No tokens for this principal.</EmptyState>}
        onRevoke={(id) => void revoke(id)}
        onDelete={(id) => void remove(id)}
      />
    </section>
  );
}
