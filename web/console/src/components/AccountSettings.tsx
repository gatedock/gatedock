import { useEffect, useMemo, useState } from "react";
import { KeyRound, Trash2, X } from "lucide-react";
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

function formatWhen(value?: string | null): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

function formatExpires(value?: string | null): string {
  if (!value) return "Never";
  return formatWhen(value);
}

type ExpiryChoice = "1" | "7" | "30" | "365" | "never" | "custom";

function expiresInDays(choice: ExpiryChoice, customDays: number): number | null {
  if (choice === "never") return null;
  if (choice === "custom") return customDays;
  return Number(choice);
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
  const [creating, setCreating] = useState(false);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [expiryChoice, setExpiryChoice] = useState<ExpiryChoice>("30");
  const [customDays, setCustomDays] = useState(30);
  const [selectedScopes, setSelectedScopes] = useState<string[]>([]);
  const [shownOnce, setShownOnce] = useState<string | null>(null);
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

  async function createToken() {
    if (!canCreate) return;
    setBusy(true);
    setError(null);
    try {
      const minted = await createMyToken({
        name: name.trim(),
        description: description.trim(),
        scopes: selectedScopes.map((path) => ({ path })),
        expires_in_days: expiresInDays(expiryChoice, customDays),
      });
      setShownOnce(minted.token);
      setCreating(false);
      setName("");
      setDescription("");
      setExpiryChoice("30");
      setCustomDays(30);
      setSelectedScopes([]);
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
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
          <button type="button" className="account-settings-close" aria-label="Close Account Settings" onClick={onClose}>
            <X size={18} aria-hidden />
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
            {canCreate ? (
              <button type="button" className="account-btn primary" disabled={busy} onClick={() => setCreating(true)}>
                Create token
              </button>
            ) : (
              <p className="account-settings-readonly">
                Creating a personal access token requires /IAM/Tokens/CreateSelf.
              </p>
            )}
          </div>

          {error ? (
            <p className="account-settings-error" role="alert">
              {error}
            </p>
          ) : null}

          {shownOnce ? (
            <div className="account-token-once" role="status">
              <strong>Token (shown once):</strong> <code>{shownOnce}</code>
              <p>Store this token now. It will not be shown again.</p>
            </div>
          ) : null}

          {creating ? (
            <form
              className="account-token-form"
              onSubmit={(e) => {
                e.preventDefault();
                void createToken();
              }}
            >
              <label>
                Name
                <input value={name} onChange={(e) => setName(e.target.value)} required maxLength={128} />
              </label>
              <label>
                Description
                <input value={description} onChange={(e) => setDescription(e.target.value)} maxLength={512} />
              </label>
              <label>
                Expires in
                <select value={expiryChoice} onChange={(e) => setExpiryChoice(e.target.value as ExpiryChoice)}>
                  <option value="1">1 day</option>
                  <option value="7">7 days</option>
                  <option value="30">30 days</option>
                  <option value="365">365 days</option>
                  <option value="never">Never</option>
                  <option value="custom">Custom…</option>
                </select>
              </label>
              {expiryChoice === "custom" ? (
                <label>
                  Custom expiry days
                  <input
                    type="number"
                    min={1}
                    value={customDays}
                    onChange={(e) => setCustomDays(Number(e.target.value) || 1)}
                  />
                </label>
              ) : null}
              {expiryChoice === "never" ? (
                <p className="account-settings-readonly">This token never expires. Revoke it when it's no longer needed.</p>
              ) : null}
              <fieldset>
                <legend>Scopes</legend>
                <p className="account-settings-readonly">
                  Scopes cannot exceed your current permissions. Leave all unchecked for an unscoped token that still
                  intersects your grants at request time.
                </p>
                {scopeChoices.length === 0 ? (
                  <p className="account-settings-readonly">You have no effective permissions to scope.</p>
                ) : (
                  <div className="account-scope-list">
                    {scopeChoices.map((path) => (
                      <label key={path} className="account-scope-item">
                        <input
                          type="checkbox"
                          checked={selectedScopes.includes(path)}
                          onChange={(e) => {
                            setSelectedScopes((prev) =>
                              e.target.checked ? [...prev, path] : prev.filter((item) => item !== path),
                            );
                          }}
                        />
                        <code>{path}</code>
                      </label>
                    ))}
                  </div>
                )}
              </fieldset>
              <div className="account-token-form-actions">
                <button type="button" className="account-btn" disabled={busy} onClick={() => setCreating(false)}>
                  Cancel
                </button>
                <button
                  type="submit"
                  className="account-btn primary"
                  disabled={busy || !name.trim() || (expiryChoice === "custom" && customDays < 1)}
                >
                  Create
                </button>
              </div>
            </form>
          ) : null}

          {tokens.length === 0 ? (
            <p className="account-settings-readonly">No personal access tokens yet.</p>
          ) : (
            <div className="account-token-table-wrap">
              <table className="account-token-table">
                <thead>
                  <tr>
                    <th>Name</th>
                    <th>Description</th>
                    <th>Prefix</th>
                    <th>Created</th>
                    <th>Expires</th>
                    <th>Status</th>
                    <th> </th>
                  </tr>
                </thead>
                <tbody>
                  {tokens.map((token) => {
                    const revoked = Boolean(token.revoked_at);
                    return (
                      <tr key={token.id}>
                        <td>{token.name}</td>
                        <td>{token.description || "—"}</td>
                        <td>
                          <code>{token.prefix}</code>
                        </td>
                        <td>{formatWhen(token.created_at)}</td>
                        <td>{formatExpires(token.expires_at)}</td>
                        <td>{revoked ? "Revoked" : "Active"}</td>
                        <td className="account-token-actions">
                          {!revoked ? (
                            <button type="button" className="account-btn" disabled={busy} onClick={() => void revoke(token.id)}>
                              Revoke
                            </button>
                          ) : null}
                          <button
                            type="button"
                            className="account-btn danger"
                            disabled={busy}
                            aria-label={`Delete ${token.name}`}
                            onClick={() => void remove(token.id)}
                          >
                            <Trash2 size={14} aria-hidden /> Delete
                          </button>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
    </div>
  );
}
