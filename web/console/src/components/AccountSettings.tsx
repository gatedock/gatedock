import { useEffect, useMemo, useState } from "react";
import { KeyRound, X } from "lucide-react";
import { TokenCreate, TokenList, type TokenCreateBody } from "@gatedock/ui";
import {
  createMyToken,
  deleteMyToken,
  listMyTokens,
  revokeMyToken,
  type Me,
  type PersonalToken,
} from "../api";

type AccountSettingsProps = {
  me: Me;
  onClose: () => void;
};

function displayNameOf(me: Me): string {
  return me.display_name || me.username;
}

function initialsOf(me: Me): string {
  return displayNameOf(me)
    .split(/\s+/)
    .map((s) => s[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();
}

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

export function AccountSettings({ me, onClose }: AccountSettingsProps) {
  const [tokens, setTokens] = useState<PersonalToken[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const canCreate = Boolean(me.tokens_create_self);
  const effective = me.effective ?? [];

  async function load() {
    const list = await listMyTokens();
    setTokens(list);
  }

  useEffect(() => {
    load().catch((e: unknown) => setError(errorText(e)));
  }, []);

  const scopeChoices = useMemo(() => {
    const seen = new Set<string>();
    const out: string[] = [];
    for (const path of effective) {
      if (!path || seen.has(path)) continue;
      seen.add(path);
      out.push(path);
    }
    return out.sort((a, b) => a.localeCompare(b));
  }, [effective]);

  async function createToken(body: TokenCreateBody) {
    if (!canCreate) throw new Error("Creating a personal access token requires /IAM/Tokens/CreateSelf.");
    setError(null);
    try {
      const minted = await createMyToken({
        name: body.name,
        description: body.description,
        expires_in_days: body.expires_in_days,
        scopes: body.scopes.map((path) => ({ path })),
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
      await revokeMyToken(id);
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function remove(id: string) {
    if (!window.confirm("Delete this token? It cannot be recovered.")) return;
    setBusy(true);
    setError(null);
    try {
      await deleteMyToken(id);
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="account-settings-backdrop" role="presentation" onClick={onClose}>
      <div
        className="account-settings"
        role="dialog"
        aria-modal="true"
        aria-labelledby="account-settings-title"
        onClick={(e) => e.stopPropagation()}
      >
        <header className="account-settings-header">
          <h2 id="account-settings-title">Account Settings</h2>
          <button
            type="button"
            className="account-settings-close"
            aria-label="Close"
            title="Close"
            onClick={onClose}
          >
            <X size={16} aria-hidden />
          </button>
        </header>

        <section className="account-settings-profile">
          <span className="user-avatar account-settings-avatar" aria-hidden>
            {initialsOf(me)}
          </span>
          <div>
            <div className="account-settings-name">{displayNameOf(me)}</div>
            <div className="account-settings-meta">{me.username}</div>
            {me.email ? <div className="account-settings-meta">{me.email}</div> : null}
            <p className="account-settings-readonly">Name is read-only.</p>
          </div>
        </section>

        <section className="account-settings-tokens">
          <div className="account-settings-tokens-head">
            <h3>
              <KeyRound size={16} aria-hidden /> Personal access tokens
            </h3>
            {!canCreate ? (
              <p className="account-settings-readonly">
                Creating a personal access token requires /IAM/Tokens/CreateSelf.
              </p>
            ) : null}
          </div>

          {error ? (
            <p className="account-settings-error" role="alert">
              {error}
            </p>
          ) : null}

          <TokenCreate kind="user" canCreate={canCreate} scopeChoices={scopeChoices} onCreate={createToken} />

          <TokenList
            tokens={tokens}
            busy={busy}
            empty={<p className="account-settings-readonly">No personal access tokens yet.</p>}
            onRevoke={(id) => void revoke(id)}
            onDelete={(id) => void remove(id)}
          />
        </section>
      </div>
    </div>
  );
}
